# How Matinee transcoding works

How the server decides between direct play, remux and transcode, and which settings and variables control it.

Related documents:

- [GPU.md](GPU.md): set up NVIDIA, Intel Quick Sync and VAAPI for containers.
- [API.md](API.md#streaming): the streaming endpoints for client developers.
- [matinee-ffmpeg](https://github.com/getmatinee/matinee-ffmpeg/blob/main/README.md): the FFmpeg build Matinee ships and [its patches](https://github.com/getmatinee/matinee-ffmpeg/blob/main/patches/README.md).

## Where the code lives

Engine, in `matinee-server/internal/transcode/`:

| File | Content |
|------|---------|
| `session.go` | sessions, quality ladder, audio and subtitle renditions |
| `writer.go` | the running FFmpeg processes of a session, throttling and seeks |
| `encoder.go` | FFmpeg arguments per encoder, HDR tone mapping |
| `directplay.go`, `client_capabilities.go` | what a client can play and whether a stream is copied |
| `capabilities.go`, `hwprobe.go`, `renderdevice.go`, `gpuhost*.go` | hardware detection and the test encode at start |
| `preset.go` | threads and preset for software encoding |
| `keyframes.go` | keyframe list for the live remux |
| `probe.go`, `probe_cache.go`, `memocache.go` | ffprobe and its cache |
| `download.go`, `render.go`, `audio_rendition.go`, `subtitle_download.go` | offline renders, audio renditions, downloaded subtitles |
| `trickplay.go` | preview thumbnails |
| `prune.go`, `thumbcache.go` | cache cleanup |
| `albumart.go`, `languages.go` | single-frame images, language names |

HTTP handlers, in `matinee-server/internal/api/`:

| File | Content |
|------|---------|
| `streaming.go` | session creation, stream tokens, playlists and segments |
| `stream_admission.go` | stream limit per account |
| `stream_auth.go`, `playback_stop.go` | token checks, stops by an administrator |
| `downloads.go`, `audio_variant.go` | offline downloads, audio renditions |
| `trickplay.go`, `trickplay_index.go`, `trickplay_pregen.go` | preview thumbnails and their scheduled job |
| `settings_transcoding.go` | transcoding settings |

HLS playlists and WebVTT segments are built in `matinee-server/internal/stream/`.

## The decision flow

`POST /api/stream/sessions` decides how a file is played. The server checks in this order:

1. The account may play the file. A playback that an administrator stopped answers `403` with code `player.stoppedByAdmin`.
2. The account is below "Max simultaneous streams per account" (`max_concurrent_streams`) from **Server settings -> Playback**, where 0 means no limit. The limit counts titles, and a title stays counted for 30 seconds after its last request. A refusal answers `429` with code `player.streamLimitReached`.
3. An audio file is sent as it is or as an AAC rendition.
4. A video the client can play is sent as it is (direct play).
5. Every other video becomes an HLS session. The video is copied when live remux is enabled and possible, otherwise it is transcoded.

The `format` field of the answer is `mp4` for every direct play, `hls` or `audio`. The real container of a direct play is in `container`.

### Audio files

The qualities `high`, `medium` and `low` request an AAC rendition at 320, 192 or 128 kbit/s. FLAC and WAV files always get one, other files only when their bitrate is more than 32 kbit/s above the target. While a rendition is being made, the original plays, and the next start uses the rendition.

When the client sends `audio_codecs` and the file uses another codec, only a rendition is played, at 320 kbit/s unless a lower quality was requested. The request waits up to 30 seconds for it and then answers `503` with `audio_transcode_pending`.

### Direct play

The client gets the original file with range support when all of this is true:

- The picture fits the requested quality.
- The picture fits "Maximum resolution", or an entry of `video_limits` covers it. With the default of 1080, a 4K file plays directly on a TV that decodes 4K and is transcoded to 1080p for every other device.
- The bitrate is within "Maximum bitrate (kbit/s)". This is only checked when "Apply the bitrate limit to direct play too" is on.
- The client listed the container in `containers`.
- The client can play the video:
  - H.264 with 8 bits, 4:2:0, up to High profile and level 5.1
  - HEVC Main or Main 10, 4:2:0, up to level 5.1, when `video_codecs` lists it
  - AV1 or VP9 with 8 or 10 bits, 4:2:0, when an entry of `video_limits` covers size, frame rate, color depth and HDR
- The file has at least one audio track, and `audio_codecs` covers every audio track.
- The request has no `subtitle_track_index` and no `force_hls: true`, and `audio_track_index` only together with `switches_audio: true`. The Android apps send it, because their player selects the audio track in the file.

A client that sends no lists is treated as playing H.264 and AAC in MP4.

The Android and Apple apps report the limits of the hardware decoders in `video_limits`. The web app reports what the browser calls smooth, above 1080p only with a hardware decoder. All of them mark their 10-bit entries with `:hdr` when the screen shows HDR. For any other screen, HDR video that needs an entry is transcoded with tone mapping.

When direct play fails on the device, the client sends `force_hls: true` with the previous attempt ID and continues at the current position. This session encodes video and audio.

### Live remux

Off by default, enabled with `TRANSCODE_LIVE_REMUX=true`. The session copies the video into HLS segments that start on the keyframes of the file. It is used when:

- the video is H.264 within the direct play limits and fits the requested height
- no subtitle is burned in and `force_hls` is not set
- keyframes are at most 12 seconds apart, with a median distance of at least 0.5 seconds, and there are at most 20,000
- the file is on a disk or mount of the server and not streamed from a remote source

The bitrate limit does not apply to a remux.

### Transcode ladder

The output is H.264 in SDR. The player switches between these steps:

| Height | Video bitrate (kbit/s) |
|--------|------------------------|
| 2160 | 18000 |
| 1080 | 6000 |
| 720 | 3000 |
| 480 | 1500 |
| 360 | 800 |

The ladder stops at the source height, the requested quality and "Maximum resolution". "Maximum bitrate (kbit/s)" caps the bitrate of every step, and so does the bitrate of an H.264 source.

A wide film such as 1920x800 gets an extra top step at its own size. For upright videos the height in the table is the short side, so 1080x1920 counts as 1080. `BANDWIDTH` in the master playlist is the video target plus the highest audio bitrate of the session.

### HLS audio

Every audio track of the file is its own rendition:

| Source | Rendition |
|--------|-----------|
| Mono, stereo | AAC stereo, 160 kbit/s |
| Surround | AAC with up to 5.1 channels, 384 kbit/s |
| AC-3 or E-AC-3 | copied, when all tracks have the same codec and the client listed it in `hls_audio_codecs` |

`TRANSCODE_HLS_AUDIO_COPY=false` turns the copy off.

## Session architecture

One FFmpeg process runs per rendition in use. It encodes ahead of the player, pauses at `TRANSCODE_AHEAD_HIGH` segments and continues at `TRANSCODE_AHEAD_LOW`. A jump of more than `TRANSCODE_SEEK_THRESHOLD` segments restarts it at the new position. After a start or a seek, a separate short process encodes the first video segment.

| Event | Result |
|-------|--------|
| A rendition is no longer requested after a switch | its process stops after 20 seconds |
| The client stops requesting segments | all processes stop after 3 x `TRANSCODE_AHEAD_HIGH` x segment duration, at least 2 minutes. The default is 192 seconds |
| No request for `SESSION_IDLE_TIMEOUT_MIN` | the session is removed. A later request with a valid token rebuilds it under the same URL |
| The file breaks off before its stated length | the segments behind the break answer `422` with `player.fileDamaged` |
| No segment for 75 seconds while the client keeps asking | the encoder is stopped and the request answers `500` with `player.transcodeFailed` |
| The cache disk is full | the request answers `507` with `player.storageFull`. The encoder tries again after 10 seconds |
| The client deletes the session or an administrator stops it | the session is not rebuilt |
| The encoder changes during playback | the playlists mark the segment with `#EXT-X-DISCONTINUITY` |

Answers of a segment request:

| Status | Meaning |
|--------|---------|
| `404` | the segment lies past the end of its track, or the session is gone |
| `500`, code `player.transcodeFailed` | encoding failed three times at this position |
| `503`, code `player.serverBusy`, `Retry-After: 1` | the server is at its limit or shutting down, or the segment took longer than 40 seconds. Try again |

Segments are stored under `HLS_CACHE_PATH`. The session directories in it are deleted at every start.

## Hardware acceleration

At start the server encodes a short clip with each encoder it finds, in the order NVENC, Quick Sync, VAAPI. The first one that works is used, otherwise libx264.

| Encoder | Requirement on Linux | Requirement on Windows |
|---------|----------------------|------------------------|
| NVENC | `/dev/nvidia0` or `/dev/nvidiactl` | NVIDIA driver with `nvEncodeAPI64.dll` |
| Quick Sync | a render node of an Intel GPU | Intel driver |
| VAAPI | a render node of an Intel or AMD GPU | not available |

"Hardware acceleration" under **Server settings -> Playback -> Transcoding** selects an encoder by hand. An encoder that failed the test cannot be used, and the page shows the reason.

`TRANSCODE_HW_PROBE=off` skips the test and trusts the detected devices. Quick Sync on Windows and subtitle burn-in on the GPU are then not available.

What runs where:

| Encoder | Decode and scale | HDR to SDR |
|---------|------------------|------------|
| NVENC | GPU | GPU, or CPU when the FFmpeg build has no `tonemap_cuda` |
| Quick Sync, VAAPI | GPU, or CPU for HDR and when the FFmpeg build has no `scale_qsv` or `scale_vaapi` | CPU |
| libx264 | CPU | CPU |

A PQ source without luminance metadata is treated as mastered at 1000 nits.

Fallbacks, for playback and downloads:

- A source the GPU cannot decode is decoded on the CPU and still encoded on the GPU. Examples are AV1 on a card without an AV1 decoder, 10-bit H.264, 4:2:2 and DivX 3.
- When the hardware encoder fails or produces nothing within 15 seconds, this session continues with libx264. The log shows a warning with the FFmpeg command. Other sessions keep the GPU.

"Software encoder speed" sets the libx264 preset, from `medium` to `superfast`. "Automatic" uses `veryfast`, or `superfast` on four CPU cores or fewer. When encoding is slower than playback, the session switches to the next faster preset.

## Subtitles, trickplay, markers

### Subtitles

| Type | Delivery |
|------|----------|
| Text tracks in the file | WebVTT |
| `.srt`, `.vtt`, `.ass` and `.ssa` files next to the video | WebVTT |
| Image-based tracks (PGS, VobSub, DVB, XSUB) | burned into the video |

- Text subtitles are HLS renditions in a session and `GET /api/stream/subtitle` in direct play. The whole track is also available through its `vtt_url`.
- The conversion to WebVTT loses ASS styling and fonts.
- A request for a whole track answers `422` with `subtitle_conversion_failed` when FFmpeg cannot convert it, and `503` with `Retry-After` while the conversion can still finish.
- `subtitle_offset_ms` in a subtitle or master playlist URL moves the cues of text subtitles, see [API.md](API.md#streaming).

`GET /api/media-files/:id/tracks` marks image-based tracks with `burn_in: true`. The client sends the track as `subtitle_track_index` when it creates the session. Burn-in always transcodes. The subtitle is drawn on the GPU with NVENC when the test at start succeeded. Servers with Quick Sync or VAAPI encode these sessions on the CPU.

An administrator can turn off "Allow subtitle burn-in". The tracks are then not offered, and a request for one answers `422` with `subtitle_burn_in_disabled`.

### Preview thumbnails

- Thumbnails are 320 pixels wide and packed into JPEG sheets of 5x5, stored under `<METADATA_CACHE_PATH>/trickplay/<file id>/`.
- One thumbnail covers 10 seconds, or 5 with "Preview interval". A change applies to new sets only.
- Only keyframes are read. A file with few keyframes shows the same picture several times in a row.
- A file gets its thumbnails when it is played for the first time. A replaced file gets new ones. A file that fails is tried again after 24 hours.
- "Create preview thumbnails" in the library settings is on for video libraries. Turning it off deletes the thumbnails of the library, and `/api/trickplay/:fileId/manifest` and its images answer `404`. Audio libraries have none.
- The scheduled job "Create preview thumbnails ahead of time" covers the rest of the library. It is off by default.

| Job option | Default | Values |
|------------|---------|--------|
| Interval | 24 hours | up to 720 hours |
| "Parallel files" | 1 | 1 to 4 |
| "CPU priority" | Low | Low, Normal |
| "Pause while videos play" | on | on, off |

The job stops when the cache reaches 95 percent of "Preview thumbnails (GB)". Administrators then see a message with the number of files left.

### Markers

`GET /api/playback/markers/:media_file_id` returns the recap, intro and credits segments of a file. A scheduled job finds them, see `matinee-server/internal/introdetect`. Chapters are part of the stream session answer.

## Shared process budgets and shutdown

| Work | Processes at once |
|------|-------------------|
| Live playback | `TRANSCODE_MAX_LIVE_WRITERS` slots, each for one video and one audio process of a session |
| First segment after a start or seek, subtitles, ffprobe, artwork | `TRANSCODE_MAX_JOBS` |
| Intro detection | 1. `INTRODETECT_WORKERS` does not raise this |
| Preview thumbnails | 5, one for played files and up to 4 for the scheduled job |
| Downloads | `TRANSCODE_MAX_JOBS` minus 1, at least 1 |

A new session on a full server first stops abandoned processes and waits up to 5 seconds for them. When no slot is free, it answers `503`.

These limits count processes. They do not guarantee that the CPU, the disk or the GPU can keep up. Measure how many streams your server handles.

Stopping the server takes up to about 50 seconds, plus the time to write the play history. The supplied Compose files and Linux packages allow 75 seconds. Set the same stop timeout in your own deployment, or play history can be lost.

## Offline downloads

The phone apps download the original file when the device can play it, it fits the requested height and no other audio language is chosen. Otherwise the server renders an MP4:

| Stream | Copied when | Otherwise |
|--------|-------------|-----------|
| Video | it is H.264, or HEVC on a device that supports it, and fits the requested height | H.264 with the preset `fast` in software, or the hardware encoder |
| Audio | it is mono or stereo in AAC, or in AC-3, E-AC-3, MP3 or ALAC on a device that supports it | AAC stereo, 160 kbit/s |

- iOS does not play HEVC tagged `hev1`. Such a file is copied into an MP4 tagged `hvc1` with all audio tracks.
- When a copy fails, the stream is encoded. When the hardware encoder fails, libx264 is used.
- "Maximum resolution" and "Maximum bitrate (kbit/s)" do not apply to downloads.
- `DOWNLOAD_MAX_CONCURRENT` and `DOWNLOAD_AUDIO_MAX_CONCURRENT` set how many renders run at once. Raise `TRANSCODE_MAX_JOBS` as well when they exceed the download processes above.
- At most 64 renders run or wait, 16 per account. Further requests answer `503` with `Retry-After: 1`.
- A video render is cancelled after 4 hours, an audio render after 30 minutes.
- A failed render is not tried again for 6 hours.
- A render larger than "Offline downloads (GB)" fails.

Renders are stored under `<METADATA_CACHE_PATH>/downloads/`:

| File | Meaning |
|------|---------|
| `{key}.mp4` | finished video |
| `{fileID}-a{kbps}.m4a` | finished audio rendition |
| `{fileID}-sub-{hash}.vtt` | text subtitle |
| `{key}.mp4.part` | render in progress |
| `{key}.progress` | progress of the running render |
| `{key}.failed` | failed render, blocks a new attempt for 6 hours |
| `*.source` | size and modification time of the source. A changed source is rendered again |

The key is `{fileID}-{maxHeight}`, followed by `-{lang}` for a chosen audio language, `-hevc` for a copied HEVC video and `-{codec}` for copied audio other than AAC. The `hvc1` copy uses `{fileID}-0-remux`.

Downloads carry no subtitles inside the file. The answers of `POST /api/downloads/prepare` and `GET /api/downloads/status/:media_file_id` list the text subtitles in `subtitles`, and the app stores each one next to the video:

| Field | Meaning |
|-------|---------|
| `index` | position in the list, the same as for `/api/stream/subtitle` |
| `language` | language code, `und` when unknown |
| `title` | name of the track |
| `forced`, `default` | flags of the track, at most one track is the default |
| `url` | `/api/downloads/subtitles/{media_file_id}/{index}`, WebVTT, with the same `Authorization` header as the download |

Image-based subtitles are not available offline.

## Stream token auth

Stream URLs carry a signed token in the query string. It is valid for 6 hours and names the file, the account, the device and the session or device token that started the stream.

| Change | Effect on a running stream |
|--------|----------------------------|
| Session ended, device revoked, account locked, playback stopped by an administrator | refused at the next request |
| Library access removed, kids mode switched on | refused within 5 minutes |

A token of an HLS session cannot be used to fetch the original file.

## Knobs

### Environment variables

[DOCKER.md](DOCKER.md) explains how to pass them to a container.

| Variable | Default | Meaning |
|----------|---------|---------|
| `TRANSCODE_MAX_JOBS` | half the CPU cores, 1 to 3 | helper processes, see [process budgets](#shared-process-budgets-and-shutdown) |
| `TRANSCODE_MAX_LIVE_WRITERS` | twice `TRANSCODE_MAX_JOBS`, at least 2 | live playback slots |
| `FFMPEG_THREADS` | half the CPU cores, 2 to 6, fewer with many live slots | threads per FFmpeg process |
| `TRANSCODE_HW_PROBE` | on | `off` skips the test encode at start |
| `TRANSCODE_LIVE_REMUX` | `false` | copy H.264 video into HLS when the keyframes allow it |
| `TRANSCODE_HLS_AUDIO_COPY` | `true` | copy AC-3 and E-AC-3 into HLS for clients that support it |
| `TRANSCODE_AHEAD_HIGH` | 16 | pause encoding this many segments ahead of the client |
| `TRANSCODE_AHEAD_LOW` | 10 | continue encoding at this many segments ahead |
| `TRANSCODE_SEEK_THRESHOLD` | 20 | a request this many segments beyond the encoder counts as a seek |
| `SESSION_IDLE_TIMEOUT_MIN` | 30 | minutes without a request before a session is removed, 1 to 1440 |
| `HLS_CACHE_PATH` | `/tmp/matinee-hls` | directory for HLS segments |
| `DOWNLOAD_MAX_CONCURRENT` | 1 | parallel video renders for downloads, 1 to 8 |
| `DOWNLOAD_AUDIO_MAX_CONCURRENT` | 2 | parallel audio renders, 1 to 8 |
| `CUDA_CACHE_PATH` | `/data/cuda-cache` in the image, `/var/lib/matinee/cuda-cache` in the Linux packages | cache for compiled CUDA code. It must be writable and persistent, or every hardware transcode starts slowly |
| `SEGMENT_DURATION` | 4 | first start only, see `segment_duration` |
| `HLS_CACHE_MAX_GB`, `TRICKPLAY_CACHE_MAX_GB`, `DOWNLOAD_CACHE_MAX_GB` | 10, 50, 20 | first start only, see the cache budgets |

Variables marked "first start only" are copied into the settings once and ignored afterwards.

The values must satisfy `TRANSCODE_AHEAD_LOW` < `TRANSCODE_AHEAD_HIGH` < `TRANSCODE_SEEK_THRESHOLD`, otherwise all three defaults are used. `TRANSCODE_SEEK_THRESHOLD` must also be larger than the buffer of the client in segments. A higher `TRANSCODE_AHEAD_HIGH` helps clients that stutter and costs CPU time and disk space.

### Settings

**Server settings -> Playback**, or `/api/settings/transcoding`:

| Field | Label | Default | Values |
|-------|-------|---------|--------|
| `segment_duration` | "Segment duration (seconds)" | 4 | 2 to 10 |
| `max_remote_height` | "Maximum resolution" | 1080 | up to 4320. A taller file plays directly only when `video_limits` of the client covers it |
| `max_remote_bitrate_kbps` | "Maximum bitrate (kbit/s)" | 6000 | 0 for no limit |
| `direct_play_bitrate_cap` | "Apply the bitrate limit to direct play too" | off | needs a bitrate limit |
| `subtitle_burn_in` | "Allow subtitle burn-in" | on | |
| `hw_accel_override` | "Hardware acceleration" | `auto` | `auto`, `software`, `nvenc`, `qsv`, `vaapi` |
| `software_preset` | "Software encoder speed" | `auto` | `auto`, `medium`, `fast`, `faster`, `veryfast`, `superfast` |
| `trickplay_interval` | "Preview interval" | 10 | 10 or 5 seconds |
| `hls_cache_max_gb` | "Streaming cache (GB)" | 10 | at least 0.5 |
| `trickplay_cache_max_gb` | "Preview thumbnails (GB)" | 50 | at least 0.5 |
| `download_cache_max_gb` | "Offline downloads (GB)" | 20 | at least 0.5 |

One GB is 1024 MB here. A budget below 0.5 is reset to its default. When a budget is lowered, the oldest entries are deleted right away, in the streaming cache within a minute. `GET /api/settings/transcoding/caches` returns the space in use as `hls_bytes`, `trickplay_bytes` and `download_bytes`.

## Mixed-load verification

`TestFFmpegPlaybackUnderBackgroundLoad` plays several sessions with seeks and audio switches while a download and an analysis process run. Run it from `matinee-server/` with the patched FFmpeg installed:

```sh
MATINEE_TEST_FFMPEG=/usr/lib/matinee/ffmpeg/bin/ffmpeg \
MATINEE_TEST_FFPROBE=/usr/lib/matinee/ffmpeg/bin/ffprobe \
MATINEE_TEST_VIEWERS=4 \
  go test -race ./internal/transcode -run TestFFmpegPlaybackUnderBackgroundLoad -count=1 -v -timeout=4m
```

| Variable | Meaning |
|----------|---------|
| `MATINEE_TEST_MEDIA` | video with at least 90 seconds and two audio tracks. Without it the test generates one |
| `MATINEE_TEST_VIEWERS` | 1 to 8 sessions, default 2 |
| `MATINEE_TEST_ENCODER` | `software` (default) or `nvenc`, which fails when the GPU is not used |

To test a GPU without installing FFmpeg, build the test with `go test -race -c ./internal/transcode` and run it in `docker.io/getmatinee/matinee-ffmpeg:9.0.3`, where the binaries are in `/opt/matinee-ffmpeg/bin`.

## Whole-server workload verification

`TestServerPlaybackWithBackgroundJobs` starts a server with its own database. Four viewers play while scans, downloads, intro detection and preview generation run. Run it from `matinee-server/` with the patched FFmpeg in `PATH`:

```sh
MATINEE_TEST_SOAK_DURATION=1h MATINEE_TEST_MEDIA=/path/to/video.mkv \
  go test -race ./internal/api -run '^TestServerPlaybackWithBackgroundJobs$' -count=1 -v -timeout=70m
```

The duration can be `10s` to `2h`. The video needs at least 110 seconds and two audio tracks. `MATINEE_TEST_ENCODER` works as above.

Neither test covers real client devices.

## Known limitations

1. Intel Quick Sync and VAAPI have not been tested on real hardware. On Windows, NVENC and Quick Sync have not been tested on real hardware either. AMD GPUs on Windows are not supported.
2. The copy of AC-3 and E-AC-3 into HLS has not been tested on a receiver, a TV or a browser. DTS and TrueHD are always converted in HLS.
3. Direct play uses the default audio track of the file. Choosing another track starts an HLS session.
4. One audio track the client cannot play prevents direct play of the whole file, for example a DTS or TrueHD extra next to AC-3.
5. Only the Android apps for TV and phone play MKV files directly. Browsers, iPhone, iPad and Apple TV get them remuxed or transcoded.
6. Downloads convert DTS and TrueHD on every device. Converted audio is stereo.
7. Image-based subtitles always need a transcode, on the CPU unless the server encodes with NVENC.
