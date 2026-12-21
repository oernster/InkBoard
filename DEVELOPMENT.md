# Development

Every command is PowerShell, run from the repository root.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| OpenSSH client (`ssh`, `scp`) | deploying to the tablet | built into Windows |
| A reMarkable Paper Pro in developer mode with xovi and AppLoad 0.6.0 | running it | AppLoad's own instructions |

`staticcheck` needs no install: the gate fetches it through `go run`.

## Building

```powershell
.\build.ps1
```

1. Runs `test.ps1` (see [TESTING.md](TESTING.md)); a failure stops the build.
2. Reads `VERSION`.
3. Builds `cmd/dashboard` for `linux/arm64` with `CGO_ENABLED=0`,
   `-trimpath` and `-ldflags "-s -w -X main.version=<VERSION>"` into
   `build\dashboard\dashboard`.
4. Draws the launcher icon with `cmd/genicon` into `build\dashboard\icon.png`.
5. Writes `build\dashboard\external.manifest.json` from
   `appload\external.manifest.json` plus the version.

## Deploying

Close the dashboard on the tablet first; a running binary cannot be
replaced. Then:

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

It copies `build\dashboard` to `/home/root/xovi/exthome/appload/dashboard/`
and never touches the settings file. To upload settings as well, which the
first install needs:

```powershell
.\deploy.ps1 -Tablet <tablet address> -SettingsFile <path to your settings.json>
```

## The settings file

Copy [settings.example.json](settings.example.json) somewhere outside the
repository and fill in your own place. Your location belongs only in that
file and on the tablet, never in the repository (`settings.json` is in
`.gitignore`).

| Key | Meaning |
|---|---|
| `latitude`, `longitude` | decimal degrees |
| `placeName` | shown on the screen, up to 40 characters |
| `timeZone` | an IANA zone such as `Europe/London` |
| `warningRegion` | the Met Office warnings region code as used in its regional RSS address, lower case (for example `se`) |
| `headlineCount` | 5 to 8 |
| `refreshMinutes` | 10 to 60 |
| `lowBatteryPercent` | 0 to 100 |
| `rotation` | 0 (upright) or 180 (half a turn); "Turn the screen" in the menu changes it |
| `feeds` | optional: up to 8 of your own news feeds, each `{"name": "...", "url": "https://..."}` with a different name; they appear under "My feeds" ahead of the built-in catalogue |
| `feed` | optional: the feed in use, `{"name": "...", "url": "https://..."}`; left out, the first of `feeds`, else BBC News top stories; choosing a feed from the menu writes it |

A UK postcode's coordinates can be read from postcodes.io:

```powershell
(Invoke-RestMethod https://api.postcodes.io/postcodes/<postcode>).result | Select-Object latitude, longitude
```

## Running

Open AppLoad on the tablet and start Dashboard. The log is
`/home/root/.cache/remarkablepro-display/dashboard.log`:

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/remarkablepro-display/dashboard.log"
```

There is no way to run it on Windows: the screen exists only inside AppLoad.

## The icon and the fonts

The launcher icon is drawn by `cmd/genicon` at build time from the same code
as the dashboard's partly-cloudy icon, 512 by 512 with a transparent ground
(the size AppLoad's own apps use). DejaVu Sans 2.37 regular and bold are
embedded from `internal/ui/paint/fonts`, with their licence beside them.

## Versioning

`VERSION` holds the only version. The binary receives it through
`-ldflags -X` against `var version` in `cmd/dashboard/main.go` (`-X` cannot
reach a `const`). The build also writes it into the manifest.

## Cutting a release

1. Bump `VERSION`.
2. `.\build.ps1`.
3. Deploy and check it on the tablet.

## Standing rules

- `ui → application → domain ← infrastructure`; `tests/structural` fails on
  a wrong import.
- Colours live in `internal/ui/theme` only; sizes and rectangles in
  `internal/ui/layout`.
- No user data anywhere in the tree: the structural guard fails on a
  postcode or an email address.
- No Go file over 400 lines, none in 381 to 399.
- A deliberate change to the screen means rewriting the golden images and
  looking at them.

---

[ARCHITECTURE.md](ARCHITECTURE.md) · [TESTING.md](TESTING.md)
