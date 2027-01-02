# How Matinee scanning and metadata works

This document describes how Matinee turns files into library items: which names it reads, how it finds a title at a provider, and what it reads from and writes to NFO files and artwork.

Related documents: [API.md](API.md) for the endpoints, and the [plugin guide](https://github.com/getmatinee/matinee-plugins/blob/main/docs/plugin-api.md) for metadata-provider and filename-parser plugins.

## Scanning

### Folder and file names

```
/media
  /movies
    Example Movie (2024)/Example Movie (2024).mkv
    Example Movie (2024)/Example Movie (2024).de.forced.srt
    Example Movie (2024)/Example Movie (2024)-trailer.mkv
  /tv
    Example Show (2019)/Season 01/Example Show - S01E05.mkv
    Example Show (2019)/Specials/Example Show - S00E01.mkv
  /music
    Example Artist/Example Album (1998)/01 - Example Track.flac
    Example Artist/Example Box/CD1/01 - Example Track.flac
  /audiobooks
    Example Series/009 - Example Title/01.mp3
```

| Library type | How names are read |
|--------------|--------------------|
| Movies | Each video file is one film. Title and year come from the file name, without release tags such as `1080p`, `BluRay` or `x264`. A file named `movie`, `film`, `video`, `index` or `title` takes the name of its folder. A file name without a year takes the year of its folder when both carry the same title. |
| TV shows | A show is a folder that holds a `tvshow.nfo`, season folders, or video files and no subfolder. The folder name gives title and year, and a title in `tvshow.nfo` replaces it. Shows can sit one level deeper, inside a folder that groups them. |
| Documentaries | Each folder is a film or a series. See [Documentary libraries](#documentary-libraries). |
| Music | Each folder with audio files is one album. A year in parentheses at the end of the folder name is the release year. The parent folder is used as the artist when the tags name none. |
| Audiobooks | As in music. The parent folder of the book is its series, and a leading number (`009 - Title`) or `Folge 9` in the folder name is its number. |

- **Provider tags**: `[tmdb-123]`, `[tvdb-123]` or `{imdb-tt0113277}` in the name of a film, its folder or a show folder names the title directly.
- **Discs**: folders named `CD`, `Disc`, `Disk`, `DVD`, `Vinyl`, `Cassette` or `Digital Media` with a number belong to the album around them. Sibling folders such as `Album CD1` and `Album (CD2)` are merged into one album when their disc numbers differ.
- **Subtitles**: `.srt`, `.vtt`, `.ass` and `.ssa` files whose name starts with the full name of the video and continues with a dot, another separator or nothing. `Aliens.srt` does not belong to `Alien.mkv`. When several videos match, the one with the longest name gets the file. Behind the name, separated by dots, follow the language, `forced` and `sdh`, `cc` or `hi`.
- **Lyrics**: a `.lrc` file with the name of the track.

A library can use the filename parser of a plugin instead.

### Indexed files

| Kind | Extensions |
|------|------------|
| Video | `.mp4 .mkv .avi .mov .wmv .flv .m4v .webm .ts .m2ts .mts .mpg .mpeg .vob .ogv .divx .asf .rmvb .3gp` |
| Audio, in music and audiobook libraries | `.mp3 .flac .aac .wav .m4a .m4b .ogg .opus` |

Skipped are names that start with a dot, folders that start with `.` or `@`, `.trickplay` folders, `Samples` folders in video libraries, and samples: `sample.mkv` or a name that ends with `-sample`, `.sample` or `_sample`.

### Trailers and extras

Extras belong to their film or series and are not titles of their own. The kind comes from the file name or from the folder. Case does not matter.

| Kind | File name suffix | Folder |
|------|------------------|--------|
| `trailer` | `-trailer`, `.trailer`, `_trailer`, or a file named `trailer` | `Trailers` |
| `featurette` | `-featurette` | `Featurettes` |
| `behind_the_scenes` | `-behindthescenes` | `Behind The Scenes` |
| `deleted_scene` | `-deleted` | `Deleted Scenes` |
| `interview` | `-interview` | `Interviews` |
| `scene` | `-scene` | `Scenes` |
| `short` | `-short` | `Shorts` |
| `other` | `-other` | `Extras`, `Other` |

- A film in its own folder takes the suffixed files and the extras folders beside it.
- Films that share a folder take only suffixed files that carry their name, such as `Alpha (2001)-trailer.mkv` for `Alpha (2001).mkv`. An extras folder there is ignored.
- A series takes the suffixed files and the extras folders in its show folder and in its season folders.
- `Scenes`, `Shorts` and `Other` hold extras only inside a show folder or beside the video of a single film. Elsewhere they are scanned for titles.
- A name with an episode number, such as `S02E05 - Crime-Scene.mkv`, stays an episode unless it ends with a trailer suffix.

Extras play under the access rules of their title and keep no progress, history or watched state. Each one gets a still image in `<METADATA_CACHE_PATH>/extras/`.

### Seasons and episodes

**Season folders**: `Season 01`, `Staffel 1`, `Saison 1`, `Stagione 1`, `Temporada 1`, `Series 1`, `S01`, or a plain number up to 100. `Specials`, `Special` and `Season 00` are season 0. Any other folder is season 1. Episodes directly in the show folder take the season of their file name, or season 1.

**Episode numbers**: `S01E05`, `1x05`, or a number behind `E`, `Ep`, `Episode`, `Folge`, `Episodio`, a hyphen or an underscore. In a season folder, a number at the start of the name counts too, as in `04 - Title.mkv`. `S01E01E02`, `S01E01-E02` and `S01E01-02` create one entry per episode. Each number of such a chain must be higher than the one before it, by at most 20.

**Dates**: a name with a date and no season and episode number, such as `Show 2026-03-14.mkv`, is the episode of that day. Its number is month and day, here 314. Its season is the season folder, or the year when the file is directly in the show folder.

**Numbers in NFO files**: an episode number in an NFO file or from a plugin replaces the one in the file name, except when it lies inside the range of a multi-episode file, when another file is named for that episode, or when the NFO files of a folder give one number to several episodes. In the last two cases the file name decides and the NFO file is not read.

**Two files for one episode**: only one of them plays. The first rule that tells them apart decides:

1. A file whose name states the episode beats one that only an NFO file or a plugin points there.
2. A file first seen more than 10 minutes after the other one wins.
3. The larger file wins.
4. The file that holds the episode keeps it.

A new file must be readable before it replaces one that plays. The other files are listed as duplicates under **Server settings -> Media libraries**, and one of them takes over when the winner is deleted.

**Episodes in parts**: `Show - S01E05 - part1.mkv` and `Show - S01E05 - part2.mkv` in one folder are one episode. Behind the episode number, `part`, `pt`, `teil`, `partie`, `parte`, `cd`, `disc`, `disk` and `dvd` with a number mark a part. `Show - S01E05.mkv` beside `Show - S01E05 - part2.mkv` is the first part.

### Films in parts

`Movie - part1.mkv` and `Movie - part2.mkv` in one folder are one film. The markers are `part`, `pt`, `cd`, `disc`, `disk` and `dvd`, behind a dot, an underscore or a hyphen, or in brackets. `part` and `pt` are joined to their number unless they stand in brackets. A single file with a marker, or a group in which a number repeats, stays separate films.

### Documentary libraries

The first rule that applies decides whether a folder is a film or a series:

1. "Treat as movie" or "Treat as series" in the metadata review.
2. A `tvshow.nfo` or a season folder makes it a series.
3. A `movie.nfo` or an NFO file named after the video makes it a film.
4. Two or more file names with an episode number make it a series.
5. Everything else is a film.

A folder that only groups such folders is entered one level deep. When a folder changes its kind, watch history and playlists move along.

### Full and partial scans

A scan reads only files whose size or modification time changed. "Library auto scan" scans every library every 24 hours by default (`auto_scan_interval_hours`, 1 to 720). On a new install the first run follows one interval after the first start.

A partial scan covers only the top-level folders that changed. It widens to the whole library folder for a file directly in it, for a library folder that is itself one show, and for a disc folder directly in a music library folder.

A library holds at most one waiting scan. New requests are merged into it.

After a scan, unlocked items that are unmatched, partial or pending are looked up again. An item that already has a provider ID is asked at most every 7 days.

### Change detection

Matinee watches the library folders and starts a partial scan of the folder that changed.

| Storage | How changes are seen |
|---------|---------------------|
| Local file systems on Linux | inotify. A folder is scanned one minute after its last change. |
| NFS, SMB/CIFS, FUSE (sshfs, rclone, mergerfs, ntfs-3g), 9P and cluster file systems on Linux | The folders are compared every 5 minutes by default (`change_detection_poll_minutes`, 2 to 60). A folder is scanned once two comparisons in a row agree. |
| Windows, local disks and SMB shares | Change notifications of the system. A folder with a file that is still open for writing waits. |
| Other platforms | The folders are compared. |

- Only media files, extras and subtitles start a scan. NFO, artwork and lyrics files do not.
- An unreachable library folder is checked every 5 minutes and scanned in full when it comes back.
- More than 64 changed folders at once lead to a full scan.
- When the system allows too few inotify watches, the library is compared instead. The admin banner names `fs.inotify.max_user_watches` and the value that would be enough. Matinee uses at most 90 percent of the limit.

**Server settings -> Media libraries -> Change detection** shows how each library is followed and switches detection off (`change_detection_enabled`). A single library opts out with "Detect folder changes" in its settings (`advanced_settings.change_detection`).

### Missing files

A file that is gone is marked, not removed. A title without any file left is hidden from every listing. When the file comes back, the title returns with its watch history and its place in lists.

"Remove missing entries after" under **Server settings -> Media libraries** (`missing_retention_days`) sets how long an entry is kept: 30 days by default, at most 365, and `0` ("Never") keeps it for good. The first scan after that period removes it.

Nothing is marked or removed while a folder of the library is unreachable or empty, which is what an unmounted share looks like.

### Moved files

A renamed or moved file keeps its ID, watch history and playlists. Matinee recognizes it by its size and a SHA-256 fingerprint of at most 192 KiB from the beginning, middle and end of the file. The match must be unique on both sides. Equal fingerprints do not prove that the bytes between the samples are equal.

Each successful scan stores the fingerprints of new and changed files. A library needs one such scan before its files are moved. A file that was already missing before that scan is not recognized.

### Replaced files

When another file takes the place of an old one, watch history, playlists, favorites and tags move to it. Requests with the old file ID act on the new file.

| Media | Matched by |
|-------|------------|
| Film | The same TMDB or IMDb ID in the same library, for films in one file. Not when the names state different years or sequel numbers. |
| Episode | The same season and episode, and the same part. Not for files with several episodes. |
| Track | The same disc and track number in the same album. |

A file overwritten under its old name keeps its ID and loses its intro, recap and credits markers and its subtitle offsets.

## Matching files to items

### Films and series

Matinee uses the first ID it finds in this order. Without one it searches by title and year.

1. The provider ID stored from an earlier match.
2. A provider tag in the file or folder name.
3. The ID in the NFO file.

An NFO file whose ID contradicts the stored match or the tag is ignored. TMDB also resolves IMDb IDs, and TVDB IDs of series. When it cannot resolve one, it searches by name. A provider that has no entry under its own ID is skipped, and the next one is asked.

A search without results is repeated once without the year and without everything behind a colon or a spaced hyphen.

Set "Match strictness" under **Server settings -> Metadata**. It applies to all libraries.

| Setting | Films and series |
|---------|------------------|
| `lenient` | The titles must overlap. The year may differ. |
| `normal` (default) | The titles must overlap, and the years may differ by one. |
| `strict` | As `normal`, and the titles must be equal or one must start with the other. A tie between two results is rejected. |

Equal titles score 4 points, 2 when one starts with the other, 1 when one contains the other. The same year adds 2 points, one year apart adds 0.5. With `lenient` and `normal` the first result wins a tie.

A title without a match appears in the metadata review.

### Music and audiobooks

An album is looked up by its stored provider ID first, then searched by title and artist at the providers in their configured order. A track tag `MUSICBRAINZ_RELEASEGROUPID` identifies an album that has no ID yet.

- The title is searched as it is, then with `Vol. 16` shortened to `16`, without bracketed text, edition words and a leading `VA - `, and without leading zeros. An audiobook is searched without its number, and with the series name in front.
- The artist must agree with the credit of the provider. A compilation accepts any artist. When the full credit finds nothing, each name of a joined credit is tried, then the title alone.
- A plain album is preferred over a single, an EP, a live album, a remix or a compilation.
- When the first result lacks a cover, genres or an audiobook description, the other providers fill the gaps.

What a scan changes on an album:

- Tags set title and artist only while the album has no provider ID and is not locked. They always fill an empty year.
- Provider data fills only empty fields. Audible and Storytel may also replace the title of an audiobook. Identifying an album or a reset overwrites title, artist and release date.
- An audiobook keeps the release date of its tags, because the catalogs only know the date of the edition.
- The cover comes from a picture in the album folder, then from the tags. It is used only while the album has no cover.

A folder that holds loose tracks next to album folders is not looked up, and its NFO file is not read.

Audiobooks have further rules against wrong matches:

- Podcast episodes at Audible are ignored.
- A numbered episode of a series does not take a book that Audible or Storytel list without a series, unless the title of the book names the series.
- A match that breaks these rules, or an Audible or Storytel ID that three or more audiobooks share, is removed. The book returns to its folder name and is looked up again. Shared IDs are checked by every full scan and refresh, the other rules only when the book is looked up again, for example by "Refresh from providers".

Series names that differ only in case, punctuation, umlaut spelling or a leading article are one book series. The spelling already used in the library stays.

## Providers and match confidence

Set the provider order under **Server settings -> Metadata** (`provider_priority`). The default is `local, tmdb, tvdb, audible, storytel, musicbrainz, discogs`. Each media type uses the providers that serve it. They are asked in order until the title is complete, and each one fills what the ones before it left empty.

| Provider | Used for | Key |
|----------|----------|-----|
| `local` | NFO files and artwork in the media folders | None |
| `tmdb` | Films, series, episodes, cast, age ratings, trailers | Required, a shared key ships with Matinee |
| `tvdb` | Series | Required. The PIN is only for subscriber accounts. |
| `omdb` | Films, ratings. Not in the default list. | Required |
| `audible`, `storytel` | Audiobooks | None |
| `musicbrainz` | Music, with covers from the Cover Art Archive. Last resort for audiobooks. | None |
| `discogs` | Music | Personal access token |
| `audiodb` | Music. Not in the default list. Artist details and backgrounds come from it even when it is not listed. | Optional |
| `fanarttv` | Backgrounds of music artists. It is set under "Artwork sources" and is not part of the order. | Required |
| Plugins | What the plugin offers | In the settings of the plugin |

- A provider without its required key drops out of the order.
- TheAudioDB finds albums only by artist and cannot find compilations.
- Episode details come from TMDB only. A series matched at TVDB gets its TMDB ID from its IMDb or TVDB ID. A series TMDB does not know has no episode details. An episode without title or overview is asked for again after 7 days.
- "Rating provider" sets where ratings come from: `imdb` (default), `omdb` or `tmdb`.
- A provider that answers `429` or `503` is asked once more after its `Retry-After`, 3 seconds by default and 30 at most. When it refuses again, it is left alone for a minute or longer. The items keep their status until the next refresh, and the job log counts them.

**Keys**: a provider marked "Shared Matinee API key" uses a key that all Matinee servers share, so it can be rate limited. Only TMDB has one. Your own key replaces it. Keys are encrypted with a key derived from `JWT_SECRET`. After a change of `JWT_SECRET` you must enter them again.

**Per library**: a library can override the provider order and switch off "Look up metadata online". A scan then uses NFO files and local artwork only. "Refresh from providers" still goes online, and so do "Re-read local metadata" and the metadata review for films and series. A library of the type `other` has no providers, and a refresh or a reset does nothing there.

### Post-match enrichment

"People sync" adds cast, tagline, status, studios, director, homepage and trailer to films and series. "Age certification sync" adds age ratings. Both run every 6 hours by default and need TMDB in the provider order, a TMDB key and online lookups in the library.

When TMDB no longer has an ID, "People sync" clears it and the next scan matches the title again. A locked title keeps its ID.

### People and artists

Biography, dates and links of a person are loaded when the page is first opened, or in the background after "People sync". They use the library language, or English when TMDB has no translation. A lookup without a result is repeated after 30 days.

Artist pages take biography, country, year, genre, website and portrait from TheAudioDB. An `artist.nfo` and a picture in the artist folder take part, see [Artist folders](#artist-folders).

### Lyrics

Lyrics come from a `.lrc` file beside the track, then from the tags `LYRICS`, `UNSYNCEDLYRICS`, `USLT` or `lyrics-*`. Lyrics with timestamps are followed line by line.

The "Lyrics" job looks up the other tracks at [LRCLIB](https://lrclib.net), which needs no account:

- It runs every 24 hours by default and after a scan that added tracks. One pass takes at most 90 minutes, and the next one continues.
- It asks only for tracks with title, artist and duration, in libraries that allow online lookups.
- A result must agree in title, version, artist and duration within three seconds, or carry the same recording code.
- A track LRCLIB does not know is asked for again after 30 days, or when you start the job by hand.
- `lyrics_source` is `local`, `lrclib` or `instrumental`. Lyrics in the file always win.

With "Storage mode" set to "Local (alongside media files)" and "Save metadata as NFO files" on, lyrics from LRCLIB are saved as `<track name>.lrc`. A `.lrc` file that Matinee did not write is not changed.

### Artwork

Names Matinee reads in the folder of a title, in any letter case, as `.jpg`, `.png` or `.webp`:

| Image | Names, first match wins |
|-------|-------------------------|
| Poster or cover | `poster`, `folder`, `cover`, `album`, `front` |
| Background | `fanart`, `backdrop`, `landscape` |
| Artist portrait | `folder`, `artist`, `poster`, `thumb` |

Downloaded images stay in their original format, JPEG, PNG or WebP. Other formats and images over 32 MiB are refused, portraits over 5 MiB. They are stored in the metadata cache, or as `<name>.poster.<format>` and `<name>.backdrop.<format>` beside the media with local storage. A series uses `tvshow.poster.<format>` and `tvshow.backdrop.<format>`. Portraits of people and artists always stay in the cache.

An album without a background gets one from its artist, else one made from its cover. An audiobook gets one made from its cover.

`GET /api/assets?w=<width>` serves a smaller copy, cached under `<METADATA_CACHE_PATH>/thumbs`. The width snaps to the nearest of 96, 160, 240, 320, 480, 960, 1280 and 1920 pixels. Copies are JPEG, or PNG for an image with transparency. An image that is not wider than requested, or that cannot be converted, is served as it is.

### Artwork precedence

| Source of the image | Rule |
|---------------------|------|
| Scans, refreshes, resets and re-identification of a library | An image in the media folder wins over the one of a provider. A chosen image is not replaced. |
| "Apply match" in "Edit metadata" | Poster and background of the match become the chosen images, even when the folder holds others. For a series the downloaded season posters are replaced too. |
| An image picked in "Edit metadata" | It becomes the chosen image. Images "From the media folder" are listed first and used where they lie. |
| An image you removed | The next scan or refresh fills it again. Lock the item to keep it empty. |

Matinee does not change image files it did not write. `media.poster_chosen` and `media.backdrop_chosen` record a choice.

### Online trailer

Matinee asks TMDB for the trailers of films and series on YouTube and Vimeo, in the library language and in German, English, French, Italian and Spanish. An official trailer is preferred, then the newest. An account sees the trailer in its interface language, otherwise the one picked for the library.

The web app and the phone app embed the player from `www.youtube-nocookie.com` or `player.vimeo.com`. The TV app shows a QR code. Nothing is requested from the video site before the user starts the trailer. From then on the site sees the address of the viewer and a referrer: the address of the web app, or `https://ch.matinee.mobile` in the phone app.

In Kids mode the player has no link to the video site, and the TV app shows no QR code.

"Online trailers" under **Server settings -> Metadata** switches the feature off.

## NFO handling

Matinee reads and writes the NFO elements of [Kodi](https://kodi.wiki/view/NFO_files), Jellyfin, Emby and the Plex NFO agents.

### Reading NFO files

| NFO file | Elements read |
|---------|---------------|
| `movie.nfo`, `<video name>.nfo`, `tvshow.nfo` | `title` (or `originaltitle`), `plot` (or `outline`), `tagline`, `premiered` (or `year`), `ratings` (or `rating` and `votes`), `mpaa`, `genre`, `tag`, `studio`, `actor`, `trailer`, `tmdbid`, `tvdbid`, `imdbid`, `imdb_id`, `uniqueid`, `id`, `thumb`, `fanart`, `dateadded`, `lockdata`. A film also reads `runtime` and the first `director`, a show `status` and `namedseason`. |
| `season.nfo` | `title`, `plot` (or `outline`), `premiered` (or `releasedate`, `year`), `seasonnumber`, `art/poster`, `dateadded`, `lockdata`. |
| `<episode>.nfo` | `title`, `plot`, `episode`, `episodenumberend`, `aired`, `runtime`, `art/poster`, `thumb`, `dateadded`, and `fileinfo/streamdetails` for a file that could not be probed. |
| `album.nfo` | `title`, the album artist, `releasedate` (or `premiered`, `year`), `review`, `genre`, `bookseries`, `booknumber`, `narrator`, `musicbrainzreleasegroupid`, `audiodbalbumid`, `discogsid`, `audibleasin`, `storytelid`, `thumb`, `fanart`, `dateadded`, `lockdata`. |
| `artist.nfo` | `name` (or `title`), `musicBrainzArtistID` (or `musicbrainzartistid`), `audiodbartistid`, `biography`, `formed`, `born`, `died`, `genre`, `thumb`. |

- `movie.nfo` counts only in a folder with one film. With several films in a folder, each uses `<video name>.nfo`.
- Files are read as UTF-8, UTF-16, ISO-8859-1, ISO-8859-15 or Windows-1252. A stray `&` does not reject a file.
- A scan reads an NFO file only for a new or changed media file. To import edited NFO files, start "Re-read local metadata".

**IDs**: `tmdbid`, `tvdbid` and `imdbid` win, then `uniqueid` with `default="true"`, then the first `uniqueid` of that provider, then `imdb_id` and `id`. A bare number in `id` is not read. Last comes a link to IMDb, TMDB or TheTVDB in the file, when it names one title only. An ID in an NFO file does not replace a stored one.

| Element | Meaning |
|---------|---------|
| `ratings` | The entry with `default="true"` counts, else the first. Its value is converted to a scale of ten by its `max`. |
| `mpaa` | Age rating, also used by Kids mode. It wins over the provider when "Prefer local metadata" is on. |
| `tag` | Stored as keywords. |
| `actor` | Fills the cast of a title that has none. "People sync" replaces it with the cast of TMDB. |
| `trailer` | Used when TMDB has none. Kodi add-on addresses of YouTube videos are understood. |
| `namedseason` | Name of a season without one. It wins over the provider when "Prefer local metadata" is on. |
| `thumb`, `fanart` | Only names of local files. Addresses are not downloaded. |
| `episodenumberend` | Together with `episode`, the range of episodes in one file, up to 20. One `<episodedetails>` element per episode is read too. |
| `art/poster` in an episode | Replaces the still. `thumb` only fills a missing one. |
| `dateadded` | When the item joined the library, as `yyyy-MM-dd HH:mm:ss` in UTC. It keeps the order of "Recently added" when you move to Matinee. |
| `lockdata` | `true` locks the item. |

The album artist comes from `albumArtistCredits/artist`, `artistdesc`, `albumartist` or `artist`, in this order. An `album.nfo` needs a title. Its `track` list is not read.

Not read, but kept when Matinee writes the file: `set`, `country`, `credits`, `sorttitle`, `top250`, `userrating`, `playcount`, `watched`, `lastplayed`, `resume`, `lockedfields`, `episodeguide`. `VIDEO_TS.nfo` is not looked for.

### Artist folders

The artist folder holds the album folders of one artist and carries the name of the artist, or holds an `artist.nfo` that states it. Albums directly in a library folder have none, and audiobooks have none.

With "Prefer local metadata" on, `artist.nfo` wins over TheAudioDB. Otherwise it fills gaps. A picture in the folder always wins over a downloaded portrait.

### Writing NFO files

With "Save metadata as NFO files" on, Matinee writes the files beside the media: `<video name>.nfo`, `tvshow.nfo`, `season.nfo`, `<episode>.nfo`, `album.nfo` and `artist.nfo`. An existing `movie.nfo` of a folder with one film is updated.

| NFO file | Elements written |
|---------|------------------|
| Film | `title`, `plot`, `outline`, `tagline`, `year`, `premiered`, `runtime`, `ratings`, `rating`, `votes`, `mpaa`, `tmdbid`, `tvdbid`, `imdbid`, one `uniqueid` per known ID, `genre`, `tag`, `studio`, `director`, `trailer`, `actor` with `name`, `role`, `order` and `tmdbid`, `thumb`, `fanart`, `fileinfo/streamdetails` of the first file, `dateadded`, `lockdata`. |
| Show | The same without `runtime`, `director` and `fileinfo`, and with `status` and one `namedseason` per season with a name of its own. |
| Season | `title`, `plot`, `outline`, `year`, `premiered`, `releasedate`, `seasonnumber`, `art/poster`, `dateadded`, `lockdata`. |
| Episode | `title`, `showtitle`, `plot`, `season`, `episode`, `aired`, `year`, `runtime`, `rating`, `thumb`, `fileinfo/streamdetails`, `dateadded`, `lockdata`. A file with several episodes gets one `<episodedetails>` element per episode. |
| Album, audiobook | `title`, `artist`, `albumartist`, `year`, `releasedate`, `runtime`, `review`, `genre`, `bookseries`, `booknumber`, `narrator`, the five ID elements, `thumb`, `fanart`, `dateadded`, `lockdata`, one `track` per file. |
| Artist | `name`, `title`, `musicBrainzArtistID`, `musicbrainzartistid`, `audiodbartistid`, `biography`, `formed`, `born`, `died`, `genre`, `thumb`, one `album` with `title` and `year` per album of the library. |

A YouTube trailer is written as `plugin://plugin.video.youtube/play/?video_id=ID`, the form Kodi and Jellyfin play.

What another tool wrote stays in the file:

- Elements Matinee does not know, also inside `actor`, `streamdetails` and `track`.
- Ratings and `uniqueid` entries of other providers, all `thumb` and `tag` elements, and `namedseason` and `album` entries the library does not hold.
- An existing `dateadded`, and an `outline` that differs from the plot.

Lost on a rewrite are XML comments and attributes on the root element and on plain text elements such as `<title>`. A file that cannot be read as an NFO file, such as the text file of a release named like the video, is replaced.

What happens to a field that is empty in Matinee:

| Mode | Used by | Effect |
|------|---------|--------|
| Fill | Scans, refreshes, "Rewrite NFO files", scheduled jobs, image changes | The value in the NFO file stays. |
| Edited | Saving in "Edit metadata" or for an episode | A field you cleared is cleared in the NFO file. |
| Identity | Identifying a title, and a reset with re-identification | Everything that described the old title is replaced or removed. Elements Matinee does not know stay. |

The ID elements of `album.nfo` are written as stored in every mode.

### Locking

The lock switch in "Edit metadata", or `lockdata` in an NFO file, protects an item from scans, refreshes, resets and scheduled jobs. You can still edit it, identify it and pick images by hand.

Two gaps are still filled on a locked title: its online trailer, and episodes of a locked series that have no title or overview.

## Genres and keywords

| Media | Rule |
|-------|------|
| Films, series, documentaries | Known genres are translated into the library language, whatever their source. Combined TMDB genres such as "Sci-Fi & Fantasy" are split. Unknown names are kept. |
| Music | An album has the genres of all its tracks. Genres from providers and `album.nfo` count only when no track has a genre tag. |
| Audiobooks | One list in the library language: Krimi, Thriller, True Crime, Fantasy, Science Fiction, Horror, Abenteuer, Humor, Liebesroman, Geschichte, Biografie, Sachbuch, Klassiker, Märchen, Kinder, Hörspiel and Podcast, shown here in German. Names from providers and tags are mapped to it, and everything else is dropped. |

- Spellings that differ only in case, spaces, hyphens, dots, underscores, slashes or `&` are one genre, such as "Hip-hop" and "Hip Hop".
- You can edit genres in "Edit metadata". A refresh or a tag read replaces them unless the item is locked.
- The "Cleanup and maintenance" job translates stored genres, merges spellings and updates the NFO files.

## Storage settings

Set these under **Server settings -> Metadata**. The defaults leave the media folders untouched.

| Setting | Field | Default | Effect |
|---------|-------|---------|--------|
| "Storage mode" | `store_mode` | `cache`, "Managed cache" | Artwork is stored under `METADATA_CACHE_PATH`. `local`, "Local (alongside media files)", stores it beside the media. |
| "Save metadata as NFO files" | `write_nfo` | off | Writes NFO files beside the media. |
| "Prefer local metadata" | `prefer_local` | on | A value in an NFO file wins over the one of a provider. When off, the provider wins and the NFO file fills gaps. |

- Existing NFO files are read with every combination.
- An NFO file does not stop the lookup. Providers still fill what it lacks, unless it carries `lockdata`.
- To keep a library readable for other media servers, set "Storage mode" to "Local (alongside media files)" and switch "Save metadata as NFO files" on. Matinee needs write access to the media folders for that.
- When you save these settings and at every server start, Matinee tests whether it can write to each library folder. A folder that refuses raises an admin alert and is listed under `unwritable_paths` in the answer.
- Files are replaced as a whole. An NFO file that another user created belongs to the user of the Matinee service after its first update and keeps its permissions.

## Refresh, reset, review

The settings of a library offer these under "Maintenance". Each one starts a job. Locked items are skipped, except by "Rewrite NFO files".

| Action | `mode` | Effect |
|--------|--------|--------|
| "Re-read local metadata" | `refresh` | Imports NFO files, local artwork and audio tags that changed after the item last changed in Matinee, then looks up incomplete items. An older NFO file does not overwrite an edit. `dateadded` is read in any case. |
| "Refresh from providers" | `reset` | Loads every item again from the providers by its stored ID. |
| "Re-identify from file and folder names" | `reset` with `reidentify` | Searches every item again, including matches you made by hand. An item without a new match keeps the old one. You cannot undo this, so lock the items you want to keep first. |
| "Rewrite NFO files" | `nfo` | Writes every NFO file of the library again. Needs "Save metadata as NFO files" and asks no provider. |

"Preview searches" shows the names a re-identification will search for. It changes nothing. The endpoint for all four is `POST /api/libraries/:id/refresh-metadata`. The jobs of a library have the types `scan`, `metadata_refresh`, `metadata_review_retry` and `series_episode_refresh`.

**Server settings -> Metadata -> Metadata review** lists pending, unmatched and partial items:

- The list is at the left, the matches of the open title at the right. "Apply" takes a match, locks the title and opens the next one.
- "Search again" in the menu of a title retries that one, "Search all again" retries all of them.
- "Possible mismatches" lists matched films and series whose path disagrees with the match: another provider ID, a year more than one apart, or a title without overlap. A translated title can be correct.

An item is partial while its poster or its overview is missing. A documentary needs no overview. A music album needs a provider ID, a cover, and a genre or a description.

## Known limitations

1. "Match strictness" cannot be set per library.
2. Episode details need TMDB to know the series.
3. A file overwritten under the same name on network storage is not seen by change detection. "Library auto scan" finds it.
4. Changes made while the server is stopped are found by the next "Library auto scan".
5. Every FUSE mount is compared on a schedule, local ones such as mergerfs included.

## Where the code lives

Scanning, in `matinee-server/internal/scanner/`:

| File | Responsibility |
|------|----------------|
| `job_runner.go` | Job queue, scan requests, "Library auto scan" |
| `job_runner_util.go` | Title from a path, folder walk |
| `scan_scope.go` | Folders of a partial scan |
| `watch.go` | Starts and stops change detection |
| `job_runner_movie.go`, `movie_parts.go` | Films, films in parts |
| `job_runner_tv.go`, `episode_parts.go` | Shows, seasons, episodes, episodes in parts |
| `job_runner_music.go` | Albums, audiobooks, discs |
| `job_runner_heal.go`, `album_identity.go` | Repair of wrong album matches |
| `documentary_scan.go`, `reclassify.go` | Film or series in documentary libraries |
| `extras.go` | Trailers and extras |
| `discovery.go`, `relocate.go`, `fingerprint.go` | Moved files |
| `carry_history.go` | Replaced files |
| `scan_result.go`, `file_problems.go` | Scan summary, files with problems |
| `metadata_scan.go` | Lookups during and after a scan |
| `job_runner_refresh.go` | Refresh, reset, rewriting NFO files |

Providers and NFO files, in `matinee-server/internal/metadata/`:

| File | Responsibility |
|------|----------------|
| `fetcher.go`, `merge.go` | Name parsing, provider order, scoring, merging |
| `tmdb.go`, `tmdb_resolve.go`, `tvdb.go`, `omdb.go`, `imdb.go` | Film and series providers, ratings |
| `music_providers.go`, `discogs.go` | MusicBrainz, TheAudioDB, Discogs |
| `audible.go`, `storytel.go`, `book_series.go` | Audiobook catalogs, series names |
| `fanarttv.go`, `artist_store.go` | Artist backgrounds and details |
| `lrclib.go`, `lyrics_file.go` | Lyrics |
| `external.go` | Plugin providers |
| `defaultkeys.go` | Shared TMDB key |
| `nfo.go`, `nfo_write.go`, `nfo_artist.go` | Reading and writing NFO files |
| `artwork.go`, `artwork_choice.go` | Local artwork, chosen images |
| `genre_names.go`, `vocabulary.go` | Genres and keywords |
| `apply.go` | Writes results to the database and to disk |

Elsewhere in `matinee-server/internal/`:

| File | Responsibility |
|------|----------------|
| `mediatype/names.go` | Names that are indexed, kept as extras or skipped |
| `fswatch/` | Change detection |
| `atomicfile/` | Safe replacement of files |
| `api/admin_metadata.go`, `api/admin_metadata_review.go` | "Edit metadata" and the metadata review |
| `api/cast.go`, `api/lyrics_sweep.go` | "People sync" and "Lyrics" jobs |
| `api/thumbnails.go` | Smaller copies of artwork |
