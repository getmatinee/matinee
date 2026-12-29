# Running Matinee from source

For hacking on Matinee without containers. To run it without changing it, use the container path in [DOCKER.md](DOCKER.md). For hardware transcoding see [GPU.md](GPU.md).

## Get the source

The umbrella repository holds the documentation, the workspace `Makefile`, the dev compose file and `scripts/`. The components live in their own repositories, and `scripts/dev-setup.sh` clones each one into its workspace path. It skips a path that is already a clone.

```bash
git clone https://github.com/getmatinee/matinee.git
cd matinee
scripts/dev-setup.sh
```

The result is `matinee-server/`, `matinee-web/`, `matinee-ffmpeg/` and `matinee-container/` at the root, and the packaging, app and plugin repositories under `_dev/`. Set `MATINEE_GIT_BASE` to clone from another forge.

## Prerequisites

- Go 1.27.1 or newer. If your system Go package disables toolchain selection, run `go env -w GOTOOLCHAIN=auto` to allow the version in `go.mod`.
- Node.js 24.x and npm 11 or newer (the engines field pins `node >=24 <25` and `npm >=11`).
- Matinee's patched `ffmpeg` and `ffprobe` on `PATH`. `build-el.sh` and `build-debian.sh` in [matinee-ffmpeg](https://github.com/getmatinee/matinee-ffmpeg) build them for the prefix `/usr/lib/matinee/ffmpeg`, and the Matinee RPM and DEB packages install them in `/usr/lib/matinee/ffmpeg/bin`. The transcoder pauses and resumes ffmpeg over stdin, which a stock build does not support.

## Backend

```bash
cd matinee-server
go mod download
```

Set the environment and run. The database file and its schema are created at startup:

```bash
export DATABASE_URL="sqlite://$PWD/matinee-dev.db"
export JWT_SECRET="$(openssl rand -hex 32)"
export MEDIA_PATH="/path/to/your/media"
export PORT="8080"
go run cmd/server/main.go
```

`make dev-server` from the workspace root runs the same command and already defaults `DATABASE_URL` to `matinee-server/matinee-dev.db`. It reads `JWT_SECRET` and `MEDIA_PATH` from your shell, so export them first. The explicit `DATABASE_URL` matters when you run the server directly: with `DATABASE_URL` unset the backend uses `/var/lib/matinee/matinee.db`, which a development checkout usually cannot write.

`make dev-server` also points `BRANDING_PATH`, `PLUGINS_PATH` and `METADATA_CACHE_PATH` at `matinee-server/dev-data/`. The compiled defaults of the first two live under `/data`, which exists only inside the container image, and the metadata cache defaults to `/var/lib/matinee/metadata-cache`, so a server started without them writes branding, installed plugins and artwork to directories a development host has no reason to own. Set the same three variables when you run the binary directly.

### PostgreSQL backend (alternative)

Matinee defaults to embedded SQLite, so most development needs no database service. Develop against the PostgreSQL backend when your change touches SQL or the database layer. The dev stack ships a PostgreSQL service behind the `postgres` Compose profile: image `postgres:18-alpine`, container `matinee_dev_postgres`, port 5432 published on the host, user, password, and database all `matinee`, data under `/opt/matinee-data/postgres`.

Prerequisites:

- Podman or Docker with Compose.
- The `/opt/matinee-data` bind-mount directories. `make dev-data-dirs` creates them, including `/opt/matinee-data/postgres`.
- A `.env` beside `docker-compose.dev.yml` with `JWT_SECRET` set. Copy `.env.example` and fill it in. Compose reads the whole file, and the backend service refuses an empty `JWT_SECRET`.

Procedure:

1. Start the PostgreSQL service from the workspace root:

   ```bash
   podman compose -f docker-compose.dev.yml --profile postgres up -d postgres
   ```

   `make dev-up-postgres` starts the full dev stack including this service, and `make dev-down` stops it together with the rest.

2. Export the connection URL for a backend process running on the host:

   ```bash
   export DATABASE_URL="postgres://matinee:matinee@localhost:5432/matinee?sslmode=disable"
   ```

3. Run the backend with `make dev-server` or `go run cmd/server/main.go`. The exported `DATABASE_URL` overrides the SQLite default.

Verification: the startup log prints `Database: postgres <redacted url>`. A line reading `Database: sqlite <path>` means the export did not reach the server process.

To run the containerized dev backend against this service instead, edit the backend service in `docker-compose.dev.yml` before starting the stack:

1. In its `environment` block, comment out `DATABASE_URL: sqlite:///data/db/matinee.db`.
2. Uncomment the `DATABASE_URL: postgres://matinee:matinee@postgres:5432/matinee?sslmode=disable` line above it.
3. Uncomment the `depends_on` block at the end of the backend service.

Inside the Compose network the database host is `postgres:5432`, not `localhost`.

To run the test suite against PostgreSQL without the dev stack, use the throwaway container recipe in [DATABASE.md](DATABASE.md#test-databases).

### Moving the dev database between backends

The procedure is [migrate-db: moving between the backends](DATABASE.md#migrate-db-moving-between-the-backends), and its per-deployment table lists the stop, start and switch commands for the host process and the dev stack. Both commands below assume the dev server or dev backend is stopped and the dev PostgreSQL service is running, and each prints one line per copied table.

For the host-process workflow, run from `matinee-server/` against the repo-local `matinee-dev.db`:

```bash
go run ./cmd/server migrate-db --from "sqlite://$PWD/matinee-dev.db" --to "postgres://matinee:matinee@localhost:5432/matinee?sslmode=disable"
```

For the containerized dev stack, run the copy as a one-off compose container, which joins the dev network with the `/opt/matinee-data` bind mounts:

```bash
podman compose -f docker-compose.dev.yml --profile postgres run --rm --no-deps backend ./main migrate-db --from sqlite:///data/db/matinee.db --to "postgres://matinee:matinee@postgres:5432/matinee?sslmode=disable"
```

To move back to SQLite, move the old SQLite file and its `-wal` and `-shm` files away, then swap the two URLs.

## Frontend

```bash
cd matinee-web
npm install
npm run dev
```

`make dev-web` from the workspace root is the same shortcut.

The web UI discovers the backend API automatically: on `:3000` in the browser (the dev default) it calls the API at `same-host:8080/api`, and behind a reverse proxy on one domain it uses same-origin `/api`.

Login and first-admin setup work without the public URLs under **Server settings -> General -> Public addresses**. They are for emails, shared links, registration links and the phone apps.

## Tests

`go test ./...` in `matinee-server/` runs every test against a temp-file SQLite database and needs no external service. Set `MATINEE_TEST_DATABASE_URL` to the URL of a scratch PostgreSQL server to run the database tests against PostgreSQL instead. [DATABASE.md](DATABASE.md#test-databases) has the throwaway container recipe. Never point it at a database you care about.

The tests that encode real video skip unless `MATINEE_TEST_FFMPEG` holds the path to an `ffmpeg` binary with `ffprobe` beside it. Set `MATINEE_TEST_GPU=1` as well to run the GPU fallback and subtitle tests on the NVIDIA GPU of the host.

`make test` from the workspace root runs the Go tests together with the typechecks and suites of the web app, of the phone and TV apps in `_dev/matinee-clients` and of the archived TV app in `_dev/matinee-tv`, the plugin manifest validation and plugin tests from `_dev/matinee-plugins`, and the packaging tests under `scripts/`. The app steps need the `_dev/matinee-clients` and `_dev/matinee-tv` checkouts and the plugin steps need `python3` and the `_dev/matinee-plugins` checkout, and each is skipped when its directory is absent.

### Browser tooling

The browser scripts use Playwright. Install their pinned dependencies and the selected engines once, from the workspace root:

```bash
(cd scripts && npm ci && npx playwright install chromium firefox webkit)
```

The result is `scripts/node_modules` with Playwright and `sharp`, and browser builds in the Playwright cache under your home directory. The screenshot script uses Chromium. Session, web-flow and player checks accept `MATINEE_TEST_BROWSER=chromium`, `firefox` or `webkit`, defaulting to Chromium. Linux WebKit checks do not qualify Safari on Apple platforms.

### Browser session checks

The browser script signs in as an existing disposable administrator, creates a unique temporary account for the run and deletes it again at the end, also after a failure. Point it at a disposable API and web service only.

`browser-sessions.mjs` drives real browser tabs through token refresh, cross-tab logout and a temporary account API outage:

```bash
MATINEE_BROWSER_API_URL=http://127.0.0.1:8080/api MATINEE_BROWSER_WEB_URL=http://127.0.0.1:3000 \
MATINEE_BROWSER_USERNAME=disposable-admin MATINEE_BROWSER_PASSWORD=disposable-password \
node scripts/browser-sessions.mjs
```

`MATINEE_BROWSER_EXECUTABLE` points the run at a browser binary other than the one Playwright downloaded. Each check prints a `PASS` line, and a failed assertion sets a nonzero exit code.

For a disposable local certificate, `MATINEE_BROWSER_ALLOW_SELF_SIGNED=1` opts the Playwright contexts into accepting it. The session script also uses Node fetch; set `NODE_EXTRA_CA_CERTS=/absolute/path/to/test-ca.pem` to trust that certificate in Node. Keep these test options scoped to the command.

### Mobile layout checks

The safe-area fixture compiles the shipped stylesheet and reads the component classes. It checks toolbar spacing, dialogs, authentication forms and playback controls with simulated phone/tablet insets in every theme. From the workspace root, with the browser tooling installed:

```bash
MATINEE_TEST_PLAYWRIGHT="$PWD/scripts/node_modules/playwright/index.mjs" \
MATINEE_TEST_BROWSER=webkit node --test matinee-web/scripts/safe-area.test.mjs
```

Repeat with `chromium` and `firefox`. `matinee-web/scripts/cover-placeholder.test.mjs` runs the same way and checks the placeholder of a cover without a picture: the width of the mark, the label from 120 px of cover width and the tint in every theme. On Android the safe-area fixture zeroes the WebView insets and sets the reported values inline, as the Capacitor app in `_dev/matinee-mobile` does. The Android native inset tests of that app run with its APK builder's unit tests and cover legacy cutout fields, keyboard padding, the insets reported to the page, theme restoration and fullscreen. The phone app in `_dev/matinee-clients` renders its own interface without a WebView, so this fixture does not cover it. The browser fixture simulates safe areas, so qualify the final APK and iOS app on physical devices before a release.

### README screenshots

`scripts/screenshots.mjs` takes the four web pictures of the README, `home.jpg`, `film.jpg`, `series.jpg` and `music.jpg`, in the dark theme and writes them to `screenshots/`:

```bash
MATINEE_SCREENSHOT_WEB_URL=http://127.0.0.1:3000 MATINEE_SCREENSHOT_API_URL=http://127.0.0.1:8080/api \
MATINEE_SCREENSHOT_USER=admin MATINEE_SCREENSHOT_PASSWORD=secret \
node scripts/screenshots.mjs
```

| Variable | Description |
|---|---|
| `MATINEE_SCREENSHOT_FILM`, `MATINEE_SCREENSHOT_SERIES`, `MATINEE_SCREENSHOT_ALBUM` | Title to show. Without it, the first title with artwork and a description is used |
| `MATINEE_SCREENSHOT_ONLY` | Comma-separated picture names, for example `home,film` |
| `MATINEE_SCREENSHOT_OUT` | Output directory, `screenshots` by default |

Take `tv.jpg` and `phone.jpg` from the apps, for example with `adb exec-out screencap -p`. Use a server with freely licensed media and a demo account, because the pictures show titles, artwork and the account name. The script changes nothing on the server.

## Handy commands

Run these from the workspace root. `make help` lists every target.

In a complete workspace, `make check-local` compares server, web and package versions, checks the native app lockfile, compares the FFmpeg references in all three packaging scripts and validates translations, generated files and plugin manifests. It reads the working files and needs no Git metadata or network access.

Use `make check-release` when preparing a release. It also checks the workflow references against Git objects available locally. An unpublished translation change can pass the working-file check while differing from the revision selected by a release build. Neither command fetches or changes any repository.

```bash
make check-local
make lint
make test
(cd matinee-server && go build ./... && go vet ./... && gofmt -l internal/ cmd/)
(cd matinee-web && npm run lint && npm run typecheck && npm test && npm run build)
```

`make lint` runs the backend build, vet and gofmt checks plus golangci-lint, which enforces the database rules go vet cannot see, and the comment, locale and UI checkers over every component, and ESLint over the web app. It then looks for dead code, with `deadcode` for the backend and `knip` for the web app and the apps in `_dev/matinee-tv` and `_dev/matinee-clients`. golangci-lint, deadcode and knip are each skipped with an install hint when they are missing, so a fresh checkout still lints. The web `npm run lint` runs the comment, locale and UI checkers over the web tree before ESLint. `make test` runs the typechecks of the web app and of the apps in `_dev/matinee-tv` and `_dev/matinee-clients` with the backend, web, app, plugin and packaging test suites in one command.

For adding media, branding, and the reverse-proxy layout, see [DOCKER.md](DOCKER.md); it is the same regardless of how you run it.
