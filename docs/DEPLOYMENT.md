# Production deployment on Rocky Linux 10

This guide sets up an always-on, internet-facing server with rootless Podman, persistent storage and autostart through Quadlet. See [GPU.md](GPU.md) for GPU transcoding, [DOCKER.md](DOCKER.md) for adding media, the reverse proxy and environment variables, and [DEVELOPMENT.md](DEVELOPMENT.md) for running from source.

## Which compose file

| File | Storage | Use |
|------|---------|-----|
| `docker-compose.prod.yml` | **named volumes**, read-only media from `MEDIA_HOST_PATH` (required), health checks | **production** (this guide) |
| `docker-compose.yml` | named volumes, read-only media from `MEDIA_HOST_PATH` or `./media`, no health checks | quick local run |
| `docker-compose.postgres.yml` | named `postgres_data` volume | optional PostgreSQL backend, stacked on one of the files above ([chapter 8](#8-optional-postgresql)) |
| `docker-compose.dev.yml` (development workspace root, not matinee-container) | `:Z,U` **bind mounts** under `/opt/matinee-data`, GPU enabled | development on SELinux |

The first three files live in the [matinee-container](https://github.com/getmatinee/matinee-container) repository. Both base files refuse to start without `JWT_SECRET` in `.env`. The backend container runs as a non-root user, **uid/gid 1000** (`matinee`), with `/data` as its home.

## 1. Base system

```bash
sudo dnf -y update
sudo dnf -y install epel-release
sudo dnf -y install git podman podman-compose openssl policycoreutils-python-utils systemd-container
```

Rocky Linux 10 ships Podman 5.x and enforces SELinux. Keep it enforcing. This guide sets the labels SELinux needs.

## 2. GPU (optional)

For NVIDIA, install the driver, the NVIDIA Container Toolkit and CDI now, following steps 1-3 of [GPU.md](GPU.md). Intel Quick Sync and AMD VAAPI need only the host steps in [GPU.md section 6](GPU.md#6-intel-quick-sync-and-amd-vaapi). [Chapter 6](#6-start-the-stack) passes the GPU to the container. Without a GPU, Matinee transcodes in software.

## 3. Dedicated rootless user

Run the stack as an unprivileged `matinee` user, so a container escape does not reach root:

```bash
sudo useradd -m -s /bin/bash matinee
# subuid/subgid ranges for the user namespace (skip if useradd already added them):
grep -q '^matinee:' /etc/subuid || echo "matinee:100000:65536" | sudo tee -a /etc/subuid
grep -q '^matinee:' /etc/subgid || echo "matinee:100000:65536" | sudo tee -a /etc/subgid
# Keep this user's services running after logout and start them at boot:
sudo loginctl enable-linger matinee
```

Work as that user from here on, with `sudo machinectl shell matinee@`. It opens a full user session, which `systemctl --user` needs.

## 4. Get Matinee and configure

1. Clone the container repository. The compose files pull the published server and web images:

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

4. Set the absolute path of your media library, replacing `/mnt/media`:

   ```bash
   sed -i "s|^MEDIA_HOST_PATH=.*|MEDIA_HOST_PATH=/mnt/media|" .env
   ```

Compose reads `.env` from this directory. Run all later commands in this guide here.

## 5. Storage and permissions

Matinee writes its database, caches, artwork, downloads and plugins to `/data` inside the container, as uid 1000.

Neither `chown 1000:1000` on the host nor mode 777 is a fix. Rootless Podman maps container uid 1000 to a high host uid from your subuid range, which `ls -n` shows as the owner of the data directories. Use one of these instead:

- Named volumes (`docker-compose.prod.yml` and the Quadlet units, recommended for production): Podman creates the volume with the right owner. You need no chown and no SELinux label.
- Host folders that belong to the user who runs Podman, and NAS shares: map that user to uid 1000, as [Host folders and NAS shares](#host-folders-and-nas-shares) describes.
- Bind mounts (as in the development workspace's `docker-compose.dev.yml`, when you want host-visible files): mount the writable `/data` directories with `:Z,U`. `:U` chowns the host directory to the container's uid on start, and `:Z` sets the SELinux label. Create the directories:

  ```bash
  sudo mkdir -p /opt/matinee-data/{db,hls,metadata,branding,media,plugins,cuda-cache}
  ```

  On SELinux you can pre-label them:

  ```bash
  sudo semanage fcontext -a -t container_file_t "/opt/matinee-data(/.*)?" && sudo restorecon -R /opt/matinee-data
  ```

  Do not add `:U` to the media mount. It would chown your library.

If a data directory is not writable, every signed-in admin sees a banner, and **Server settings -> Insights -> Server logs** names the path. Use one of the storage options above.

Change detection works through the media mount, with or without `:ro`. A folder on a local disk reports changes at once. A folder on NFS, SMB or a FUSE mount is compared every few minutes, because these do not report changes made elsewhere. **Server settings -> Media libraries -> Change detection** shows how each library is followed.

### Host folders and NAS shares

By default the backend runs as a uid of your subuid range on the host. It can read a folder only when everyone may read it, and it cannot write to a folder of the `matinee` user. Map that user to uid 1000 in the container when you keep `/data` in a host folder, or when Matinee writes metadata, artwork or downloads beside your media. The backend then opens host folders as the `matinee` user, and new files belong to that user.

| Installation | Setting |
|--------------|---------|
| Quadlet | `UserNS=keep-id:uid=1000,gid=1000` under `[Container]` in `matinee-backend.container.d/local.conf` |
| Compose | `userns_mode: "keep-id:uid=1000,gid=1000"` on the `backend` service |

To keep the data in a host folder under Quadlet:

1. Create the folder for the `matinee` user:

   ```bash
   sudo install -d -o matinee -g matinee /srv/matinee
   ```

2. Set the mapping and the folder in `matinee-backend.container.d/local.conf`:

   ```ini
   [Container]
   UserNS=keep-id:uid=1000,gid=1000
   Volume=
   Volume=/srv/matinee:/data
   Volume=/mnt/media:/media:ro
   ```

3. Run `systemctl --user daemon-reload` and `systemctl --user restart matinee-backend.service`.

To let Matinee write to a NAS share:

1. Give the uid or gid of the `matinee` user write access on the NAS. NFS compares the numbers that `id matinee` prints on the server, not the names.
2. Set the mapping from the table.
3. Mount the share without `:ro` in the drop-in or the Compose file, as in `Volume=/mnt/media:/media`.
4. If the write access comes from an additional group of the `matinee` user, add `GroupAdd=keep-groups`.
5. Apply the change. Under Quadlet, run `systemctl --user daemon-reload` and `systemctl --user restart matinee-backend.service`. Under Compose, run `podman compose -f docker-compose.prod.yml up -d --force-recreate backend`.

To verify, run `podman exec matinee-backend test -w /media && echo writable`. This check does not see the groups from step 4.

Set the mapping before the first start. Existing data keeps its owner, in a named volume too, and the backend cannot write it under another mapping. To change the mapping later, stop the backend and hand the data over as the `matinee` user:

| New mapping | Command |
|-------------|---------|
| `keep-id:uid=1000,gid=1000` | `podman unshare chown -R 0:0 /srv/matinee` |
| Default, without `UserNS=` | `podman unshare chown -R 1000:1000 /srv/matinee` |

For a named volume, use the path that `podman volume inspect matinee-data --format '{{.Mountpoint}}'` prints. Never run these commands on the media library.

## 6. Start the stack

```bash
podman compose -f docker-compose.prod.yml pull
podman compose -f docker-compose.prod.yml up -d
```

For NVIDIA transcoding, uncomment the CDI block in `docker-compose.prod.yml` first (see [GPU.md](GPU.md)):

```yaml
    devices:
      - nvidia.com/gpu=all
```

For Intel Quick Sync or AMD VAAPI, uncomment the `/dev/dri` block in the same file, as [GPU.md](GPU.md#6-intel-quick-sync-and-amd-vaapi) describes.

The containers keep running after logout, but do **not** reliably come back after a reboot or crash. Use Quadlet for that.

## 7. Autostart on boot with Quadlet (recommended)

Quadlet runs each container as a `systemd` unit. The templates are in [`quadlet/`](https://github.com/getmatinee/matinee-container/tree/main/quadlet/), and [quadlet/README.md](https://github.com/getmatinee/matinee-container/blob/main/quadlet/README.md) has the install steps. You link the templates and keep your own values in drop-in files. With lingering enabled (step 3), the services start at boot.

A new Quadlet install uses its own `matinee-data` volume and starts empty. To keep the data of a Compose stack, move it as described below.

If you cannot use Quadlet, `podman generate systemd --new --files --name matinee_backend` produces a unit. Quadlet is the supported way.

### Move from Compose to Quadlet

The units can use the volume of the Compose stack, so the server keeps its database, users, artwork and plugins.

Prerequisites:

- The stack runs from `docker-compose.prod.yml` on SQLite. For the PostgreSQL overlay and for host folders, see [Other storage layouts](#other-storage-layouts).
- The `Image=` lines of the units name the release you run, or a newer one. An older release refuses the database.

Procedure, run as the `matinee` user from the `matinee-container` checkout:

1. Pull the images, as step 1 in [quadlet/README.md](https://github.com/getmatinee/matinee-container/blob/main/quadlet/README.md#rootless-recommended) shows.

2. Create the directories and link the units, as steps 2 and 3 there show.

3. Create the drop-in with the volume of the Compose stack and the values from `.env`:

   ```bash
   (umask 077; cat > ~/.config/containers/systemd/matinee-backend.container.d/local.conf <<EOF
   [Container]
   Volume=
   Volume=matinee_backend_data:/data
   $(sed -n 's|^MEDIA_HOST_PATH=\(..*\)|Volume=\1:/media:ro|p' .env)
   $(grep -E '^(JWT_SECRET|CORS_ORIGIN|DOWNLOAD_MAX_CONCURRENT|DOWNLOAD_AUDIO_MAX_CONCURRENT|SESSION_IDLE_TIMEOUT_MIN|TRANSCODE_HLS_AUDIO_COPY)=.' .env | sed 's/^/Environment=/')
   EOF
   )
   ```

4. If you changed the Compose file, for example for a GPU, or set `TRUSTED_PROXIES`, add the matching lines from [Local settings](https://github.com/getmatinee/matinee-container/blob/main/quadlet/README.md#local-settings). The Quadlet network has another subnet than the Compose network.

5. Stop the Compose stack, because both publish ports 8080 and 3000. Do not add `-v`, which deletes the volumes:

   ```bash
   podman compose -f docker-compose.prod.yml down
   ```

6. Export the volume as a backup:

   ```bash
   podman volume export matinee_backend_data > backend_data.tar
   ```

7. Generate the services:

   ```bash
   systemctl --user daemon-reload
   ```

8. Start the stack:

   ```bash
   systemctl --user start matinee-frontend.service
   ```

Verification:

```bash
podman logs matinee-backend | grep 'Database:'
```

The line reads `Database: sqlite /data/matinee.db`. Sign in and look for your libraries, users and watch state.

To go back to Compose:

1. Stop the services:

   ```bash
   systemctl --user stop matinee-frontend.service matinee-backend.service
   ```

2. Remove the links, so the services do not start at boot:

   ```bash
   rm ~/.config/containers/systemd/matinee-{backend,frontend}.container ~/.config/containers/systemd/matinee-data.volume ~/.config/containers/systemd/matinee.network
   ```

3. Run `systemctl --user daemon-reload`.

4. Start the Compose stack with `podman compose -f docker-compose.prod.yml up -d`.

#### Other storage layouts

| Compose stack | Drop-in |
|---------------|---------|
| Host folders instead of a volume | One `Volume=` line per folder with the same paths as in the Compose file, and the same `DATABASE_URL` |
| `userns_mode: "keep-id"` on the backend | `UserNS=keep-id`, with the same options after a colon if there are any. Another mapping cannot write the existing data |
| PostgreSQL overlay | In `matinee-db.container.d/local.conf`, `Volume=`, `Volume=matinee_postgres_data:/var/lib/postgresql` and the `POSTGRES_PASSWORD` from `.env`. The backend needs the lines from [Optional PostgreSQL](https://github.com/getmatinee/matinee-container/blob/main/quadlet/README.md#optional-postgresql) with the same password |

## Rootless vs. rootful containers

| | Rootless (this guide) | Rootful |
|--|----------------------|---------|
| Isolation | Container root is an unprivileged uid on the host | Container root is root on the host |
| Ports < 1024 | Need `net.ipv4.ip_unprivileged_port_start` or a proxy. Matinee uses 3000 and 8080. | Any port |
| Storage ownership | Named volumes, or host folders with a user mapping | Direct host ownership |
| GPU | CDI (`nvidia.com/gpu=all`) | The same |
| Autostart | `systemctl --user` + `enable-linger` | system `systemctl` |

Prefer **rootless**. Use rootful only when something forces it, such as binding port 443 without a proxy.

## Hardening checklist

- Use a strong `JWT_SECRET` (`openssl rand -hex 32`). The backend refuses to start without it.
- Create the first admin account at `http://<host>:3000/login` before you open the firewall or the proxy. Until then, anyone who reaches the server can create it.
- Put a reverse proxy with HTTPS (Let's Encrypt) in front, and firewall the host down to the proxy.
- Back up the `backend_data` volume ([Backup and restore](#backup-and-restore)).
- Set up the reverse proxy and `CORS_ORIGIN` as [DOCKER.md](DOCKER.md#reverse-proxy) describes.
- List your proxy in `TRUSTED_PROXIES` (next section), or all clients share one address.

### Trusted proxies

`TRUSTED_PROXIES` lists the reverse proxies whose `X-Forwarded-For`, `X-Forwarded-Host` and `X-Forwarded-Proto` headers the backend believes, as comma-separated IP addresses or CIDR blocks. The default `127.0.0.1,::1` covers a proxy on the same host that reaches the backend over loopback. Headers from any other address are ignored.

Set the variable when the proxy runs in its own container or on another machine. Your value replaces the default, so keep the loopback entries. The Compose files read it from `.env`. Under Quadlet, it is an `Environment=` line in `matinee-backend.container.d/local.conf`:

```ini
[Container]
Environment=TRUSTED_PROXIES=127.0.0.1,::1,10.89.100.0/24
```

The client address is used for the rate limits on login, registration, password reset, single sign-on and token refresh, and it appears in the sign-in history and the admin activity list.

- If your proxy is not listed, all clients share one address and one rate limit, so failed sign-ins of one person lock out everybody.
- If you list an address that is not your proxy, clients can send any address themselves and the rate limits stop working.
- An invalid entry is ignored, with a warning in the log at startup.

Set **Public API URL** in **Server settings -> General -> Public addresses**. While it is empty, the backend builds registration links, the single sign-on start address and the API URL for the phone apps from the request, and it takes the forwarded host and protocol only from a listed proxy.

Under rootless Podman, every request to a published port arrives from the container's own address. List that network, not the address of the proxy:

1. Find the subnet. Quadlet creates the network `matinee` with `10.89.100.0/24`, or with the subnet from [your drop-in](https://github.com/getmatinee/matinee-container/blob/main/quadlet/README.md#subnet-of-the-network). `podman network inspect matinee --format '{{range .Subnets}}{{.Subnet}}{{end}}'` prints the one in use. Under Compose, print the address with `podman inspect <backend container> --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}'` and use its `/24`.
2. Trust the whole subnet, because the single address can change when the container is recreated.
3. Restrict the published port to the proxy, because the backend now trusts everyone who reaches it. For a proxy on the same host, publish the port on loopback only, as in `127.0.0.1:8080:8080`. Under Quadlet, an empty `PublishPort=` line has to come first. Otherwise use the host firewall.

If the proxy runs as a container on the same network, give the backend `expose: ["8080"]` instead of `ports:`, publish only the proxy's port, and trust the proxy's container address.

## Backup and restore

### Automatic database backups

With SQLite, the server writes its own copies of the database to the folder `backups` beside the database file. In the containers this is `/data/db/backups`, inside the `backend_data` volume.

| Copy | Written | Kept |
|------|---------|------|
| `matinee-<UTC time>.db` | by the scheduled job "Database backup", every 24 hours | the newest 7 |
| `matinee-before-schema-<version>-<UTC time>.db` | before an upgrade of the database schema | one per schema version, for the newest 2 versions |

- Interval, number of copies and the switch are under **Server settings -> Scheduled jobs**.
- A copy needs its own size plus 512 MB of free space. The job fails without it, and administrators see the reason in the problems banner.
- An upgrade does not start when its copy fails. The server stops with the reason in the log and leaves the database unchanged.
- The copies hold password hashes. Only the service user can read them.
- The copies are on the same disk as the database. Copy the folder to another machine as well.

To restore a copy:

1. Stop the backend.
2. Move `matinee.db`, `matinee.db-wal` and `matinee.db-shm` out of the database folder. The last two can be missing.
3. Copy the backup to `matinee.db` in the same folder. It must belong to the user the backend runs as.
4. Start the backend with the same `JWT_SECRET` as before.

To go back to an older release, restore the `before-schema` copy and start the release it came from.

### Backup of all data

The `backend_data` volume holds the SQLite database, the metadata cache, artwork, branding and plugins. Stop the backend before the export, so the database files are consistent:

```bash
podman compose -f docker-compose.prod.yml stop backend
podman volume export matinee_backend_data > backend_data.tar
podman compose -f docker-compose.prod.yml up -d
```

To restore, import the volume with `podman volume import matinee_backend_data backend_data.tar` before you start the backend.

- Keep `.env` with the backup. The stored SMTP password, TOTP secrets and provider API keys can only be read with the same `JWT_SECRET`.
- The media library is not part of the volume. Back it up separately.
- With PostgreSQL, also dump the database as described in [chapter 8](#8-optional-postgresql).
- Under Quadlet, the volume is `matinee-data`, or the one your drop-in names. `systemctl --user stop matinee-backend.service` stops the backend. Keep `matinee-backend.container.d/local.conf` with the backup instead of `.env`, because it holds the `JWT_SECRET`.

## Upgrading

Take a backup first. The backend upgrades the [database schema](DATABASE.md#schema-versions) when it starts, and an older release refuses the upgraded database, so the backup is the only way back. With SQLite, the server writes [a copy of the database](#automatic-database-backups) before it upgrades the schema.

1. Update the checkout:

   ```bash
   git pull
   ```

2. Set `MATINEE_VERSION` in `.env` to the new release, then pull its images:

   ```bash
   podman compose -f docker-compose.prod.yml pull
   ```

3. Recreate the containers from the new images:

   ```bash
   podman compose -f docker-compose.prod.yml up -d --force-recreate
   ```

Under Quadlet, the release is in the `Image=` lines of the linked units, so an update of the checkout changes it:

1. Update the checkout:

   ```bash
   git pull
   ```

2. Pull the images the units name:

   ```bash
   podman pull $(sed -n 's/^Image=//p' quadlet/matinee-backend.container quadlet/matinee-frontend.container)
   ```

3. Generate the services again:

   ```bash
   systemctl --user daemon-reload
   ```

4. Restart the backend. The frontend restarts with it:

   ```bash
   systemctl --user restart matinee-backend.service
   ```

If you copied the units instead of linking them, change the `Image=` lines in your copies before step 2 and pull those images.

## Troubleshooting

- **Every transcode starts slow (about 8-10 s), then runs fine:** the CUDA cache is not writable, so the kernels are compiled again on each run. **Server settings -> Insights -> Server logs** shows the error. See [chapter 5](#5-storage-and-permissions).
- **Artwork, NFOs or the logo do not save:** a data directory is not writable by uid 1000. The log names the path. See [chapter 5](#5-storage-and-permissions).
- **Alert that a library folder is read-only:** **Server settings -> Metadata** saves metadata beside the media, but the media mount is read-only. Either set "Storage mode" to "Managed cache" and switch "Save metadata as NFO files" off, or remove `:ro` from the media volume and make the folders writable as [Host folders and NAS shares](#host-folders-and-nas-shares) describes. On a package install, `ProtectHome=read-only` in `matinee-server.service` keeps a library under `/home` read-only. Keep the library elsewhere, or override that line with `systemctl edit matinee-server`.
- **The log says `Transcoder ready: software (libx264) encoding` on a host with an NVIDIA card:** the GPU does not reach the container. See [GPU.md](GPU.md).
- **Banner that the system allows too few file watches:** a library on a local disk has more folders than `fs.inotify.max_user_watches` allows. Its folders are compared every few minutes until you raise the limit on the host:

  1. Read the current limit:

     ```bash
     cat /proc/sys/fs/inotify/max_user_watches
     ```

  2. Store a higher limit, here 524288, or the one the banner names if it is higher:

     ```bash
     echo fs.inotify.max_user_watches=524288 | sudo tee /etc/sysctl.d/90-matinee-inotify.conf
     ```

  3. Apply it:

     ```bash
     sudo sysctl --system
     ```

  4. Recreate the backend, so the container picks up the new limit:

     ```bash
     podman compose -f docker-compose.prod.yml up -d --force-recreate backend
     ```

## 8. Optional PostgreSQL

Matinee runs on embedded SQLite by default. Choose PostgreSQL 15 or newer when you already operate a PostgreSQL server, want the database on another host, or need a [failover setup](DATABASE.md#high-availability-with-postgresql). [DATABASE.md](DATABASE.md) documents both backends, the connection URLs and `migrate-db`.

This chapter covers the compose overlay. Other installations:

- Quadlet ships the database as the optional units `matinee-db.container` and `matinee-db.volume`, described in [quadlet/README.md](https://github.com/getmatinee/matinee-container/blob/main/quadlet/README.md). The commands for switching the backend are in [Per-deployment values](DATABASE.md#per-deployment-values).
- RPM and DEB packages use `matinee-db-setup`, or `DATABASE_URL` in `/etc/matinee/matinee.conf`.

### How the overlay works

`docker-compose.postgres.yml` is stacked on the base file with a second `-f`. It adds the `postgres` service with its own `postgres_data` volume and sets the backend's `DATABASE_URL` to `postgres://matinee:PASSWORD@postgres:5432/matinee?sslmode=disable`. It requires a URL-safe `POSTGRES_PASSWORD` in `.env`. A `DATABASE_URL` in `.env` is ignored by every shipped compose file.

PostgreSQL stores the password in the `postgres_data` volume on the first start only. A later edit in `.env` does not change it and locks the backend out. Set the password before the first start, or [rotate it](#rotating-the-postgresql-password).

Every compose file sets the project name `matinee`, which gives the containers `matinee_backend` and `matinee_postgres`, the volumes `matinee_backend_data` and `matinee_postgres_data`, and the network `matinee_default`. If you override the name with `-p`, change the commands accordingly.

> **Warning:** the overlay does not move any data. On an existing SQLite install it starts an empty PostgreSQL database, and the server looks freshly installed. Your data is still on the `backend_data` volume. Run the [migration](#moving-data-between-sqlite-and-postgresql) before you switch, or start the stack without the overlay to go back.

### Fresh install on PostgreSQL

Prerequisites:

- A configured checkout as of [step 4](#4-get-matinee-and-configure), with the images from [step 6](#6-start-the-stack).
- No existing `matinee_postgres_data` volume, because PostgreSQL would keep its old password.

Procedure:

1. Set a strong password in `.env`:

   ```bash
   sed -i "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=$(openssl rand -hex 32)|" .env
   ```

2. Start the stack with the overlay:

   ```bash
   podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml up -d
   ```

Verification:

```bash
podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml ps
podman exec matinee_postgres pg_isready -U matinee
podman logs matinee_backend | grep 'Database:'
```

All three services are running, `pg_isready` prints `accepting connections`, and the backend logs `Database: postgres ...`.

### Moving data between SQLite and PostgreSQL

The full procedure, with its rollback, is [migrate-db: moving between the backends](DATABASE.md#migrate-db-moving-between-the-backends). On this stack, stop the backend, start only the `postgres` service on an empty volume, and run the copy as a one-off container. Replace `PASSWORD` with the value from `.env`:

```bash
podman run --rm --network matinee_default -v matinee_backend_data:/data docker.io/getmatinee/matinee-server:2.3.0 ./main migrate-db --from sqlite:///data/matinee.db --to "postgres://matinee:PASSWORD@postgres:5432/matinee?sslmode=disable"
```

To move back to SQLite, swap the two URLs.

### Rotating the PostgreSQL password

Prerequisites:

- The postgres container is running.

Procedure:

1. Change the role password in the running server, replacing `newpass`:

   ```bash
   podman exec -it matinee_postgres psql -U matinee -c "ALTER ROLE matinee PASSWORD 'newpass'"
   ```

2. Set `POSTGRES_PASSWORD` in `.env` to the same value.

3. Recreate the backend so it picks up the new `DATABASE_URL`:

   ```bash
   podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml up -d --force-recreate backend
   ```

Verification:

```bash
podman logs matinee_backend | grep 'Database:'
```

A new `Database: postgres ...` line confirms that the backend signed in with the new password.

### External or managed PostgreSQL

To use a PostgreSQL server outside this stack, leave out the overlay and set `DATABASE_URL` on the backend, either in the `environment` block of `docker-compose.prod.yml` or in an override file:

```yaml
# docker-compose.external-db.yml
name: matinee
services:
  backend:
    environment:
      DATABASE_URL: postgres://matinee:PASSWORD@db.example.com:5432/matinee?sslmode=require
```

```bash
podman compose -f docker-compose.prod.yml -f docker-compose.external-db.yml up -d --force-recreate
```

The server must be PostgreSQL 15 or newer, and the `matinee` database must exist. It is empty for a fresh install, or filled by `migrate-db` with `--to` pointing at it. Verify with the `Database: postgres` log line as above.

### Backup with PostgreSQL

The server makes no copies of a PostgreSQL database.

A backup has two parts: the database dump and the `backend_data` volume, which still holds artwork, branding and plugins.

```bash
podman exec matinee_postgres pg_dump -U matinee matinee > backup.sql
podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml stop backend
podman volume export matinee_backend_data > backend_data.tar
podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml up -d
```

To restore, start the postgres container, replay the dump with `podman exec -i matinee_postgres psql -U matinee matinee < backup.sql`, import the volume, and start the backend last.

### PostgreSQL major-version upgrades

A `postgres_data` volume of an older major version, such as 15, does not start under the current `postgres:18-alpine` image. Dump with the old image, recreate the volume and restore with the new one.

Prerequisites:

- A running stack whose postgres container still uses the old image.
- Enough disk space for the SQL dump and the volume export.

Procedure:

1. Stop the backend:

   ```bash
   podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml stop backend
   ```

2. Dump the database with the old image still running:

   ```bash
   podman exec matinee_postgres pg_dump -U matinee matinee > pg15-backup.sql
   ```

3. Export the `backend_data` volume as a safety copy:

   ```bash
   podman volume export matinee_backend_data > backend_data.tar
   ```

4. Take the stack down:

   ```bash
   podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml down
   ```

5. Remove the old data volume:

   ```bash
   podman volume rm matinee_postgres_data
   ```

6. Start only the postgres service, which creates a database of the new version:

   ```bash
   podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml up -d postgres
   ```

7. Replay the dump:

   ```bash
   podman exec -i matinee_postgres psql -U matinee matinee < pg15-backup.sql
   ```

8. Start the full stack:

   ```bash
   podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml up -d
   ```

Verification:

```bash
podman exec matinee_postgres psql -U matinee -c 'SELECT version()'
podman logs matinee_backend | grep 'Database:'
```

`version()` reports the new major version, and the backend logs `Database: postgres ...`.
