# Matinee API

The REST API that the web app, the phone apps and the TV app use. There is no private API beside it.

## Base URL

```
http://localhost:8080/api
```

Every path below is relative to that base, so `POST /auth/login` means `http://localhost:8080/api/auth/login`.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/version` | `product`, `app_version`, `api_version`, `min_api_version`, `website_url` and `repository_url`. |
| GET | `/health` | `{"status": "ok"}`, or `503` with `{"status": "degraded"}` when the database does not answer. |
| GET | `/public/config` | `brand_name`, `display_name`, `brand_logo_url`, `brand_icon_url`, `public_web_url` and `public_api_url`. Needs no sign-in. |

The server supports the API levels from `min_api_version` to `api_version`. Both are `3` today. A native client accepts a server when its own level is in that range. If `min_api_version` is missing, only `api_version` is supported.

A request body may have 1 MiB, a logo upload 5 MiB and a profile picture 10 MiB. A larger body answers `413`. A request must arrive within two minutes.

Lists take `page`, starting at 1, and `limit`. A paged list that answers a bare array carries the total in the `X-Total-Count` header.

## Authentication

Send the token in the header:

```
Authorization: Bearer <token>
```

| Token | Lifetime | Use |
|-------|----------|-----|
| Session token (JWT) | 24 hours | From `POST /auth/login`. Used by the web app and renewed with the refresh token. |
| Refresh token (`mrt_`) | 30 days, extended at every use | Only for `POST /auth/refresh` and `POST /auth/logout`. |
| Device token (`mtk_`) | Until revoked | From `POST /me/devices` or the TV sign-in. Used by the phone and TV apps. |
| Asset token | 12 hours | From `GET /me/asset-token`. Accepted only for images, as `?token=`. |
| Stream token | 6 hours | Part of the URLs that `POST /stream/sessions` returns. |

Never put a session token into a URL. Use the asset token for images. The native apps use their device token for `/assets` URLs only until they hold an asset token.

Every client sends its installation id in `X-Matinee-Device` and describes itself once per app start with `PUT /me/device`:

```
{"name", "form_factor", "platform", "model", "os_version", "app_version"}
```

`form_factor` is `browser`, `desktop`, `phone`, `tablet`, `tv` or `car`. An empty field keeps the stored value. A browser sends only its form factor, and the server reads the rest from the user agent. A session keeps the device id it was created with, so changing or omitting the header does not turn Kids mode off.

A password has at least 8 characters and at most 72 bytes. Otherwise the answer is `400` with code `errors.passwordTooShort` or `errors.passwordTooLong`.

### Login

```
POST /auth/login
Body:     { "username": "...", "password": "...", "totp_code": "123456", "local": false }
Response: { "token": "...", "user": { ... }, "expires_at": "...", "refresh_token": "mrt_...", "refresh_expires_at": "..." }
```

`username` also accepts the email address. When the account uses two-factor authentication and `totp_code` is missing, the answer is `200 {"two_factor_required": true}`. Repeat the request with the code.

| Status | Code | Meaning |
|--------|------|---------|
| `401` | `errors.invalidCredentials` | Wrong username or password. |
| `401` | `errors.invalidAuthCode` | Wrong two-factor code. |
| `403` | `errors.accountLocked` | An admin locked the account. |
| `403` | `errors.directoryAccount` | The account has no local password, it signs in through the directory. |
| `409` | `errors.directoryLocalAccount` | A local account with this username exists and is not linked to the directory. |
| `409` | `errors.directoryConflict` | The local account is linked to another directory user. |
| `429` | `errors.tooManyAttempts` | A limit below was reached. |
| `503` | `errors.directoryUnavailable` | The directory cannot be reached. |

Limits: 10 sign-ins per minute per address, 5 two-factor codes per minute per account, and 10 wrong passwords per account in 15 minutes. Every route that asks for the account password counts toward the last one.

When a plugin provides password sign-in, the credentials go to the directory first. A name the directory does not know is checked against the local accounts. Send `"local": true` to skip the directory. The first sign-in of a directory user creates an account. An existing local account with the same username is used only after an admin linked it with `POST /admin/users/:id/link`. Name, address and admin flag follow the directory at every sign-in.

`POST /auth/refresh` returns a new session token and a new refresh token. Store the new one, because each refresh token works once. The old token returns the same replacement for another 60 seconds, in case the answer was lost. After that it counts as stolen, and the session it belongs to ends.

A password change or reset revokes all sessions, refresh tokens and device tokens of the account.

### First-run setup and registration

Except for `/auth/status` and `/auth/device/token`, every route here allows 10 requests per minute per address.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/auth/status` | `needs_setup`, true until the first admin exists, `default_language`, `default_theme`, `timezone`, `hour_format`, `allow_self_registration`, `require_registration_secret`, `password_reset_available` and `sso`. `sso` has `active`, `password` for the provider that checks the login form, and `redirect`, the providers with a `start_url` to open in the browser. While a provider is active, self-registration and password reset are off. |
| POST | `/auth/register` | Creates the first admin. Body `username`, `email`, `password`. Answers `201` like a login, and `403` once an admin exists. |
| POST | `/auth/registration/validate-secret` | Step 1, only when the server requires an invite code. Body `secret`. Answers `session_id`, or `401` with code `errors.invalidSecret`. |
| POST | `/auth/registration/start` | Step 2. Body `email`, `language` and the `session_id` of step 1. Sends a mail with a PIN and a link, both valid for 15 minutes, and answers `session_id`. |
| POST | `/auth/registration/verify-pin` | Step 3. Body `session_id`, `pin`. A wrong PIN answers `401` with code `errors.invalidPin`. |
| GET | `/auth/registration/verify` | The link in the mail, instead of step 3. Redirects to `/register` on the public web URL, with `session=<id>&verified=1` or with `error`. |
| POST | `/auth/registration/complete` | Step 4. Body `session_id`, `first_name`, `last_name`, `password`. Creates the account, with a username made from the name, and answers `201` like a login. |
| POST | `/auth/refresh` | Body `refresh_token`. Answers like a login, or `401` for an invalid token. After a `503` the token is still valid, so retry. |
| POST | `/auth/logout` | Body `refresh_token`, `device_token` or both. Revokes them and the session in the `Authorization` header, which is optional. Unknown tokens also succeed. `503` when the server could not store the change. |
| POST | `/auth/password-reset` | Body `{"identifier": "username or email"}`. Sends a link that works once within an hour, at most 3 per account in 15 minutes. Answers `200` even for an unknown account, `503` with code `errors.mailNotConfigured` without outbound mail, and `403` with code `errors.ssoLocked` while a sign-in provider is active. |
| POST | `/auth/password-reset/complete` | Body `token`, `password`. A used or expired link answers `401` with code `errors.resetLinkInvalid`. |
| POST | `/auth/sso/exchange` | Body `ticket`, `totp_code`, `verifier`. Trades the ticket of a redirect provider for a session. The ticket is valid for two minutes, also after a `two_factor_required` answer. An invalid one answers `401` with code `errors.ssoTicketInvalid`. |
| POST | `/auth/device/start` | Starts the TV sign-in. Needs `X-Matinee-Device` and the device identity as body. Answers `201` with `device_code`, `user_code`, `expires_in` and `interval` in seconds. The codes are valid for two minutes. The TV shows `user_code` as a QR code and keeps `device_code` secret. |
| POST | `/me/device-pairing/:code` | Approves the TV with this `user_code` for the signed-in account. Answers `{"status": "approved", "device_name": "..."}`, `400` with code `pairing.expired`, or `409` with code `pairing.claimed` when it is already approved. |
| POST | `/auth/device/token` | Polled by the TV with `{"device_code": "..."}` and the same `X-Matinee-Device`. Answers `202` while it waits, `200` with `id`, `token` and `user` once approved, and `400` when the code is invalid or expired. Start again after a `400`. |

The registration steps answer `403` with code `errors.selfRegisterOff` while self-registration is off. Over the limit, the TV routes answer `429` with code `pairing.slowDown`, the others with `errors.tooManyAttempts`.

A redirect provider returns the browser to `/login?sso_ticket=<ticket>`. An app adds `app_challenge` to the `start_url`, the unpadded base64url SHA-256 of a random verifier. It then receives the ticket as `matinee://sso?ticket=<ticket>` and sends the `verifier` with the exchange. The app has 10 minutes to finish.

## Catalog

All catalog routes need a signed-in user.

### Access rules

- A user sees only libraries that were granted to them. New accounts receive the default set from the server settings. Admins see every library.
- Kids mode applies to one account on one device, admins included. It shows only the libraries allowed for the child. A movie or series also needs a known age rating within the limit. Music and audiobooks have no age check.
- Media the caller may not see answers `404`.
- A title whose files are all missing is hidden everywhere and answers `404`. When only some files are missing, the title stays and those files carry `missing_since`. A season without a playable episode is hidden.
- Playlists, favorites and lists keep missing entries and mark them `unavailable`. Do not queue those.

While Kids mode is active, these routes answer `403` with `{"error": "kids_mode_active"}`:

- all admin routes and admin WebSockets
- `PUT /me/preferences`, `PUT` and `DELETE /me/account`, `PUT /me/password`, `POST` and `DELETE /me/avatar`
- `/me/totp/*`, `POST` and `DELETE /me/devices`, `POST /me/device-pairing/:code`
- `GET` and `PUT /me/kids`, `PUT` and `DELETE /me/profile-pin`

### Missing and replaced files

Requests that open a file (stream sessions, direct play, subtitles, downloads) answer:

| Status | Code | Meaning |
|--------|------|---------|
| `404` | `detailCommon.fileMissing` | The file is gone, or the caller may not see it. |
| `500` | `player.fileUnreadable` | The file exists but cannot be read. |
| `500` | `player.transcodeFailed` | FFmpeg cannot encode it. |
| `503` | `player.storageOffline` | The disk or network share of the file does not answer. `Retry-After` is set. |

A `media_file_id` stays usable after a scan replaced the file with another version. The server then uses the new file, and a `media_file_id` in the answer names it.

### Titles

`/media`, `/tv`, `/music` and `/audiobooks` share these parameters: `page` (default 1), `limit` (default 20, maximum 500), `type`, `genre`, `album_artist`, `book_series`, `library_id`, `sort` (`created_at` by default, `title`, `release_date`, `rating_average`, `duration_minutes`, `book_number`) and `order` (`asc` or `desc`, default `desc`). `/tv` takes only `page`, `limit`, `library_id`, `genre`, `sort` and `order`. `created_at` sorts a series by the day its newest episode was added. A replaced file does not change that day. They answer `media`, `total`, `page` and `limit`.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/media` | All titles. A malformed `library_id` answers `400`. |
| GET | `/media/letters` | Index for an A-Z bar, as `{"letters": [{"letter": "A", "index": 123}, ...]}`. `index` is the zero-based position of the first title under that letter. Takes the parameters of the list it belongs to. `#` stands for digits and symbols. Only `sort=title` has letters, any other sort answers an empty list. Add `listing=series` for `/tv` and `listing=book_series` for `/audiobooks?group=1`. |
| GET | `/media/:id` | One title of any type with genres and files. An album or an audiobook includes its tracks. |
| GET | `/media/:id/extended` | `available` and `details`, with `tagline`, `status`, `production_companies`, `director`, `homepage`, `original_language` and `imdb_id` where known. |
| GET | `/media/:id/cast` | Cast and crew. |
| GET | `/media/:id/related` | Similar titles, best first, in the shape of `/media`. `limit` defaults to 12, maximum 50. |
| GET | `/media/:id/extras` | Trailers and extras, see below. |
| GET | `/media/languages` | Audio and subtitle languages in the caller's libraries, most common first. |
| GET | `/tv`, `/tv/:id` | Series. Without `library_id` the list has TV series only. The detail carries `certification`, `certification_age` and `genres`. |
| GET | `/tv/:id/seasons` | Seasons of a series in the order they play, which is the newest first with `newest_first`. |
| GET | `/tv/:id/seasons/:seasonNumber/episodes` | Episodes of a season in the same order. |
| GET | `/audiobooks` | Audiobooks. With `group=1`, a book series with more than 3 books becomes one `book_series` entry. With `genre`, such an entry appears when at least half of its books carry the genre. |
| GET | `/audiobooks/series-meta?name=` | The pinned cover of a book series as `poster_url`, or an empty object. Optional `library_id`. |
| GET | `/people/:id` | Name, portrait, biography, birthday, deathday, place of birth, IMDb id and the filmography within your libraries. |
| GET | `/genres` | Genres as a bare array. Query: `type`, `library_id`, `page`, `limit` (default and maximum 500). |
| GET | `/media-files/:id/tracks` | `audio_tracks`, `subtitle_tracks`, `defaults` (the tracks the server chose for the caller), `series_media_id`, `chapters` and `subtitle_offset_ms`. `chapters` is empty when the file has none. See [Chapters](#chapters). |
| GET | `/assets?path=` | Artwork. Takes an asset token or a device token as `?token=`, or a bearer header. `w` asks for a narrower JPEG copy. A file the caller may not see answers `404`, a path that is not artwork `403`. An asset token stops working within 30 seconds when its session or device token is revoked or the account is locked. |

Related titles share a keyword, a genre or an actor. A similar release year and age rating rank them higher. Films and series recommend each other, albums only albums, audiobooks only audiobooks.

### Extras

`GET /media/:id/extras` answers `{"trailer_url": "..." | null, "trailer_in_app_only": false, "extras": [...]}`.

- `trailer_url` is a trailer on YouTube or Vimeo, or `null` when there is none or online trailers are off.
- `trailer_in_app_only` is true in Kids mode. Show the embedded player without a link to the video site, or no trailer.
- Each extra has `id`, `extra_type` (`trailer`, `featurette`, `behind_the_scenes`, `deleted_scene`, `interview`, `scene`, `short` or `other`), `title`, which may be empty, and `duration_seconds`, `width`, `height` and `still_url` when known. Trailers come first.
- `still_url` is `/api/extras/:id/still?v=<version>`. Add the `token` like for any image URL. It accepts `w`.
- An extra plays through `POST /stream/sessions` with its `id` as `media_file_id`. Its progress is not stored.

### Search

`GET /search?q=` answers `media`, `episodes`, `artists`, `tracks` and `people`, plus `limits` and `has_more` per group. `400` without `q` or for an unknown group.

| Parameter | Description |
|-----------|-------------|
| `limit` | Titles in `media`, default 20, maximum 100. The other groups are fixed: 20 episodes, 10 artists, 20 tracks, 12 people. |
| `groups` | Comma-separated groups to search, for example `groups=media,tracks`. |
| `types` | Comma-separated media types. Without `groups` the answer then has only `media`. |

- All words must match. Accents, umlaut spellings, `ss` for `ß`, ligatures and punctuation make no difference. Exact matches come first.
- Audiobooks also match their book series. Episodes match their own title and need a playable file.
- An episode has the fields of a `/playback/recent` entry, with the series in `media_id` and `title`, plus its own `id`, `still_url` and `air_date`.
- When a query of 4 or more characters leaves `media`, `artists` or `people` below its limit, matches with typos follow. A word of 5 to 8 letters may have one wrong letter, a longer one two. The first letter must be right.
- Common abbreviations (`dr`, `st`, `vol`, `pt`, `vs`) match their long forms, and the numbers 2 to 20 match roman numerals.

### Music

| Method | Path | Description |
|--------|------|-------------|
| GET | `/music` | Albums. |
| GET | `/music/tracks` | Tracks as a bare array. Query: `page`, `limit` (default and maximum 500), `library_id`. |
| GET | `/music/artists` | Artists, with the same parameters and shape. |
| GET | `/music/artist?name=` | `{"artist": {...}}` with `name`, `biography`, `country`, `formed_year`, `born_year`, `died_year`, `genre`, `website` and `thumb_url`. Details that are not stored yet are fetched, except in Kids mode. An unknown artist answers only the name. Optional `library_id`. |
| GET | `/music/recent` | Albums the caller played in the last 365 days, newest first. `limit` defaults to 12, maximum 50. |
| GET | `/music/favorites` | Favorite tracks as a bare array, newest first. Query: `page`, `limit` (default and maximum 500). |
| GET | `/music/favorites/ids` | Ids of all favorite tracks as a bare array. |
| PUT/DELETE | `/music/favorites/:media_file_id` | Add or remove a favorite. |
| GET | `/music/lyrics/:media_file_id` | `{"lyrics": "..."}`, empty when there are none. |

## Playback state

Progress is stored per user and is the same on every client.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/playback/state/:media_file_id` | Progress of one file. |
| PUT | `/playback/state` | Progress report. Body `media_file_id`, `current_time_seconds`, `paused`, `stopped`, `watched` and `attempt_id`. See [Progress verdicts](#progress-verdicts). |
| POST | `/playback/state/batch` | Reports collected offline. Body `entries`, at most 200, each with `media_file_id`, `current_time_seconds`, `watched`, `attempt_id` and `client_timestamp`. An entry applies only when it is newer than the stored progress. Answers the counts `applied`, `skipped` and `denied`. |
| POST | `/playback/watched` | Marks something watched or unwatched. Body `media_id` and `watched`, plus `season_number` or `episode_id` for part of a series, or `media_file_id` for one file of another title. Answers `{"status": "updated", "files": n}`. Music answers `400`. |
| GET | `/playback/recent` | The "Continue watching" row. `limit` defaults to 20, maximum 100. Libraries with `show_in_continue` off are left out, and music libraries unless it is on. It holds the titles played in the last 60 days and the series the caller had watched to the end before a new episode arrived in that time. Such a series stands at the date of that episode, and libraries that show their newest videos first are excluded from it. |
| DELETE | `/playback/recent/:media_id` | Removes a title from the row and keeps its progress. The title returns with the next progress. Answers `204`, `400` for a malformed id and `404` for a title the caller cannot see. |
| POST | `/playback/summary` | Watch state for the posted `media_ids`, in the same order, as `media_id`, `watched`, `in_progress`, `progress_percent` and, where one applies, `current_file_id`. For a series, `current_file_id` is the episode that "Continue watching" opens, with the progress of that episode. A series is `watched` when every episode is. A film in parts and an audiobook count all files together. A title the caller may not see looks unwatched. |
| GET | `/playback/media/:id` | Progress of all files of a title. |
| GET | `/playback/next/:media_file_id` | The next file for autoplay: the next part of the same film or episode, otherwise the next episode, also across seasons. A part carries `part_number` and `part_count`. |
| GET | `/playback/prev/:media_file_id` | The previous part or episode, with the same fields. |
| GET | `/playback/markers/:media_file_id` | Recap, intro and credits segments for the skip buttons. |
| GET | `/playback/rules` | The limits the server applies: `min_resume_seconds`, `watched_threshold_percent`, `music_play_minimum_seconds` and `music_resume_minimum_duration_seconds`. |
| GET | `/playback/series/:id/resume` | The episode a series continues with. See [Series resume](#series-resume). |
| PUT | `/playback/series/:id/tracks` | Remembers the tracks chosen for a series. Body `audio_language`, `subtitle_language`, `subtitle_forced`, `reset`. A field left out keeps its value. An empty `subtitle_language` means no subtitles, `"inherit"` clears one side and `reset` clears both. |
| GET/PUT | `/playback/subtitle-offset/:media_file_id` | The caller's subtitle timing offset for one file, as `media_file_id` and `offset_ms`. PUT takes `{"offset_ms": n}`. Positive values show the subtitles later, 0 removes the offset. The limit is five minutes either way. |

### Progress verdicts

`PUT /playback/state` answers `200` with a `status`:

| `status` | `reason` | Meaning | Client |
|----------|----------|---------|--------|
| `updated` | | Stored. `watched` says whether the file counts as watched. | Continue. |
| `skipped` | `below_min_resume` | Too early to count. Only the position was stored. | Continue. |
| `skipped` | `extra` | Extras keep no progress. | Continue. |
| `expired` | `paused` | The pause was longer than the server allows. May carry `watched`. | End playback, show the long-pause notice. |
| `expired` | `stopped` | An administrator stopped the playback. | End playback, show the stop message. |
| `expired` | `ended` | This playback is already over. | End playback silently. |
| `expired` | `superseded` | A newer playback of the same file replaced this one. | End playback silently. |

On `expired`, also stop reporting and delete the stream session. A `503` is not a verdict. Keep playing and report again.

Reporting:

- Report regularly, also while paused. The Matinee apps report every 10 seconds during a pause.
- Send `stopped: true` when playback ends, and nothing more for that file until it starts again. A later paused report is answered with `ended`.
- The server computes `watched` from the position. The `watched` field of a report is used only when the length of the file is unknown.
- One device plays one thing at a time. A report ends the other playbacks of the user on the same device.

Attempts:

- `POST /stream/sessions` returns an `attempt_id`. Send it with every report, so that a late report of an old playback cannot overwrite a newer one. Reports without it are not checked.
- Send it as `previous_attempt_id` when you request a new session for the same playback: recovery after an error, token renewal, or a change of quality or track. If that playback is over, the answer is `409` with `status: "expired"` and a `reason`. Stop the recovery then.
- When the user starts playback, leave `previous_attempt_id` out.

After an administrator stopped a playback, its stream URLs answer `403` with code `player.stoppedByAdmin`. A new session for the same file is refused in the same way for one minute.

What counts as progress:

- Audiobooks count from the start, music from 30 seconds, everything else from `min_resume_seconds`. A finished file always counts.
- Below that line, `watched` and `last_played_at` do not change and the title does not appear in "Continue watching".
- Music resumes only in tracks of at least 15 minutes. A shorter track always starts at the beginning.

### Series resume

`GET /playback/series/:id/resume` returns `series_media_id`, `status`, `media_file_id`, `episode_id`, `season_number`, `episode_number`, `episode_title`, `still_url`, `position_seconds`, `duration_seconds` and `progress_percent`. All keys are always present.

| `status` | Meaning |
|----------|---------|
| `start` | The user has not played the series. |
| `resume` | The series is in progress. |
| `completed` | Nothing unwatched is left. The episode fields are `null`. |

Open the episode named here and start at `position_seconds`. It is the one the user played last. If that one is finished, it is the next unwatched part or episode after it, so a skipped episode stays skipped. "Continue watching" uses the same rule.

## Streaming

Playback starts with a stream session. The server decides between direct play and HLS from the file and the abilities of the client.

```
POST /stream/sessions
Body: {
  "media_file_id": "<uuid>",           required
  "previous_attempt_id": "<uuid>",     renews the same playback, see Progress verdicts
  "force_hls": true,                   forces HLS encoding after direct play failed
  "quality": "1080p",                  "360p" to "2160p" for video, "low", "medium" or "high" for audio, "auto", "original" or empty for no limit
  "audio_track_index": 2,              container stream index of the wanted audio track
  "switches_audio": true,              the player plays any audio track of a file itself (default false)
  "video_codecs": ["h264", "hevc"],    video codecs the client decodes (default h264)
  "audio_codecs": ["aac", "ac3"],      audio codecs the client decodes (default aac)
  "containers": ["mp4", "mkv"],        containers the client reads (default mp4 family)
  "hls_audio_codecs": ["ac3", "eac3"], which of ac3 and eac3 the HLS player decodes from MPEG-TS (default none)
  "video_limits": ["hevc:3840x2160:60:10:hdr"], what the client plays smoothly, as codec, largest size, frame rate and bits per color, with `:hdr` for an HDR screen (default none)
  "subtitle_track_index": 4            container stream index of a bitmap subtitle to burn into the video
}
Response: {
  "url": "...",                        direct-play file or HLS master playlist
  "format": "mp4" | "hls" | "audio",   mp4 is the original video file in any container, audio an audio file or its converted copy
  "container": "mkv",                  the real container, only for direct play of video
  "session_id": "...",                 HLS only
  "attempt_id": "...",                 send it back with progress reports
  "duration": 5400,                    seconds
  "damaged_at_seconds": 1234,          absent unless the file is known to break off there
  "source_height": 1080,               absent for audio or when unknown
  "expires_at": "...",
  "subtitles": [ ... ],                text subtitles with index, language, title, forced, default, url and vtt_url
  "chapters": [ ... ],                 video only, absent when the file has none
  "subtitle_offset_ms": 0              video only, the stored timing offset of the caller
}
```

| Method | Path | Description |
|--------|------|-------------|
| GET | `/stream/play` | Direct play with range requests. Token in the query. |
| GET | `/stream/:sessionId/*resource` | HLS: `master.m3u8`, playlists, segments and `s<index>/track.vtt`. Token in the query. |
| GET | `/stream/subtitle` | Text subtitle `idx` of the file as WebVTT, for direct play. Token in the query. |
| DELETE | `/stream/sessions/:sessionId` | Ends an HLS session. |
| GET | `/trickplay/:fileId/:resource` | Seek previews. See [Seek-preview sheets](#seek-preview-sheets). |

The returned URLs carry a stream token that is valid for 6 hours from the start of the session. The server checks access again during playback and answers `403` once it is revoked.

### Quality and codecs

- A video quality counts the short side of the picture, so an upright 1080x1920 video fits into `1080p`. `source_height` follows the same rule.
- AV1 and VP9 play directly only when an entry in `video_limits` covers size, frame rate, color depth and HDR, whatever `video_codecs` says. An upright video needs its own entry, such as `av1:1080x1920:60:10`.
- An entry that covers the video also lifts "Maximum resolution" for direct play, whatever the codec.
- `audio_track_index` leads to HLS, unless `switches_audio` is true. The player then selects the track in the original file.
- The audio qualities are 128, 192 and 320 kbit/s. While the converted copy is not ready, the original plays.
- When a client lists `audio_codecs` and cannot decode an audio file, the server converts it, at 320 kbit/s unless `quality` asks for less. The request waits for the copy or answers `503` with `audio_transcode_pending`.

### Subtitles

- `url` is for a native player: a WebVTT file for direct play, a subtitle playlist for HLS.
- `vtt_url` is the whole track as one WebVTT file, for a client that draws the text itself.
- Both carry the stream token and need no header.

A request to `vtt_url` can take up to 30 seconds and answers:

| Status | Meaning |
|--------|---------|
| `200` | The track. |
| `404` | Unknown index, or a bitmap subtitle. |
| `422` with `subtitle_conversion_failed` | The track cannot be converted. Do not ask again during this playback. |
| `503` with `Retry-After` | Not ready yet, or the server is busy. Ask again. |

The server does not apply `subtitle_offset_ms` by itself. A client that draws the subtitles moves them by this value. For a native player, append `subtitle_offset_ms=<n>` to the direct-play subtitle URL or to the HLS master playlist URL, and the server shifts the times. Burned-in subtitles cannot be shifted.

Bitmap subtitles (PGS, VobSub, DVB, XSUB) are not in `subtitles`. Request them with `subtitle_track_index`, which always transcodes the video. The answer is `422` with `subtitle_burn_in_disabled` when an admin turned burn-in off, and `422` with `subtitle_track_unavailable` when the index is not a bitmap subtitle.

### Chapters

`chapters` lists `start`, `end` and `title` in seconds of the file. A title may be empty. Chapters that a ripping tool wrote at a fixed interval are left out. In a film with several parts, every part has its own chapters. For one seek bar over the whole film, add the length of the parts before it.

### How a stream reaches the device

Admins see it in the `stream` object of a `now_playing` entry. It is absent for a playback this server does not deliver, such as an offline copy.

| Field | Meaning |
|-------|---------|
| `kind` | `original` is the untouched file, `container` a new container around the same picture and sound, `audio` converted sound, `video` a converted picture. |
| `reason` | `quality` and `audio_track` are choices of the viewer, `height_limit` and `bitrate_limit` limits of the server. `video_codec`, `audio_codec` and `container` name what the device does not play, `no_audio` a file without sound. `subtitle` is a subtitle burned into the picture, `device_failed` a player that failed on the original. |
| `reason_codec` | The codec or container behind `video_codec`, `audio_codec` and `container`. |
| `video_codec`, `audio_codec`, `width`, `height`, `bitrate_kbps` | What the device receives. A converted picture has no bitrate. |

### Stream limit

`max_concurrent_streams` in the server settings limits how many titles one account plays at once. 0 means no limit. Files of the same title count once, and downloads do not count.

Over the limit, session creation, direct play and HLS requests answer `429` with code `player.streamLimitReached` and the `limit`. A title is free again after a report with `stopped: true`, once its running transfers end. Without that report it stays counted for at least 30 seconds after the last request or report. If the server cannot check the limit, it answers `503` with `Retry-After`.

### Server busy

When all transcoding slots are taken, the server answers `503` with code `player.serverBusy`, `Retry-After: 1` and `Cache-Control: no-store`. Retry and do not cache the answer. A segment past the end of the file answers `404`.

### Damaged files and full disks

- A segment behind the point where the file breaks off answers `422` with code `player.fileDamaged` and the second in `at_seconds`. Do not retry. Everything before that point plays.
- A segment that cannot be written because the cache disk is full answers `507` with code `player.storageFull`.

## Offline downloads

Used by the phone apps. The server prepares one MP4 per file, without encoding when the source allows it.

| Method | Path | Description |
|--------|------|-------------|
| POST | `/downloads/estimate` | Body `{"media_file_ids": [...]}`, at most 500. Answers `{"bytes": n, "files": {"<media_file_id>": n}}` with the source sizes. |
| POST | `/downloads/prepare` | Starts a render or joins a running one. Body `media_file_id`, `max_height`, `audio_lang`, `audio_kbps`, `video_codecs`, `audio_codecs`, `containers` and `video_limits`. |
| GET | `/downloads/status/:media_file_id` | State of the render. Takes the fields of `/downloads/prepare` as query parameters, with `codecs` for the video codecs. |
| POST | `/downloads/cancel` | Cancels a render. Body as for `/downloads/prepare`. Answers `{"cancelled": bool}`. |
| GET | `/downloads/subtitles/:media_file_id/:index` | A text subtitle as WebVTT, numbered as in `subtitles`. `202` or `503` with `Retry-After` while it is not ready, `404` for a bitmap or unknown index. The request can take up to 20 seconds. |
| GET | `/media-files/:id/download` | The original or the finished render, with range requests. Same query as the status call. `409` with `transcode_required` when neither fits, so call `/downloads/prepare`. |

| `status` | Meaning |
|----------|---------|
| `ready` | Download it. `source: "original"` means the file fits as it is. |
| `processing` | A render is running. The status call adds `progress` and `speed`. `/downloads/prepare` answers it with `202`. |
| `failed` | The last render failed. Try again after `retry_after_seconds`. |
| `none` | No render exists. Call `/downloads/prepare`. |

For a video, `ready` answers and every status answer carry `subtitles`, the text subtitles as `index`, `language`, `title`, `forced`, `default` and `url`.

When 64 renders are already queued, `/downloads/prepare` answers `503` with `Retry-After: 1`. Repeat it until it is accepted, then poll the status.

## Lists and playlists

| Method | Path | Description |
|--------|------|-------------|
| GET/POST | `/lists` | Personal lists. GET answers `lists`, `total`, `page` and `limit`. `?media_id=` sets `contains` on the lists that hold the title. |
| GET/PUT/DELETE | `/lists/:id` | One list. |
| POST | `/lists/:id/items` | Adds a title. Body `{"media_id": "..."}`. |
| DELETE | `/lists/:id/items/:mediaId` | Removes a title. |
| PUT | `/lists/:id/order` | Body `{"media_ids": [...]}`. The named titles take the given order in the places they hold, the others stay where they are. `400` for a title that is not in the list or named twice. Owner only. |
| GET/PUT | `/lists/:id/shares` | GET answers `users` with `id`, `username` and `shared`, plus `email` for admins. PUT takes `{"user_ids": [...]}`. Owner only. A favorites list cannot be shared. |
| GET/POST | `/playlists` | Music playlists. GET answers `playlists`, `total`, `page` and `limit`. `?media_file_id=` sets `contains` on the playlists that hold the track. |
| GET | `/playlists/track-ids` | Ids of all tracks in the caller's own playlists as a bare array. |
| GET/PUT/DELETE | `/playlists/:id` | One playlist. GET answers `playlist`, `tracks` and `ghost_tracks`. `synced` marks a playlist that a plugin keeps up to date. `updated_at` changes when the playlist or its tracks change, except when a library is deleted. Treat only `404` as a deleted playlist. |
| POST | `/playlists/:id/tracks` | Adds a track. Body `{"media_file_id": "..."}`. |
| DELETE | `/playlists/:id/tracks/:trackId` | Removes a track. |
| PUT | `/playlists/:id/order` | Body `{"entries": [{"track_id": "..."}, {"ghost_id": "..."}]}`, with the rules of `/lists/:id/order`. `409` for a synced playlist. |
| DELETE | `/playlists/:id/ghost-tracks/:ghostId` | Removes a ghost track, a synced track that is not in your library. Answers `200` also when it is already gone. Owner only. |
| GET/PUT | `/playlists/:id/shares` | Like `/lists/:id/shares`. |

An owner-only route answers `404` to anyone else.

## Libraries

`GET /libraries`, `/libraries/:id` and `/libraries/:id/recent` work for every signed-in user. The other routes are for admins.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/libraries`, `/libraries/:id` | Libraries the caller may see. Without admin rights, `paths` is empty and `advanced_settings` has only `show_in_continue`, `show_recently_added` and `group_book_series`. |
| GET | `/libraries/:id/recent` | Recently added titles, in the order of `sort=created_at`. `limit` defaults to 20, maximum 100. |
| POST | `/libraries` | Creates a library and answers `201`. Body `name`, `library_type` (`movie`, `tv`, `music`, `audiobooks`, `documentary` or `other`), `language` (default `en-US`), `paths`, `scanner`, `advanced_settings` and `metadata_settings`. `other` is for videos without online metadata. `advanced_settings.change_detection: false` turns change detection off for this library. A path that is not a folder on the server answers `400`. Two spellings of one folder count once. |
| PATCH | `/libraries/:id` | Same body. Another `library_type` answers `400`. New paths or another scanner queue a scan. The titles of a folder that is not in `paths` are hidden by the next scan. |
| DELETE | `/libraries/:id` | Removes the library. |
| PUT | `/libraries/order` | Body `{"library_ids": [...]}` in the new order. |
| POST | `/libraries/:id/scan` | Queues a full scan. Answers `202` with `job_id`, plus `already_queued` when one is already waiting, and `404` for an unknown library. |
| POST | `/libraries/:id/refresh-metadata` | Queues a metadata job. Body `mode` (`refresh` by default, `reset` or `nfo`) and `reidentify`, only with `reset`. `nfo` rewrites the NFO files and answers `400` when the library saves none. Answers like a scan. |
| GET | `/libraries/:id/file-problems` | `{"files": [...]}`, sorted by path. Each has `kind` and `path`: `unreadable` for a damaged file, `duplicate` for a file whose episode plays from the file in `plays`, `unnumbered` for a series file without an episode number. |
| GET | `/libraries/:id/jobs/:jobId` | One job with its log in `logs`. While it runs, `log_entries` is the number of entries in the log. |
| DELETE | `/libraries/:id/jobs/:jobId` | Cancels a job. Answers `202` with `status` `cancelling` for a running job and `cancelled` for a waiting one, or `404` when it has ended. |
| GET | `/libraries/:id/stats` | `media_counts`, `episodes`, `files`, `missing_files`, `media_bytes` and `trickplay` with `enabled`, `eligible`, `ready` and `bytes`. |

In the list, an admin also gets `last_scan` with `status` (`completed` or `failed`), `finished_at` and `result`, and `file_problems` with the counts `unreadable`, `duplicates` and `unnumbered`. Both are missing when the library was never scanned.

A finished scan job carries `result` with the counts `added`, `replaced`, `removed` and `failed`, and `problems` with the counts of the file problems. Its `payload` has `source`, `paths` with the scanned folders of a partial scan, and `covers` with the folders of change detection that a full scan included.

A library that a plugin fills has `plugin_id`, and in the list `plugin_active` while the plugin runs. It has no `paths`. PATCH ignores name, paths, scanner and metadata settings. DELETE answers `409` while the plugin holds it. A scan runs the sync of the plugin. With `square_posters`, its titles carry `square_poster`. Titles of a library with the newest episode first carry `newest_first`.

## Account (`/me`)

| Method | Path | Description |
|--------|------|-------------|
| GET/PUT | `/me/preferences` | `autoplay_next`, `autoplay_countdown_seconds`, `auto_skip_intro`, `subtitle_size` (`medium`, `small`, `large`, `extra_large`), `subtitle_color` (`white`, `yellow`, `cyan`, `green`) and `subtitle_background` (`translucent`, `outline`, `solid`). The first value is the default, another value answers `400`. PUT keeps the fields it does not name and answers all of them. |
| GET/PUT | `/me/account` | Profile and email. GET also carries `display_name`, `profile_pin_set`, `avatar_url` or `null`, and with a kids profile `kids_max_age` and `kids_library_ids`. |
| DELETE | `/me/account` | Deletes the account. Body `password`. The last admin is refused. |
| POST/DELETE | `/me/avatar` | Profile picture. POST takes the multipart field `image`, a JPEG, PNG or WebP of at most 10 MiB, 40 megapixels and 16384 pixels per side. Pictures with 16 bits per channel may have half the pixels. The server crops it to a square of 512 pixels. Both answer `avatar_url`, which is `null` without a picture. `429` after ten uploads in a minute. |
| GET | `/avatars/:file` | A profile picture. Needs no sign-in. The address changes with every upload. |
| PUT | `/me/password` | Body `current_password`, `new_password`. Signs out every device, including this one. A directory account answers `403` with code `errors.directoryAccount`. |
| POST | `/me/totp/setup` | Starts two-factor enrollment. Answers `secret`, `otpauth_url` and `qr_code` as a data URL. |
| POST | `/me/totp/verify` | Turns it on. Body `code`. |
| POST | `/me/totp/disable` | Turns it off. Body `password`. |
| GET | `/me/devices` | Device tokens of the account, with the described device and when it was last seen. |
| POST | `/me/devices` | Creates a device token. Body `name`, or the whole device identity. Answers `201` with `id`, `name` and `token`. The token is shown only once. |
| DELETE | `/me/devices/:id` | Revokes a device token. |
| PUT | `/me/device` | Describes the calling device. Answers `204`, or `400` without a device id. |
| GET | `/me/sign-ins` | The last 20 sign-in attempts with address and user agent. Entries are kept for 90 days. |
| GET | `/me/asset-token` | `token` and `expires_at`. Ends with the session or device token of the request. |
| GET | `/me/library-languages` | The caller's audio and subtitle language per library. |
| PUT | `/me/library-languages/:id` | Body `audio_language`, `subtitle_language`, `reset`. A field left out keeps its value, `"inherit"` clears one side and `reset` clears both. |
| GET/PUT | `/me/kids` | Kids profile: `kids_profile_enabled`, `max_age` (0 to 18), `pin` (4 to 6 digits, answered as `pin_set`) and `library_ids`. Turning it on without a PIN answers `400` with `pin_required`. |
| POST | `/me/kids/activate` | Turns Kids mode on for this account on this device. |
| POST | `/me/kids/deactivate` | Turns it off. Body `pin`. A wrong PIN answers `401` with code `kids.wrongPin`. |
| PUT/DELETE | `/me/profile-pin` | Sets or removes the PIN that the apps ask for before they switch to this account. Body `pin` (4 to 6 digits, PUT only), `password` and `totp_code` with two-factor authentication. Answers `{"profile_pin_set": bool}`. A missing or wrong code answers `401` with code `errors.invalidAuthCode` and `two_factor_required`. |
| POST | `/me/profile/unlock` | Called before an app switches to an account, with the token of that account. Body `pin` and `from_token`, the device token of the account it leaves. |

`/me/kids/activate`, `/me/kids/deactivate` and `/me/profile/unlock` need the device id. Without it they answer `400` with `unknown_device`.

`/me/profile/unlock` answers `{"status": "unlocked", "kids_mode_active": bool}`, or `401` with code `errors.profilePinRequired` or `errors.profileWrongPin`. `accepts` names the PINs that work: `profile_pin`, and `kids_exit_pin` when the account it leaves is in Kids mode. Without a valid `from_token`, every account in Kids mode on the device counts as the one it leaves. An account that is itself in Kids mode opens without a PIN.

Five wrong PINs in 15 minutes lock a PIN, and twenty from one address lock all PIN routes for that address. Both answer `429` with code `errors.tooManyAttempts`.

## Admin

Every route below needs an admin session or the device token of an admin, except the plugin callback, `/files/download` and the two `/branding` routes.

### Users and activity

| Method | Path | Description |
|--------|------|-------------|
| GET | `/admin/users` | `{"users": [...]}`, with `locked`, `two_factor_enabled`, `auth_provider`, `avatar_url` and `link_pending`, which is true until a linked account signs in through the directory. `password_links` is true when outbound mail and a public web URL are set up, so the server can mail a link to choose a password. |
| POST | `/admin/users` | Creates an account. Body `username`, `email`, `password`, `is_admin`, `first_name`, `last_name`, `send_email`. Answers `201` with `id` and `email_sent`. `send_email` mails a link to choose a password, valid for seven days, and `password` may then be left out. Without outbound mail and a public web URL it answers `400` with code `errors.mailNotConfigured`. |
| PUT/DELETE | `/admin/users/:id` | PUT takes `username`, `email`, `is_admin` and `locked`. The last admin cannot be demoted, locked or deleted. Admins delete their own account under `/me/account`. |
| PUT | `/admin/users/:id/password` | Body `{"new_password": "..."}`. Signs the user out everywhere. Refused with code `errors.directoryAccount` for a directory account. |
| POST | `/admin/users/:id/link` | Body `{"provider": "<plugin id>"}`. Links a local account to a sign-in provider. Its password stops working and its sessions end. The next directory sign-in with this username takes the account over. `400` for your own account or one that is already linked. |
| POST | `/admin/users/:id/detach` | Body `{"new_password": "..."}`. Turns a directory account back into a local one and ends its sessions. |
| DELETE | `/admin/users/:id/totp` | Turns off two-factor authentication for a user who lost the authenticator. |
| DELETE | `/admin/users/:id/avatar` | Removes the profile picture. |
| GET | `/admin/users/:id/sign-ins` | The last 50 sign-in attempts. |
| GET/PUT | `/admin/users/:id/libraries` | GET lists every library with `granted`. PUT replaces the grants with `{"library_ids": [...]}`. |
| POST | `/admin/activity/stop` | Body `user_id`, `media_file_id`. Stops that playback, see [Progress verdicts](#progress-verdicts). |
| GET | `/admin/server/statistics` | `libraries`, each with `media_counts`, `episodes`, `files` and `size_bytes`, and `media_free_bytes` and `media_total_bytes` of the volumes that hold the library folders. Both are 0 when no volume answers. |
| GET | `/admin/activity/user-stats` | Totals, media types and top titles per user. |
| GET | `/admin/activity/user-stats/:userId/history` | Play history of one user. |

### Metadata tools

| Method | Path | Description |
|--------|------|-------------|
| GET/PATCH | `/admin/media/:id/metadata` | Reads or edits the metadata, including the metadata lock. `genres` replaces the whole list, an empty list clears it. GET carries `genre_choices`, the genres an audiobook may have, or `null` when any name is allowed, and `from_plugin` for a title in a plugin library. |
| GET | `/admin/media/:id/search` | Searches a provider for a manual match. Query: `q`, `provider` (default `tmdb`), `year`, and `artist` for music and audiobooks. |
| POST | `/admin/media/:id/identify` | Applies a match. Its poster and backdrop stay through later scans and refreshes. `409` for a title in a plugin library. |
| GET | `/admin/media/:id/images` | Artwork files in the title's folders, with `source: "local"`, then the images of the provider. A film or series with neither answers `400`. |
| POST | `/admin/media/:id/images` | Body `type`, `image_url`. Takes an http or https URL, or an `/api/assets` URL of an artwork file. |
| DELETE | `/admin/media/:id/images` | Returns the image to automatic selection. `?type=` is `poster` by default or `backdrop`. |
| GET/PATCH, POST, GET/POST | `/admin/media/:id/episodes/:episodeId/metadata`, `/identify`, `/images` | The same for an episode. |
| POST | `/admin/media/:id/reclassify` | Changes the media type of a title. After an error, repeat the request or scan the library to finish it. |
| PATCH | `/admin/book-series` | Renames a book series or pins its cover. Body `library_id`, `name`, `new_name`, `poster_url`. |
| POST | `/admin/media/files/:fileId/lyrics` | Looks up the lyrics of a track again and replaces the stored ones. |
| GET | `/admin/media/files/:fileId/probe` | Raw ffprobe output of a file. |
| GET | `/admin/media/:id/intro-status` | Intro detection per season. `failures` lists `media_file_id`, `file_path`, `error` and `retry_after`. |
| POST | `/admin/media/:id/seasons/:seasonNumber/detect-intros` | Runs intro detection for one season. `202`, `409` with `intro_detection_running` when it already runs, `503` with `intro_detection_busy` when no slot is free. |
| GET | `/admin/metadata/review` | Titles that are unmatched, incomplete or pending, with `metadata_locked` and the `artist` of an album or audiobook. Query: `status`, `type` (`movie`, `tv`, `documentary`, `music` or `audiobook`), `page`, `limit` (default 50, maximum 200). |
| GET | `/admin/metadata/review?view=conflicts` | Matched films and series that do not fit their path, with `source_title`, `source_year` and `conflict` (`id`, `year` or `title`). |
| GET | `/admin/metadata/review?view=sources&library_id=<uuid>` | The names and years Matinee would search for, per title of one library. |
| POST | `/admin/metadata/review/:id/retry`, `/admin/metadata/review/retry-all` | Tries the match again. |

### Jobs, files, cast credits

| Method | Path | Description |
|--------|------|-------------|
| GET | `/jobs` | `{"jobs": [...]}`, the library jobs without logs. Query: `status`, `limit` (default 20, maximum 100). |
| GET | `/admin/jobs/schedules` | `schedules`, `plugin_activities` and `change_detection`. The schedule ids are `auto_scan`, `cast_sync`, `certification_sync`, `trickplay_pregen`, `intro_detect`, `lyrics_fetch`, `maintenance` and, with SQLite, `database_backup`. Its `extra` has `folder`, `copies`, `latest_bytes` and `total_bytes`. |
| POST | `/admin/jobs/schedules/:id/run` | Runs a schedule now. `202`, or `404` for an unknown id. |
| GET | `/admin/cast/status` | State of the cast and crew sync. Start it with the schedule `cast_sync`. |
| GET | `/admin/files` | Lists a folder. `path` is relative to the media root. Answers `path`, `root` and `entries`. The file of a title carries `media_id`, `media_type` and `media_title`. `dirs=1` lists only folders. |
| GET | `/admin/files/preview`, `/admin/files/stat` | Preview and details of one `path`. |
| GET | `/admin/files/locate` | Finds a typed `path` below the media root. Answers the folder as `path` and the file name as `file`, or `404`. Accepts relative, absolute and host paths. |
| POST | `/admin/files/download-link` | Body `path`. Answers a `token` that is valid for one minute. |
| GET | `/files/download?token=` | Sends the file as an attachment. `401` for an invalid or expired token. |
| PATCH | `/admin/files` | Renames a file or a folder in place. Body `path` and `name`. Answers the new `path`. `400` for an invalid name, `403` for a folder the server cannot write to, `409` for a name that exists and for the folder of a library. |
| DELETE | `/admin/files` | Deletes a file, or a folder with everything in it. Body `path` and `password`. 5 attempts per minute per account. |

`change_detection` has `enabled`, `poll_minutes` and `libraries`. Each library has `library_id`, `library_name`, `mode`, `reason`, `fs` for a polled network file system, `folders`, and `needed`, the watch limit it would need.

| Field | Values |
|-------|--------|
| `mode` | `starting`, `events`, `poll`, `unavailable`, `off` |
| `reason` | `network`, `watch_limit`, `instance_limit`, `watch_denied`, `unsupported`, `notify_failed`, `unreachable`, `disabled`, `library_off` |

### Plugins

| Method | Path | Description |
|--------|------|-------------|
| GET | `/admin/plugins` | Installed plugins. |
| GET | `/admin/plugins/catalog` | Available plugins and the active release channel. |
| PATCH | `/admin/plugins/catalog` | Body `{"channel": "stable"}` or `"development"`, for the official registry. Custom registries always use stable. |
| GET/POST | `/admin/plugins/registries` | Custom registries. POST takes `{"url": "..."}`, https only. |
| DELETE | `/admin/plugins/registries/:id` | Removes a custom registry. |
| POST | `/admin/plugins/install` | Body `registry_url`, `plugin_id` and `scopes`, the scopes the admin accepted. If the plugin needs more, the answer is `409` with code `plugins.scopeConsentRequired` and the missing `scopes`. All sources must be https. |
| POST | `/admin/plugins/:pluginId/enable`, `/admin/plugins/:pluginId/disable` | Turns a plugin on or off. `503` when it has not stopped yet. It then stays enabled. |
| PUT | `/admin/plugins/:pluginId/config` | Changes the configuration and reloads the plugin. A key left out keeps its value, `null` removes it. A `list` field is sent whole: entries keep their `id`, a new entry gets one, and an entry left out is removed. |
| DELETE | `/admin/plugins/:pluginId` | Uninstalls a plugin. `503` when it has not stopped yet. |
| ANY | `/plugins/:pluginId/hook/:name` | A hook of a plugin. `?item=<id>` names the entry of a `list` field. A redirect is answered as `{"redirect": "..."}`. |
| GET | `/plugins/:pluginId/callback` | Public page for OAuth and sign-in redirects. 30 requests per 5 minutes per address. |
| GET | `/admin/plugins/extensions` | Extension points that plugins provide. |

Pages that a hook or callback returns are served with `Content-Security-Policy: sandbox`, and redirects must be http, https or a path.

The plugin host API is documented in the [plugin guide](https://github.com/getmatinee/matinee-plugins/blob/main/docs/plugin-api.md).

### Settings

`GET` and `PUT` exist for `/settings/metadata`, `/settings/transcoding`, `/settings/scanner`, `/settings/server`, `/settings/jobs` and `/settings/email`. A field left out of a `PUT` keeps its value, and an empty string clears a text field. `/settings/email` is the exception: send the whole object, only the password may be left out.

| Group | Field | Values |
|-------|-------|--------|
| `server` | `max_concurrent_streams` | Titles per account at once, 0 for no limit. |
| `server` | `problem_banner_hidden` | Hides the admin problems banner. |
| `server` | `local_discovery_enabled` | Announces the server in the home network, on by default. |
| `server` | `local_discovery_name` | Name in that announcement, at most 63 bytes. Empty means the host name. |
| `scanner` | `missing_retention_days` | 0 to 365, default 30. |
| `scanner` | `auto_scan_enabled`, `change_detection_enabled` | On by default. |
| `scanner` | `auto_scan_interval_hours` | 1 to 720, default 24. |
| `scanner` | `change_detection_poll_minutes` | 2 to 60, default 5. |
| `jobs` | `trickplay_pregen_pause_for_playback` | Pauses preview generation during playback. |
| `jobs` | `trickplay_pregen_workers` | 1 to 4. |
| `jobs` | `trickplay_pregen_priority` | `low` or `normal`. |
| `jobs` | `database_backup_enabled` | On by default. |
| `jobs` | `database_backup_interval_hours` | 1 to 720, default 24. |
| `jobs` | `database_backup_keep` | 1 to 60 copies, default 7. |
| `transcoding` | `trickplay_interval` | Seconds per preview, 10 or 5. Any other value becomes 10. Applies to new previews. |

`null` resets `local_discovery_enabled`, `auto_scan_enabled` and `change_detection_enabled` to on.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/settings/transcoding/caches` | `hls_bytes`, `trickplay_bytes` and `download_bytes`. |
| GET | `/settings/transcoding/capabilities` | What the transcoder can use: `backend`, `summary`, `available` encoders, `reasons` for the unavailable ones and `devices`. |
| POST | `/settings/metadata/test/:provider` | Tests the key of `tmdb`, `tvdb`, `omdb`, `discogs`, `audiodb` or `fanarttv`. Body `api_key`, plus `pin` for `tvdb`. A field that is missing, empty or `********` tests the stored key, or the shared one. Answers `200` with `{"valid": bool, "message": string}`, `400` when there is no key and `404` for another provider. |
| GET | `/settings/registration-secrets` | Unused invite codes. |
| POST | `/settings/registration-secrets` | Creates `count` invite codes, 1 by default, at most 20. |
| POST/DELETE | `/settings/branding/logo` | Uploads the logo as the multipart field `logo` (PNG, JPEG, WebP or SVG, at most 5 MiB), or removes it. |
| GET | `/branding/logo`, `/branding/icon` | The logo and a square icon made from it. Need no sign-in. |
| POST | `/settings/email/test` | Sends a test mail. |
| GET | `/settings/email/queue` | The newest 50 mails as `entries`, with the totals `pending` and `failed`. |
| POST | `/settings/email/queue/:id/retry` | Sends a mail again. |
| DELETE | `/settings/email/queue/:id` | Deletes a mail from the queue. |

Matinee tries a mail up to eight times over about a day, then reports the failure to the admins. Sent mails stay in the queue list for 7 days, failed ones for 30.

Secrets are never returned. A stored secret reads as `********`, and a `PUT` treats it like this:

| Secret | Keeps the stored value | Clears it |
|--------|------------------------|-----------|
| Provider keys, `providers.*` in `/settings/metadata` | missing, `null` or `********` | empty string |
| `smtp_password` in `/settings/email`, `pin` in `/me/kids` | missing, empty string or `********` | `null` |
| Plugin fields of type `password`, also in `list` entries | missing, empty string or `********` | `null` |

Any other string replaces the value. `password_configured` and `pin_set` tell whether a value is stored. The server encrypts provider keys and plugin passwords with a key made from `JWT_SECRET`.

`GET /settings/metadata` also has `providers_status`. Each entry carries `requires_key` and `configured`. `"optional": true` marks a key the provider works without (`audiodb`, `discogs`, `tvdb_pin`), and `"default_key": true` marks a provider that uses the shared Matinee key.

## WebSockets

Every socket needs an admin session token or the device token of an admin. It answers `401` without one.

| Path | Frames |
|------|--------|
| `/ws/jobs` | First a `snapshot` of the newest 50 jobs and a `schedules` frame like `GET /admin/jobs/schedules`. Then `job_update` and `schedules` on every change, and `job_log` with `job_id`, `from` and the new `entries` of a running job. |
| `/ws/logs` | A `snapshot` of the last 2000 `entries`, then a `log` frame per entry. |
| `/ws/plugins/:pluginId/logs` | A `snapshot` of `lines`, then `log` frames with `timestamp` and `line`. |
| `/ws/alerts` | A `problems` frame with `problems` and `banner_hidden`, again on every change. Each problem has `id`, `level`, `kind`, `code`, `params` and `since`. Then a `snapshot` of the alerts of the last 5 minutes and an `alert` frame per new alert. |
| `/ws/insights` | `insights` with `active_streams` when the count changes, and every six seconds `stats` with `server`, `now_playing`, `bandwidth` and `gpu`. An entry of `now_playing` has `stream` when this server delivers it, see [How a stream reaches the device](#how-a-stream-reaches-the-device). |

Send the token as a bearer header. A browser cannot set headers and offers it in `Sec-WebSocket-Protocol`, where the server then selects `matinee`:

```
new WebSocket(url, ["matinee", "token." + token])
```

`?token=<token>` also works, but puts the token into the URL.

## Client logs

`POST /client-logs` writes a line of a client to the server log. Body `{"message": "...", "level": "debug" | "info" | "warn" | "error"}`. An unknown level counts as `error`. Messages are cut at 2000 bytes, and each user may send 60 per minute. While the debug setting is off, `debug` and `info` lines answer `204` and are dropped.

## Car browsing

Android Auto and CarPlay read music and audiobooks from two routes. An answer has at most 500 tracks.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/car/browse?parent=` | The entries below `parent`, default `root`, as `{"items": [...]}`. Each has `id`, `title`, `subtitle`, `poster_url`, `playable` and `browsable`. |
| GET | `/car/resolve?id=` | The play queue of an entry: `media_type`, `start_index`, `start_time_seconds` and `tracks`. An entry the caller may not see has no tracks. |

- `parent=recent` lists up to 20 audiobooks in progress as `audiobook/<id>`, then up to 20 recently played albums and audiobooks as `album/<id>`.
- `parent=audiobooks` lists the audiobooks in progress, then the others by book number and title.
- In these two lists, `group` names the section of an entry: `continue`, `recent` or `all`. `parent=audiobooks` has no `group` when no audiobook is in progress.
- `/car/resolve?id=audiobook/<id>` resumes at the first unfinished chapter.
- `parent=search&q=` lists matching artists, then tracks. `/car/resolve?id=search&q=` queues the same tracks.

## Errors

An error is JSON with a matching status: `{"error": "message"}`. There are two kinds of machine-readable values:

- `code` is a key of the web translations, for errors that a user sees. Show the translated text, or `error` when you do not know the code.
- For errors that only the client handles, `error` itself is a fixed word. This document writes those without "code".

| Status | Meaning |
|--------|---------|
| `401` | The token is missing, invalid or expired. |
| `403` | The account lacks permission or is locked, or Kids mode blocks the action. |
| `404` | Not found, or the caller may not see it. |
| `413` | The request body is too large. |
| `429` | Too many requests, or the stream limit. |
| `503` | Temporarily not possible. Wait for `Retry-After` if it is there and try again. |
| `507` | No space left for the conversion. |

Codes:

- `errors.*` for sign-in, registration, password reset, PINs and the directory
- `kids.wrongPin`, `plugins.scopeConsentRequired`
- `pairing.expired`, `pairing.claimed`, `pairing.slowDown`
- `detailCommon.fileMissing`
- `player.fileUnreadable`, `player.transcodeFailed`, `player.serverBusy`, `player.stoppedByAdmin`, `player.streamLimitReached`
- `player.fileDamaged`, `player.storageFull`, `player.storageOffline`

Fixed words in `error`: `kids_mode_active`, `unknown_device`, `pin_required`, `transcode_required`, `audio_transcode_pending`, `subtitle_burn_in_disabled`, `subtitle_track_unavailable`, `subtitle_conversion_failed`, `intro_detection_running` and `intro_detection_busy`.

## Seek-preview sheets

`GET /trickplay/:fileId/manifest` takes the stream token of the file as `?token=` or a bearer header. An admin can use an asset token the same way, or a session or device token as a bearer header.

While the previews are not ready, the answer is `{"ready": false}`. A request with a stream token starts their generation, so ask again later. A finished set carries:

| Field | Meaning |
|---|---|
| `interval` | Seconds per thumbnail, 10 or 5. |
| `count` | Thumbnails in the whole set. |
| `width`, `height` | Size of one thumbnail in pixels. |
| `columns`, `rows` | Thumbnails per sheet, 5 and 5. |
| `url_template` | Path of a sheet, with a one-based `{index}` and a `v` query. |

To find the thumbnail for a position:

```
n      = min(count - 1, floor(seconds / interval))
index  = floor(n / (columns * rows)) + 1
column = n % columns
row    = floor(n / columns) % rows
```

`GET /trickplay/:fileId/:index.jpg` returns a sheet. Keep the `v` query when you add the token. A sheet can be cached for good, and an outdated `v` answers `404`. Then load the manifest again.

Both routes answer `404` when the file does not exist or its library generates no previews, and `403` when the stream token was revoked.
