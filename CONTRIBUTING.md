# Contributing to Matinee

Patches are welcome, from a typo in a translation to a new metadata provider. Matinee is maintained by a small team, so the fastest way to get something merged is to keep it focused and to talk to us before you build anything large. Open an issue first for a feature or a refactoring. For a bug fix, the pull request is enough.

## Setup

[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) gets you from a clone to a running server and web app. You need Go 1.27.1 or newer and Node 24. The default database is an embedded SQLite file, so nothing else has to run. PostgreSQL only matters when you touch the PostgreSQL dialect, and the dev compose stack carries one behind a profile for that.

The project is split into component repositories: `matinee-server` (Go backend), `matinee-web` (Next.js), `matinee-ffmpeg`, `matinee-container`, the apps, the plugins and the packaging repos. This repository ties them together and holds the product documentation. `scripts/dev-setup.sh` clones the components into their workspace paths. Open a pull request against the `dev` branch of the repository that owns the code you change. `main` only receives merges from `dev`, and releases are tagged there. A release tags `matinee-server` and `matinee-web` with the same `vX.Y.Z`.

## Before you open a pull request

Run both gates from the workspace root. They are the same checks every release has to pass.

```
make lint
make test
```

`make lint` builds and vets the backend, runs gofmt and golangci-lint, checks for unreachable Go code and unused exports of the web app and of the apps in `_dev/matinee-clients`, and runs our own checkers for source comments, translations and UI primitives. When one of those checkers complains, its message names the file, the line and the rule. `make test` runs the Go tests, the typechecks and test suites of the web app and of the apps in `_dev/matinee-clients`, the plugin tests and the packaging tests.

The Go tests use a temporary SQLite file and need no service. If your change contains SQL, also run them against PostgreSQL once by setting `MATINEE_TEST_DATABASE_URL` to a scratch server. [docs/DATABASE.md](docs/DATABASE.md#test-databases) has a throwaway container recipe for it. Never point the tests at a database you care about.

## What we look for in a change

- **It does one thing.** A bug fix and a rename are two pull requests. Small ones get reviewed quickly, large ones wait for a free evening.
- **It comes with a test** when it changes behavior somebody could break later without noticing: parsers, matching, SQL predicates, access rules. Write the test so it fails without your change. Wiring and markup do not need one.
- **It reads like the code around it.** Same naming, same idioms, same error handling. We comment sparingly: a comment explains why something is the way it is, never what the next line does. New source files start with the copyright header you see in every other file.
- **It leaves nothing behind.** Internal functions carry no compatibility promise, so change the callers instead of adding a wrapper, and delete what your change makes unused.
- **Database code checks its errors.** Every `rows.Next()` loop ends with a `rows.Err()` check, and the error of a `Query` call is never discarded. A schema change edits `baseSchema` in `internal/database/migrations.go` in `matinee-server`, appends the matching step to `schemaSteps`, and has to work on both backends. [docs/DATABASE.md](docs/DATABASE.md#changing-the-schema) describes the steps.

## Text and translations

Every user-facing string lives in `locales/` of the [matinee-translations](https://github.com/getmatinee/matinee-translations) repository and exists in every catalog: English, German, Bernese German, Italian, Spanish and French. Each catalog is a full file named by language and region, such as `de_DE.json`. The web app and the phone and TV apps keep generated copies, so after you change a string run `npm run sync-locales` in the workspace's `matinee-web` checkout and `npm run sync-i18n` in its `_dev/matinee-clients` checkout, and commit the results in those repositories. The README of matinee-translations describes how to add a language. If you do not speak one of the languages, say so in the pull request and we will help with it.

Keep the wording short and plain. Labels and buttons use sentence case, and an error says what could not be done ("Could not start playback") without apologizing for it.

Update the affected documentation in the same pull request. For a user-visible change, add one short entry under **Unreleased** in [CHANGELOG.md](CHANGELOG.md). Describe the effect on users and any action needed on upgrade. Group related fixes together. At release time, move those entries under the actual version and date and leave a fresh Unreleased section.

## Pull requests

Describe what changed and why, and link the issue if there is one. Screenshots help for anything visible. Mention what you tested and on what, in particular for playback changes, where the browser, the device and the media file all matter. Expect review comments, we read everything, and do not take them personally.

## License

Matinee is licensed under AGPL-3.0-or-later. You keep the copyright on your contribution. By opening a pull request you agree to the following:

- Your contribution is licensed under AGPL-3.0-or-later, like the rest of the project.
- You grant Swissmakers GmbH a non-exclusive, worldwide, royalty-free and irrevocable license to distribute your contribution as part of the official Matinee apps through app stores such as the Apple App Store and Google Play, under the terms those stores require.
- You wrote the contribution yourself, or you have the right to submit it under these terms.

The second point is needed because the terms of the Apple App Store are not compatible with the AGPL, so an app can only be published there with the permission of everyone who holds copyright in it. The source code of every store build stays public under the AGPL.

The name and the logo are not part of the license. [TRADEMARKS.md](TRADEMARKS.md) says how a fork may use them.

## Security

Do not report a vulnerability in a public issue. [SECURITY.md](SECURITY.md) says where to send it.
