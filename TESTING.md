# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

The code shared with the newspaper app (feeds, the story reader, the screen
client, the canvas and the menu, choice and story screens) is tested in its
own repository, `remarkablepro-common`, with its own gate; this suite tests
how the dashboard uses it. Run both after changing the shared module.

## The gate

```powershell
.\test.ps1
```

On macOS and Linux, `./test.sh` runs the same gate through `gate.sh`.

`test.ps1` runs the shared module's `gate.ps1` over this tree, the gate
every reMarkablePro repository runs. The formatting is
checked first and stops it; the rest run at the same time, each told in this
order. Any failure fails the gate:

1. `gofmt -l` over `cmd`, `internal` and `tests`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet, so every Linux-only path
   the dashboard compiles is checked too.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor or where a
   statement was run by no test; it names each.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed. `build.ps1` runs the gate first and builds nothing if it fails.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| domain | 100% | pure rules; nothing stops a test reaching every line |
| application | 100% | every port has a hand-written fake |
| infrastructure | none | error paths such as a failing `fsync` cannot be produced on demand |
| ui | none | `paint` and `app` are tested in full on behaviour; `theme` is values; `layout` is tested on its geometry (100% measured) |

The domain and application floors were proved by planting an untested
function in the domain: the gate failed at 99.5% and named it.

## What the tests prove

### The rules are right

Table tests in `internal/domain` cover every band edge (a value on a bound
belongs to the lower band), the moon's phase names and lit share, word
staleness, the warning levels from a title or a US severity, the Met
Office region for each measured postcodes.io region and country, the
warnings each country gets and daylight saving in `Settings.Local`.

### The use cases hold under failure

`internal/application` drives `Refresh` with fakes that fail, panic or fail
to save: a failed source keeps its old panel and time; a panicking source is
recovered; a save failure is logged. `ComposeView` is checked field by field
in a zone an hour off UTC, so a missed conversion shows. `WarningsBy` and
the credits are checked for each warnings provider. `place.Find` runs the
requirements' worked examples against fakes answering what the services
answered for the same public sample places, plus every refusal: several
matches, a pick out of range, a name too long, a Scottish council area no
table holds. The domain suite holds the Scottish table to all 32 council
areas, each in a region the refusal offers.

### The adapters read the real formats

`openmeteo` parses responses recorded from the live API (in `testdata`);
`metoffice` parses documents with the structure of the live Met Office
warnings feed, an empty channel being no warnings; `nws`, `postcodesio`,
`zippopotam` and the place search parse answers with the shape measured
from each live service, a 404 reading as no such place; `filestore` and `sysfs`
work in temporary folders. The feed parser, the catalogue, the story reader,
the screen client and the atomic write are the shared module's and are
proved there.

### The screen looks as approved

`internal/ui/paint` paints fixed views and compares them pixel by pixel with
the PNGs in `testdata`: a full dashboard, a stale one with eight headlines and
no warning, an empty one, the fault screen, the menu, the feed categories at
their fullest, a feed list with a name too long for its button, a story's
first, middle and last pages, a story showing only its summary, a story
opening with a picture and its caption, the units choice, a dashboard in
imperial units; then the portrait layout: a dashboard with eight headlines, one
with a warning and six, an empty one, the fault screen, the menu, the feed
categories, a story's first and last pages under a three-line headline,
a story with a picture and a dashboard in imperial units. The menu's and the story page's tests also check, in both layouts, that
every label fits its button, as does each units choice with all its marks; the choice screens' test checks that the grid holds
the most choices the rules allow, inside the frame with no button
overlapping another; another checks that the footer's update line never reaches the
battery. Every dashboard image carries the feed's name on the headline
panel's border (FR-046) and each other panel's source on its own (FR-047);
the images failed when those labels were first drawn. The current
conditions panel is also checked at its extremes: a cold temperature ends
clear of the widest weather icon, which is itself checked against the reach
the layout allows; the UV row beside the maximum and minimum stays inside the
panel for every band, after the widest maximum and minimum and after none,
clear of the index, the pressure and the condition; each band's text colour
clears the large-text contrast minimum. The forecast row is checked with
its widest values, "104°F" and "-20°C": each fits half its day's column
at no less than 36 px, the columns clear of the border, while values that
fit keep 52 px (FR-015 Amendment 1). The chart's rain scale reads 0%, 50%
and 100% on the lines the bars reach, "100%" fits between the plot and
the border, the two keys keep 40 px apart and no two hour labels drawn
come within 20 px of each other, in both layouts (FR-013 Amendment 3).
Every drawn pixel of each scale and key is exactly the colour of the line or
bars it names (FR-013 Amendment 4). The hour labels fall on one even
spacing, the tightest that fits: every two hours in landscape, three in
portrait (FR-013 Amendment 5). Every width check measures on the frame the
dashboard is drawn on, through its scaled view, since text measured on a
plain canvas reads a few pixels narrower. Each check was seen to
fail with its rule broken. A test was seen to fail with the label left
undrawn; another failed with the name left out of the view. Partly
transparent pixels may differ by one step in 256, the rounding PNG's storage
adds; anything else fails. The check is the shared module's `testkit.Golden`,
the one the newspaper uses. After a deliberate change, rewrite them and look
at them before keeping them:

```powershell
go test ./internal/ui/paint/ -run Golden -update
```

### Both layouts fit

`internal/ui/layout` checks each geometry: every panel inside the frame with
none overlapping another, the menu control inside the footer; also the
portrait headline panel holding eight headlines with no warning and six
with one, each block tall enough for a title and two lines of description
(FR-045). The menu buttons, story areas and choice buttons are the shared
screens' geometry and are checked in the shared module.

### The run loop never goes quiet

`internal/ui/app` runs the loop against the shared fake screen
(`testkit.Screen`) and a fake painter: the cached
frame comes first, then a refresh at once and then on the interval; the menu
changes the news feed by category (saving it, emptying the headlines and
refreshing at once; Back stepping out one screen at a time), changes the
units (saving them and drawing again; Back saving nothing), closes the run,
goes back on Back or after a minute and ignores taps outside its buttons, on
the dashboard and on a fault screen; a tapped headline opens its story,
which pages forward and back within its pages, falls back to its summary
with a logged reason, returns on Back or after ten minutes and lets a
refresh run meanwhile; held portrait from the start, taps are read against
the portrait geometry; a panic gives a fault screen and a log line. The turn
tests turn the fake screen while each screen shows (the dashboard, the menu,
a story, a choice screen and a fault screen) and check that it is drawn
again in the new layout and that the next tap is read against it; the
dashboard shows the new layout's own number of headlines and a story keeps
its page or the last it still has. A turn no wait loop takes fails the test
after half a minute rather than hanging. The menu, choice and story loops are
the shared module's `screens.Session`, so these tests drive the shared code
through the dashboard.

### The structure holds

`tests/stalled` runs the real adapters against a server that takes each
request and never finishes answering, silent or half way through: each
request, a story's page and pictures included, gives up after exactly 20 s;
a refresh with every source stalled ends after 20 s too, the last readings
kept (NFR-NET-002). The clock is `testing/synctest`'s, so nothing waits.

`tests/structural` runs the shared module's guards (`archtest`) over this
tree: layer direction across both modules, domain purity, the colour home,
that no postcode or email address is anywhere in the tree and the file length
cap. Each guard is run on a planted violation in the shared module's own
tests and must fail there; a domain file here importing the shared screen
client was also seen to fail this suite.

## What the tests never do

They never reach the network, the tablet, a real qtfb socket or the clock.

## Running part of the suite

```powershell
go test ./internal/domain/...
```

```powershell
go test -race ./internal/ui/app/
```

## Checked by hand

The dashboard is also checked on the tablet in a real build.

---

[ARCHITECTURE.md](ARCHITECTURE.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
