# Running Matinee with Containers

Containers are the default way to run Matinee. Rootless Podman is recommended. Docker works with the same compose files. See [DEPLOYMENT.md](DEPLOYMENT.md) for a hardened production install on Rocky Linux 10, [GPU.md](GPU.md) for GPU transcoding, and [DEVELOPMENT.md](DEVELOPMENT.md) for running from source.

## Prerequisites

- Git
- Podman and podman-compose, or Docker and Docker Compose
- A directory of media files
- Optionally a GPU for hardware transcoding, see [GPU.md](GPU.md)

## Compose files

The compose files live in the [matinee-container](https://github.com/getmatinee/matinee-container) repository and pull the published `docker.io/getmatinee/matinee-server` and `docker.io/getmatinee/matinee-web` images, also on `ghcr.io/getmatinee`. The `docker-compose.build.yml` overlay builds both from `matinee-server` and `matinee-web` checkouts next to it instead. [Which compose file](DEPLOYMENT.md#which-compose-file) lists the files and their storage. The backend container runs as a non-root user, **uid/gid 1000** (`matinee`), with `/data` as its home.

## Quick start

1. Clone the container repository:

   ```bash
   git clone https://github.com/getmatinee/matinee-container.git
   cd matinee-container
   ```

2. Create `.env` from the template:

   ```bash
   cp .env.example .env
   ```

3. Generate the signing secret:

   ```bash
   sed -i "s|^JWT_SECRET=.*|JWT_SECRET=$(openssl rand -hex 32)|" .env
   ```

4. Set `MEDIA_HOST_PATH` in `.env` to the absolute path of your media library.

5. Pull the images and start the stack:

   ```bash
   podman compose -f docker-compose.prod.yml up -d
   ```

Docker users run the same commands with `docker compose`. For a local run without health checks, `podman compose up -d` uses `docker-compose.yml`, which mounts `./media` when `MEDIA_HOST_PATH` is unset. Compose reads `.env` from the same directory.

Access:
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080/api

Open http://localhost:3000/login and fill in the "Create admin account" form. It is shown until an administrator exists.

## Dev stack (bind mounts under /opt/matinee-data)

`docker-compose.dev.yml` at the root of the development workspace is for development on SELinux hosts. It bind-mounts the data under `/opt/matinee-data` (with `:Z,U`) instead of using named volumes. `scripts/dev-setup.sh` sets up the workspace, see [DEVELOPMENT.md](DEVELOPMENT.md).

| Host path | Contents |
|-----------|----------|
| `/opt/matinee-data/db` | SQLite database |
| `/opt/matinee-data/postgres` | PostgreSQL data (only with the optional `postgres` profile) |
| `/opt/matinee-data/hls` | HLS cache |
| `/opt/matinee-data/metadata` | Metadata cache (+ offline downloads) |
| `/opt/matinee-data/branding` | Logos, and profile pictures under `avatars/` |
| `/opt/matinee-data/plugins` | Installed plugins |
| `/opt/matinee-data/cuda-cache` | CUDA JIT cache |
| `/opt/matinee-data/media` | Media library (override with `MEDIA_HOST_PATH`) |

The dev stack enables the NVIDIA CDI device. On a host without an NVIDIA GPU, remove the `devices:` entry from the backend service first.

Run these steps from the workspace root:

1. Create the directories, owned by your user:

   ```bash
   make dev-data-dirs
   ```

2. Create `.env` from the workspace template:

   ```bash
   cp .env.example .env
   ```

3. Generate the signing secret:

   ```bash
   sed -i "s|^JWT_SECRET=.*|JWT_SECRET=$(openssl rand -hex 32)|" .env
   ```

4. Build and start the stack:

   ```bash
   podman compose -f docker-compose.dev.yml up --build -d
   ```

`make dev-build` followed by `make dev-up` does the same. The PostgreSQL service only starts with the `postgres` profile, which `make dev-up-postgres` uses:

```bash
podman compose -f docker-compose.dev.yml --profile postgres up -d
```

`:Z,U` sets the SELinux label and the ownership of the directories, see [DEPLOYMENT.md](DEPLOYMENT.md#5-storage-and-permissions).

## Adding media

1. Log in as an admin.
2. Click **+** next to **Libraries** in the sidebar, or open **Server settings -> Media libraries -> Add library**.
3. Pick the type, the name and language, and one or more absolute folder paths reachable from the backend container, e.g. `/media/movies`.
4. Submit. Matinee creates the library and starts a scan.

Later changes are found by change detection, which scans only the folder that changed. A local disk reports changes at once. An NFS or SMB share is compared every 5 minutes by default, because it does not report changes made on the NAS. "Library auto scan" also scans every library once a day.

An admin token can start a scan of an existing library. The answer is `202 Accepted` with the `job_id`. Get a token from `POST /api/auth/login`, see [API.md](API.md#login):

```bash
curl -X POST http://localhost:8080/api/libraries/<library-id>/scan \
  -H "Authorization: Bearer <token>"
```

### Media directory layout

```
/media
  /movies
    Example Movie (2024)/Example Movie (2024).mkv
  /tv
    Example Show/Season 01/Example Show S01E01.mkv
  /documentaries
    Example Documentary (2023)/Example Documentary (2023).mkv
```

The **Matching help** button in **Server settings -> Media libraries** shows the folder and filename rules. [METADATA.md](METADATA.md#scanning) has them in full.

## Configuration

Most settings (debug logging, time zone, hour format, NFO files) are in **Server settings**, not in environment variables.

From `.env`, the compose files pass `JWT_SECRET`, `CORS_ORIGIN`, `TRUSTED_PROXIES`, `DOWNLOAD_MAX_CONCURRENT`, `DOWNLOAD_AUDIO_MAX_CONCURRENT`, `SESSION_IDLE_TIMEOUT_MIN` and `TRANSCODE_HLS_AUDIO_COPY` to the backend. They use `MEDIA_HOST_PATH`, `MATINEE_VERSION`, `FFMPEG_IMAGE` and `POSTGRES_PASSWORD` themselves. Add any other variable to the backend `environment` block of the compose file, or as an `Environment=` line in the Quadlet drop-in `matinee-backend.container.d/local.conf`.

| Variable | Description |
|----------|-------------|
| `DATABASE_URL` | database, see [DATABASE.md](DATABASE.md#database_url). Unset means SQLite at `/var/lib/matinee/matinee.db`, `sqlite:///absolute/path/matinee.db` moves the file, `postgres://user:pass@host:5432/matinee?sslmode=...` selects PostgreSQL 15+. The compose files set it themselves (`sqlite:///data/matinee.db`, or the `postgres://` URL of the overlay), so a value in `.env` has no effect |
| `POSTGRES_PASSWORD` | password of the `docker-compose.postgres.yml` overlay, required there. Use a URL-safe value such as the output of `openssl rand -hex 32`. PostgreSQL stores it on the first start only, so a later edit in `.env` does not change it ([DEPLOYMENT.md](DEPLOYMENT.md#8-optional-postgresql)) |
| `JWT_SECRET` | required signing secret, at least 32 bytes, no surrounding whitespace, no placeholder. Generate it once with `openssl rand -hex 32` and keep it |
| `SESSION_IDLE_TIMEOUT_MIN` | minutes until an idle streaming session is stopped and its cache deleted, 1-1440 (default 30) |
| `MEDIA_HOST_PATH`, `MEDIA_PATH` | media path on the host, and inside the container (`/media`) |
| `MATINEE_VERSION` | release of the server and web images the compose files pull |
| `FFMPEG_IMAGE` | image the `docker-compose.build.yml` build copies ffmpeg and ffprobe from (default `docker.io/getmatinee/matinee-ffmpeg:9.0.3`) |
| `PORT` | backend port (default 8080) |
| `CORS_ORIGIN` | allowed browser origins, comma-separated, or `*` for any. The compose files default to `*`, which is safe because sign-in uses bearer tokens. Without the variable, the backend allows `http://localhost:3000`. The phone app origins are always allowed |
| `TRUSTED_PROXIES` | reverse proxies whose `X-Forwarded-For`, `X-Forwarded-Host` and `X-Forwarded-Proto` the backend believes, as comma-separated IP addresses or CIDR blocks (default `127.0.0.1,::1`), see [Trusted proxies](DEPLOYMENT.md#trusted-proxies) |
| `DEBUG` | initial debug-logging value, read on the first boot only. After that, the switch in **Server settings** counts |
| `HLS_CACHE_PATH`, `METADATA_CACHE_PATH`, `BRANDING_PATH`, `PLUGINS_PATH` | data directories. The compose files set `/data/hls`, `/data/metadata`, `/data/branding` and `/data/plugins`. Offline downloads are cached under the metadata path |
| `DOWNLOAD_CACHE_MAX_GB`, `HLS_CACHE_MAX_GB`, `TRICKPLAY_CACHE_MAX_GB` | cache limits in GB for offline downloads, streaming segments and preview thumbnails (defaults 20, 10 and 50). The oldest files are deleted first. Read on the first boot only. After that, **Cache size** in **Server settings -> Playback** counts |
| `DOWNLOAD_MAX_CONCURRENT` | offline videos rendered in parallel, 1-8 (default 1) |
| `DOWNLOAD_AUDIO_MAX_CONCURRENT` | offline audio files rendered in parallel, 1-8 (default 2) |
| `INTRODETECT_WORKERS` | seasons analyzed in parallel by intro detection, 1-8 (default 2) |
| `JOB_WORKERS` | library jobs run in parallel, 1-8 (default 3). Jobs of one library run one at a time |
| `TRANSCODE_HW_PROBE` | `off` skips the test encode with each hardware backend at boot. NVENC, QSV and VAAPI can only be selected under **Hardware acceleration** in **Server settings -> Playback** after a successful test |
| `SEGMENT_DURATION` | HLS segment length in seconds (default 4). Read on the first boot only. After that, **Server settings -> Playback** counts |

The transcoder variables `TRANSCODE_MAX_JOBS`, `TRANSCODE_MAX_LIVE_WRITERS`, `TRANSCODE_LIVE_REMUX`, `TRANSCODE_HLS_AUDIO_COPY`, `TRANSCODE_AHEAD_HIGH`, `TRANSCODE_AHEAD_LOW`, `TRANSCODE_SEEK_THRESHOLD` and `FFMPEG_THREADS` are listed under [Knobs](TRANSCODING.md#knobs).

Offline downloads use the encoder selected in **Server settings -> Playback**. A file the device can already play is copied without re-encoding.

### Database backend

SQLite is the default, and the `docker-compose.postgres.yml` overlay switches to PostgreSQL. [DATABASE.md](DATABASE.md) describes both and how to [move data between them](DATABASE.md#migrate-db-moving-between-the-backends). [DEPLOYMENT.md](DEPLOYMENT.md#8-optional-postgresql) covers a fresh install, password rotation and external servers.

## Branding and public URLs

Set them in **Server settings -> General**. **Appearance** has the display name (navigation, sign-in page and emails) and an optional logo. **Public addresses** has the public web URL (links in emails and shared links) and the public API URL (registration links and phone apps). Clients read them without a sign-in from `GET /api/public/config`.

## Finding the server on the home network

The backend announces itself as `_matinee._tcp` over multicast DNS, so the phone and TV apps on the same network offer it on their connect screen. The announcement names the backend's port and plain HTTP. Its TXT record has `txtvers=1`, `name`, `version`, `scheme`, `path` and `url`.

`url` is the public API URL without `/api`, or the public web URL when no API URL is set, or empty. The phone and tablet app connects through `url` when it answers, so the connection also works away from home. Otherwise it uses the home network address and says that this address only works at home. The TV app always uses the home network address.

The switch and the name are in **Server settings -> General -> Home network**. The announcement is on by default, and an empty name uses the host name. A backend that listens on loopback only is not announced.

Multicast DNS needs UDP port 5353 on the local network:

| Setup | What the announcement needs |
|-------|-----------------------------|
| Container on the default bridge network | Does not work. The backend logs `Local network discovery` once and runs as usual. For discovery, use `network_mode: host` (Docker and Podman compose) or `Network=host` (Quadlet), and remove the `ports:` mapping. |
| Container with host networking | Works. The announced port is `PORT`. |
| Package install or `go run` | Works. Allow UDP 5353 and the backend port in the host firewall, for example with `firewall-cmd --permanent --add-service=mdns` on Rocky Linux. |
| Behind a reverse proxy only | The apps connect to the backend port directly. If the firewall blocks that port, switch the announcement off and give the apps the public address. |

The apps also accept a typed address. You need it across networks, VPNs and the internet.

## Reverse proxy

On one domain, route `/` to the frontend (`localhost:3000`) and `/api` to the backend (`localhost:8080`). The web client uses the same origin for `/api` when the browser is not on port `3000`. An example for nginx:

```nginx
map $http_upgrade $connection_upgrade {
    default upgrade;
    ""      close;
}

server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $connection_upgrade;
    }
}
```

The `map` block belongs in the `http` context. Without the upgrade headers on `/api`, the live updates of the admin pages fail. Caddy and Traefik set the forwarded and upgrade headers without configuration.

Then:

1. Set `CORS_ORIGIN=https://your-domain.com` in `.env`.
2. Set `TRUSTED_PROXIES` to the address the proxy connects from, unless it reaches the backend over loopback. Under rootless Podman, a published port never counts as loopback, see [Trusted proxies](DEPLOYMENT.md#trusted-proxies).
3. After the first sign-in, set the public URLs in **Server settings -> General -> Public addresses**.

Only if the API is on a **different host** than the web interface, uncomment `NEXT_PUBLIC_API_URL` under `frontend.build.args` in `docker-compose.build.yml` and build the web image with that overlay. The address is fixed at build time.

## Troubleshooting

- **The backend cannot open its SQLite file:** the data volume is not writable, see [DEPLOYMENT.md](DEPLOYMENT.md#5-storage-and-permissions).
- **The backend cannot connect to PostgreSQL:** check `podman logs matinee_postgres` for startup errors, `podman exec matinee_postgres pg_isready -U matinee` for readiness, and `podman exec -it matinee_postgres psql -U matinee -c '\dt'` for the tables.
- **Password authentication fails after an edit of `POSTGRES_PASSWORD`:** the database still has the old password. Rotate it as described in [DEPLOYMENT.md](DEPLOYMENT.md#rotating-the-postgresql-password).
- **Media does not play:** check that the library paths exist inside the backend container and are readable.
- **CORS errors:** `CORS_ORIGIN` does not match the URL you open the web interface with.
- **Permission errors, settings that do not save, slow transcodes:** usually a data directory is not writable, see [DEPLOYMENT.md](DEPLOYMENT.md#5-storage-and-permissions).
- **No hardware transcoding:** see [GPU.md](GPU.md).
