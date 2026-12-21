# Development

How to build the dashboard from source and put it on a tablet. Every command
is PowerShell, run from the repository root unless it says otherwise.

## Tools

| Tool | For | Where |
|---|---|---|
| Go 1.26 | building and testing | https://go.dev/dl/ |
| Git | getting the source | https://git-scm.com/ |
| OpenSSH client (`ssh`, `scp`, `ssh-keygen`) | deploying to the tablet | built into Windows |
| A reMarkable Paper Pro in developer mode with xovi and AppLoad 0.6.0 | running it | reMarkable's developer mode guide, then the xovi and AppLoad projects' own instructions |

`staticcheck` needs no install: the gate fetches it through `go run` the first
time, so that first run needs the network.

## Getting the source

The dashboard builds against the shared module, `remarkablepro-common`, which
`go.mod` reaches through a `replace` directive pointing at
`../reMarkablePro-common`. Clone both into the same folder:

```powershell
git clone https://github.com/oernster/reMarkablePro-common.git
```

```powershell
git clone https://github.com/oernster/reMarkablePro-dashboard.git
```

```powershell
Set-Location reMarkablePro-dashboard
```

## Preparing the tablet (once)

1. Put the tablet in developer mode and install xovi plus AppLoad, following
   their own instructions. AppLoad's apps live in
   `/home/root/xovi/exthome/appload/`, one folder each.
2. Connect it to the same network as this machine and note its address.
3. Let this machine in by key rather than password, so the scripts never
   stop to ask. Make a key if you have none (press Enter at each question):

   ```powershell
   ssh-keygen -t ed25519
   ```

   Then add it to the tablet, typing the tablet's root password this once:

   ```powershell
   Get-Content $env:USERPROFILE\.ssh\id_ed25519.pub | ssh root@<tablet address> "mkdir -p /home/root/.ssh && cat >> /home/root/.ssh/authorized_keys"
   ```

4. Check that a command now runs with no password:

   ```powershell
   ssh root@<tablet address> "uname -m"
   ```

   It answers `aarch64`.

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
| `headlineCount` | 5 to 8; the landscape layout shows this many, the portrait layout as many as fit |
| `refreshMinutes` | 10 to 60 |
| `lowBatteryPercent` | 0 to 100 |
| `feeds` | optional: up to 8 of your own news feeds, each `{"name": "...", "url": "https://..."}` with a different name; they appear under "My feeds" ahead of the built-in catalogue |
| `feed` | optional: the feed in use, `{"name": "...", "url": "https://..."}`; left out, the first of `feeds`, else BBC News top stories; choosing a feed from the menu writes it |

There is no setting for the layout or the angle: both follow the way the
tablet is held. A `rotation` or `layout` key left by an earlier version is
ignored.

A UK postcode's coordinates can be read from postcodes.io:

```powershell
(Invoke-RestMethod https://api.postcodes.io/postcodes/<postcode>).result | Select-Object latitude, longitude
```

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
3. Empties `build\dashboard`.
4. Builds `cmd/dashboard` for `linux/arm64` with `CGO_ENABLED=0`,
   `-trimpath` and `-ldflags "-s -w -X main.version=<VERSION>"` into
   `build\dashboard\dashboard`.
5. Draws the launcher icon with `cmd/genicon` into `build\dashboard\icon.png`.
6. Writes `build\dashboard\external.manifest.json` from
   `appload\external.manifest.json` plus the version.
7. Lists the three files and prints "Built dashboard <VERSION> in <folder>".

Check it worked by the exit code, not the text:

```powershell
.\build.ps1; "BUILD=$LASTEXITCODE"
```

## Deploying

A running binary cannot be replaced, so close the dashboard first, either
from its own menu (Close the dashboard) or over SSH:

```powershell
ssh root@<tablet address> 'pidof dashboard && kill $(pidof dashboard) || echo not running'
```

The app logs "remarkablepro-display stopping" when it closes. Then copy the
build across:

```powershell
.\deploy.ps1 -Tablet <tablet address>
```

It copies the three files in `build\dashboard` to
`/home/root/xovi/exthome/appload/dashboard/`, marks the binary executable and
never touches the settings file. The first install also needs the settings,
which `-SettingsFile` uploads to
`/home/root/.config/remarkablepro-display/settings.json`:

```powershell
.\deploy.ps1 -Tablet <tablet address> -SettingsFile <path to your settings.json>
```

Pass `-SettingsFile` again only to replace the settings; it overwrites the
file on the tablet, including the feed chosen from the menu.

To be sure the tablet runs what you built, compare the two hashes:

```powershell
(Get-FileHash build\dashboard\dashboard).Hash.ToLower()
```

```powershell
ssh root@<tablet address> "sha256sum /home/root/xovi/exthome/appload/dashboard/dashboard"
```

Then open AppLoad on the tablet and start Dashboard.

## Updating

Close the dashboard, build, deploy without `-SettingsFile`, start it again.
The settings and the cached data stay where they are, so the screen comes back
with the last good data before the first refresh lands.

## Running and the log

There is no way to run it on Windows: the screen exists only inside AppLoad.
On the tablet the log is
`/home/root/.cache/remarkablepro-display/dashboard.log`. At start a log over
512 KiB moves aside to `dashboard.log.1`, so at most two exist:

```powershell
ssh root@<tablet address> "tail -n 40 /home/root/.cache/remarkablepro-display/dashboard.log"
```

Each run starts with "remarkablepro-display <version> starting" and ends with
"remarkablepro-display stopping"; every failed fetch, save or story is
logged with its reason.

## Removing it

These delete the app, then its settings, cache and log, from the tablet.
They cannot be undone; keep a copy of your settings first if you want them.

```powershell
ssh root@<tablet address> "rm -r /home/root/xovi/exthome/appload/dashboard"
```

```powershell
ssh root@<tablet address> "rm -r /home/root/.config/remarkablepro-display /home/root/.cache/remarkablepro-display"
```

## When something goes wrong

| What you see | Why | What to do |
|---|---|---|
| "Cannot reach <address> over SSH." | the tablet is asleep, off the network or the address changed | wake it, check its address, try `ssh root@<tablet address>` |
| "Copying the app failed (is Dashboard still open on the tablet?)." | the binary is in use | close the dashboard, deploy again |
| "Nothing built yet: run .\build.ps1 first." | `build\dashboard` is empty | build first |
| A test passes having run nothing | the anti-virus quarantined the test binary | see the top of [TESTING.md](TESTING.md) |
| The dashboard shows a settings fault | a value in the settings file is missing or out of range | the screen names the key; fix it and deploy with `-SettingsFile` |

## The icon and the fonts

The launcher icon is drawn by `cmd/genicon` at build time from the same code
as the dashboard's partly-cloudy icon, 512 by 512 with a transparent ground
(the size AppLoad's own apps use, the shared `screens.IconSize`). DejaVu Sans 2.37 regular and bold are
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

`VERSION` holds the only version. The binary receives it through
`-ldflags -X` against `var version` in `cmd/dashboard/main.go` (`-X` cannot
reach a `const`); the build also writes it into the manifest.

## Cutting a release

1. Bump `VERSION`.
2. Write the release notes in `NOTES.md` (kept out of git).
3. `.\build.ps1` and read the exit code.
4. Deploy and check the change on the tablet.
5. Commit, tag and push.

There is no packaged download: a release is the tagged source, built as
above.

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
