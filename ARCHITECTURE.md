# Architecture

Status: built, gate-green and running on the tablet, where it follows the
tablet's turn in every direction (confirmed on the tablet, 2026-12-21). What
was measured there is in section 9.

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md) and the approved
screens are the golden images in `internal/ui/paint/testdata`. What was chosen
over what and what it costs, in plain words, is in
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike; only `cmd` sees both infrastructure and ui | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`, boundaries) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard (forbidden imports; `time.Now` and the like, called or taken as a value) |
| I-3 | Every time shown is turned into the configured zone in one place, `Settings.Local` | `internal/domain/settings_test.go` (`TestLocalFollowsDaylightSaving`); by review elsewhere, no scan |
| I-4 | One home per colour: `internal/ui/theme`, which takes black, white and the pure hues from the shared theme | structural guard (colour home); geometry in `ui/layout` and URLs in their adapter are held by review |
| I-5 | No user-specific data in source, tests or docs: no postcode, no email address | structural guard (no user data) |
| I-6 | A failed source never blanks a panel that has data (FR-023) | `internal/application/refresh_test.go` (`TestRefreshKeepsPreviousPanelWhenASourceFails`) |
| I-7 | Once the window is open, every failure reaches the log and the screen | `internal/ui/app/app_test.go` (bad settings, panic, show failure) |
| I-8 | No Go file over 400 lines; none in the 381 to 399 band | structural guard (line counts) |

The guards are written once, in the shared module's `archtest` package,
then run over this tree by the one structural test. `archtest`'s own tests run
every guard against a tree holding a planted violation
(`TestEveryGuardBitesOnAPlantedViolation`), so a guard that cannot fail is
caught there.

## 2. Layers and packages

Module path `inkboard` (no account name in the path, per I-5).
One static binary, Go, `CGO_ENABLED=0`, built for `linux/arm64`.

```
cmd/inkboard/                 composition root: builds everything, starts the loop
files.go                       the files built in from the repository's root for About
                               and Licence: the manifest, assets/app-icon.png and LICENSE
                               (a package can embed only files at or below its folder;
                               only the composition root imports it)
cmd/genicon/                   scales the logo into the launcher icon at build time
cmd/place/                     finds a place on a computer and writes it into a settings file
internal/domain/               the dashboard's model and rules
internal/application/          its use cases and the ports they need
internal/infrastructure/       its adapters: Open-Meteo, the Met Office, the NWS, sysfs, files
internal/ui/                   its theme, layout, painting and run loop
tests/structural/              runs the shared guards over this tree
```

`cmd/screenshot` with `internal/ui/shot` draws both layouts from live data
for the README and the site; `tests/stalled` runs the real adapters against
a server that never finishes answering.

What any app on the tablet needs lives in the shared module,
`remarkablepro-common`, a sibling clone reached by a `replace` directive in
`go.mod` (see [DEVELOPMENT.md](DEVELOPMENT.md)): news headlines, feeds and
the feed catalogue, reading a story's text, text fitting, the screen client,
the log and clock, the drawing canvas with its fonts; also the menu, choice
and story screens with the loops that run them. The tables below say which
parts come from there.

### 2.1 Domain (`internal/domain`)

| Type or rule | Owns |
|---|---|
| `Settings` | validation with one named error per field (FR-028); `Local`, the one zone conversion; `HeadlineLimit`, the headlines a layout shows |
| `Weather`, `Current`, `Hour`, `Day` | the forecast; wind direction turned downwind for the arrow |
| `Condition` | WMO code to condition and its text |
| `AirBand`, `UVBand`, `WindBand` | value to band (EAQI, WHO UV, Beaufort-based wind) |
| `MoonPhase`, `MoonLit` | Open-Meteo's phase fraction to a named phase and the lit share |
| `Warning`, `WarningLevelFromTitle`, `WarningLevelFromSeverity` | yellow, amber or red from a Met Office title or a US alert's severity (FR-052) |
| `Panel[T]`, `Snapshot` | each panel's data with its fetch time; stale after two intervals (FR-003) |
| `Battery` | low below the threshold, good from 70% (FR-021) |

From the shared module: `place` (`Place`, `Provider`, `ProviderFor`, `MetOfficeRegion`,
`ScottishRegions`: where the dashboard is, which warnings a country gets and a UK place's Met
Office region from its country, English region or Scottish council area, FR-049 to FR-053),
`news` (`Headline`, `NewestFirst` with each story once
(FR-018), `Feed` and its checks), `text` (`FitWords` and `WrapWords`: cutting at a word
with an ellipsis, FR-019) and `surface` (the two layouts).

### 2.2 Application (`internal/application`)

Ports, declared here and implemented in infrastructure:

```go
type WeatherSource interface { Weather(ctx, domain.Settings) (domain.Weather, error) }
type AirSource     interface { Air(ctx, domain.Settings) (domain.AirQuality, error) }
type WarningSource interface { Warnings(ctx, domain.Settings) ([]domain.Warning, error) }
type NewsSource    interface { Headlines(ctx, url string) ([]news.Headline, error) }
type BatteryReader interface { Battery() (domain.Battery, error) }
type SnapshotStore interface { Load() (domain.Snapshot, error); Save(domain.Snapshot) error }
type SettingsStore interface { Load() (domain.Settings, error); SaveFeed(news.Feed) error; SaveUnits(domain.Units) error }
type Clock         interface { Now() time.Time }
type Logger        interface { Printf(format string, args ...any) }
```

The story's sources (`story.Source`, `story.Pictures`) and the run loop's logger
(`logging.Logger`) are the shared module's ports.

| Use case | Does | Serves |
|---|---|---|
| `Refresher.Refresh` | fetches the four sources at once, each with a 20 s timeout and its own recover; keeps each success with its fetch time, keeps the previous panel on failure, saves the snapshot | FR-022, FR-023, NFR-NET-001/002 |
| `ComposeView` | turns settings, the layout the screen is in, snapshot, battery and the moment into a `DashboardView`: every string formatted, every time local, every band chosen, the temperature axis picked, the headlines cut to the layout's own limit | FR-001 to FR-021, FR-029, FR-045 |
| `WarningsBy` | asks the warning source the settings name: the Met Office or the NWS; for none, an empty list with no request | FR-053 |
| `lookup.Find` (shared) | the place lookup run by `cmd/place`: one of a postcode, a name or coordinates to coordinates, then the zone and the warnings; several matches listed for `-pick`; ports `UKPostcodes`, `Postcodes`, `Names`, `Zones` | FR-049 to FR-051 |
| `ChooseFeed` | puts a feed in use and saves it, dropping the old feed's headlines so they never appear under the new name; a failed save still changes the feed | FR-040 |
| `story.Compose` (shared) | fetches a story's text, then its pictures at once (at most 12), a picture that cannot be had keeping its caption; falls back to the feed's summary with the reason when there is no https link, the fetch fails or the page has no text; given `Settings.Local`, so I-3 holds | FR-034, FR-037 |
| `catalogue` (shared) | the category list with "My feeds" first, the names on each screen and the one in use | FR-040 |

`DashboardView` is plain data. The painter never formats a reading or
converts a time; it places what it is given.

### 2.3 Infrastructure (`internal/infrastructure`)

| Package | Implements | Notes |
|---|---|---|
| `openmeteo` | `WeatherSource`, `AirSource` | `wind_speed_unit=kmh`; `timezone=<zone>` so daily figures follow local days; `timeformat=unixtime` so every time is an instant (I-3); mismatched arrays refused |
| `metoffice` | `WarningSource` (Met Office regional) | reads the feed with the shared RSS parser (`feeds.Fetch`); an empty channel is "no warnings" |
| `nws` | `WarningSource` (US) | the National Weather Service's active alerts for the settings' point, sent with the app's name as User-Agent; each alert of status Actual becomes a warning named by its event |
| `postcodesio` (shared) | `lookup.UKPostcodes` | a UK postcode; also the postcode nearest a point, with its council, country and English region |
| `zippopotam` (shared) | `lookup.Postcodes` | any other country's postcode, each place it covers |
| `geocoding` (shared) | `lookup.Names`, `lookup.Zones` | Open-Meteo's place search; the zone from the forecast's `timezone=auto` |
| `feeds` (shared) | `NewsSource` (the feed in use), the built-in `Catalogue` | each headline keeps its link; a description is read as HTML and kept as its text alone (the Guardian's and the Independent's hold markup; the Guardian's closing link to the story itself is left out); `DefaultFeed` is the catalogue's first, BBC News top stories |
| `article` (shared) | `story.Source` | reads a story's paragraphs and pictures from its page inside `<article>`: the `data-block="text"`, `subheadline` and `image` blocks measured on BBC pages, else the WordPress `wp-block-paragraph`, `wp-block-heading` and `wp-block-image` blocks measured on New Scientist pages, else the paragraphs, `edTag` headings and image buckets inside `storytext` measured on NPR pages (no disclaimer, no links to other stories), else every paragraph outside an aside or nav plus each figure's picture (never a thumbnail from an aside or a card linking to another story; no link list from the Guardian's summary under the headline); text inside an icon is never read; a page with several `<article>`s, a Guardian live blog, gives each update once, newest first, headed by its title and posting time; a page capped at 4 MiB |
| `picture` (shared) | `story.Pictures` | JPEG, PNG or WebP (the only format NPR offers), at most 8 MiB and 4096 px a side, checked before decoding |
| `boardsettings` (shared) | the keys `SavePlace` writes; a whole new settings file | a program that sets the dashboard up can make a file with it, so the keys and what a new file starts with have one home |
| `sysfs` | `BatteryReader` | `max1726x_battery/capacity`; `max77963-charger/online`, absent meaning not charging |
| `filestore` | `SettingsStore`, `SnapshotStore` | JSON written whole through the shared `atomic.Write` (a temporary file and a rename); `SaveFeed`, `SaveUnits` and `SavePlace` keep every other key, through the shared `jsonkey`; a file without `warnings` means the Met Office; one without `units` means metric; keys the app no longer reads (an older version's `rotation` and `layout`) are ignored; the cache carries a format number |
| `qtfb` (shared) | the screen | portable: one 1620 by 2160 surface asked for through custom initialize, each frame packed into RGB565 turned against AppLoad's rotation code (four codes, the directions measured on the tablet), taps turned back the same way, the layout a code means, the wire messages; Linux only: socket, shared memory, the reader goroutine, which records each rotation code and signals the turn |
| `awake` (shared) | `Deps.After`, `Deps.Awake` | wakes the sleeping tablet when a refresh falls due and keeps it awake while something is fetched (FR-022) |
| `runtime` (shared) | `Clock`, `Logger` | the only `time.Now`; a log capped at 512 KiB with one older copy; `KeepStderr` points standard error at the log |

Every HTTP adapter shares one `http.Client`, made by `web.Client`, with the
system certificate pool (measured present on the tablet) and the 20 s
timeout, which covers the whole answer (NFR-NET-002). Every response body is read through a size cap; the JSON
adapters share the common module's `webjson.Get`, which also tells a 404
(nothing there) apart from a failure.

### 2.4 UI (`internal/ui`)

| Package | Does |
|---|---|
| `theme` | the palette and the colour roles; nothing else here defines a colour (I-4) |
| `layout` | a `Geometry` for each layout (`Landscape`, 2160 by 1620; `Portrait`, 1620 by 2160) holding every panel's rectangle and the dashboard's text sizes, plus the banner and the scale the panels are drawn at beneath it (FR-048); it embeds the shared screens' geometry (menu, choices, story) |
| `paint` | draws a `DashboardView` or a fault screen on the shared canvas, every icon drawn as shapes in code; the menu, a choice screen and a story page are the shared screens in the dashboard's wording |
| `app` | the run loop: cached frame first, refresh at once and then on the interval, a headline's story on a tap, the menu (change the news feed by category, change the units, About, Licence, close, back), every screen drawn again in the other layout when the tablet turns, a panic becomes a fault screen; the menu, choice and story loops are the shared `screens.Session` |

`Geometry.HeadlineBlocks` is the one division of the headline panel: the
painter draws headline i in block i and the run loop opens the story of the
block tapped, so the two cannot disagree. Landscape gives one column and a
block for every headline the settings ask for; portrait gives two columns,
filled top to bottom then left to right, with only as many rows as keep each
block tall enough for a title and two lines of description (eight headlines,
six while a warning is shown; FR-045). `main` builds one painter per
layout; the run loop reads taps against the geometry of the painter that
drew the screen, so the two cannot disagree.

Every dashboard frame (the dashboard and the fault screen) carries the
banner across its top: the app's name and subtitle from its About, as
About shows them, with the logo at its top left as tall as that text
(the shared `screens.BannerLogo`, FR-048 amendment 1). The panels keep their rectangles in their own
units; the painter draws them through the shared canvas's `Within`, at
`Geometry.Scale` from `Geometry.Origin`, so every shape and every type
size shrinks together and text is set at the smaller size rather than
squeezed. The run loop turns a tap back into the panels' units with
`Geometry.Panels` before reading it against the menu button or a headline
block; a tap on the banner falls above every panel and opens nothing.

### 2.5 Following the tablet's turn (FR-030, FR-043)

AppLoad fixes a surface's size for the life of its connection and refuses a
second connection of another size while the first is open (its source, read
2026-12-21), so the dashboard never changes the surface. With
`supportsRotation` in the manifest, AppLoad reports a rotation code on
connecting and on every turn, then shows the surface turned by that code
while the tablet's own interface turns with the tablet. The dashboard keeps
one 1620 by 2160 surface and draws each frame in the shape the turned
surface has on the screen: landscape for codes 1 and 2, portrait for 0 and
3. `qtfb.Pack` turns the frame against the code; the two turns cancel, so
the picture is upright and fills the screen. Taps come back through the
same mapping (`qtfb.ToFrame`).

`qtfb.Screen` records each code, answers the layout it means through
`Layout()` and signals on `Turns()`. Every wait loop in `app` (the
dashboard, the menu, a story, a choice screen, a fault screen) takes that
signal and draws its own screen again with the painter for the new layout. A
frame drawn just before a turn no longer fits the surface; `Show` refuses it
with a log line. The turn's own signal then brings the redraw.

| Decision | Chosen | Rejected (with the reason) |
|---|---|---|
| How the layout is chosen | the rotation code AppLoad reports | a menu choice that saved the layout and closed the app: rejected, as the layout is not chosen by hand; the accelerometer: lying flat it cannot tell the orientation; AppLoad already knows |
| How the picture turns | one fixed surface, each frame turned against the code | reconnecting with a surface of the new shape: AppLoad refuses it while the first connection is open; closing first races the window's own close (a probe crashed doing it) |
| Turning by hand | removed | a half turn on top of AppLoad's would read upside down |

## 3. One refresh cycle

```
timer (interval from settings; wakes a sleeping tablet, kept awake until the end)
  → Refresher.Refresh       four sources at once; partial failure kept
  → SnapshotStore.Save      the cache survives a restart (NFR-RECOVER-001)
  → ComposeView             strings, local times, bands
  → paint.Dashboard         image.RGBA, the layout's own size
  → qtfb.Screen.Show        pack as RGB565 (117 ms measured by the probe), full update (content refresh mode, set once on opening)
```

A tap on the menu button (its drawing plus a 24 px margin) shows the menu.
"Close InkBoard" ends the loop, after which `main` sends AppLoad the terminate message;
"Back" or a minute without a choice redraws the dashboard as it was. "About"
shows the app's name, logo, author and open source credits; "Licence" shows
the licence page by page (FR-033 amendment 5); Back on either shows the menu
again. "Change
news feed" lists the categories ("My feeds" first when the settings file
lists the user's own, then the built-in catalogue, `feeds.Catalogue`); a tap
lists that category's feeds, the one in use with a heavier border. Tapping a
feed saves it whole (name and address), empties the headline panel and
refreshes at once. Back on a feed list returns to the categories; Back on the
categories changes nothing, as does a minute without a choice on either. The
catalogue reaches the UI through `Deps`, since the UI never imports
infrastructure; every entry was measured with the feed parser and the
article reader before it was listed (FR-042).
"Change units" offers metric or imperial, the one in use with a heavier
border; a choice is saved as the settings file's `units` and the dashboard
is drawn again in it. The readings stay metric in the domain; the
application's `units.go` converts them and names each unit as it composes
the view, so the painter draws whatever marks the view carries.
The fault screens use the same menu; there "Change news feed" and
"Change units" return to the fault screen, since without valid settings
there is no feed list and no file to record units in. A fault
screen follows the tablet's turn like every other screen.

A tap on a headline shows its story page at once with the feed's summary and
"Fetching the full text", then the text and pictures the `article` reader
found, each picture with its caption, split into pages that fit; a picture
never splits across pages. The headline is drawn whole (up to four lines);
one longer than two lines moves the page under it down. Next and Previous move a page. "Back to the dashboard"
returns, as do ten minutes without a tap. A refresh that falls due meanwhile
still runs; the dashboard shows its result on return. With no https link, a
failed fetch or no text on the page, the summary stays with a line saying
why (FR-037). The fetch happens on the run loop, so a tap during it waits for
it: the page, then its pictures together, each at most the 20 s source
timeout. Every picture the page shows is drawn, the BBC's newsletter banners
included, since their markup is the same as a story's photographs.

## 4. Files on the tablet

| Path | What |
|---|---|
| `/home/root/xovi/exthome/appload/inkboard/` | binary, `external.manifest.json`, `icon.png`; replaced by each deploy |
| `<config home>/inkboard/settings.json` | settings; a deploy touches it only when told to |
| `<cache home>/inkboard/snapshot.json` | last good data per source |
| `<cache home>/inkboard/inkboard.log` | the log, capped (NFR-LOG-001) |

The homes come from Go's `os.UserConfigDir` and `os.UserCacheDir`, which on
the tablet are `/home/root/.config` and `/home/root/.cache` when `HOME` is
`/home/root` (measured in an SSH shell; see section 9).

An example settings file with stand-in values is
[settings.example.json](settings.example.json).

## 5. Failure handling

| Situation | Behaviour |
|---|---|
| `QTFB_KEY` missing, screen or font unavailable | logged, exit 1: no window exists to show anything in |
| Settings missing or holding a bad value | a full-screen message naming the file and the field (FR-028); the menu still closes it |
| A source fails | its panel keeps its data; once older than two cycles the panel's outline and the "Updated" line turn red (FR-003, FR-023) |
| No data yet for a panel | "Weather: no data yet" and the like (FR-024) |
| Battery unreadable | "-%" with an empty battery |
| A panic in the loop | logged and shown as a fault screen; the next refresh tries again |
| A panic in a source | recovered on that source's goroutine; logged; the panel is kept |
| AppLoad closes the window | the reader sees the socket close; the loop ends; logged |
| SIGTERM or interrupt | the loop ends; the window is released |

## 6. Testing

See [TESTING.md](TESTING.md) for the gate, the floors and what each suite
proves.

## 7. Build and deploy

See [DEVELOPMENT.md](DEVELOPMENT.md). In short: `VERSION` is the only
version, embedded in the binary from the file itself; `build.ps1` (or
`build.sh` on macOS and Linux) runs the gate, then builds for
`linux/arm64`; `deploy.ps1` (or `deploy.sh`) copies the app folder over
SSH.

## 8. Decisions

| Decision | Chosen | Over | Because |
|---|---|---|---|
| Host | AppLoad app | own full-screen program | the screen goes through DRM with no framebuffer device; AppLoad lends a measured, working surface |
| Language | Go | QML inside AppLoad | pure Go cross-compiles with no CGO |
| Rendering | paint into `image.RGBA`, then pack | drawing straight into RGB565 | golden tests compare plain images; packing is one measured step |
| Rasterising | one rasterizer per shape, sized to the shape | one the size of the frame | the frame-sized version took 27 s for four test frames; per shape, under 1 s |
| Times | Unix instants with local-day aggregation, turned local in the domain | local wall-clock strings | one conversion point (I-3); the tablet's own zone is UTC |
| Redraw | one full update per cycle | partial updates per panel | the whole frame changes every cycle; about 0.5 s every 15 minutes |
| Refresh mode | the content mode, asked for once on opening | AppLoad's default quick UI mode | in the UI mode the panel showed pure green as grey (seen by eye, 2026-12-21) |
| Font | DejaVu Sans, embedded | the bitmap font | scales to any size; redistributable with its notice (in the shared module, `ui/canvas/fonts/LICENSE-DejaVu.txt`) |
| Icons | drawn in code as shapes | image files | no third-party artwork; colours stay in `theme`; the launcher icon is the app's own logo |
| Panel titles | none; an empty panel names itself in its message | titles on every panel | the approved layout has no titles; FR-024 is met in the message |
| Choosing a feed and closing | one menu button opening a menu over the corner of the page | separate controls in the footer | the footer has no room for a second control (measured: the update line and a 100% battery reading fill it; `TestFooterTextClearsTheWidestBattery` holds the gap between them); AppLoad's own close was not reachable from the full-screen window on the tablet |
| Shared code | one sibling module, `remarkablepro-common`, reached by `replace` | copying the code into each app | the newspaper needs the same feeds, story reader, screen client and screens; one copy keeps them from drifting; the dashboard's 20 golden images stayed byte-identical through the move |
| AppLoad rotation | `supportsRotation` in the manifest; each rotation code drives the layout and the packing (section 2.5) | ignoring them | AppLoad 0.6.0 draws an app without it untransformed and sends no turn; with it, AppLoad reports the window's rotation (messages 7 and 8) and turns the surface by it |

## 9. Measured on the tablet

Measured on the first runs:

- AppLoad starts the app with `HOME=/home/root`, so the settings and the log
  are where section 4 says.
- A tap reaches the corner control and opens the menu.
- Without `supportsRotation`, AppLoad draws the qtfb surface upright in the
  tablet's interface and sends no turn: a portrait surface showed as a
  banded box on a landscape screen (photographs, 2026-12-21).
- With it, AppLoad reports a rotation code on connecting (0 at most
  launches; one launch gave 1) and on every turn. A probe keeping one 1620
  by 2160 surface and turning its frame against the code filled the screen
  upright through codes 0, 2, 3, 0, 1 and 0 with no reconnection (probe 3,
  confirmed on the tablet, 2026-12-21). The mapping in `qtfb.ToFrame` is that
  probe's.

- The dashboard itself follows the turn in every direction on that mapping
  (confirmed on the tablet, 2026-12-21).
- The battery falls by about 20% in 4 hours, so about 5% an hour (read on
  the tablet, NFR-BATT-001). That was before the tablet was woken for each
  refresh; it has not been read since.

---

[TESTING.md](TESTING.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
