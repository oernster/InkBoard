# Testing

## Before the first run

On Windows, allow Go's build folder in the anti-virus: a quarantined test
binary reports "ok" having run nothing. `go env GOCACHE` and
`go env GOTMPDIR` name the folders (an empty `GOTMPDIR` means the system
temporary folder).

## The gate

```powershell
.\test.ps1
```

It runs these in order, stopping at the first failure:

1. `gofmt -l` over `cmd`, `internal` and `tests`: nothing may be listed.
2. `go vet ./...` on this machine.
3. `go vet ./...` for `linux/arm64`, the tablet, so the Linux-only qtfb
   client and `KeepStderr` are checked too.
4. `staticcheck` (fetched through `go run` on first use).
5. `go test ./...`: every suite.
6. Coverage of the domain and application layers, failing below the floor
   and naming every function short of it.

Read the exit code, never the text: `$LASTEXITCODE` is 0 when every step
passed. `build.ps1` runs the gate first and builds nothing if it fails.

### The coverage floors

| Layer | Floor | Why |
|---|---|---|
| domain | 100% | pure rules; nothing stops a test reaching every line |
| application | 100% | every port has a hand-written fake |
| infrastructure | none | the Linux socket and shared memory cannot run here; error paths such as a failing `fsync` cannot be produced on demand |
| ui | none | `paint` and `app` are tested in full on behaviour; `theme` and `layout` are values |

The domain and application floors were proved by planting an untested
function in the domain: the gate failed at 99.5% and named it.

## What the tests prove

### The rules are right

Table tests in `internal/domain` cover every band edge (a value on a bound
belongs to the lower band), the moon's phase names and lit share, word
cutting and wrapping, staleness and daylight saving in `Settings.Local`.

### The use cases hold under failure

`internal/application` drives `Refresh` with fakes that fail, panic or fail
to save: a failed source keeps its old panel and time; a panicking source is
recovered; a save failure is logged. `ComposeView` is checked field by field
in a zone an hour off UTC, so a missed conversion shows.

### The adapters read the real formats

`openmeteo` parses responses recorded from the live API (in `testdata`);
`feeds` parses documents with the structure of the live BBC and Met Office
feeds. It also holds the built-in catalogue to what the screens can show (every
address https, no name twice, no more categories or feeds than one screen
holds); whether each catalogue feed is still live is measured by hand, since
the suite never touches the network. `article` reads pages built with the
block structure measured on BBC
article pages, a page with only plain paragraphs and pages with no article
(sample text, never a copied story); `filestore` and `sysfs` work in
temporary folders. `qtfb` proves the
rotation both ways round, the RGB565 packing, the inverse used for taps and
that an init reply asking for an absurd amount of shared memory is refused.

### The screen looks as approved

`internal/ui/paint` paints fixed views and compares them pixel by pixel with
the PNGs in `testdata`: a full dashboard, a stale one with eight headlines and
no warning, an empty one, the fault screen, the menu, the feed categories at
their fullest, a feed list with a name too long for its button, a story's
first, middle and last pages, a story showing only its summary and the
launcher icon. The menu's and the story page's tests also check that every
label fits its button; the choice screens' test checks that the grid holds
the most choices the rules allow, inside the frame with no button
overlapping another; another checks that the footer's update line never reaches the
battery. Partly
transparent pixels may differ by one step in 256, the rounding PNG's storage
adds; anything else fails. After a deliberate change, rewrite them and look
at them before keeping them:

```powershell
go test ./internal/ui/paint/ -run Golden -update
```

### The run loop never goes quiet

`internal/ui/app` runs the loop against a fake screen and painter: the cached
frame comes first, then a refresh at once and then on the interval; the menu
turns and saves, changes the news feed by category (saving it, emptying the
headlines and refreshing at once; Back stepping out one screen at a time), closes the run, goes back on Back or after a minute and
ignores taps outside its buttons, on the dashboard and on a fault screen; a
tapped headline opens its story, which pages forward and back within its
pages, falls back to its summary with a logged reason, returns on Back or
after ten minutes and lets a refresh run meanwhile; a panic gives a fault
screen and a log line.

### The structure holds

`tests/structural` checks layer direction, domain purity, the colour home,
that no postcode or email address is anywhere in the tree and the file length
cap. Each check is also run on a planted violation and must fail.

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

The panel itself, the menu, legibility at arm's length and battery drain are
checked on the tablet in a real build.

---

[ARCHITECTURE.md](ARCHITECTURE.md) · [DEVELOPMENT.md](DEVELOPMENT.md)
