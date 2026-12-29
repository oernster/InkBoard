# Development

How to build the dashboard from source and put it on a tablet. Every command
is PowerShell, run from the repository root unless it says otherwise.
Every script also has a twin for macOS and Linux, run from a terminal:
`test.sh`, `build.sh`, `deploy.sh <tablet address> [settings file]` and
`common.sh --check`. Each runs the same steps as its `.ps1` and builds the
same binary; the shared module's `gate.sh`, `build-app.sh` and
`deploy-app.sh` hold them.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`, `ssh-keygen`) | deploying to the tablet | built into Windows |
| A reMarkable Paper Pro in developer mode with xovi and AppLoad 0.6.0 | running it | the shared module's [SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md) |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network.

## Getting the source

```powershell
git clone https://github.com/oernster/InkBoard.git
```

```powershell
Set-Location InkBoard
```

The dashboard builds against the shared module, `remarkablepro-common`, which
`go.mod` reaches through a `replace` directive pointing at
`../reMarkablePro-common`. Its gate, build and deploy scripts live there
too. Nothing needs cloning by hand: `build.ps1`, `test.ps1` and `deploy.ps1`
each run `common.ps1` first. When the folder is missing, it clones the
module there from the same GitHub account as this repository's `origin`.
A copy already there is used as it is; update it yourself:

```powershell
git -C ..\reMarkablePro-common pull
```

`.\common.ps1 -Check` prints the address it would clone from and asks the
server whether it exists, without cloning.

## Preparing the tablet (once)

The shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
covers it step by step:

1. developer mode, which erases the tablet;
2. the root password in its settings;
3. the first SSH over USB at `10.11.99.1`;
4. an SSH key (so the scripts never ask for a password) and how to keep it;
5. SSH over Wi-Fi with `rm-ssh-over-wlan on` and a fixed address;
6. xovi and AppLoad.

Afterwards this must answer `aarch64` with no password:

```powershell
ssh root@<tablet address> "uname -m"
```

## The settings file

Copy [settings.example.json](settings.example.json) somewhere outside the
repository, then fill in your own place with the place lookup below. Your
location belongs only in that file and on the tablet, never in the
repository (`settings.json` is in `.gitignore`).

| Key | Meaning |
|---|---|
| `latitude`, `longitude` | decimal degrees |
| `placeName` | shown on the screen, up to 40 characters |
| `timeZone` | an IANA zone such as `Europe/London` |
| `warnings` | optional: where warnings come from, `metoffice`, `nws` (the US National Weather Service) or `none`; left out, `metoffice` |
| `warningRegion` | for `metoffice` only: the Met Office warnings region code as used in its regional RSS address, lower case (for example `se`) |
| `units` | optional: `metric` (°C, km/h, hPa) or `imperial` (°F, mph, inHg); left out, `metric`; the menu's Change units writes it |
| `headlineCount` | 5 to 8; the landscape layout shows this many, the portrait layout as many as fit |
| `refreshMinutes` | 10 to 60 |
| `lowBatteryPercent` | 0 to 100 |
| `feeds` | optional: up to 8 of your own news feeds, each `{"name": "...", "url": "https://..."}` with a different name; they appear under "My feeds" ahead of the built-in catalogue |
| `feed` | optional: the feed in use, `{"name": "...", "url": "https://..."}`; left out, the first of `feeds`, else BBC News top stories; choosing a feed from the menu writes it |

There is no setting for the layout or the angle: both follow the way the
tablet is held. A `rotation` or `layout` key left by an earlier version is
ignored.

### Finding your place

`cmd/place` looks a place up on the computer and writes `latitude`,
`longitude`, `placeName`, `timeZone`, `warnings` and `warningRegion` into
the settings file, keeping every other key. Give it one of a postcode
with its country, a place name or coordinates:

```powershell
go run ./cmd/place -settings <path to your settings.json> -country gb -postcode "<postcode>"
```

```powershell
go run ./cmd/place -settings <path to your settings.json> -country us -postcode <ZIP code>
```

```powershell
go run ./cmd/place -settings <path to your settings.json> -name "<town>"
```

```powershell
go run ./cmd/place -settings <path to your settings.json> -lat <latitude> -lon <longitude> -label "<name to show>"
```

- A UK postcode is read from postcodes.io; another country's (`-country`
  takes its two-letter code, such as `de` or `fr`) from Zippopotam.us; a
  name from Open-Meteo's place search. The time zone comes from
  Open-Meteo for the coordinates found.
- Warnings follow the country: the Met Office and its region in the UK,
  the National Weather Service in the US, none elsewhere. Coordinates
  carry no country, so add `-country gb` or `-country us` to them for
  warnings.
- `-country` with `-name` looks in that country alone.
- When several places match, they are listed by number; nothing is
  written; run it again with `-pick <number>`.
- `-label` replaces the name found; the screen takes up to 40 characters.
- A place in Scotland gets its Met Office region from its council area.
  `-region` overrides it; should a council area ever be unknown, the
  command lists the six regions to choose from.
- Nothing is written unless the lookup succeeds. The postcode or name
  typed goes to those services from the computer, once. The tablet sends
  its coordinates and time zone to Open-Meteo, its coordinates to the
  National Weather Service for a US place and its warnings region to the
  Met Office for a UK one.

A wrong or missing value does not stop the app: the screen names the
setting and the file instead of showing weather.

## Building

```powershell
.\build.ps1
```

It takes about a minute. The steps are the shared module's
`build-app.ps1`, the one every reMarkablePro app runs; `deploy.ps1` likewise
runs its `deploy-app.ps1`. In order, it:

1. Runs `test.ps1` (see [TESTING.md](TESTING.md)); a failure stops the build
   with "The gate failed; nothing was built."
2. Reads `VERSION`.
3. Empties `build\inkboard`.
4. Builds `cmd/inkboard` for `linux/arm64` with `CGO_ENABLED=0`,
   `-trimpath` and `-ldflags "-s -w"` into
   `build\inkboard\inkboard`.
5. Scales the logo into the launcher icon with `cmd/genicon`, writing
   `build\inkboard\icon.png`.
6. Writes `build\inkboard\external.manifest.json` from
   `appload\external.manifest.json` plus the version.
7. Lists the three files and prints "Built inkboard <VERSION> in <folder>".

Check it worked by the exit code, not the text:

```powershell
.\build.ps1; "BUILD=$LASTEXITCODE"
```

## Deploying

A running binary cannot be replaced, so close the dashboard first, either
from its own menu (Close InkBoard) or over SSH:

```powershell
ssh root@<tablet address> 'pidof inkboard && kill $(pidof inkboard) || echo not running'
```

The app logs "inkboard stopping" when it closes. Then copy the
build across:

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

The computer must be online, even with the tablet on its cable: `deploy.ps1` reads the list of published
versions first and refuses a build later than the published one.

It copies the three files in `build\inkboard` to
`/home/root/xovi/exthome/appload/inkboard/`, marks the binary executable and
never touches the settings file. The first install also needs the settings,
which `-SettingsFile` uploads to
`/home/root/.config/inkboard/settings.json`:

```powershell
.\deploy.ps1 -Tablet <tablet address> -SettingsFile <path to your settings.json>
```

Pass `-SettingsFile` again only to replace the settings; it overwrites the
file on the tablet, including the feed chosen from the menu.

To be sure the tablet runs what you built, compare the two hashes:

```powershell
(Get-FileHash build\inkboard\inkboard).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/inkboard/inkboard"
```

Then open AppLoad on the tablet and start InkBoard.

## Updating

Close InkBoard, build, deploy without `-SettingsFile`, start it again.
The settings and the cached data stay where they are, so the screen comes back
with the last good data before the first refresh lands.

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad.
On the tablet the log is
`/home/root/.cache/inkboard/inkboard.log`. At start a log over
512 KiB moves aside to `inkboard.log.1`, so at most two exist:

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/inkboard/inkboard.log"
```

Each run starts with "inkboard <version> starting" and ends with
"inkboard stopping"; every failed fetch, save or story is
logged with its reason.

## Removing it

These delete the app, then its settings, cache and log, from the tablet.
They cannot be undone; keep a copy of your settings first if you want them.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/inkboard"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/inkboard /home/root/.cache/inkboard"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address, try `ssh root@<tablet address>` |
| "Copying the app failed (is InkBoard still open on the tablet?)." | the binary is in use | close the dashboard, deploy again |
| "Nothing built yet: run .\build.ps1 first." | `build\inkboard` is empty | build first |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |
| The dashboard shows a settings fault | a value in the settings file is missing or out of range | the screen names the key; fix it and deploy with `-SettingsFile` |

## The README pictures

`cmd/screenshot` fetches every source once for the place in a settings file
(with the app's own adapters), then draws both layouts with the app's own
painter into `docs\inkboard-landscape.png` and `docs\inkboard-portrait.png`.
The battery reads as unknown, since a computer has none:

```powershell
go run ./cmd/screenshot -settings <path to a settings.json> -out docs
```

The pictures name nobody. Choose a feed for the settings file whose stories
name no person, in the headline or the text beneath it (a business or
science feed often does; a news feed rarely does). Look at every line before
committing a picture: it is live news, so the feed that worked last time may
not work today.

## The icon and the fonts

The launcher icon is the app's logo, `assets/app-icon.png`, scaled by
`cmd/genicon` at build time to 512 by 512 (the size AppLoad's own apps use,
`screens.IconSize`) with its transparency kept; the shared
`genicon.FromLogo` refuses a logo smaller than that rather than blur it. DejaVu Sans 2.37 regular and bold are
embedded from the shared module's `ui/canvas/fonts`, with their licence
beside them.

## The news feed catalogue

The built-in feeds live in the shared module, in
`infrastructure/feeds/catalogue.go`, so the newspaper app lists the same. A
feed goes in only after it has been measured with the app's own feed parser
and article reader: its headlines must come with links and the text of its
first story must be found (FR-042). The catalogue test holds the rest: every
address https, no name twice, no more categories or feeds than one screen
shows.

## Versioning

`VERSION` holds the only version. `files.go` embeds it, so About, the
log's first line and a `go run` all read the same file with no build
step between; the build also writes it into the manifest.

## Cutting a release

1. `.\build.ps1` while `VERSION` still holds the published version; read the exit code.
2. Deploy and check the change on the tablet. `deploy.ps1` refuses a version later than the
   published one, so a tablet is never ahead of what is released.
3. Bump `VERSION`. Write the release notes in `NOTES.md` (kept out of git) and add the release
   to the top of `docs/whats-new.html`, with no date.
4. `.\build.ps1` again and read the exit code.
5. Commit, tag and push.
6. Release the tag on GitHub with the app's install package, which InkFoundry's `cmd/package`
   makes from the build.

InkFoundry offers the version once it is on
[the published list](https://paperdev.ink/inkfoundry/catalogue.json), which picks up a release by
itself.

## Standing rules

- `ui → application → domain ← infrastructure`; `tests/structural` fails on
  a wrong import.
- Colours live in `internal/ui/theme` only; sizes and rectangles in
  `internal/ui/layout`, one `Geometry` per layout. A change to the screen is
  made in both layouts; each is then checked by eye.
- No user data anywhere in the tree: the structural guard fails on a
  postcode or an email address.
- No Go file over 400 lines, none in 381 to 399.
- A deliberate change to the screen means rewriting the golden images with
  `go test ./internal/ui/paint/ -update` and looking at every one changed.

---

[ARCHITECTURE.md](ARCHITECTURE.md) · [TESTING.md](TESTING.md)
