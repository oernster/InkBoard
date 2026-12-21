# Architecture

Status: built and gate-green on the development machine. It has not yet run
on the tablet; the first run there settles the items marked unverified in
section 9.

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md) and the approved
screen layout in [LAYOUT-MOCKUP.svg](LAYOUT-MOCKUP.svg).

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`; only `cmd` sees both infrastructure and ui | `tests/structural/structural_test.go` (boundaries) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard (forbidden imports and `time.Now`-style calls) |
| I-3 | Every time shown is turned into the configured zone in one place, `Settings.Local` | `internal/domain/settings_test.go` (`TestLocalFollowsDaylightSaving`); by review elsewhere, no scan |
| I-4 | One home per colour: `internal/ui/theme` | structural guard (colour home); geometry in `ui/layout` and URLs in their adapter are held by review |
| I-5 | No user-specific data in source, tests or docs: no postcode, no email address | structural guard (no user data) |
| I-6 | A failed source never blanks a panel that has data (FR-023) | `internal/application/refresh_test.go` (`TestRefreshKeepsPreviousPanelWhenASourceFails`) |
| I-7 | Once the window is open, every failure reaches the log and the screen | `internal/ui/app/app_test.go` (bad settings, panic, show failure) |
| I-8 | No Go file over 400 lines; none in the 381 to 399 band | structural guard (line counts) |

Every structural guard is also run against a tree holding a planted violation
(`TestEveryGuardBitesOnAPlantedViolation`), so a guard that cannot fail is
caught.

## 2. Layers and packages

Module path `remarkablepro-display` (no account name in the path, per I-5).
One static binary, Go, `CGO_ENABLED=0`, built for `linux/arm64`.

```
cmd/dashboard/                 composition root: builds everything, starts the loop
cmd/genicon/                   draws the launcher icon at build time
internal/domain/               pure model and rules
internal/application/          use cases and the ports they need
internal/infrastructure/       adapters: HTTP sources, sysfs, files, qtfb, log and clock
internal/ui/                   theme, layout, painting, the run loop
tests/structural/              the invariant guards
```

### 2.1 Domain (`internal/domain`)

| Type or rule | Owns |
|---|---|
| `Settings` | validation with one named error per field (FR-028); `Local`, the one zone conversion; `Rotation` and `Flipped` |
| `Weather`, `Current`, `Hour`, `Day` | the forecast; wind direction turned downwind for the arrow |
| `Condition` | WMO code to condition and its text |
| `AirBand`, `UVBand`, `WindBand` | value to band (EAQI, WHO UV, Beaufort-based wind) |
| `MoonPhase`, `MoonLit` | Open-Meteo's phase fraction to a named phase and the lit share |
| `Headline`, `NewestFirst` | newest-first ordering with a limit |
| `Warning`, `WarningLevelFromTitle` | yellow, amber or red from the feed title |
| `FitWords`, `WrapWords` | cutting at a word with an ellipsis (FR-019); wrapping to a line limit |
| `Panel[T]`, `Snapshot` | each panel's data with its fetch time; stale after two intervals (FR-003) |
| `Battery` | low at or below the threshold (FR-021) |

### 2.2 Application (`internal/application`)

Ports, declared here and implemented in infrastructure:

```go
type WeatherSource interface { Weather(ctx, domain.Settings) (domain.Weather, error) }
type AirSource     interface { Air(ctx, domain.Settings) (domain.AirQuality, error) }
type WarningSource interface { Warnings(ctx, region string) ([]domain.Warning, error) }
type NewsSource    interface { Headlines(ctx, url string) ([]domain.Headline, error) }
type ArticleSource interface { Article(ctx, link string) ([]string, error) }
type BatteryReader interface { Battery() (domain.Battery, error) }
type SnapshotStore interface { Load() (domain.Snapshot, error); Save(domain.Snapshot) error }
type SettingsStore interface { Load() (domain.Settings, error); SaveRotation(domain.Rotation) error; SaveFeed(domain.Feed) error }
type Clock         interface { Now() time.Time }
type Logger        interface { Printf(format string, args ...any) }
```

| Use case | Does | Serves |
|---|---|---|
| `Refresher.Refresh` | fetches the four sources at once, each with a 20 s timeout and its own recover; keeps each success with its fetch time, keeps the previous panel on failure, saves the snapshot | FR-022, FR-023, NFR-NET-001/002 |
| `ComposeView` | turns settings, snapshot, battery and the moment into a `DashboardView`: every string formatted, every time local, every band chosen, the temperature axis picked | FR-001 to FR-021, FR-029 |
| `Flip` | turns the rotation and saves it; a failed save still turns the screen | FR-031 |
| `ChooseFeed` | puts a feed in use and saves it, dropping the old feed's headlines so they never appear under the new name; a failed save still changes the feed | FR-040 |
| `ComposeStory` | fetches a story's text; falls back to the feed's summary with the reason when there is no https link, the fetch fails or the page has no text | FR-034, FR-037 |

`DashboardView` is plain data. The painter never formats a reading or
converts a time; it places what it is given.

### 2.3 Infrastructure (`internal/infrastructure`)

| Package | Implements | Notes |
|---|---|---|
| `openmeteo` | `WeatherSource`, `AirSource` | `wind_speed_unit=kmh`; `timezone=<zone>` so daily figures follow local days; `timeformat=unixtime` so every time is an instant (I-3); mismatched arrays refused |
| `feeds` | `NewsSource` (the feed in use), `WarningSource` (Met Office regional), the built-in `Catalogue` | one RSS parser for both; an empty channel is "no warnings"; each headline keeps its link; `DefaultFeed` is the catalogue's first, BBC News top stories |
| `article` | `ArticleSource` | reads a story's paragraphs from its page inside `<article>`: the `data-block="text"` and `subheadline` blocks measured on BBC pages, else every paragraph outside a figure, aside or nav; a page capped at 4 MiB |
| `sysfs` | `BatteryReader` | `max1726x_battery/capacity`; `max77963-charger/online`, absent meaning not charging |
| `filestore` | `SettingsStore`, `SnapshotStore` | JSON written through a temporary file and a rename; `SaveRotation` keeps every other key; the cache carries a format number |
| `qtfb` | the screen | portable: a 2160 by 1620 surface asked for through custom initialize, the frame packed upright or half a turn into RGB565, taps turned back, the wire messages; Linux only: socket, shared memory, the reader goroutine |
| `runtime` | `Clock`, `Logger` | the only `time.Now`; a log capped at 512 KiB with one older copy; `KeepStderr` points standard error at the log |

Every HTTP adapter shares one `http.Client` made in the composition root,
with the system certificate pool (measured present on the tablet) and the
20 s timeout. Every response body is read through a size cap.

### 2.4 UI (`internal/ui`)

| Package | Does |
|---|---|
| `theme` | the palette and the colour roles; nothing else defines a colour (I-4) |
| `layout` | panel rectangles for the 2160 by 1620 frame and every text size |
| `paint` | draws a `DashboardView`, a story page, the menu, a choice screen, a fault screen or the launcher icon: DejaVu Sans embedded, every icon drawn as shapes in code |
| `app` | the run loop: cached frame first, refresh at once and then on the interval, a headline's story on a tap, the menu (turn the screen, change the news feed by category, close, back), a panic becomes a fault screen |

`layout.HeadlineBlocks` is the one division of the headline panel: the
painter draws headline i in block i and the run loop opens the story of the
block tapped, so the two cannot disagree.

## 3. One refresh cycle

```
timer (interval from settings)
  → Refresher.Refresh       four sources at once; partial failure kept
  → SnapshotStore.Save      the cache survives a restart (NFR-RECOVER-001)
  → ComposeView             strings, local times, bands
  → paint.Dashboard         image.RGBA, 2160 by 1620
  → qtfb.Screen.Show        pack as RGB565 (117 ms measured by the probe), full update
```

A tap on the menu button (its drawing plus a 24 px margin) shows the menu.
"Turn the screen" turns it and saves the rotation; "Close the dashboard"
ends the loop, after which `main` sends AppLoad the terminate message;
"Back" or a minute without a choice redraws the dashboard as it was. "Change
news feed" lists the categories ("My feeds" first when the settings file
lists the owner's own, then the built-in catalogue, `feeds.Catalogue`); a tap
lists that category's feeds, the one in use with a heavier border. Tapping a
feed saves it whole (name and address), empties the headline panel and
refreshes at once. Back on a feed list returns to the categories; Back on the
categories changes nothing, as does a minute without a choice on either. The
catalogue reaches the UI through `Deps`, since the UI never imports
infrastructure; every entry was measured with the feed parser and the
article reader before it was listed (FR-042).
The fault screens use the same menu; there "Change news feed" returns to the
fault screen, since without valid settings there is no feed list.

A tap on a headline shows its story page at once with the feed's summary and
"Fetching the full text", then the text the `article` reader found, split
into pages that fit. Next and Previous move a page. "Back to the dashboard"
returns, as do ten minutes without a tap. A refresh that falls due meanwhile
still runs; the dashboard shows its result on return. With no https link, a
failed fetch or no text on the page, the summary stays with a line saying
why (FR-037). The fetch happens on the run loop, so a tap during it waits for
it, at most the 20 s source timeout.

## 4. Files on the tablet

| Path | What |
|---|---|
| `/home/root/xovi/exthome/appload/dashboard/` | binary, `external.manifest.json`, `icon.png`; replaced by each deploy |
| `<config home>/remarkablepro-display/settings.json` | settings; a deploy touches it only when told to |
| `<cache home>/remarkablepro-display/snapshot.json` | last good data per source |
| `<cache home>/remarkablepro-display/dashboard.log` | the log, capped (NFR-LOG-001) |

The homes come from Go's `os.UserConfigDir` and `os.UserCacheDir`, which on
the tablet are `/home/root/.config` and `/home/root/.cache` when `HOME` is
`/home/root` (measured in an SSH shell; see section 9).

An example settings file with stand-in values is
[settings.example.json](settings.example.json).

## 5. Failure handling

| Situation | Behaviour |
|---|---|
| `QTFB_KEY` missing, screen or font unavailable | logged, exit 1: no window exists to show anything in |
| Settings missing or holding a bad value | a full-screen message naming the file and the field (FR-028); the menu still turns or closes it |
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
version; `build.ps1` runs the gate, then builds for `linux/arm64` with the
version passed by `-ldflags -X` to a `var`; `deploy.ps1` copies the app
folder over SSH.

## 8. Decisions

| Decision | Chosen | Over | Because |
|---|---|---|---|
| Host | AppLoad app | own full-screen program | the screen goes through DRM with no framebuffer device; AppLoad lends a measured, working surface |
| Language | Go | QML inside AppLoad | pure Go cross-compiles with no CGO |
| Rendering | paint into `image.RGBA`, then pack | drawing straight into RGB565 | golden tests compare plain images; packing is one measured step |
| Rasterising | one rasterizer per shape, sized to the shape | one the size of the frame | the frame-sized version took 27 s for four test frames; per shape, under 1 s |
| Times | Unix instants with local-day aggregation, turned local in the domain | local wall-clock strings | one conversion point (I-3); the tablet's own zone is UTC |
| Redraw | one full update per cycle | partial updates per panel | the whole frame changes every cycle; about 0.5 s every 15 minutes |
| Font | DejaVu Sans, embedded | the bitmap font | scales to any size; redistributable with its notice (`internal/ui/paint/fonts/LICENSE-DejaVu.txt`) |
| Icons | drawn in code as shapes | image files | no third-party artwork; colours stay in `theme`; the launcher icon comes from the same code |
| Panel titles | none; an empty panel names itself in its message | titles on every panel | the approved layout has no titles; FR-024 is met in the message |
| Turning and closing | one menu button opening a full-screen menu | separate controls in the footer | the footer has no room for a second control (measured: the update line and a 100% battery reading fill it; `TestFooterTextClearsTheWidestBattery` holds the gap between them); AppLoad's own close was not reachable from the full-screen window on the tablet |
| AppLoad rotation | `supportsRotation` in the manifest; rotation messages logged | ignoring them | AppLoad 0.6.0 draws an app without it untransformed; with it, AppLoad reports the window's rotation (messages 7 and 8) |

## 9. Measured on the tablet; still open

Measured on the first runs:

- AppLoad starts the app with `HOME=/home/root`, so the settings and the log
  are where section 4 says.
- A tap reaches the corner control: the saved rotation changed when it was
  tapped.
- AppLoad draws the qtfb surface upright in the tablet's interface: a
  portrait surface showed as a portrait box on a landscape screen
  (photographs, 2026-12-21). The surface is therefore landscape.
- With `supportsRotation`, AppLoad reported rotation 0 on connecting.

Still open:

- How the picture sits against the way the tablet is held, which decides
  whether the app should follow AppLoad's rotation by itself.
- The battery drain over a day (NFR-BATT-001).

---

[TESTING.md](TESTING.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
