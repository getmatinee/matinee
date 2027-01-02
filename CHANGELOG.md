# Changelog

[Unreleased](#unreleased) | [2.3.0](#230---2026-12-29) | [Changes without a confirmed release](#changes-without-a-confirmed-release) | [Internal builds](#internal-builds) | [Early goFlix history](#early-goflix-history)

## [Unreleased]

- Fixed the missing fullscreen button of the web player on iPhones. The film opens in the iOS player, which also shows the selected subtitles.
- The Quadlet network `matinee` has the fixed subnet `10.89.100.0/24`. An existing network keeps its subnet until you recreate it.

### Backup

- SQLite servers back up the database every 24 hours and keep seven copies. "Scheduled jobs" has the settings.
- The server copies a SQLite database before it upgrades the schema. An upgrade without a copy does not start.

### Playback

- A damaged file plays up to the damage, and the player then names the time at which it ends.
- "Skip outro" goes to the end of the credits when a scene follows, instead of the end of the file.
- Full disks and storage that does not answer have their own messages in the player.
- Fixed playback that did not continue after a long pause.
- Fixed software conversions that hung forever and blocked a slot.
- Fixed files that stayed unavailable until the next scan after they came back.
- Fixed library scans that took conversion slots from viewers.
- Fixed progress that was lost in the browser while the server was unreachable.

### Library and metadata

- Files named `04 - Title.mkv`, `Episode 4.mkv` or `Folge 4.mkv` in a season folder and episodes with a date are recognized.
- Fixed titles that stayed in a library after their folder was removed. The next scan hides them, and another library takes them over with their history.
- Fixed a library without folders after the same folder was entered twice.
- Fixed names with accents from a Mac that did not match their metadata.
- Fixed subtitles of another film with a similar name.
- Fixed intro detection that stopped at one unreadable episode.
- Fixed actor and artist biographies that were replaced by nothing while the internet was down.
- Fixed umlauts from NFO files that name the wrong encoding.

### Accounts and administration

- Accounts without admin rights no longer receive server paths or library settings.
- A correct sign-in ends the count of wrong passwords. Each mailed registration code allows five attempts.
- The file browser refuses to delete the folder of a library.
- The server logs a warning for an environment variable it cannot read.
- `migrate-db` names the table and the row at which it stops.
- Fixed artwork that stayed away when the token in its address had expired.
- Fixed the disk warning that disappeared when the disk did not answer.

### Web and apps

- The browser tab shows the name of the open page.
- An expired confirmation or reset link shows the reason and offers a new one.
- The TV apps name their buttons for screen readers.
- The apps find a server typed without a port on port 8080 as well.
- Deleted playlists, artists and book series show a message instead of an empty page.
- Kids mode hides the two player switches that it does not allow.
- Fixed the normal sign-in that did not come back after an expired single sign-on.
- Fixed favorites of another account that stayed marked after switching.
- Fixed Ctrl+F in the web player, which opened fullscreen.
- Fixed a web app that stayed blank when the browser blocked its storage.
- Fixed the missing focus on TV after the PIN dialog and on series without a playable episode.
- Fixed progress on Apple TV that the system could delete before it was sent.
- Fixed phone layouts with cut-off badges, track titles and file names.


## [2.3.0] - 2026-12-29

Matinee 2.3.0 is the first public release. These notes cover the transition from private builds to the public version.

### Phones, tablets and TVs

- The new React Native apps share one project, `matinee-clients`, across phones, tablets and TVs. Upgrading from the Capacitor apps keeps sign-in, downloads and queued progress. Phones and tablets require Android 7.0 or iOS/iPadOS 16.4 or later.
- Several accounts can stay signed in on a device. Each account can set a four- to six-digit profile PIN. Kids mode applies to the active account.
- Apps discover local servers through `_matinee._tcp`. Administrators can change the advertised name or disable discovery.
- The new phone app can return from OpenID Connect sign-in in the browser. A signed-in phone can scan a TV code to authorize the selected account.
- You can upload a profile picture on the web or a phone. It appears in the account picker, the top bar and the administrator's user and activity lists.
- Phones and tablets support picture-in-picture, keep navigation history for each tab and store recent searches on the device.
- The [app privacy policy](docs/PRIVACY_POLICY.md) is available under "About the app" on phones and through a QR code under "TV app" on TVs.

### Downloads and playback

- Phones can download playlists and favorite tracks as a group. Android Auto can play saved music and audiobooks offline. Downloads follow replacement files and keep their saved positions.
- The new TV app shows shared lists and favorite tracks. It adds a configurable autoplay countdown, shuffle, repeat and a sleep timer.
- Saved playlists follow changes on the server. Playlist and watchlist pages stay available offline and show which items are on the device.
- The TV app adds Recently Played and an alphabetical artist index. A failed upload leaves playback progress in the queue.
- On Apple TV, fixed a crash when starting video or music playback and a bug that left library covers offscreen when opening a library while the home page was scrolling. Also fixed focus, Back navigation and sign-in persistence.

### App compatibility

- The shared apps use Expo SDK 58. The phone app requests camera access when scanning a TV code.
- QR sign-in replaces manual pairing codes, the web `/pair` page and `GET /api/me/device-pairing/:code`. Codes from `POST /api/auth/device/start` expire after two minutes.

### Repositories and distribution

- Translation sources moved to `matinee-translations`. The web and native apps carry generated copies of six regional catalogs.
- The development setup now clones `matinee-clients`. The former `matinee-mobile` and `matinee-tv` projects remain available as archived apps.

## Changes without a confirmed release

These changes appear in the project notes, but the notes do not establish which build first included them. Some may predate 2.2.1.

### Library and metadata

- Search now finds episodes by title and tolerates typos and abbreviations. Exact matches appear first. New titles can take up to a minute to appear in approximate matches.
- Added trailers and extras to film and series pages. TMDB trailers play on the web and phone, with a QR link on TV. Kids mode hides external trailer links. When online trailers are enabled again, the next people sync fills in missing trailers without changing locked metadata.
- The metadata review flags possible mismatches and previews search terms before re-identifying a title. A failed search leaves the current match intact.
- The file browser accepts pasted paths, filters and sorts entries, previews subtitle and lyrics files and can open a title from its file. Write mode supports renaming files and subfolders while preserving history and metadata.
- Library settings show the last scan and list unreadable, duplicate or unnumbered files. Users can cancel jobs that are still waiting to run.
- Scans skip unchanged series, seasons and extras. The people sync updates cast details in NFO files, and the certification sync writes the stored age rating.
- Multi-part episodes play in sequence. When several files represent the same episode, the newest takes precedence, with size breaking ties.
- Added artist portraits and `artist.nfo`, multi-episode NFO files, Kodi album artist credits, named seasons, trailers and ratings. Administrators can rewrite a library's NFO files from the catalog.
- Re-reading local metadata respects newer edits made in Matinee. Fixed lost NFO fields, overwritten episode entries and replacement files inheriting stale intro markers.
- File and folder names can specify a match with identifiers such as `[tmdbid-603]` or `{imdb-tt0133093}`. A difference of more than one year sends an uncertain title match to review.
- The metadata editor opens the selected file in the browser. Library roots cannot be renamed. Removing a field in the editor also clears its value in the NFO file.
- Provider jobs wait up to ten minutes when rate limited. Discogs searches require a token. The people sync continues past individual lookup failures.
- Fixed episode numbering after a rename, accidental imports of sample files and repeated scans of damaged files. Newly added episodes bring the series back to Recently Added.

### Playback and lists

- Recently Played includes albums played in the past 365 days. Clearing the watched mark on a title that was never started removes the empty history entry.
- The video player shows named chapters with previews and hides numbered chapters generated at fixed intervals.
- The web player can switch quality while keeping the position and selected tracks. Escape and Back close the settings before closing the player. Playback falls back to HLS if direct play fails.
- Compatible HLS sessions can pass through AC-3 and E-AC-3. Set `TRANSCODE_HLS_AUDIO_COPY=false` to disable this.
- Windows servers can use NVIDIA or Intel Quick Sync after an encoder check. These changes still need testing on Windows hardware. If hardware decoding fails, the CPU can decode while the GPU encodes.
- Viewers can remove items from Continue Watching and Continue Listening. A completed series returns to Continue Watching for 60 days when a new episode arrives.
- Manual ordering now extends to video lists and works across the web, phone and TV apps. Playlists managed by plugins follow the source order.
- Fixed incorrect dimensions for wide and portrait video, lost progress after a proxy interruption and queues that stopped on a missing track.
- Text subtitle size, color and background follow the account across devices. Timing offsets are saved separately for each account and file.
- Compatible devices can play AV1 and VP9 directly. Direct 4K playback requires hardware decoding. HDR playback requires an HDR display.
- When a source file changes, the next download uses a fresh render. Fixed lost cast and season details on download updates and startup failures for saved videos on iOS.
- Fixed unexpected playback after seeking in a paused multi-part film and incorrect progress when skipping from the credits to the next episode.

### Administration and integrations

- Insights reports available storage, failed scans and why each stream needs transcoding. Windows servers report CPU and memory use.
- Administrators can send password setup links when email delivery is configured. The library wizard checks that the folder exists.
- Plugins with the `libraries` scope can provide video libraries. TubeArchivist channels open newest first. Migration plugins can import Jellyfin progress and cancel running migrations.
- Fixed stalled migrations, syncs blocked by large Spotify playlists, conflicts between playlists with identical names and failures when plugins handle the same event concurrently.
- Updated FFmpeg to 9.0.3, which includes the subtitle fix that previously required a separate patch. Production Compose settings include optional Intel Quick Sync and AMD VAAPI support.
- The PostgreSQL Compose overlay and Quadlet unit require `POSTGRES_PASSWORD`. Existing volumes keep their database password.
- Plugin settings support list and select fields. Sign-in providers appear only after their required fields are configured.

### API changes

- `GET /api/version` reports `min_api_version`. Clients can check whether a newer server still supports their API level.
- `GET /api/search` returns `episodes`. `GET /api/libraries/:id/file-problems` lists scan issues. `POST /api/downloads/estimate` returns per-file sizes.
- `POST /api/stream/sessions` accepts `hls_audio_codecs` and `switches_audio`.
- `GET /api/libraries` includes `last_scan` for administrators. Media responses include `metadata_locked` and `tvdb_id`. The current stream description is available as `now_playing.stream`.
- `GET /api/admin/server/statistics` returns `media_counts`, episodes, files and `size_bytes` per library. Storage totals use `media_free_bytes` and `media_total_bytes`.
- Plugin libraries can set `newestFirst` in `matinee.libraries.open`. The corresponding response field is `newest_first`.

### Security

- Plugin passwords and stored plugin values are encrypted. Failed plugin requests no longer log keys embedded in URLs.
- Only administrators can see email addresses in shared lists. Cached artwork respects library permissions and age limits.
- Changing an email address requires a new PIN. Sign-in limits group IPv6 addresses by network.
- Fixed redirect sign-in completion, unintended changes to administrator privileges and directory account selection.

## Internal builds

Versions 0.2.4 through 2.2.1 were private builds. The dates below come from project notes and are approximate. Development paused for a time during this period. The public Git history skips these builds.

We renamed goFlix to Matinee in 2.0.0 on June 20, 2026 and split the project into separate repositories in 2.1.1 on August 2, 2026.

## [2.2.1] - 2026-11-09

- Added a shared, rate-limited TMDB key for installations without their own key and a way to link local accounts to directory providers.
- Added artist and album links in Android Auto, an Up Next queue in CarPlay and a privacy manifest for iOS.
- Server and web images now build for amd64 and arm64. Removing the Debian package with `apt purge` preserves data under `/var/lib/matinee`.
- Improved plugin sync progress, tablet rotation and TV connection handling. Fixed expired artwork links, iOS 15 downloads and feedback for failed two-factor sign-in.
- Deleting a library stops its scan. A failed background job no longer stops the server.
- The phone app retries after a network change. Car playlists are sorted alphabetically. Selecting Sync now during a Spotify sync adds newly selected playlists to the running job.
- Fixed missing episodes after file replacement, stalled direct and offline playback and failed web container health checks.
- Passwords over 72 bytes now produce a validation error. Updated dependencies across the web app, phone, TV and workspace builds.
- The library wizard rejects an empty folder list and shows the server's reason when a change fails.
- The Capacitor app hides browser-based sign-in providers because redirects cannot return to the app.

### Security

- Metadata provider API keys are stored encrypted under a key derived from `JWT_SECRET`.
- Request bodies are capped at 1 MiB, the logo upload at 5 MiB, and a request that takes longer than two minutes to arrive is dropped.
- Plugin ids must be lowercase names with hyphens, so an install cannot reach outside the plugin directory.
- An account takes at most 10 wrong passwords in 15 minutes, counted over every address.
- Directory sign-in no longer takes over a local account of the same username.
- Access to artwork in library folders requires the appropriate library grant, including the Kids mode grant on restricted devices.
- Asset tokens stop working with the session or device token they were issued under.
- Admin seek previews carry an asset token in their URLs instead of the session token.
- Artist lookups run only for artists in a library the caller can see, and never on a device in kids mode.

## [2.2.0] - 2026-10-17

- Added folder change detection per library using filesystem events on local disks and polling on network shares. Partial scans visit only changed folders.
- Automatic scans run every 24 hours by default. A second scan request waits for the running scan to finish.
- Scans fetch cast and age certifications when a title matches. Items matched through TVDB or OMDb can also use TMDB episode data.
- Added double-tap seeking on phones, repeating ten-second skips on TV and a player lock in Kids mode.
- Fixed incomplete copies of live SQLite databases and recovery of missing files when another folder stays offline.
- Seek previews prefetch adjacent images. TV playback resumes correctly after holding a seek button.
- Fixed SQLite opening the wrong database when the path contained a hash or question mark. Replaced episode files without history no longer inflate missing file counts.

### Removed

- The `start_time` of a stream session request, which the server never used.
- `POST /admin/cast/sync`, which duplicated the cast sync job's "Run now".

## [2.1.9] - 2026-10-11

- TV search results can play individual tracks. Plugins receive `media.added` events for series, albums and audiobooks.
- The server rejects existing databases without a recorded schema version. Partial settings updates leave omitted fields unchanged.
- Recap detection now requires an explicitly named chapter. Fixed playlist order for unmatched tracks and temporary TV login sessions.
- Fixed watch-state imports that left stale progress in the write cache and corrected the way Android handles the space behind system bars.

### Removed

- `GET /movies` and `GET /documentaries`, since `GET /media?type=` lists the same titles.

### Security

- Registry indexes, plugin sources and their redirects must use https.
- Admin job, plugin hook, admin socket and admin preview routes refuse a device in kids mode.
- Artwork accepts only asset tokens, so a session token kept by a signed-out browser no longer opens images.
- A stream token has to name a live session or device token.
- Plugin registry downloads go through the plugin network guard.
- A single sign-on ticket is redeemed exactly once, also when two requests arrive together.
- Detaching an account from its directory asks for the administrator's own password again.
- The TV signs in with an expiring approval code that a signed-in web page confirms over HTTPS, instead of a local HTTP form for the credentials.
- The build scripts check the WinSW and JDK downloads against SHA-256 sums.
- Access sessions and device tokens are bound to the installation that signed in, so a changed device header cannot leave kids mode.
- Changing or resetting a password also revokes the access sessions and device tokens of the account.
- Signing out revokes the access session as well as the refresh token.
- A password reset link is used up and the old credentials are revoked in one transaction.
- Initial setup and administrator changes run one at a time, and the last unlocked administrator stays unlocked.
- Usernames are unique regardless of case.

## [2.1.8] - 2026-10-03

- Added numbered database migrations. The server refuses to open a database with a newer schema.
- Plugin installations and updates require consent for new permissions. Added plugin-scoped cookies and the `matinee.crypto` API.
- Added local files to the artwork picker and warnings when a server requires a newer app. Moved client log submissions to `POST /api/client-logs`.
- Package builds pin the FFmpeg revision and publish checksums. Component READMEs cover local usage and the umbrella holds the shared guides.
- `GET /search` combines titles, artists, tracks and people, with prefix matches first. Android Auto also finds albums and audiobook chapters.
- `GET /playback/recent` applies library visibility settings. Transcoder capabilities moved to the admin-only `/api/settings/transcoding/capabilities` endpoint. Stream limit errors include `player.streamLimitReached`.
- Renamed `parent_mode_enabled` to `kids_profile_enabled` in the database and API. Maintenance clears signed-out device identities and those inactive for 180 days.
- User settings, library access and plugin preferences save automatically. The file browser reports unreadable folders with HTTP 403.
- Manual artwork choices take precedence over local and automatic matches. Fixed TVDB identifier storage and conflicting metadata updates during scans.

### Removed

- The metadata cache path setting, since cache-mode artwork always lives under `METADATA_CACHE_PATH`.
- The detail aliases `/movies/:id`, `/documentaries/:id`, `/music/:id` and `/audiobooks/:id`, since `GET /media/:id` serves them.
- `GET /search/music` and `GET /search/people`, since `GET /search` answers both.
- The `search`, `q` and `types` filters of `GET /media` and the `search` filter of `GET /audiobooks`, since search has its own endpoint.
- `DELETE /media/:id`, which no client called.
- `GET /libraries/browse`, since the library folder picker lists folders through `GET /admin/files?dirs=1`.
- The `server_name` and `capabilities` fields of `GET /version`.
- The `prefer_hw_accel` transcoding setting, since `hw_accel_override` alone picks the encoder.
- The web pages `/movies`, `/tv`, `/documentaries` and `/music/artists`, since the library pages list the same titles and artists.

### Security

- Startup refuses a missing, short, whitespace-padded or published placeholder JWT secret before it opens the database.
- The Compose files supply no public development JWT secret.
- The `oidc-sso` plugin 0.3.0 binds each sign-in state to the browser that started it.
- The `oidc-sso` plugin 0.3.0 uses PKCE with S256 and checks the nonce of the id token.
- The Emby and Plex migration plugins verify TLS certificates unless "Accept self-signed certificates" is on.
- The plugin catalog and plugin installs treat a plugin that asks for an unknown scope as incompatible.
- A plugin manifest may ask only for the scopes its registry entry lists.
- Plugin hook and callback redirects must be http, https or a relative path.
- Plugin hook and callback bodies carry `Content-Security-Policy: sandbox` and `X-Content-Type-Options: nosniff`.
- Plugin `Math.random` draws from the system random source.
- Forwarded host and protocol headers count only from proxies listed in `TRUSTED_PROXIES`.
- The admin sockets and admin preview access take only a session or device token, not the asset and stream tokens that travel in URLs.
- A locked admin account cannot open the admin sockets.
- `/api/assets` serves artwork only, so a media file cannot bypass library grants and kids mode through it.
- Revoking a device token ends the streams it already started within five minutes.
- `migrate-db` prints the target URL of its final line with the password removed.

## [2.1.7] - 2026-09-26

- New installations keep artwork and metadata in the managed cache by default. Existing installations keep their storage settings.
- Added device and app details to the activity view and a waiting screen while the server starts. An unavailable server no longer opens administrator setup.
- Updated native builds to FFmpeg 9.0.2. Container builds still default to the published 9.0.1 image.
- Fixed picture-in-picture subtitles and playback keys on TV remotes.
- Pinned Go 1.27.1 and Node 24.21.0 for builds. Added audiobook genre selection on TV and automatic home page updates.
- Fixed incorrect episode matches from unrelated NFO files and false setup prompts during a server restart.

## [2.1.6] - 2026-09-19

- Library settings show file counts, storage use, missing files and seek preview coverage. Missing titles are hidden while their history is retained for a configurable period, initially 30 days.
- Added image subtitle rendering for PGS, VobSub and DVB, with GPU acceleration where supported.
- Added links from genres to filtered libraries and improved album details. Fixed search focus on TV and fullscreen controls on iOS.
- An empty or unreachable library root leaves the catalog untouched. Files that return within the retention period regain their history and list entries. Partly available titles stay visible.
- Seek previews are on by default for video libraries. A failing hardware encoder can fall back to libx264. Fixed AVI playback and stale audio and subtitle selections.
- Added optional load tests covering simultaneous playback, scanning, downloads, intro analysis and administrative stops.
- Lists and playlists mark missing files as unavailable and leave them out of the playback queue.

### Removed

- The "Automatically remove missing files" switch. The retention period replaces it.

## [2.1.5] - 2026-09-06

- Added LDAP and OpenID Connect sign-in through plugins. Directory accounts are created on first sign-in and administrators can convert them back to local accounts.
- Self-registration and password reset are disabled while a sign-in provider is registered.
- Added genre editing and improved matching for numbered audiobooks. Scans preserve manually selected album covers and episode descriptions.
- Fixed stalled PostgreSQL cancellations and Windows service installation on paths with special characters.
- `POST /admin/users/:id/detach` sets a local password when an account leaves its directory. The login page lets users choose local or directory sign-in.
- The PostgreSQL driver changed from lib/pq to pgx. Scans now ignore macOS resource files whose names start with `._`.

## [2.1.4] - 2026-08-30

- Added genre filters in the web and TV apps and genre browsing in Android Auto and CarPlay.
- Plugins with the `watch-states` permission can transfer playback progress and watched marks from Plex and Emby.
- Replacing a file with another encode preserves playback progress, history, playlists, favorites, watchlists and locked metadata, even when the name changes. Offline progress is kept separately for each server and account.
- Songs restart from the beginning. Tracks at least 15 minutes long retain a resume point.
- A track enters Recently Played after 30 seconds. Albums appear in Continue Watching only when a long track is in progress.
- Search handles accents and umlauts. MusicBrainz takes priority for album matching. An explicit match clears the previous provider association.

### Removed

- The filesystem watcher prototype, since one inotify watch per folder did not scale and saw nothing on network shares.

## [2.1.3] - 2026-08-29

- New installations use SQLite at `/var/lib/matinee/matinee.db` by default. Set `DATABASE_URL` for PostgreSQL. Use `matinee-server migrate-db --from --to` to move data between them.
- Added SQLite full-text indexing, Intel Quick Sync detection, VAAPI drivers and consolidated transcoding settings.
- Moving or renaming a file within a library preserves its watch history and playlist entries. Renaming a series folder updates season and episode paths together. Ambiguous matches stay unchanged.
- Download requests for the same file share one render. A full queue returns `503` with `Retry-After`.
- Episode names in SxxEyy format accept up to four digits per number. The shorter NxM pattern stays limited to avoid matching years and video dimensions.
- Added TV navigation sounds, server recovery checks and concurrent FFmpeg playback tests. Fixed automatic playback of subsequent parts on TV.

### Removed

- `PUT /api/libraries/:id/paths`, since `PATCH /api/libraries/:id` replaces the paths and rescans.
- `GET /api/playback/summary` and `GET /api/playback/history`, which no client read.
- `GET /api/libraries/:id/jobs`, since `GET /api/jobs` lists every job.
- `GET` and `PUT /api/libraries/:id/permissions`, since the per-user grants write the same table.
- `POST /api/media` and `PUT /api/media/:id`, since the metadata editor is the write path that respects NFO files and locks.
- `provider_language` in the metadata settings, since the library language decides the provider language.

## [2.1.2] - 2026-08-22

- Added Audible and Storytel lookups, audiobook series editing and related titles for films and series.
- Multi-part films share one timeline and resume point. Continue Watching skips files that are missing from disk.
- Added Android Auto browsing and playback, preliminary CarPlay support and TV playlist editing. Viewers can create a watchlist or add and remove titles from the TV detail page. The phone apps now use native playback controls.
- Only administrators can change tags.
- Added narrator and `book_number` fields for audiobook credits and publisher order. Phone playback now runs outside the web view and supports Bluetooth controls. Android requires WebView 101 or later.

## [2.1.1] - 2026-08-02

- Split the main repository into `matinee-server`, `matinee-web`, `matinee-ffmpeg` and `matinee-container`. The `matinee` umbrella retained shared documentation and development tooling.
- Added TV setup by QR code and per-library controls for provider lookups.
- The development setup clones the components independently, including the mobile and TV apps and the native packaging projects.
- Added native packages alongside the existing container images. Supported systems include Enterprise Linux 9 and 10, Debian 12 and 13, Ubuntu 22.04 and 24.04, and Windows. Packages bundle Node and FFmpeg. On Linux, `matinee-db-setup` provisions PostgreSQL and writes `DATABASE_URL` to `/etc/matinee/matinee.conf`.
- The web catalogs became the translation source for the TV build. Its build checks for out-of-date copies.
- The account API now uses `kids_mode_active` and `/api/me/kids`. Automatic skipping also covers recaps and credits.
- Added an alphabetical index and cover size settings for TV, plus artist backgrounds from fanart.tv. Removed the Ambient music visualization.

## [2.1.0] - 2026-07-12

- Added the Coffee themes and an Insights dashboard with live server activity, viewing history, jobs and logs.
- Players report supported codecs and containers to avoid unnecessary transcoding. Downloaded lyrics can be saved beside tracks without overwriting local edits.
- The `/ws/insights` feed reports live statistics. Per-account history includes watched hours, play counts and most played titles. Job updates carry only new log entries.
- Android TV reads supported codecs from the device. Artist sorting variants now share one page. The lyrics job remembers instrumental recordings.

## [2.0.4] - 2026-07-11

- Added Discogs metadata, live job updates and per-library seek preview settings. The official plugins moved into `matinee-plugins`, with stable and development registry channels.
- The metadata editor shows the source of each track's lyrics and can look them up again. Apps can connect to a local server over HTTP or with a self-signed certificate.

## [2.0.3] - 2026-07-03

- Added scheduled lyrics lookup through LRCLIB, synchronized TV lyrics and drag-and-drop library ordering.
- Synced playlists keep unavailable tracks in place until a scan finds them. Plugins can match a track through `matinee.music.matchTrack`. Selecting a timed lyric on TV seeks to that line.

## [2.0.2] - 2026-06-28

- Added a patched FFmpeg build, GPU statistics, HEVC downloads and timed lyrics from audio tags. Kids mode can be enabled separately on each device.
- The FFmpeg patches added pause control, limits for 4K decoding and CUDA tone mapping for HDR video. Each rendition now uses one continuous encoder. Seek previews changed to WebP.
- Added ReplayGain volume leveling and container health checks. The server now supports a configurable time zone and 12-hour or 24-hour clocks. Plugins gained OAuth callback support for Spotify. The initial inotify watcher was disabled by default.

## [2.0.1] - 2026-06-26

- Added per-library settings and size totals, a notification center and live remuxing for compatible video streams.
- Plugins can supply metadata and parse file names during a scan. Closing the player cancels its conversion job. Fixed unnecessary HLS sessions while dragging the seek bar.

## [2.0.0] - 2026-06-20

- Renamed goFlix to Matinee. The server and web app still shared one repository under `backend/` and `frontend/`.
- Centralized the product name and links in `internal/product`. The Go module became `github.com/getmatinee/matinee-server` and the web package became `matinee-frontend`.
- Reorganized the API by resource and unified audio and video session management. Removed photo libraries.
- Added CPU and memory sampling for administrators. Fixed skipped titles between pages, expired sessions returning a server error and music continuing when a video starts.
- The admin log viewer reads recent entries from an in-memory buffer.

## [1.9.4] - 2026-06-09

- Added API compatibility checks during pairing and controls to end an active stream. Image and preview URLs use short-lived asset tokens.
- `GET /api/version` exposes the API level. Fixed abandoned library jobs that stayed marked as running after a crash.

## [1.9.3] - 2026-06-08

- Added administrator alerts, client log reporting and clearer errors for inaccessible storage.
- `POST /api/admin/client-logs` accepts app diagnostics. File permission errors identify the affected path and the server user.

## [1.9.2] - 2026-05-31

- Added a scheduled jobs panel and automatic cleanup of stale sessions, unused cache entries and orphaned catalog data.
- Schedules survive restarts. `JOB_WORKERS` limits concurrent jobs to between one and eight. `GET /api/media/letters` returns an index across the full library.

## [1.9.1] - 2026-05-24

- Plugins can schedule tasks and respond to library events. Administrators can inspect plugin logs and job progress.
- Plugins receive `media.added`, `scan.completed` and `job.completed` events. Outbound requests require the network permission.
- Plugin manifests define the settings shown to administrators. Fixed a settings response that exposed stored passwords in plain text.

## [1.9.0] - 2026-05-23

- Added a JavaScript plugin runtime with declared permissions and an administration page for installation and configuration.

## [1.8.4] - 2026-05-17

- Added music playlists with drag-and-drop ordering. Owners can share playlists and video lists with specific accounts or everyone. Unmatched tracks keep their artist and title.

## [1.8.3] - 2026-05-08

- Added custom video lists and controls to mark individual episodes, seasons and entire series as watched.
- `POST /api/playback/watched` also handles films and audiobooks. Marking an entire series as watched does not count as active playback.

## [1.8.2] - 2026-05-05

- Added silence analysis, recap and credits markers, skip buttons and automatic intro skipping.
- A refresh retry within 60 seconds returns the same replacement token. Later reuse revokes the session chain.
- Markers retain their detection source. `INTRODETECT_WORKERS` controls the size of the background analysis pool.

## [1.8.1] - 2026-05-02

- Added audio fingerprint comparison across episodes to find repeated intros without chapter markers.
- A recurring intro must match at least three episodes of a season. Added analysis status for each title.

## [1.8.0] - 2026-05-01

- Added chapter-based intro detection and per-season analysis controls.

## [1.7.4] - 2026-04-18

- Library grids restore the previous scroll position and load the page containing the selected letter directly.

## [1.7.3] - 2026-04-12

- Added size-specific thumbnails with a cache budget and a cleanup setting for missing files.

## [1.7.2] - 2026-04-10

- Cached probe results, keyframes and directory listings to reduce repeated reads on network storage.
- A running scan can stop after the current file. Directory listings refresh when the folder modification time changes.

## [1.7.1] - 2026-04-04

- The scanner follows moved files and preserves progress and playlist entries. Scan reports list files added, moved, removed and skipped.
- Concurrent stream limits count titles. A refused start returns HTTP 429.

## [1.7.0] - 2026-03-28

- Scans skip unchanged files and run on a per-library schedule. The mail outbox retries failed deliveries.
- Each library job keeps a log with a severity level for each entry.

## [1.6.4] - 2026-03-25

- Added translated TV menus and per-device interface, audio and subtitle preferences.
- Added `TRUSTED_PROXIES` to control which proxies can supply the client address.

## [1.6.3] - 2026-03-20

- Added TV search, device pairing, actor and album pages and a music player.

## [1.6.2] - 2026-03-13

- Added TV playback with cross-device resume, episode navigation, track selection and seek previews.

## [1.6.1] - 2026-03-06

- Added Continue Watching and Recently Added to the TV home screen. Improved initial focus for remote controls.

## [1.6.0] - 2026-02-27

- Introduced the Android TV and Google TV app with server setup and remote navigation.

## [1.5.4] - 2026-02-17

- Running streams recheck access after permissions change. Account settings show when and where each device last connected. Password changes and administrator resets revoke refresh tokens.
- Administrators can reset a lost second factor through `DELETE /admin/users/:id/totp`.

## [1.5.3] - 2026-02-12

- Added Kids mode with library and age restrictions and a PIN to exit.

## [1.5.2] - 2026-02-06

- Added single-use registration secrets, email verification by PIN and rate limits for refresh and two-factor requests.
- Administrators can generate a registration secret, view it once and check whether it has been used.

## [1.5.1] - 2026-01-30

- Added rotating refresh tokens and controls to revoke one device or sign out everywhere.

## [1.5.0] - 2026-01-28

- Added TOTP two-factor authentication and administrator account locks. Protected the last administrator from deletion.

## [1.4.4] - 2026-01-24

- Audiobooks can be saved offline with their chapters and playback position. The downloads page shows storage use and removal options.

## [1.4.3] - 2026-01-17

- Added chapter-aware resume across devices and a sleep timer that can stop at the end of a track.

## [1.4.2] - 2026-01-16

- Grouped books into series and displayed them in reading order.
- Folder names containing Book 3 or Band 3 supply the series number.

## [1.4.1] - 2026-01-10

- Added M4B chapters, adjustable playback speed and separate completion rules for audiobooks.

## [1.4.0] - 2026-01-09

- Added audiobook libraries, book detail pages and separate search results for books.

## [1.3.4] - 2025-12-21

- Saved titles, season lists and cast details remain available offline. Progress syncs when the server reconnects.
- Downloads can be limited to selected episodes, a quality and an audio language. Fixed stale entries after the device removed a saved file to free storage.

## [1.3.3] - 2025-12-11

- Added background downloads on iOS and the ability to resume interrupted transfers.

## [1.3.2] - 2025-12-04

- Android downloads continue in the background. Added server controls to prepare, monitor and cancel downloads.
- `DOWNLOAD_CACHE_MAX_GB` sets the cache budget. `DOWNLOAD_MAX_CONCURRENT` and `DOWNLOAD_AUDIO_MAX_CONCURRENT` limit simultaneous renders.

## [1.3.1] - 2025-12-02

- Added offline downloads on phones, with size estimates and indicators for saved titles.

## [1.3.0] - 2025-11-29

- Added the Capacitor iOS app with lock-screen and Control Center playback controls.

## [1.2.5] - 2025-11-15

- Fixed deep links on cold starts and inconsistent sign-in state between the Android shell and web view.

## [1.2.4] - 2025-11-09

- Fixed player rotation, obscured controls and keyboard overlap on phones.

## [1.2.3] - 2025-11-02

- Added deep links to titles, seasons and albums and background token renewal.

## [1.2.2] - 2025-11-01

- Android now exposes music playback and artwork to the lock screen, headsets and Bluetooth controls.

## [1.2.1] - 2025-10-24

- Added the Capacitor Android app with saved server addresses and revocable device tokens.
- The server stores hashes of device tokens. Users can revoke a lost phone without changing the account password.

## [1.2.0] - 2025-10-18

- Adapted navigation, grids and dialogs for touchscreens and added a web build for mobile apps.

## [1.1.5] - 2025-10-11

- Separate audio renditions allow track changes without restarting video. Fixed subtitle encoding and forced-track selection.
- External subtitle files can be converted to WebVTT on demand. Audio track labels now include the codec and channel layout.

## [1.1.4] - 2025-09-28

- Added client playback profiles and a server capabilities endpoint to guide direct play decisions.

## [1.1.3] - 2025-09-14

- Added bandwidth sampling, resolution and bitrate limits, and playback details in the administration panel.

## [1.1.2] - 2025-09-07

- Added an HLS cache budget, session idle timeout and storage usage figures.
- `HLS_CACHE_MAX_GB` limits storage. Cleanup starts with the oldest sessions. `SESSION_IDLE_TIMEOUT_MIN` sets how long idle sessions keep their files.

## [1.1.1] - 2025-09-06

- Software encoding adapts its speed when playback falls behind. Added limits for encoding threads and concurrent jobs.
- `FFMPEG_THREADS` limits threads per encode and `TRANSCODE_MAX_JOBS` caps concurrent jobs.

## [1.1.0] - 2025-08-30

- Added VAAPI hardware transcoding, manual encoder selection and lower priority for background encoding.

## [1.0.4] - 2025-08-24

- Administrators can choose the minimum resume position and watched threshold. Fixed duplicate scans of paths with trailing slashes.

## [1.0.3] - 2025-08-06

- Documented reverse proxy and environment settings. Fixed playback stalls behind buffering proxies.

## [1.0.2] - 2025-08-03

- Scan summaries explain skipped files. A temporarily unavailable network folder no longer removes its titles from the catalog.

## [1.0.1] - 2025-07-12

- Fixed playback of videos without audio and prevented cache cleanup from deleting active streams.

## [1.0.0] - 2025-07-06

- The first stable private build included a setup wizard that creates the administrator, adds a library and starts its first scan.

## [0.9.4] - 2025-06-28

- Added production Compose configuration, unprivileged containers and deployment guides for storage and GPU access. The production stack requires a session secret.

## [0.9.3] - 2025-06-13

- Added scheduled library scans, actor photo updates and age certification lookups.
- Each schedule shows the previous and next run and can be disabled separately.

## [0.9.2] - 2025-06-03

- Added light and dark themes and custom server names and logos.

## [0.9.1] - 2025-05-20

- Added French, Italian and Spanish. Each account can choose its interface language.

## [0.9.0] - 2025-05-16

- Added English and German interface catalogs and a build check for missing translation keys.

## [0.8.4] - 2025-05-11

- Added regional age certifications, TheAudioDB artwork and artist biographies, and per-library provider priorities.

## [0.8.3] - 2025-05-06

- Added metadata locks, adjustable match strictness and OMDb ratings.

## [0.8.2] - 2025-05-03

- Added a review queue for missing or uncertain matches, manual identification and an artwork picker.
- Local NFO files can identify a title through an IMDb, TMDB or TVDB link.

## [0.8.1] - 2025-05-02

- Extended NFO export to include cast, provider IDs, tags and stream details. Rewrites preserve existing dates and unmanaged fields.
- Metadata and artwork writes now complete atomically and report read-only library folders.

## [0.8.0] - 2025-04-26

- Extended local metadata support to movie and series NFO files and nearby artwork. Libraries can prefer local metadata and choose where to store it.
- A shared `movie.nfo` applies only when the folder holds one film. The scanner looks for `poster.jpg`, `fanart.jpg` and episode stills beside the media.

## [0.7.4] - 2025-04-16

- Improved recovery from failed segments and interrupted seeks. The seek bar shows the buffered range around the playhead.
- The player retries failed segments before rebuilding the stream. Closing the player during a seek releases the session. Typing in a text field no longer triggers playback shortcuts.

## [0.7.3] - 2025-04-13

- Added picture-in-picture, playback shortcuts and an optional countdown before the next episode. Autoplay pauses in background tabs.

## [0.7.2] - 2025-03-30

- Added series resume, saved track preferences and playback reporting across devices. Preview generation can pause during playback.

## [0.7.1] - 2025-03-27

- Seeking reuses buffered segments when possible and restarts the encoder at a nearby keyframe otherwise.
- Added five-second preview intervals and ten-second keyboard skips.

## [0.7.0] - 2025-03-26

- Added seek previews from thumbnail sheets generated in the background after a scan.
- The initial preview sheets held 25 frames at ten-second intervals. The manifest is written last to avoid serving incomplete sheets.

## [0.6.5] - 2025-03-21

- Added cast lists and person pages with roles, biographies and titles in the library. Actor photos can be stored locally.

## [0.6.4] - 2025-03-18

- Large poster grids render only visible rows. Stable pagination prevents repeated or missing titles at page boundaries.

## [0.6.3] - 2025-03-15

- Added per-library sorting and an A-Z index that ignores leading articles.

## [0.6.2] - 2025-03-09

- Added genre filters and normalized provider genres and keywords.

## [0.6.1] - 2025-03-01

- Search now groups results by media type and opens a matching track within its album.
- Fixed results from inaccessible libraries and older requests replacing the current results.

## [0.6.0] - 2025-02-16

- Documentary libraries can hold films and episodic series together. Administrators can correct how a folder was classified.

## [0.5.7] - 2025-02-02

- Added favorite tracks, recently played music and artist discographies. Tracks with the same name on different albums stay separate.

## [0.5.6] - 2025-01-26

- Added MusicBrainz album matching and Cover Art Archive artwork, with embedded covers as a fallback.

## [0.5.5] - 2025-01-25

- Multi-disc albums display tracks by disc and show the combined running time.
- The scanner recognizes disc folders named CD1 and CD2.

## [0.5.4] - 2025-01-17

- Added a persistent queue with shuffle, repeat and track navigation.

## [0.5.3] - 2025-01-13

- A persistent music player keeps playing across pages and expands to a full Now Playing view.

## [0.5.2] - 2025-01-05

- Music streams play in their original format when supported and convert to AAC otherwise.
- The player remembers the volume on each device.

## [0.5.1] - 2025-01-03

- Music libraries group tracks by album and artist and show track order and duration.

## [0.5.0] - 2024-12-14

- Added a music scanner that reads audio tags and embedded cover art.

## [0.4.5] - 2024-12-09

- Added short-lived stream tokens, concurrent stream limits and a timeout for paused sessions.

## [0.4.4] - 2024-12-08

- Added preferred audio and subtitle languages, with library overrides. The audio menu shows language and channel layout.

## [0.4.3] - 2024-11-30

- Added external subtitles and on-demand WebVTT extraction. Viewers can select a track or turn subtitles off.
- Subtitle files match the media file by name and use the suffix for language. Forced subtitles stay separate from regular tracks in the same language.

## [0.4.2] - 2024-11-24

- Compatible files play directly using byte-range requests. The player and administration page show when transcoding is necessary.

## [0.4.1] - 2024-11-16

- Added NVIDIA hardware decoding, scaling and NVENC encoding. The administration page reports encoder availability.

## [0.4.0] - 2024-11-10

- Added an active stream list and automatic removal of idle sessions. Players can reuse a running transcode for the same file.
- `HLS_CACHE_PATH` sets the output directory and `SEGMENT_DURATION` sets the segment length. The player closes a session with `DELETE /api/stream/sessions/:sessionId`.

## [0.3.5] - 2024-11-02

- Added file previews and ownership details to the directory browser, plus filters for the server log.

## [0.3.4] - 2024-10-24

- Added sign-in and registration rate limits. Administrator password resets revoke existing sessions.

## [0.3.3] - 2024-10-20

- Added SMTP configuration, a test message and plain-text and HTML email templates.
- Mail settings include implicit TLS and STARTTLS. Fixed encoding of non-ASCII email subjects.

## [0.3.2] - 2024-10-11

- Added optional self-registration with a registration secret and controls to change account roles or remove accounts.

## [0.3.1] - 2024-10-05

- Administrators can grant library access per account and choose default libraries for new accounts. Catalog and playback requests respect those grants.

## [0.3.0] - 2024-10-04

- Added administrator settings for the server, scanner and metadata providers. Account settings cover contact details and password changes.

## [0.2.5] - 2024-09-28

- The player previews the target time while dragging the seek bar and seeks once on release.

## [0.2.4] - 2024-09-22

- Added automatic and manual streaming quality selection. The available resolutions depend on the source and server limits.

## Early goFlix history

The first 23 commits cover the original server and web app in one repository. We reconstructed these snapshots from surviving source files and notes. The dates, times and grouping of changes are estimates.

## [0.2.3] - 2024-09-18

- Added Recently Played and Continue Watching to the home page, with watched marks on posters.
- The player saves progress every ten seconds and marks a file as watched at 90% to account for closing credits.

## [0.2.2] - 2024-09-15

- Viewers can expand a season, select an episode and play it from the series page.

## [0.2.1] - 2024-09-02

- Added TVDB authentication, series lookup and a provider key test.

## [0.2.0] - 2024-08-28

- Added TV libraries with series, seasons and episodes. The scanner recognizes season folders and episode numbers such as `S01E02`.
- The scanner reads local season and episode NFO files. It can create missing ones when `WRITE_NFO_METADATA` is enabled.

## [0.1.5] - 2024-08-03

- Added a library page and a row of recent additions for each library on the home page.
- The player can resume a file from the account's saved position.

## [0.1.4] - 2024-07-07

- Library scans and metadata refreshes run in the background. Administrators can check job status and read the scan log.

## [0.1.3] - 2024-07-05

- Added a movie grid and detail pages with artwork, descriptions, ratings and playback controls. The watchlist API lets viewers save and remove titles.

## [0.1.2] - 2024-06-28

- Added TMDB movie lookup, artwork downloads and a connection test for the provider key.

## [0.1.1] - 2024-06-22

- The scanner cleans up dots and underscores in file names and extracts release years from paths.

## [0.1.0] - 2024-06-15

- Administrators can create and edit libraries, choose multiple source folders and browse directories under the media root.

## [0.0.13] - 2024-06-11

- Added Makefile commands and setup instructions for the development stack.

## [0.0.12] - 2024-06-02

- Added HTTP request logs and startup diagnostics.

## [0.0.11] - 2024-05-31

- Saved playback progress in each profile's watch history.

## [0.0.10] - 2024-05-19

- Separated titles from files in the database. Scans check file paths before adding records to the catalog.

## [0.0.9] - 2024-05-12

- Packaged the API, web app and PostgreSQL in Docker Compose. The backend image includes FFmpeg.

## [0.0.8] - 2024-05-10

- Added a sign-in page and shared session handling for API requests.

## [0.0.7] - 2024-05-03

- Built the first Next.js web interface with video playback, volume and fullscreen controls.

## [0.0.6] - 2024-04-28

- Added FFmpeg transcoding and HLS playback sessions with temporary playlists and cleanup.

## [0.0.5] - 2024-04-22

- Added ffprobe support for duration, resolution, codecs and audio and subtitle tracks.

## [0.0.4] - 2024-04-20

- The scanner walks media folders and filters files by extension.

## [0.0.3] - 2024-04-12

- Added first-run administrator setup, password hashing with bcrypt and JWT sign-in.

## [0.0.2] - 2024-04-05

- Connected PostgreSQL and created the user and media tables at startup.

## [0.0.1] - 2024-03-23

- Started goFlix with a Go API, a health check at `/api/health` and configuration through environment variables.
