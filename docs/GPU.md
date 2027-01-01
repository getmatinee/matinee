# Hardware Transcoding

Matinee auto-detects a GPU at startup and offloads transcoding to it, falling back to software (libx264) when none is present. Both live playback and offline downloads use it. Sections 1 to 5 cover NVIDIA NVENC end to end, and section 6 covers Intel Quick Sync and AMD VAAPI, which need a render node, a VA driver and a group that may open the node.

On NVIDIA the whole pipeline runs on the GPU -> NVDEC decodes the source, `scale_cuda` resizes it, and NVENC encodes, so frames never leave the card. Host CPU stays very low, so many more simultaneous HD/4K streams are possible than with software transcoding. When NVDEC cannot decode a source, such as AV1 on a card without an AV1 decoder, 10-bit H.264 or DivX 3, the CPU decodes it and NVENC still encodes. Only when that fails too does the stream encode in software. HDR sources (PQ/HLG, BT.2020) are tone-mapped to SDR (BT.709) directly on the GPU via the `tonemap_cuda` filter from the Matinee FFmpeg patches. On builds without the filter the stream falls back to a CPU tonemap applied after downscaling, so it stays cheap even for 4K.

Matinee ships its own FFmpeg build from [matinee-ffmpeg](https://github.com/getmatinee/matinee-ffmpeg), a GPL build with the Matinee patch series, the full NVIDIA pipeline (NVDEC, CUDA filters, NVENC), Intel Quick Sync through oneVPL, and VAAPI. Container builds default to the published `docker.io/getmatinee/matinee-ffmpeg:9.0.3` image, so a normal `docker compose build` or `podman compose build` needs no extra step.

The published server image, the native packages and the Windows installer all carry FFmpeg 9.0.3. To build the server image on another FFmpeg image, set `FFMPEG_IMAGE` in `.env` and build from source, as described under [Images](https://github.com/getmatinee/matinee-container#images) in the matinee-container README.

> The container base is Debian, not Alpine, on purpose: the NVIDIA driver libraries are glibc-only and cannot load under Alpine's musl C library.

How the transcoder decides between direct play, live remux, and the encode ladder is documented for contributors in [docs/TRANSCODING.md](TRANSCODING.md).

## 1. Install the NVIDIA driver (host)

On Rocky Linux 10 / RHEL 10, DKMS needs kernel headers and a compiler:

```bash
sudo dnf -y install epel-release
sudo dnf -y install kernel-devel-$(uname -r) gcc make dkms
```

The commands below work for data-center and GeForce cards, but the exact package can vary by GPU. If `nvidia-smi` fails afterwards, follow NVIDIA's RHEL 10 driver docs. Add NVIDIA's CUDA repo and install the driver:

```bash
sudo curl -s -L -o /etc/yum.repos.d/cuda-rhel10.repo \
  https://developer.download.nvidia.com/compute/cuda/repos/rhel10/x86_64/cuda-rhel10.repo
sudo dnf clean expire-cache
sudo dnf -y install nvidia-driver-cuda kmod-nvidia-latest-dkms
sudo reboot
```

After reboot, confirm the driver and card:

```bash
nvidia-smi   # must list your GPU, driver version, and CUDA version
```

Matinee's bundled FFmpeg pins `nv-codec-headers` (currently `n13.0.19.1`, NVIDIA Video Codec SDK 13.0), which needs driver 570 or newer. Its NVENC and NVDEC calls must not exceed the version your host driver supports, and an older driver fails NVENC init. Upgrade the driver, not the headers.

## 2. NVIDIA Container Toolkit + CDI

```bash
curl -s -L https://nvidia.github.io/libnvidia-container/stable/rpm/nvidia-container-toolkit.repo \
  | sudo tee /etc/yum.repos.d/nvidia-container-toolkit.repo
sudo dnf -y install nvidia-container-toolkit
```

Wire it into your runtime. For rootless Podman, the recommended runtime, generate the CDI spec. Re-run this after every driver upgrade:

```bash
sudo nvidia-ctk cdi generate --output=/etc/cdi/nvidia.yaml
nvidia-ctk cdi list          # expect nvidia.com/gpu=all, nvidia.com/gpu=0, ...
```

For **Docker**:

```bash
sudo nvidia-ctk runtime configure --runtime=docker
sudo systemctl restart docker
```

## 3. Confirm the GPU reaches a container

Before touching Matinee:

```bash
# Podman
podman run --rm --device nvidia.com/gpu=all --security-opt label=disable \
  docker.io/nvidia/cuda:12.4.1-base-ubi9 nvidia-smi
# Docker
docker run --rm --gpus all nvidia/cuda:12.4.1-base-ubi9 nvidia-smi
```

## 4. Enable it in Matinee

Uncomment the GPU block for your runtime in the backend service of your compose file ([`docker-compose.yml`](https://github.com/getmatinee/matinee-container/blob/main/docker-compose.yml) or [`docker-compose.prod.yml`](https://github.com/getmatinee/matinee-container/blob/main/docker-compose.prod.yml)). The development stack's `docker-compose.dev.yml` enables it already. For rootless Podman with CDI:

```yaml
    devices:
      - nvidia.com/gpu=all
```

For Docker:

```yaml
    deploy:
      resources:
        reservations:
          devices:
            - driver: nvidia
              count: all
              capabilities: [gpu, video]
```

Under Quadlet, add `AddDevice=nvidia.com/gpu=all` under `[Container]` in `matinee-backend.container.d/local.conf` instead, run `systemctl --user daemon-reload` and restart `matinee-backend.service`.

Then recreate the containers from the `matinee-container` directory, naming the compose file you run:

```bash
podman compose -f docker-compose.prod.yml up -d --force-recreate
```

Docker users run the same command with `docker compose`.

Offline-download renders use the same encoder selection as live playback, including the **Hardware acceleration** in **Server settings -> Playback**; there is no separate download knob.

## 5. Verify transcoding

```bash
podman logs matinee_backend | grep "Transcoder ready"
podman exec matinee_backend ffmpeg -hide_banner -encoders | grep nvenc
```

The first command prints `Transcoder ready: NVIDIA NVENC hardware encoding`, not `Transcoder ready: software (libx264) encoding`. The second lists `h264_nvenc` among the encoders in the image.

An admin `GET /api/settings/transcoding/capabilities` also reports the active backend. Start a playback that forces a transcode, then run `nvidia-smi dmon -s u` on the host. With the full NVDEC + NVENC pipeline, both the decode (`%dec`) and encode (`%enc`) columns are active.

## 6. Intel Quick Sync and AMD VAAPI

These paths are probe-verified, not hardware-verified. Unit tests pin the exact ffmpeg arguments, and at boot Matinee runs a real encode on the detected render node and selects the backend only if that encode succeeded. Swissmakers has no Intel test hardware. A host whose probe fails stays on libx264. If the boot encode under [Verify](#verify) succeeds on your machine but Matinee still reports software encoding, report it as a bug in Matinee.

The runtime image already carries what these need: `mesa-va-drivers` for AMD and, on x86_64, `intel-media-va-driver` for Gen8 and newer, `i965-va-driver` for older parts and the oneVPL runtime. Two things remain host-side.

1. Find the render node that belongs to the GPU. A node's number says nothing about its vendor, and a machine with an NVIDIA card also owns a `/dev/dri/renderD128` that no VA driver can open:

   ```bash
   for n in /dev/dri/renderD*; do b=$(basename "$n"); printf '%s vendor=%s driver=%s\n' \
     "$n" "$(cat /sys/class/drm/$b/device/vendor)" \
     "$(basename "$(readlink -f /sys/class/drm/$b/device/driver)")"; done
   ```

   Intel reads `vendor=0x8086` with driver `i915` or `xe`, AMD reads `0x1002` with `amdgpu`.

2. Pass that node in and give the container a group that may open it. The server runs as uid 1000, so the device alone is not enough:

   ```bash
   stat -c '%G %g' /dev/dri/renderD128
   ```

   On Docker and rootful Podman, put that gid into `group_add`. On rootless Podman, use `keep-groups`. It hands the container the supplementary groups of the user that runs Podman, so that user must be a member of the group, for example with `sudo usermod -aG render matinee`. Services already running under that user keep their old groups until its user manager restarts, for example with a reboot. `docker-compose.yml` and `docker-compose.prod.yml` carry both variants as commented blocks, and `matinee-backend.container` shows the `AddDevice=` and `GroupAdd=keep-groups` lines that go into `matinee-backend.container.d/local.conf` under Quadlet.

### Verify

```bash
podman exec matinee_backend vainfo --display drm --device /dev/dri/renderD128
podman exec matinee_backend ffmpeg -hide_banner -encoders | grep -E 'h264_(qsv|vaapi)'
```

`vainfo` must name a driver and list `VAProfileH264High` with `VAEntrypointEncSlice`, or with `VAEntrypointEncSliceLP` on Intel parts that encode only in low-power mode. Then run the first encode Matinee itself tries at boot. For Intel Quick Sync:

```bash
podman exec matinee_backend ffmpeg -hide_banner -loglevel error -nostdin \
  -init_hw_device qsv=qs:hw_any,child_device=/dev/dri/renderD128 -filter_hw_device qs \
  -f lavfi -i color=c=black:s=1280x720:r=25:d=1 \
  -vf 'format=nv12,hwupload=extra_hw_frames=16,scale_qsv=-2:360' \
  -c:v h264_qsv -preset veryfast -profile:v high \
  -forced_idr 1 -adaptive_i 0 -flags +cgop -bf 2 -b:v 1000k -f null -
```

For VAAPI, as on AMD:

```bash
podman exec matinee_backend ffmpeg -hide_banner -loglevel error -nostdin \
  -init_hw_device vaapi=va:/dev/dri/renderD128 -filter_hw_device va \
  -f lavfi -i color=c=black:s=1280x720:r=25:d=1 \
  -vf 'format=nv12,hwupload,scale_vaapi=-2:360:format=nv12' \
  -c:v h264_vaapi -profile:v high -rc_mode VBR \
  -flags +cgop -bf 2 -b:v 1000k -f null -
```

When the first attempt fails, the boot probe also tries a VAAPI-derived QSV device, the low-power QSV encoder and VAAPI without `-rc_mode VBR` before it gives up on a backend.

Finally, ask the server what it decided. **Server settings -> Playback** shows the detected encoder and the render nodes it found under **Detected encoder**, and **Hardware acceleration** offers only the backends whose probe passed. The API returns the same answers together with the reason each other backend is unavailable:

```bash
curl -s -H "Authorization: Bearer $TOKEN" localhost:8080/api/settings/transcoding/capabilities | jq
```

A failing encode above is a host or driver problem. An encode that succeeds while Matinee still reports software is a Matinee problem.

## 7. Windows

The Windows installer ships an FFmpeg with NVENC, the CUDA filters and Intel Quick Sync. The server uses them without configuration:

| GPU | Requirement | How the server finds it |
|---|---|---|
| NVIDIA | A current NVIDIA driver | `nvEncodeAPI64.dll` in the system directory, then a test encode at start |
| Intel | A current Intel graphics driver | A test encode at start through Quick Sync |
| AMD | Not supported | Transcoding runs in software |

The startup log names the selected encoder, and **Server settings**, **Playback**, section "Transcoding" shows why an encoder is not offered. With `TRANSCODE_HW_PROBE=off` only NVIDIA is offered. Hardware transcoding on Windows has not been run on real hardware yet, see the known limitations in the README.

## Gotchas

- `NVIDIA_DRIVER_CAPABILITIES` must include `video` (the image sets `compute,video,utility`). The toolkit default of `utility,compute` loads CUDA but **not** the encoder library, so NVENC silently disappears and Matinee falls back to libx264. The CDI spec handles this for Podman.
- Keep the `nv-codec-headers` version in [matinee-ffmpeg](https://github.com/getmatinee/matinee-ffmpeg) no newer than the host driver supports; regenerate the CDI spec after driver upgrades.
- A Tesla (data-center GPU) has no NVENC session limit. GeForce cards cap concurrent encode sessions.
- A slow first transcode followed by fast ones is the CUDA JIT compile. The image sets `CUDA_CACHE_PATH=/data/cuda-cache`, so the `scale_cuda` kernels are JIT-compiled once and cached, and a boot-time warmup hides the first compile. `/data` must be writable and persistent. If it is not, every ffmpeg re-compiles the kernels, every start and seek is slow, and the backend logs a warning and shows admins a banner. See the storage section in [DEPLOYMENT.md](DEPLOYMENT.md#5-storage-and-permissions).
