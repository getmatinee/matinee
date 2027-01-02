# Database backends

Matinee keeps accounts, libraries, metadata, watch state and settings in one database. Artwork, the metadata cache, branding and plugins are files in the data directory and are not part of it.

| Backend | Versions | Use |
|---------|----------|-----|
| SQLite | built in | Default. The server creates and maintains the file. |
| PostgreSQL | 15 or newer, 18 recommended | Optional, for an existing PostgreSQL server, a database on another host, or failover. No extension is required. |

Only one Matinee server may run against a database at a time, on either backend. With PostgreSQL, a second installation can serve as a stopped standby, as described under [High availability with PostgreSQL](#high-availability-with-postgresql).

The Windows package supports SQLite only.

To set up PostgreSQL, follow the guide for your installation:

- [Containers and Quadlet](DEPLOYMENT.md#8-optional-postgresql)
- [RPM packages](https://github.com/getmatinee/matinee-rpm#optional-postgresql-backend)
- [DEB packages](https://github.com/getmatinee/matinee-deb#optional-postgresql-backend)
- [Running from source](DEVELOPMENT.md#postgresql-backend-alternative)

## DATABASE_URL

The environment variable `DATABASE_URL` selects the backend.

| Value | Backend | Meaning |
|-------|---------|---------|
| unset or empty | SQLite | `/var/lib/matinee/matinee.db` |
| `sqlite:///absolute/path/file.db` | SQLite | That file |
| `sqlite:path` or a bare absolute path | SQLite | Other spellings of the same |
| `postgres://user:password@host:5432/dbname?sslmode=...` | PostgreSQL | Connection URL. `postgresql://` works as well. |
| `host=... dbname=... user=... password=...` | PostgreSQL | libpq keyword form |
| anything else | none | The server exits with an error. |

The server creates a missing SQLite file and its parent directory. At startup it logs the backend, without the password:

```
Database: sqlite /var/lib/matinee/matinee.db
Database: postgres postgres://matinee@localhost:5432/matinee?sslmode=disable
```

`GET /api/health` returns `503` when the database does not answer within 2 seconds.

### SQLite

- The database runs in WAL mode. The files `matinee.db-wal` and `matinee.db-shm` beside `matinee.db` belong to it. They can be missing after a clean shutdown.
- The server writes [automatic copies](DEPLOYMENT.md#automatic-database-backups) while it runs. To copy the files yourself, stop the server and copy `matinee.db` together with both files if they exist. Do not copy the files of a running server. The container commands are under [Backup and restore](DEPLOYMENT.md#backup-and-restore).
- The server maps up to 2 GiB of the file into memory, except on Windows and on 32-bit systems.

### PostgreSQL

- The server opens at most 25 connections and keeps up to 5 of them idle.
- It exits when it cannot connect within 10 seconds at startup.
- Use `sslmode=require` for a server on another host.
- `DATABASE_URL` contains the password in plain text. Restrict the file that holds it to the service user.

## Schema versions

The table `schema_version` records the schema version of a database. The server compares it with its own version at every start.

| Database | What the server does |
|---|---|
| Empty | Creates the current schema. |
| Older version | Writes a copy of a SQLite database to `backups/`, then upgrades it step by step. The start stops when the copy fails. A failed step is rolled back and stops the start. Completed steps stay. |
| Current version | Changes nothing. |
| Newer version | Refuses to start with "the database is at schema version N, newer than this server supports (M)". |
| Tables but no version | Refuses to start with "the database holds tables but records no schema version". No Matinee release creates such a database. |

A downgrade is not supported. Take a backup before you upgrade Matinee. It is the only way back to an older release.

### Changing the schema

1. Edit the table definition in `matinee-server/internal/database/migrations.go`. A fresh database gets this shape.
2. Append a step to `schemaSteps` in the same file, numbered one above the previous step. It applies the same change to an existing database inside the transaction it receives. Pass its statements through `schemaDDL`, so they work on both backends.
3. Add a new table to `migratedTables` in `migratedb.go`, so `migrate-db` copies it.
4. Run `go test ./internal/database`. `TestSchemaStepsReproduceTheBaseSchema` fails when an upgraded database differs from a fresh one.

Never edit `schema_released_test.go`. It holds the schema of the first public release, version 1.

## High availability with PostgreSQL

Matinee supports an active/passive setup on two hosts. You run the database cluster yourself, with streaming replication, Patroni, repmgr or a managed service. Matinee connects to the one endpoint in `DATABASE_URL`, so that endpoint must always lead to the current primary. A virtual IP, a DNS name your failover tool updates, or a proxy such as HAProxy or PgBouncer all work.

Keep the second Matinee server stopped until failover. Matinee does not coordinate instances. Two active servers run every scheduled job twice and do not see each other's changes.

The standby needs:

- The same `JWT_SECRET`. With another value, session tokens are invalid and the stored SMTP password, TOTP secrets and provider API keys cannot be read.
- The media files at the same path, for example on shared storage.
- A copy of the branding and the installed plugins from the data directory, which is `/var/lib/matinee` on package installs and the `/data` volume on containers. The metadata and artwork cache can be copied too, otherwise the standby rebuilds it.

Failover:

1. Promote a replica or move the virtual IP, so the standby's `DATABASE_URL` reaches the new primary.
2. Start the Matinee server on the standby host.
3. Point the clients at the standby, through DNS or your load balancer.
4. Keep the former server stopped until it is rebuilt as the new standby.

To verify, look for `Database: postgres ...` in the startup log and sign in with an existing account.

SQLite has no replication.

## migrate-db: moving between the backends

The server binary copies a whole database from one backend to the other, in either direction:

```
matinee-server migrate-db --from <source DATABASE_URL> --to <target DATABASE_URL>
```

| Flag | Default |
|------|---------|
| `--from` | the `DATABASE_URL` environment variable |
| `--to` | `sqlite:///var/lib/matinee/matinee.db` |

A one-off container and a `sudo -u` call start without the server's environment, so pass both flags there. The command needs no `JWT_SECRET` and no configuration file.

The command:

1. Refuses two URLs of the same backend, a SQLite target file that exists, and a PostgreSQL target that contains rows.
2. Upgrades the source to the current [schema version](#schema-versions). The source account therefore needs write access.
3. Creates the schema on the target and copies every table from one snapshot.
4. Compares the row counts, and checks the foreign keys of a SQLite target.

It prints one line per table and ends with the URL to configure:

```
2026/09/30 10:15:02 Copied users (4 rows)
2026/09/30 10:15:02 Copied libraries (6 rows)
...
2026/09/30 10:15:09 Migration complete. Set DATABASE_URL on the server to the --to value, sqlite:///var/lib/matinee/matinee.db
```

The password is missing from a PostgreSQL URL in this line. Put it back when you configure the server.

### Rules for a safe cut-over

- Stop the Matinee server before the copy. Anything written after the copy starts stays behind on the source.
- Keep the same `JWT_SECRET` on the server. The SMTP password, TOTP secrets and provider API keys are encrypted with a key derived from it.
- Keep the source until you have verified the target. `migrate-db` changes nothing on it except the schema upgrade.
- After a failed run, delete the partial SQLite file, or drop and recreate the PostgreSQL database. Then run the command again.
- Leave the data directory in place. Artwork, metadata cache, branding and plugins are needed on either backend.

### Moving SQLite data to PostgreSQL

You need an empty `matinee` database on PostgreSQL 15 or newer, reachable from where `migrate-db` runs. The commands for your installation are under [Per-deployment values](#per-deployment-values).

1. Stop the Matinee server.
2. Start PostgreSQL if your deployment runs it beside Matinee.
3. Run `migrate-db` with the SQLite URL as `--from` and the PostgreSQL URL as `--to`.
4. Set `DATABASE_URL` on the server to the PostgreSQL URL.
5. Start the Matinee server.

To verify, check that the newest startup log line reads `Database: postgres ...`, then sign in and look for your libraries, users and watch state.

To roll back, stop the server, set `DATABASE_URL` back to the SQLite URL and start the server. Changes made on PostgreSQL in the meantime are not carried back.

### Moving PostgreSQL data back to SQLite

1. Stop the Matinee server. PostgreSQL keeps running.
2. Move an existing SQLite file at the target path away, together with its `-wal` and `-shm` files.
3. Run `migrate-db` with the PostgreSQL URL as `--from` and the SQLite URL as `--to`. Run it as the user the server runs as, or the server cannot write the new file.
4. Set `DATABASE_URL` to the SQLite URL, or remove it where the SQLite default applies.
5. Start the Matinee server.

To verify, check that the newest startup log line reads `Database: sqlite <path>`.

### Per-deployment values

The `migrate-db` commands below copy from SQLite to PostgreSQL. Swap the two URLs for the other direction, and replace `PASSWORD` with your PostgreSQL password.

#### Compose

| Step | Command |
|---|---|
| Stop the server | `podman compose -f docker-compose.prod.yml stop backend` |
| Start PostgreSQL alone | `podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml up -d postgres` |
| Start on PostgreSQL | `podman compose -f docker-compose.prod.yml -f docker-compose.postgres.yml up -d` |
| Start on SQLite | `podman compose -f docker-compose.prod.yml up -d --force-recreate` |
| Read the startup log | `podman logs matinee_backend \| grep 'Database:'` |

```bash
podman run --rm --network matinee_default -v matinee_backend_data:/data docker.io/getmatinee/matinee-server:2.3.0 ./main migrate-db --from sqlite:///data/matinee.db --to "postgres://matinee:PASSWORD@postgres:5432/matinee?sslmode=disable"
```

The compose files set `DATABASE_URL` themselves, so the start command alone switches the backend.

Before you move back to SQLite, delete the old SQLite file on the volume:

```bash
podman run --rm -v matinee_backend_data:/data docker.io/getmatinee/matinee-server:2.3.0 sh -c 'rm -f /data/matinee.db /data/matinee.db-wal /data/matinee.db-shm'
```

After the move back, the `matinee_postgres` container keeps running. Once you no longer need its data, remove it with `podman stop matinee_postgres`, `podman rm matinee_postgres` and `podman volume rm matinee_postgres_data`.

#### Quadlet

| Step | Command |
|---|---|
| Stop the server | `systemctl --user stop matinee-backend.service` |
| Start PostgreSQL alone | `systemctl --user start matinee-db.service` |
| Start the server | `systemctl --user start matinee-frontend.service`, which also starts the backend |
| Read the startup log | `podman logs matinee-backend \| grep 'Database:'` |

```bash
podman run --rm --network matinee -v matinee-data:/data docker.io/getmatinee/matinee-server:2.3.0 ./main migrate-db --from sqlite:///data/matinee.db --to "postgres://matinee:PASSWORD@matinee-db:5432/matinee?sslmode=disable"
```

To switch the backend, set `Environment=DATABASE_URL=` under `[Container]` in `matinee-backend.container.d/local.conf`. PostgreSQL also needs `Requires=matinee-db.service` and `After=matinee-db.service` under `[Unit]`. To return to SQLite, remove the three lines. Run `systemctl --user daemon-reload` after every edit. If your drop-in names another volume than `matinee-data`, use that name in the commands.

To delete the old SQLite file, use the Compose command above with the volume `matinee-data`.

#### RPM and DEB packages

Run these commands as root.

| Step | Command |
|---|---|
| Stop the server | `systemctl stop matinee-server` |
| Start the server | `systemctl start matinee-server` |
| Read the startup log | `journalctl -u matinee-server \| grep 'Database:'` |

```bash
sudo -u matinee /usr/libexec/matinee/matinee-server migrate-db --from sqlite:///var/lib/matinee/matinee.db --to "$(grep '^DATABASE_URL=' /etc/matinee/matinee.conf | cut -d= -f2-)"
```

Keep the `sudo -u matinee`. As root, the command creates files under `/var/lib/matinee` that the service cannot write.

`DATABASE_URL` is in `/etc/matinee/matinee.conf`. `matinee-db-setup` writes it when it creates the empty database. Comment the line out to return to SQLite.

#### Source, host process

Stop and restart `make dev-server` or `go run cmd/server/main.go`. The startup log is its terminal output. Start the PostgreSQL service of the dev stack first, then run in `matinee-server/`:

```bash
go run ./cmd/server migrate-db --from "sqlite://$PWD/matinee-dev.db" --to "postgres://matinee:matinee@localhost:5432/matinee?sslmode=disable"
```

To switch the backend, export `DATABASE_URL` in the shell that starts the server. Without it, `make dev-server` uses `matinee-dev.db`.

#### Source, dev stack

| Step | Command |
|---|---|
| Stop the server | `podman compose -f docker-compose.dev.yml stop backend` |
| Start PostgreSQL alone | `podman compose -f docker-compose.dev.yml --profile postgres up -d postgres` |
| Start on PostgreSQL | `make dev-up-postgres` |
| Start on SQLite | `make dev-up` |
| Read the startup log | `podman logs matinee_dev_backend \| grep 'Database:'` |

```bash
podman compose -f docker-compose.dev.yml --profile postgres run --rm --no-deps backend ./main migrate-db --from sqlite:///data/db/matinee.db --to "postgres://matinee:matinee@postgres:5432/matinee?sslmode=disable"
```

To switch the backend, swap the active `DATABASE_URL` line of the backend service in `docker-compose.dev.yml` for the commented one and toggle the commented `depends_on` block. The SQLite file is `/opt/matinee-data/db/matinee.db` on the host.

## Test databases

`go test ./...` uses temporary SQLite files and needs no service. To run the same tests on PostgreSQL, use a scratch container:

```
podman run -d --name matinee-test-pg -e POSTGRES_PASSWORD=test -p 55432:5432 docker.io/library/postgres:18-alpine
MATINEE_TEST_DATABASE_URL="postgres://postgres:test@127.0.0.1:55432/postgres?sslmode=disable" go test ./...
podman rm -f matinee-test-pg
```

Each test creates and drops its own schema, so the account needs permission to create schemas. Never point the tests at a database you care about.

## Catalog scale verification

`TestCatalogAtReleaseScale` fills a private database with 10000 or 100000 movies and prints the request times of the listing and search routes and the query plans of the listing. It is skipped unless `MATINEE_TEST_CATALOG_SIZE` is set. Run it in `matinee-server/`:

```sh
MATINEE_TEST_DATABASE_URL= MATINEE_TEST_CATALOG_SIZE=100000 \
  go test ./internal/api -run TestCatalogAtReleaseScale -count=1 -v -timeout=3m
```

For PostgreSQL, set `MATINEE_TEST_DATABASE_URL` to the scratch container. The test does not cover scans, history, music search, many libraries or network storage.

## Recovery verification

| Test | Checks |
|---|---|
| `TestSQLiteRecoversCommittedDataAfterProcessKill` | Committed data survives a killed process. |
| `TestSQLiteStoppedBackupRestoresCatalog` | A copy of a stopped database opens with the same data. It does not cover another machine or a power loss. |
| `TestSQLiteFullVolumeRollbackAndRecovery` | A full disk rolls back, and writes work again once space is free. |

The first two run with `go test ./...`. The third is skipped unless `MATINEE_TEST_FULL_VOLUME` names a directory on a disposable volume smaller than 64 MiB. Run it in `matinee-server/`, with Go and Podman installed:

```sh
CGO_ENABLED=0 go test -c -o /tmp/matinee-database.test ./internal/database
podman run --rm --network none --security-opt label=disable \
  --tmpfs /fault-disk:rw,size=16m \
  -v /tmp/matinee-database.test:/tests/database.test:ro \
  -e MATINEE_TEST_FULL_VOLUME=/fault-disk \
  docker.io/library/debian:bookworm \
  /tests/database.test -test.run=TestSQLiteFullVolumeRollbackAndRecovery -test.v -test.timeout=45s
```

Never run a recovery test against the database of a deployment.
