# InkBoard

*Your world at a glance.*

![The dashboard in landscape, drawn from live data for London](docs/inkboard-landscape.png)

*Live weather, air quality and BBC Science headlines for London, drawn
by the app's own painter with `cmd/screenshot`. A computer has no tablet
battery, so the battery reads as unknown.*

A colour dashboard for the reMarkable Paper Pro: today's weather, today's
hourly temperature and rain from midnight, five days ahead, air quality, weather
warnings in the UK and the US, news headlines and the tablet's battery, refreshed every 15
minutes. It runs as an AppLoad app and fills the screen whichever way the
tablet is held, switching between its landscape and portrait layouts as the
tablet turns.

> **Commercial licences available.** InkBoard is free and open
> source under GPL-3.0. If those terms do not suit what you are building, such
> as a closed-source product, a commercial licence can be bought from me
> separately. It covers my own code; third-party libraries keep their own
> licences. It does not cover the weather service, whose free use is
> non-commercial: see [Data and credits](#data-and-credits). See also
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

People with a Paper Pro in developer mode with xovi and AppLoad installed, who
want the tablet to sit on a shelf as an always-on information panel.

## Who it is not for

Anyone without developer mode: AppLoad needs it.

## What it does

- A banner across the top: the app's logo beside its name, InkBoard, over its
  subtitle;
  every panel is drawn a little smaller beneath it so the whole layout
  still fits the screen.
- Current conditions: temperature, condition, wind with its direction,
  humidity and pressure, with today's high, low and UV listed down the
  right of the temperature.
- Metric (°C, km/h, hPa) or imperial (°F, mph, inHg) units, chosen from
  the menu.
- Sunrise, sunset and the moon's phase.
- Today's temperature, midnight to midnight, as a line over bars for the
  chance of rain, with a key
  naming each in its own colour, the temperature scale down the left, the
  chance of rain in percent down the right and every other hour along the
  foot.
  Each scale and key is drawn in the colour of what it measures.
- Five days ahead, each high and low with its unit. In portrait the five
  days sit beside the air quality and the chart spans the full width.
- The European Air Quality Index with PM2.5, PM10, NO2 and SO2.
- The first active weather warning: from the Met Office for a place in the
  UK, from the National Weather Service for one in the US; elsewhere none.
- Five to eight headlines from the news feed in use (BBC top stories until
  another is chosen), newest first and each story once; in portrait, as many as fit in two
  columns: eight, six while a warning is shown. Tap one to read the whole
  story with its pictures and captions (a live blog's updates each headed
  by its time), a page at a time, with Next, Previous and Back to the
  dashboard.
- The battery level.
- When the data was last updated, in red once it is out of date.
- A menu button at the bottom right offers five choices: change the news
  feed; change the units; About (the logo, the version, the author and the open-source credits); the
  licence; Close InkBoard. Feeds are chosen by category from a built-in
  catalogue of 33 UK and international feeds from 11 publishers (Top
  stories, UK, World, Technology, Science, Environment, Sport, Business),
  plus any of your own listed in the
  settings file. There is no typed search.

## What it does not do

- It does not ask where you are: the place is set in a settings file. A
  command run on a computer fills it in from a postcode, a place name or
  coordinates (DEVELOPMENT.md shows how); the tablet itself never looks a
  place up.
- It does not show warnings outside the UK and the US.
- It does not work offline: it shows the last data it had, marked stale.
- It does not keep history: only the latest answer from each source.

## Install

There is no packaged download: it is built from source and copied to the
tablet over SSH. In outline:

1. Back up your documents first: turning on developer mode erases the tablet.
   [Keep your documents](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#before-you-start-keep-your-documents)
   shows how to back them up and restore them afterwards.
2. Turn on developer mode on the tablet, connect over
   USB at `10.11.99.1` with the root password from its settings, add an SSH
   key and turn on SSH over Wi-Fi with `rm-ssh-over-wlan on`.
3. Install xovi and AppLoad with remagic, a community installer, built from
   a fork at a fixed commit:
   [SETUP.md step 6](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#6-install-xovi-and-appload)
   gives the commands for Windows, macOS and Linux.
4. Clone this repository and run its build and deploy scripts. The shared
   module, [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common),
   is fetched beside it automatically the first time.

The shared module's
[SETUP.md](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md)
gives every step and menu. With Go 1.26 installed and the tablet prepared:

```powershell
git clone https://github.com/oernster/InkBoard.git
```

```powershell
Set-Location InkBoard
```

```powershell
.\build.ps1
```

```powershell
.\deploy.ps1 -Tablet <tablet address> -SettingsFile <path to your settings.json>
```

On macOS and Linux:

```sh
git clone https://github.com/oernster/InkBoard.git
cd InkBoard
./build.sh
./deploy.sh <tablet address> <path to your settings.json>
```

Then open AppLoad on the tablet and start InkBoard. DEVELOPMENT.md covers
the settings file, updating, the log and removing it again.

After a reMarkable software update, AppLoad does not come back until xovi is
set up again:
[After a reMarkable software update](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update)
gives the steps.

## Where it keeps things

| What | Where on the tablet |
|---|---|
| The app | `/home/root/xovi/exthome/appload/inkboard/` |
| Settings | `/home/root/.config/inkboard/settings.json` |
| Cached data and the log | `/home/root/.cache/inkboard/` |

## Stack

| Part | What |
|---|---|
| Language | Go, no CGO, one static `linux/arm64` binary |
| Screen | AppLoad's qtfb window, RGB565 |
| Drawing | `golang.org/x/image` (vector shapes, OpenType text), DejaVu Sans |
| Data | Open-Meteo forecast and air quality, Met Office warnings RSS, National Weather Service alerts, BBC News RSS and the story pages and pictures it links to |
| Place lookup (on a computer) | postcodes.io, Zippopotam.us, Open-Meteo geocoding |
| Story pages | `golang.org/x/net/html` |

## Build and test

```powershell
.\test.ps1
```

```powershell
.\build.ps1
```

```sh
./test.sh
./build.sh
```

## Documents

- [ARCHITECTURE.md](ARCHITECTURE.md): layers, invariants, failure handling
- [TESTING.md](TESTING.md): the gate and what it proves
- [DEVELOPMENT.md](DEVELOPMENT.md): tools, building, deploying, settings
- [REQUIREMENTS.md](REQUIREMENTS.md): what it must do

## Data and credits

Weather and air quality: Open-Meteo.com (CC BY 4.0), with air quality from
CAMS. Warnings: the Met Office in the UK, the National Weather Service in the
US. Headlines: the publisher of the feed in use, named on
the screen's credit line beside the others.

When a place is set up, on a computer, a UK postcode is looked up at
[postcodes.io](https://postcodes.io), another country's at
[Zippopotam.us](https://zippopotam.us) and a place name at Open-Meteo.

**Commercial use needs more than a licence from me.** Open-Meteo's free service is
[for non-commercial use only](https://open-meteo.com/en/terms); a business needs
[its own plan](https://open-meteo.com/en/pricing) and a change to the code to use it.
The warnings, the headlines and the place lookups have terms of their own too.

Fonts: DejaVu Sans, under
[its own licence](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside it in reMarkablePro-common.

## Supporting the project

InkBoard is free and stays free: no paid tier, no licence key and nothing held
back behind a donation. If you enjoy it, a drink for the author supports the work
on this and the other free apps.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="docs/donate-large.png" alt="Donate to InkBoard" width="120"></a>

## Licence

Distributed under the GNU General Public License v3.0; see [LICENSE](LICENSE).

A commercial licence for my own code is also available, separately from the
open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).
