<div align="center">

# Matinee Media Server

Matinee is a self-hosted media server for movies, series, documentaries, music, and audiobooks, with a Go backend, a Next.js web interface, native phone and TV apps, and an embedded database.

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](LICENSE) [![Version: 2.3.0](https://img.shields.io/badge/Version-2.3.0-orange.svg)](CHANGELOG.md) [![Backend: Go](https://img.shields.io/badge/Backend-Go-00ADD8.svg)](https://go.dev) [![Frontend: Next.js](https://img.shields.io/badge/Frontend-Next.js-000000.svg)](https://nextjs.org) [![Database: SQLite or PostgreSQL](https://img.shields.io/badge/Database-SQLite_%7C_PostgreSQL-336791.svg)](https://www.sqlite.org)

[Website](https://get-matinee.com) | [Documentation](#documentation) | [Features](#features) | [Project history](#project-history) | [Sponsor](#support-the-project) | [Contributing](#contributing)

</div>

---

## Overview

Matinee streams your films, series, music and audiobooks to the browser, phone and TV. It runs on your own hardware, without a central account and without telemetry. The server is a single Go binary with a built-in SQLite database. PostgreSQL 15 or newer works as well.

When a device cannot play a file, the server converts it with its own FFmpeg build, on the graphics card where possible.

We started Matinee in March 2024 for our own servers, and 2.3.0 is the first public release. If you run into a problem, please [open an issue](https://github.com/getmatinee/matinee/issues).


## Screenshots

| Home | Film |
|---|---|
| ![Home](screenshots/home.jpg) | ![Film](screenshots/film.jpg) |

| Series | Music |
|---|---|
| ![Series](screenshots/series.jpg) | ![Music](screenshots/music.jpg) |

| Android TV | Phone |
|---|---|
| ![TV](screenshots/tv.jpg) | ![Phone](screenshots/phone.jpg) |

The screenshots show works by Blender Foundation and Blender Studio (CC BY), Morevna Project and David Revoy (CC BY-SA 3.0), ESA/Hubble and ESO (CC BY 4.0), Broke For Free (CC BY 3.0), Nina Paley (CC0) and LibriVox.

## Features

### Media

- Films, series, documentaries, music and audiobooks, each in their own kind of library
- Pages for actors, artists, genres and book series
- New files are found on their own, on local disks and on network shares
- Metadata from TMDB, TVDB, OMDb, MusicBrainz, Discogs, TheAudioDB, Audible and Storytel, with a review list for uncertain matches
- NFO files and local artwork are read, and written only if you turn it on

### Playback

- Direct play, remux or transcoding, depending on the device
- Hardware transcoding with NVIDIA NVENC, Intel Quick Sync and VAAPI, including HDR to SDR
- Seek previews, and skipping of intros, recaps and credits
- Subtitles from the file or beside it, including image subtitles
- Lyrics, shuffle, repeat, ReplayGain, playback speed and sleep timer
- Continue on another device where you stopped

### Apps

| App | Requirement | Price |
|---|---|---|
| Web | Any modern browser | Free |
| Phone and tablet | Android 7.0, iOS or iPadOS 16.4, or newer | CHF 3 once |
| TV | Android TV, Google TV, Apple TV | Free |

The phone app downloads media for offline use and plays music and audiobooks in Android Auto. CarPlay is not available yet. You can build every app from source for free.

The apps are not in the stores yet. We will add the links here as soon as they are.

### Accounts and administration

- Library access, watch state, lists and language per account
- Kids mode with an age limit and a PIN
- Two-factor sign-in, password reset by email, and a list of signed-in devices
- LDAP and OpenID Connect sign-in, Spotify playlists, TubeArchivist, and migration from Plex, Jellyfin and Emby through [plugins](https://github.com/getmatinee/matinee-plugins)
- Activity, statistics, scheduled jobs and server log in the web app
- English, German, Bernese German, French, Italian and Spanish


## Installation

Matinee ships as OCI container images and as native packages. Podman and Docker run the same images and Compose files. The guides use Podman, which is daemonless, rootless by default and the native engine on the RHEL family. The Docker instructions work identically.

The deployment guides:

- [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) covers production on Rocky Linux 10 with a dedicated rootless user, storage and permissions, firewall, and Quadlet autostart. Start here for an internet-facing server.
- [docs/DOCKER.md](docs/DOCKER.md) covers everyday Podman/Docker use, from quick start and adding media to env vars and the reverse proxy.
- [docs/GPU.md](docs/GPU.md) covers NVIDIA, Intel Quick Sync and VAAPI hardware transcoding, with driver, Container Toolkit, CDI and render-node setup.
- Enterprise Linux, Debian and Ubuntu get Matinee from the package repository <https://repo.swissmakers.ch/matinee/>, with updates through `dnf` and `apt`.
- The native packages and the Windows installer are built from [matinee-rpm](https://github.com/getmatinee/matinee-rpm), [matinee-deb](https://github.com/getmatinee/matinee-deb), and [matinee-win](https://github.com/getmatinee/matinee-win) and attached to their releases.
- [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) covers running from source.

Quick start on any host with git and either Podman with `podman-compose` or Docker with Compose. On Enterprise Linux, `podman-compose` comes from EPEL. The Compose files pull the published server and web images:

```bash
git clone https://github.com/getmatinee/matinee-container.git
cd matinee-container
cp .env.example .env      # then edit: set JWT_SECRET (openssl rand -hex 32) and MEDIA_HOST_PATH
podman compose -f docker-compose.prod.yml up -d
```

Open `http://<host>:3000` and create the first admin account. To build the images from source instead, see [matinee-container](https://github.com/getmatinee/matinee-container#images).

## Architecture

| Layer | Technology |
|-------|------------|
| Backend | Go (Gin) |
| Database | SQLite (embedded, default) or PostgreSQL 15+ |
| Frontend | Next.js (React) |
| Transcoding | Matinee's own FFmpeg build (HLS output, NVENC, Intel Quick Sync through oneVPL, VAAPI, CUDA HDR tonemapping) |
| Phone apps | Native apps for Android and iOS with background downloads and native media playback |
| TV app | Expo on react-native-tvos for Android TV, Google TV and Apple TV |
| Deployment | OCI containers (rootless Podman or Docker), RPM, DEB, Windows installer |


## Project history

We started **goFlix** in March 2024 with a small Go server. We added a web player in May. By September, goFlix could scan film and TV libraries, fetch artwork and resume playback.

Development paused for a time and later continued privately. In June 2026 we renamed the project **Matinee**. In August we split the server, web app and deployment tools into separate repositories.

## Repositories

This repository holds the documentation in `docs/` and the development setup. Each component has its own repository and README.

| Repository | Contents | Consumed by |
|------------|----------|-------------|
| [matinee](https://github.com/getmatinee/matinee) | Product documentation and development setup | developers |
| [matinee-server](https://github.com/getmatinee/matinee-server) | Go backend (module `github.com/getmatinee/matinee-server`) | container image, rpm/deb/win |
| [matinee-web](https://github.com/getmatinee/matinee-web) | Next.js web interface | container image, rpm/deb/win, matinee-clients (shared helpers) |
| [matinee-translations](https://github.com/getmatinee/matinee-translations) | Interface texts in every language, one catalog per language and region, with their checks | matinee-web, matinee-clients, matinee-server (tests) |
| [matinee-ffmpeg](https://github.com/getmatinee/matinee-ffmpeg) | FFmpeg patches and three build scripts (Debian, Enterprise Linux, Windows) | backend image (`FROM`), rpm/deb/win |
| [matinee-container](https://github.com/getmatinee/matinee-container) | Compose quickstart and production files, Quadlet units | users deploying with containers |
| [matinee-rpm](https://github.com/getmatinee/matinee-rpm) | RPM packaging (EL9/EL10) | releases |
| [matinee-deb](https://github.com/getmatinee/matinee-deb) | DEB packaging (Debian/Ubuntu) | releases |
| [matinee-win](https://github.com/getmatinee/matinee-win) | Windows installer | releases |
| [matinee-clients](https://github.com/getmatinee/matinee-clients) | Phone and tablet apps for Android and iOS and TV apps for Android TV, Google TV and Apple TV, built from one React Native project (Expo on react-native-tvos) | releases (stores) |
| [matinee-mobile](https://github.com/getmatinee/matinee-mobile) | Legacy Capacitor phone apps for Android and iOS, replaced by matinee-clients | none |
| [matinee-tv](https://github.com/getmatinee/matinee-tv) | Legacy Android TV / Google TV app, replaced by matinee-clients | none |
| [matinee-plugins](https://github.com/getmatinee/matinee-plugins) | Official plugin registry, built into every server as the default and fetched on demand | Matinee servers |


## Configuration

The essential `.env` values are `JWT_SECRET` (required for every startup, with at least 32 bytes and no placeholder value), `MEDIA_HOST_PATH` (host path to your media, mounted read-only, which is all the default metadata settings need), and `CORS_ORIGIN` (allowed browser origin). `DATABASE_URL` is optional. Left unset, the backend uses its embedded SQLite database, and a `postgres://` URL selects [PostgreSQL](docs/DATABASE.md) instead. The full env-var reference, instance branding, and the reverse-proxy layout are documented in [docs/DOCKER.md](docs/DOCKER.md#configuration). Runtime behavior such as debug logging, time zone, and NFO writing is configured in Server settings in the UI.


## Security model

Sessions use signed, expiring tokens in the browser and revocable per-device tokens on phones and TVs, so a lost device can be cut off with one click. Accounts support TOTP two-factor authentication, enforced on every login including the apps. Per-library access control applies to every catalog and streaming request, and stream tokens are re-validated during playback. Login attempts are rate limited, and registration can require an invite code, a PIN and email verification. Plugins run in a sandboxed runtime with scoped host permissions.

The server does not start with a weak or default secret. The embedded database is a local file. On PostgreSQL deployments the database credentials sit in your `.env` or unit files, so restrict access to those files and use `sslmode=require` when the database server is remote. Matinee requires no central account and emits no telemetry.

Report vulnerabilities privately as described in [SECURITY.md](SECURITY.md) before public disclosure.


## Documentation

- [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md), [docs/DOCKER.md](docs/DOCKER.md), [docs/GPU.md](docs/GPU.md) for deploying and operating with containers.
- [docs/DATABASE.md](docs/DATABASE.md) for the SQLite and PostgreSQL backends, the `DATABASE_URL` contract, and migrating between them.
- [docs/API.md](docs/API.md) for the REST API.
- [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) for running from source.
- [docs/TRANSCODING.md](docs/TRANSCODING.md) and [docs/METADATA.md](docs/METADATA.md) for the pipeline internals, aimed at contributors.
- [Plugin development](https://github.com/getmatinee/matinee-plugins/blob/main/docs/plugin-api.md) for the manifest, host API, extension points, and publishing.
- [App privacy policy](docs/PRIVACY_POLICY.md) for phones, tablets and TVs.
- [CHANGELOG.md](CHANGELOG.md), [CONTRIBUTING.md](CONTRIBUTING.md), and [SECURITY.md](SECURITY.md).
- The database schema lives in [migrations.go](https://github.com/getmatinee/matinee-server/blob/main/internal/database/migrations.go) in matinee-server.

## Support the project

Matinee is free software with no premium tier and no locked feature. The phone and tablet apps cost CHF 3 once in the Apple App Store and on Google Play, which goes toward store fees, hosting, server rent and electricity. The TV app is free of charge, and so is building any of the apps from the sources on GitHub. You can also support the project through [GitHub Sponsors](https://github.com/sponsors/getmatinee) or [Ko-fi](https://ko-fi.com/matinee). Contributions cover build servers, test devices and app store costs. Both sponsor pages take monthly and one-time contributions, and sponsors on the larger tiers can opt in to a name listing in this README. Stars, bug reports, and recommendations help as well.


## AI assistance

Parts of Matinee were written with AI coding tools, in particular:

- Tests and the automated checks that guard correctness and performance.
- The FFmpeg command lines and the tuning of the transcoder.
- Regular expressions for file names and metadata matching.
- Hardening, for example trying different ways around the session and token checks.
- First drafts of the documentation and of the interface translations.

We reviewed every generated change, and we are responsible for all of it. If something looks wrong, open an issue.


## Contributing

Bug reports, feature requests, code, plugins, documentation, translations, and testing are all welcome. Build gates, code style, and PR expectations are in [CONTRIBUTING.md](CONTRIBUTING.md).


## License

Licensed under the [GNU Affero General Public License v3.0](LICENSE). The license covers the source code. The name and the logo are covered by [TRADEMARKS.md](TRADEMARKS.md).

Copyright (C) 2024-2026 Swissmakers GmbH.

If you run a modified version of Matinee as a network service, AGPL-3.0 requires you to make the corresponding source code available to the users who interact with it over the network.
