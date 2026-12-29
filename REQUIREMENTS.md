# InkBoard: Requirements

## 1. Introduction

### 1.1 Purpose

A glanceable home dashboard for a reMarkable Paper Pro: local weather, air
quality, sun and moon times, weather warnings and news headlines, refreshed on
a schedule and drawn in colour on the tablet's e-ink screen.

### 1.2 Intended audience

The tablet's user (the only one) and whoever builds and maintains the
application.

### 1.3 Scope

In scope: the panels listed in section 3.1, read from the public data sources
in section 3.3, shown by an application launched from the tablet's own
interface.

Out of scope (decided, not deferred):

- Finance of any kind: cryptocurrency, share prices, exchange rates.
- Indoor temperature and humidity (would need a room sensor).
- Health figures: weight, sleep, VO2 max.
- More than one location.
- A ticking clock; the "Updated" time (FR-002) is the only time of day shown.
- Choosing the layout or the picture's angle by hand. Both follow the way
  the tablet is held (FR-030, FR-043).
- A settings screen on the tablet for anything beyond the menu's choices
  (FR-033, FR-040); every other setting is edited in the settings file.
- Searching for feeds by typing; any online feed directory. Decision
  (2026-12-21): a built-in catalogue (FR-042).
- Any change to the reMarkable root partition made by this application.
- Writing, syncing or reading the user's notebooks.

Brought into scope on 2026-12-21: reading a story's full text
(FR-034 to FR-038) and choosing a news feed by category from a built-in
catalogue or the user's own list (FR-039 to FR-042). They replace two
earlier out-of-scope lines: "BBC sections other than top stories" and "no
reading of full articles". Also brought into scope on 2026-12-21: a
portrait layout that follows the tablet's turn (FR-043, FR-044), replacing
the lines "Portrait layout" and "Following the tablet's turn while running";
imperial units (FR-054, FR-055), replacing "Imperial units anywhere".

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| xochitl | The tablet's stock interface program |
| AppLoad | Community xovi extension that adds application launchers to xochitl |
| Refresh cycle | One fetch of every data source followed by one full redraw |
| Configured location | The latitude and longitude held in the settings file |
| Stale | Data older than two refresh cycles |
| EAQI | European Air Quality Index as published by the Open-Meteo Air Quality API |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- Open-Meteo forecast API docs and licence (CC BY 4.0)
- Open-Meteo Air Quality API docs
- BBC News RSS feeds
- Met Office regional warnings RSS
- postcodes.io

## 2. Overall description

### 2.1 Product perspective

A new application hosted inside xochitl through AppLoad. It replaces nothing
in the stock software; closing it returns the tablet to its normal use.

### 2.2 User classes

One: the user, who reads the dashboard and edits the settings file over SSH.

### 2.3 Operating environment (measured 2026-12-21 over SSH)

| Fact | Value |
|---|---|
| OS | Codex Linux 6.0.112, image 3.29.1.0 |
| CPU architecture | aarch64 |
| Display | DRM device `/dev/dri/card0`; no framebuffer device |
| Battery gauge | `/sys/class/power_supply/max1726x_battery/capacity` |
| Charger | `/sys/class/power_supply/max77963-charger` (type USB) |
| Root partition | 516.5 MB, 42.4 MB free (91% used) |
| User partition | `/home`, encrypted, 45.8 GB free |
| Network | Wi-Fi; SSH over Wi-Fi enabled |
| Power | Mains or a USB power bank; automatic sleep and power-off disabled |
| App host | xovi with AppLoad 0.6.0, installed and loaded in xochitl (2026-12-21) |
| App drawing surface | AppLoad qtfb shared memory, 1620 × 2160 portrait by default, RGB565; 6,998,400 bytes as expected. Without `supportsRotation`, AppLoad draws it upright in the tablet's interface and sends no rotation, so a turned tablet shows it as a banded box. With it, AppLoad reports a rotation code (0 to 3) on connecting and on every turn and turns the surface by it; the app keeps 1620 × 2160 and turns each frame against the code (FR-030). A second connection asking for another size is refused while the first is open (measured with three probes, 2026-12-21) |
| Touch input | Arrives in framebuffer coordinates (a tap at the top edge reported y=91) |
| System clock | UTC, matching an internet-synchronised PC to the second |
| System time zone | UTC ("Universal"); `/usr/share/zoneinfo/Europe/London` is present and loads |
| Certificate store | `/etc/ssl/certs/ca-certificates.crt`; Go's default HTTPS client verified all four sources |
| Measured costs (probe) | full RGB565 conversion 117 ms; each source fetched in 171 to 249 ms; peak memory 37.8 MB |
| Panel behaviour (by eye, probe card) | 12 test colours all distinct; partial update of a black region changed without a full-screen flash; partial update of a colour region alternated red and blue; full colour redraw took about 0.5 s |
| Text legibility (by eye) | 7 × 13 bitmap font enlarged 4× (52 px glyph cell) comfortable at the viewing position |

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Community reports
  (not upstream documentation) state this pairing supports 3.29.1.0.
- C-2: All application files live under `/home`.
- C-3: No API keys. Every data source is free and keyless for personal,
  non-commercial use.
- C-4: No user-specific data (location, postcode, names) in source code,
  documentation or tests; the location arrives from the settings file.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-4 | A firmware update may disable xovi until it is reinstalled | Maintainer | Ongoing |
| A-5 | Automatic firmware updates stay off on this tablet | Maintainer | Before release |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't.

### 3.1 Functional requirements

**FR-001 Date** (Must)
The dashboard shall display the current date in the form "Monday 21 December 2026".
Acceptance: given the tablet date 2026-12-21, the header reads "Monday 21 December 2026".

**FR-002 Last updated** (Must)
The dashboard shall display the local time at which the most recent refresh
cycle completed, in 24-hour form.
Acceptance: a cycle completing at 14:05 shows "Updated 14:05".

**FR-003 Stale marking** (Must)
If the data on screen is stale, then the dashboard shall mark the "Updated"
time in red.
Acceptance: with the network disconnected for longer than two cycles, the
time turns red; the previous data stays on screen.

**FR-004 Current conditions** (Must)
The dashboard shall display the current temperature in °C, today's maximum and
minimum in °C and a text description of the current weather code.
Amendment (2026-12-21, measured): a "-20" with its "°C" ran 81 px into the
weather icon in landscape. Where the temperature and its unit would reach the
widest icon, the temperature is drawn smaller, to the largest size at which
both clear it; one that fits keeps the full size.
Acceptance: in both layouts "-5", "-20" and "-50" end clear of the widest
icon; in landscape "7" and "35" keep the full size.

**FR-005 Weather icon** (Must)
The dashboard shall display a colour icon for the current weather code and
whether it is day or night.

**FR-006 Place name** (Must)
The dashboard shall display the place name held in the settings file.

**FR-007 Wind** (Must)
The dashboard shall display wind speed in km/h with an arrow pointing in the
direction the wind blows towards, coloured by speed band.

**FR-008 Humidity** (Must)
The dashboard shall display relative humidity in percent.

**FR-009 Pressure** (Should)
The dashboard shall display surface pressure in hPa.

**FR-010 UV index** (Should)
The dashboard shall display today's maximum UV index, coloured by the standard
WHO UV bands.
Amendment (2026-12-21): the band's name sits on a line of
its own beneath the index, at the 52 px reading size, on a badge of the band's
colour. Its text is black or white, whichever contrasts more with that colour:
black on green, yellow and amber; white on red and purple. Beside the index,
"Moderate", "Very high" and "Extreme" (247, 248 and 219 px) ran out of the
126 px the readings column had left. The humidity, pressure and UV rows sit
closer than on the landscape drawing to make the room.
Acceptance: in both layouts every band's badge lies inside the current
conditions panel; with a UV of 11 and the wind from each quarter, the readings
column shows its six lines apart; each band's text clears WCAG 2's 3:1 minimum
for large text.
Amendment 1 (2026-12-21, after the baseline): the UV
reading moves out of the readings column onto the maximum and minimum's line,
after the minimum: the "UV" badge, the index and the band's badge on one row,
so the band's name reads as the index's. On a line of its own it was not clear
what "Low" described. The condition sits higher and the maximum and minimum a
little lower than on the landscape drawing to make the room; the readings column
keeps the mock-up's spacing. This replaces the line of its own above.
Acceptance: in both layouts, after the widest maximum and minimum and after
none, every band's row lies inside the current conditions panel, its band's
badge starts after the index and the row sits below the pressure and the
condition; each band's text clears WCAG 2's 3:1 minimum for large text.
Amendment 2 (2026-12-21): the "UV" badge takes the
band's badge's shape: the same height and top, its word at the same 52 px
size and weight on the row's baseline, in the colour that reads on the
band (white on red and purple, as the band's name). The fixed 64 by 52 px
"UV" badge with 30 px text looked smaller than "Low" beside it.
Acceptance: in both layouts, for every band, the two badges share their
top and height.
Amendment 3 (2026-12-21): the maximum, the minimum
and the UV move into a list down the right of the temperature, one to a
line: "Max", "Min", then the "UV" badge with the index, then the band's
badge. The temperature shrinks as far as it must for the list to end short
of the weather icon and of the widest condition's name, never below the
readings' 52 px; its unit shrinks and rises with it. The panel is 360 high
instead of 426, its rows no longer stacked beneath the temperature; the
height it frees goes to the chart.
Acceptance: in both layouts and both units, for temperatures from "-50" to
"104" and every band at an index of 11, the temperature, its unit and the
list end short of the icon and the widest condition; one pixel larger would
not; every row lies inside the panel, clear of the next, with both badges
one height.
Amendment 4 (2026-12-21): the UV row reads "UV" in
black, then one badge in the band's colour holding the index and the
band's name, "0: Low"; the separate "UV" badge and band badge are gone.
Two coloured badges side by side read as unconnected words; so did the
band's badge on a line below. The list ends short of the weather icon alone:
the condition's name under the icon sits below the list's rows. Where the
list and the temperature at 52 px still do not fit (landscape with a long
band name), the list's text shrinks as far as it must, never below 36 px.
Acceptance: in both layouts and units, for temperatures from "-50" to
"104" and every band at an index of 11, everything ends short of the icon;
the list is no smaller than fits beside a 52 px temperature; no row meets
the widest condition's name; the UV row holds one badge.

**FR-011 Sun times** (Must)
The dashboard shall display today's sunrise and sunset in local 24-hour time.

**FR-012 Moon phase** (Should)
The dashboard shall display today's moon phase as an icon.
Source: Open-Meteo daily `moon_phase`, a fraction of the lunar cycle with
0 the new moon and 0.5 the full moon. Evidence: 0.4 on 2026-12-21 and 0.438
on 2026-12-22 against a full moon on 2026-12-24 (timeanddate.com); the
illuminated fraction was already 87.7% on 2026-12-20, which rules out that
reading. The quarter points 0.25 and 0.75 are inferred.

**FR-013 Temperature curve** (Must)
The dashboard shall draw the hourly temperature for the next 24 hours as a
line, coloured from blue (cold) to red (warm), with a labelled °C axis and
hour labels.
Amendment 1 (2026-12-21): the chart shall name what
it shows. Its key shall read "line: temperature (°C)" in purple at the
plot's left beside "bars: chance of rain" at its right; each axis label
shall carry its unit ("12°C"); "Time" shall stand in the margin level
with the hour labels, which stay over the plot, so the first hour's label
is left off when it would reach into the margin. Without these it was not
clear what the line or the numbers down the side measured.
Acceptance: in both layouts the two keys leave at least 40 px between them;
"-40°C" and "Time" fit between the panel's border and the plot.
Amendment 2 (2026-12-21): the line shall be drawn
in its key's colour, the mauve pink the panel shows for theme purple,
rather than from blue (cold) to red (warm); a line of another colour than
its key did not read as the thing the key names.
Acceptance: the line's pixels are the key's colour along the whole plot.
Amendment 3 (2026-12-21): the bars shall have a scale.
Down the plot's right, in the bars' key colour, each grid line a bar can
reach carries the chance of rain a bar reaching it stands for; a certain
chance fills half the plot, so the bottom three lines read "0%", "50%" and
"100%". The bars' key reads "bars: chance of rain (%)" and ends under the
scale. An hour label that would come within 20 px of the one before it is
left off, so the narrower portrait plot labels every six hours.
Acceptance: in both layouts "100%" fits between the plot and the border,
the keys keep 40 px apart and no two hour labels drawn come within 20 px;
landscape still draws every label over the plot.

Amendment 4 (2026-12-21): each scale and each key shall
be drawn in exactly the colour of what it measures, bold and without the
lighter blended edge plain text takes: the temperature scale and the line's
key in the line's purple; the rain scale and the bars' key in the bars'
colour. The bars move from light blue to pure blue, so they stand apart from
the purple line. The plot's right margin grows to fit the bold "100%".
Acceptance: in both layouts every pixel of each scale and key that is not
white is exactly its measure's colour.

Amendment 5 (2026-12-21): the hour labels and "Time"
shall be drawn at 21 px. Every hour carries its time; the chart shall label
every n-th clock hour for the smallest n dividing a day at which each label
keeps 20 px from the one before. The scales and keys shall be drawn at
28 px, the largest at which the bold keys keep 40 px apart and "-40°C"
clears the border in portrait. Widths are measured on the frame the
dashboard is drawn on, through its scaled view.
Acceptance: landscape labels every two hours and portrait every three; no
smaller spacing would fit; both layouts keep the keys and the scale inside
their rules.

Amendment 6 (2026-12-21): the chart shall show today,
from local midnight to the last hour before the next, rather than the next
24 hours from now; the day the clocks change shows its 23 or 25 hours.
Midnight's label "00:00" is drawn, "Time" ending far enough short of the
plot for it to keep 20 px clear; the hours are read in the place's own
zone, so just after local midnight the chart starts afresh even where UTC
is still on the day before. In portrait the chart spans the panel's width
(FR-044 Amendment 1), so both layouts label every two hours.
Acceptance: the outlook's first hour is "00:00" and its last "23:00";
half an hour after local midnight, with UTC still on the day before, it
starts at "00:00"; both layouts draw "00:00" 20 px or more after "Time".

**FR-014 Rain chance** (Should)
The dashboard shall draw the hourly precipitation probability for the next
24 hours as bars beneath the temperature curve, sharing its time axis.

**FR-015 Five-day forecast** (Must)
The dashboard shall display, for each of the next five days, the weekday name,
a colour weather icon and the maximum and minimum temperature in °C.

**FR-016 Air quality** (Must)
The dashboard shall display the current EAQI as a face icon coloured by band
(good and fair green, moderate amber, poor and worse red) with the band name,
plus PM2.5, PM10, NO2 and SO2 in µg/m³.
Amendment 2 (2026-12-21, after the baseline): the
smiling face for good and fair is yellow rather than green, so it reads as
joyful; the mock-up's green looked gloomy. Moderate stays amber;
poor and worse stay red.
Acceptance: good and fair draw the face in the theme's yellow, moderate in
amber and poor, very poor and extremely poor in red.

**FR-017 Weather warnings** (Should)
While the configured Met Office region has at least one active warning, the
dashboard shall display the title of the first warning, coloured by its level
(yellow, amber, red).
Acceptance: an empty regional feed shows no warning panel; a feed holding one
yellow ice warning shows its title on a yellow strip.

**FR-018 Headlines** (Must; amended 2026-12-21: the feed is the one in use,
FR-039)
The dashboard shall display between five and eight headlines from the news
feed in use, each with its one-line description, newest first.
Amendment 1 (2026-12-26): each story shall appear once. Of two headlines with
the same link or the same description, else with the same title and published
less than 12 hours apart, only the newer is shown; the next story takes the
other's place. Capitals and spacing are ignored. The Independent was measured
giving one story under two links and two titles with one description.
Acceptance: two such headlines and eight others fill portrait with eight
different stories; two episodes of a programme, one title a week apart, are
both shown.

**FR-019 Headline overflow** (Must)
If a headline or description is longer than its line, then the dashboard shall
cut it at a word boundary and end it with an ellipsis.

**FR-020 Battery** (Must)
The dashboard shall display the battery percentage read from the battery
gauge, with a charging mark while the charger reports a supply.

**FR-021 Low battery** (Must)
If the battery percentage is at or below the low threshold in the settings
file, then the dashboard shall draw the battery indicator in red.
Amendment 4 (2026-12-21, after the baseline): the
indicator has three colours. From 70% it is green; below the low threshold
in the settings file (20 by default) it is red; between the two it is
yellow. The threshold itself is now yellow, no longer red.
Acceptance: 70% draws green, 69% and 20% draw yellow, 19% draws red, with a
low threshold of 20.

**FR-022 Refresh schedule** (Must)
While the dashboard is open, it shall run a refresh cycle at the interval in
the settings file (default 15 minutes) and once immediately on opening.
The tablet sleeps within seconds of the last touch, which stops the dashboard;
so it is woken for each cycle that falls due and kept awake until the cycle ends;
a story being fetched keeps it awake too (Decision, 2026-12-22: measured, a session of 17
minutes had slept through its refresh).
Acceptance: left alone for two intervals, the "Updated" time moves twice.

**FR-023 Partial failure** (Must)
If one data source fails during a refresh cycle, then the dashboard shall keep
that source's previous data, mark that panel's data as stale and still update
every other panel.

**FR-024 First run without data** (Must)
If no data has ever been fetched for a panel, then the dashboard shall show
that panel's title with "No data yet" in place of its content.

**FR-025 Sleep picture** (Could)
When a refresh cycle completes, the application shall save the rendered
dashboard as the tablet's sleep picture, so a later sleep or power-off leaves
the dashboard on screen.

**FR-026 Attribution** (Must)
The dashboard shall display the data credits required by each source's terms,
in small type in the footer ("Weather data by Open-Meteo.com", air quality
credit to CAMS, Met Office Crown copyright, the news feed in use by name as
FR-041 sets out).

**FR-027 Settings file** (Must)
The application shall read latitude, longitude, place name, time zone, Met
Office region, headline count, refresh interval and low-battery threshold
from one settings file under `/home`. The headline count applies to the
landscape layout (FR-045). A `rotation` or `layout` key left by an earlier
version is ignored.

**FR-028 Invalid settings** (Must)
If the settings file is missing or invalid, then the dashboard shall say which
setting is wrong and where the file is, instead of showing weather.

**FR-029 Local time** (Must)
The dashboard shall show every time in the time zone named in the settings
file, never in the tablet's system zone (which is UTC).
Acceptance: with the zone set to Europe/London, a time of 15:53 UTC on
2026-07-01 shows as "16:53"; the same time on 2026-12-21 shows as "15:53".

**FR-030 Surface** (Must; amended 2026-12-21 three times, the last for
automatic rotation: measured with three probes on the tablet, AppLoad turns
the surface by the rotation code it reports while the tablet's interface
turns with the tablet; it refuses a second connection of another size)
When the dashboard starts, it shall ask AppLoad for one drawing surface 1620
wide by 2160 high, keep it for the whole run and draw each frame turned
against the rotation code AppLoad last reported, with touch positions turned
back to match, so the picture reads upright whichever way the tablet is held.
Acceptance: inspection of packed test frames for all four codes (the
surface edge each frame corner lands on matches the measured direction of
AppLoad's turn); on the tablet, the dashboard fills the screen upright held
each of the four ways; a tap on a button opens what it names.

**FR-031 Flip** (Retired 2026-12-21: a picture turned by hand on top of
AppLoad's own turn reads upside down; FR-030 now keeps it upright. The number
is not reused.)

**FR-032 Close** (Must; added 2026-12-21: AppLoad's own close was not
reachable from the full-screen window)
When the user chooses "Close the dashboard" in the menu, the dashboard
shall end and give the window back to AppLoad.
Acceptance: from the dashboard or a fault screen, the menu button in the
bottom right corner then "Close the dashboard" returns the tablet to AppLoad;
the log records "closed from the menu".

**FR-033 Menu** (Must; added 2026-12-21; amended the same day twice, the
last removing "Turn the screen" and the layout choice for automatic
rotation)
The dashboard shall show a menu button in the bottom right corner of the
dashboard and of every fault screen; a tap on it shall show a menu of
"Change news feed" (FR-040), "Close the dashboard" and "Back". If
no choice is made within one minute, then the dashboard shall leave the menu
as Back does.
Acceptance: tapping the button shows the menu; Back shows the dashboard as
it was, as does a minute with no choice.
Amendment 5 (2026-12-21, after the baseline): the
menu shall offer "About" and "Licence" between "Change news feed" and "Close
the dashboard". About shall show the app's name, its logo
(`assets/app-icon.png`), "by Oliver Ernster", "© Oliver Ernster 2026" and
the open source projects the build ships, with Back. Licence shall show the
licence the app is released under, page by page, with its web address.
Acceptance: About shows "InkBoard" above the logo; Licence opens on page 1
of the GNU General Public License, version 3; Back on either shows the menu
again; a minute with no tap on About (ten minutes on Licence, as on a story
page) shows the dashboard as it was.
Amendment 6 (2026-12-21): the app is named InkBoard.
AppLoad shall list it as "InkBoard" with the logo (`assets/app-icon.png`) as
its icon. About shall show "Your world at a glance" under the name.
Acceptance: AppLoad lists InkBoard with the logo; About shows "InkBoard"
with "Your world at a glance" between it and the logo; the settings chosen
before the rename still apply after it.
Amendment 7 (2026-12-21): the menu's "Close the
dashboard" shall read "Close" with the app's name from its AppLoad
manifest, "Close InkBoard"; it closes the app as before.
Acceptance: the menu shows "Close InkBoard" and every label fits its button
in both layouts.
Amendment 9: the menu shall open as a panel over the lower right corner of the
page showing, the rest of which stays in sight, with "Back" at its top and
"Close InkBoard" at its foot.
Acceptance: the page shows round the menu in both layouts, also once the tablet
is turned with it open.
Amendment 8 (2026-12-21): About shall show the
version, as "Version" and its number, above "by Oliver Ernster", read from the `VERSION`
file built into the app, which holds the only copy of it.
Acceptance: About shows "Version" with the text of `VERSION`; with no
version it shows none and the author line comes first.

**FR-034 Story page** (Must; added 2026-12-21)
When the user taps a headline on the dashboard, the dashboard shall show
that story's page: its title, its published time and the article's text
read from the headline's link.
Acceptance: tapping the second headline shows a page titled with the second
headline, holding the article's paragraphs in order without image captions
or links to other stories.

**FR-035 Story pages** (Must; added 2026-12-21)
While a story's text is longer than one page, the story page shall show
"Next" and "Previous" buttons that move one page and the words "Page n of
m".
Acceptance: a story of three pages opens at "Page 1 of 3"; Next shows page
2; Previous returns to page 1; Previous is not shown on page 1 nor Next on
page 3.

**FR-036 Back to the dashboard** (Must; added 2026-12-21)
When the user taps "Back to the dashboard" on a story page, the dashboard
shall show the dashboard.
Acceptance: from any page of a story, one tap shows the dashboard.

**FR-037 Story without its text** (Must; added 2026-12-21)
If the article cannot be fetched, holds no readable text (a video page) or
its link is not an https address, then the story page shall show the feed's
summary with a line saying why the full text is missing.
Acceptance: tapping a headline whose page has no article element shows its
summary and "The full text could not be read: the page holds no article
text". (A BBC video page is not such a page: measured on 2026-12-21, its
written description is read as the story.)

**FR-038 Story timeout** (Must; added 2026-12-21)
If no tap arrives on a story page for ten minutes, then the dashboard shall
show the dashboard.
Acceptance: a story page left alone shows the dashboard ten minutes later.

**FR-039 Feed in use** (Must; added 2026-12-21; amended the same day: a
feed chosen from the catalogue is in no list of the user's, so the feed in
use is stored whole)
The settings file shall hold the feed in use (a name with an RSS address)
plus an optional list of the user's own feeds; with no feed in use it is
the first of the user's feeds, else BBC News top stories.
Acceptance: a settings file with neither shows BBC top stories; one with a
feed in use shows that feed's headlines.

**FR-040 Change news feed** (Must; added 2026-12-21; amended the same day:
chosen by category)
When the user chooses "Change news feed" in the menu, the dashboard shall
list the categories ("My feeds" first when the user lists any, then those of
the catalogue, FR-042); when the user taps a category, the dashboard shall
list its feeds by name; when the user taps a feed, the dashboard shall save
it as the feed in use and show its headlines.
Acceptance: choosing Science, then New Scientist, shows New Scientist's
headlines at once; it is still in use after the application is closed and
reopened. Back on a feed list returns to the categories; Back on the
categories returns to the dashboard unchanged.

**FR-042 Feed catalogue** (Must; added 2026-12-21)
The dashboard shall carry a catalogue of UK and international news feeds in
eight categories: Top stories, UK, World, Technology, Science, Environment,
Sport and Business. A feed is included only when, measured, its headlines are read
with links and the article reader finds the text of its first story.
Acceptance: the 33 feeds measured on 2026-12-21 are listed under their
categories; each is a named https address, no name repeats within a
category and no list holds more than one screen can show. Amendment
(2026-12-21, from the newspaper's amendment 3): eight feeds joined the 18
first listed, the front pages of The Guardian, The Independent and NPR
among them; each publisher in the catalogue with "My feeds" fits one list
screen, as the newspaper's sources screen lists them. A second
amendment (the newspaper's amendment 4) added five feeds of new
publishers, The i Paper, Metro, The Mirror and The Standard under UK and
Wired under Technology; a list of more than eight takes the dense list
screen, up to 15. A third (the newspaper's amendment 5) added Environment:
the BBC's science and environment feed moved there from Science, joined by
The Guardian's environment feed and NPR's climate feed; the category list,
nine with My feeds, takes the dense list screen.

**FR-041 Feed attribution** (Must; added 2026-12-21)
The credits line shall name the news feed in use.
Acceptance: with a feed named "Example News" in use, the credits end with
"Example News".

**FR-043 Layout follows the tablet** (Must; added 2026-12-21 as a menu
choice; replaced the same day. Decision: the layout is not chosen by
hand)
When AppLoad reports a rotation, the dashboard shall draw whatever is
showing (the dashboard, a story page, the menu, a feed choice or a fault
screen) again in the landscape layout for codes 1 and 2 and in the portrait
layout for codes 0 and 3. Taps from then on are read against that layout. A
story keeps its page; it shows its last page instead when it takes fewer
pages in the new layout.
Acceptance: the app's turn tests, one per screen, each turning the screen
and then tapping a button of the new layout; on the tablet, turning it while
any screen shows redraws that screen filling the screen in the new layout.

**FR-044 Portrait layout** (Must; added 2026-12-21)
While the layout is portrait, every screen (the dashboard, the story page,
the menu, the feed choices and the fault screens) shall be laid out for a
surface 1620 wide by 2160 high, showing the same panels and controls as in
landscape.
Acceptance: inspection of a golden image of each screen in portrait, against
the approved portrait mock-up; every panel and control of the
landscape screen appears, none overlapping and none outside the surface.
Amendment (2026-12-21): measurement after approval showed the current
conditions need the full width (the readings for "UV 11 Very high" and a
"-20°C" temperature do not fit 960 px), so the air quality panel moved beside
the chart and the forecast shrank from 300 to 290 px; the portrait drawing
shows the amended layout.
Amendment 1 (2026-12-21): the forecast and the
chart change places: the forecast sits beside the air quality, both 360
high; the chart spans the width beneath them, 396 high, so its hours
have room to be labelled every two (FR-013 Amendment 6). The current
conditions shrink to 360 high (FR-010 Amendment 3). The portrait drawing
predates this amendment.
Acceptance: inspection of the portrait goldens; no two panels overlap.

**FR-045 Portrait headlines** (Must; added 2026-12-21)
While the layout is portrait, the dashboard shall show as many headlines as
fit in its headline panel, in two columns filled top to bottom then left to
right, each with its title and two lines of description; the headline count
in the settings file governs landscape only.
Acceptance: with the portrait mock-up's panel sizes and a feed of 20
stories, the panel shows the 8 newest with no warning shown and the 6 newest
with one; a tap on each block opens that block's story.

**FR-046 Feed name on the headline panel** (Must; added 2026-12-21 once the credits line proved too small to show where the
headlines come from)
The dashboard shall write the name of the feed in use on the top border of
the headline panel, in both layouts, with or without headlines to show.
Acceptance: with "BBC News" in use, the landscape and portrait dashboards
show "BBC News" in bold over the panel's top border, the border broken
around it; the headlines keep the space they had.

**FR-047 Source on every panel** (Must; added 2026-12-21: one name on the headlines beside several in the credits misled)
The dashboard shall write the source of each panel's data on that panel's
top border, as FR-046 does for the headlines: Open-Meteo on the header
(its sunrise, sunset and moon), the current weather, the outlook and the
forecast; CAMS on air quality; Met Office on a warning.
Acceptance: the landscape and portrait dashboards, with data and without,
show each name in bold over its panel's top border; the credits line names
the same sources, built from the same names.

**FR-048 Banner** (Must; added 2026-12-21: the
dashboard did not say what it was)
The dashboard shall draw a banner across the top of the screen in both
layouts: the app's name from its manifest ("InkBoard") over its subtitle
("Your world at a glance"), as About shows them. Every panel beneath it
shall be drawn at the scale that fits the whole layout into what is left,
its text set at the smaller size; a tap shall be read against the panel it
lands on. This amends NFR-LEGIBLE-001: a reading's 52 px is drawn at that
scale, 47 px in landscape and 48 px in portrait.
Acceptance: in both layouts the panels start below the banner and fit the
screen; tapping a headline just inside its corner opens it; tapping the
menu button opens the menu; a tap on the banner opens nothing.

Amendment 1 (2026-12-21): the banner shall carry
the app's logo at its top left, in line with the panels' left edge, as tall
as the banner's text as drawn (from the top of the name's letters to the
foot of the subtitle's descenders), the logo trimmed to its solid part so
its transparent margin does not make it look smaller than the text.
Acceptance: in both layouts the logo's top and foot match the text's ink
within a pixel; a tap on the logo opens nothing, as on the rest of the
banner.

### Place lookup and US warnings (approved 2026-12-21)

Reason: a request for a place to be found by software rather than by
reading lists of codes: a UK or US postcode, any country's postcode, a
place name or coordinates. Decision (2026-12-21): the lookup
runs on a computer before deploying, never on the tablet; every lookup ends
in coordinates, from which the rest follows; readings stay metric
everywhere (NFR-UNITS-001 unchanged); air quality keeps the European index
everywhere. Services measured on 2026-12-21 with public sample places
(the Westminster postcode of Buckingham Palace, 10001, 10115, Paris): see
3.3. A UK postcode is not written in this repository, where the structural
guard refuses one as possible personal data; the measured answers are
recorded in `infrastructure/postcodesio/testdata` in reMarkablePro-common.

**FR-049 Place lookup command** (Must)
When the user runs `cmd/place` with one of these (a postcode with its
country; a place name; a latitude with a longitude), the command shall
write `latitude`, `longitude`, `placeName`, `timeZone` and `warnings`
into the settings file it is given (plus `warningRegion` for the Met
Office), keeping every other key as it was. A UK postcode (country `gb`) is looked up at
postcodes.io; any other country's postcode at Zippopotam.us; a place name
at Open-Meteo's geocoding, in the country given if any. The place's own name is written as `placeName`;
`-label` replaces it.
Acceptance (measured answers):
- Given `-country gb` with Buckingham Palace's postcode, the file holds latitude
  51.50101, longitude -0.141563, placeName "Westminster", timeZone
  "Europe/London", warnings "metoffice", warningRegion "se".
- Given `-country us -postcode 10001`, the file holds 40.7484, -73.9967,
  "New York City", "America/New_York", warnings "nws".
- Given `-country de -postcode 10115`, the file holds 52.532, 13.3922,
  "Berlin", "Europe/Berlin", warnings "none".
- Given `-lat 48.85 -lon 2.35 -label Paris`, the file holds those
  coordinates, "Paris", "Europe/Paris", warnings "none".

Amendment 1 (2026-12-21, found while building it): coordinates name no
place, so `-label` is required with them; `-country gb` or `-country us`
beside them chooses that country's warnings; without it there are none.
The file is written in one step, so a lookup that fails part way writes
nothing. Measured with the built command: `-lat 48.3336 -lon -110.8655
-country us -label "Chouteau, Montana"` wrote "America/Denver" and "nws".

**FR-049a Lookup that finds several places** (Must)
If a place name or postcode matches more than one place, then the command
shall list the matches, numbered, with their region and country, leave the
file unchanged and exit with a failure; `-pick <n>` chooses one.
Acceptance: `-name Paris` lists "1. Paris, Île-de-France (FR)" and "2. Paris,
Texas (US)", each with its coordinates, then changes nothing; `-name Paris -pick 2` writes 33.66, -95.56
and "America/Chicago".

**FR-049b Lookup that fails** (Must)
If the service finds nothing, cannot be reached, answers with something
unreadable or gives a name longer than `placeName` allows without
`-label`, then the command shall say which input and which service, leave
the file unchanged and exit with a failure.
Acceptance: `-country zz -postcode 12345` reports that Zippopotam.us knows no
such postcode (it answers 404) and the file is byte for byte unchanged.

**FR-050 Time zone from coordinates** (Must)
When the command has coordinates, it shall read the time zone for them from
Open-Meteo (`timezone=auto`), whatever the coordinates came from.
Acceptance: 40.7484, -73.9967 gives "America/New_York" (measured).

**FR-051 Warning source by country** (Must)
When the place is in the UK, the command shall choose the Met Office and the
region holding it; in the US, the National Weather Service; elsewhere, no
warnings. A UK place given by name or coordinates gets its region from the
nearest postcode (postcodes.io reverse lookup). England's regions, Wales and
Northern Ireland map from postcodes.io's region and country; Scotland's six
regions from its council area (OQ-PLACE-1).
Acceptance: Buckingham Palace's postcode (region London) gives "se"; a place in Wales gives "wl";
a postcode in the City of Edinburgh gives "dg"; 10001 gives "nws".

**FR-052 US warnings** (Must)
While the settings name the National Weather Service, the dashboard shall
show the first active alert for its coordinates in the warning strip, its
headline as the text, coloured by severity: Minor and Moderate yellow,
Severe amber, Extreme red, Unknown grey; "NWS" on the strip's border
(FR-047). With no active alert the strip is not shown, as with the Met
Office.
Acceptance: an alert of severity Severe draws an amber strip with its
headline; an empty answer draws none.

Amendment 1 (2026-12-21, found while building it): the strip's text is the
alert's event ("Snow Squall Warning"), not its headline, which runs to a
sentence ("Extreme Cold Watch issued December 21 at 8:47AM PST until
December 23 at 9:00AM PST by NWS San Francisco CA", measured) and would
never fit. Only alerts whose status is "Actual" are shown; an exercise or a
test is left out.
Acceptance (measured with the built screenshot command on 2026-12-21): a
point under a Severe "Snow Squall Warning" in Montana drew an amber strip
reading "Snow Squall Warning" with "NWS" on its border and in the credits.

**FR-053 Warnings setting** (Must; amends FR-027)
The settings file shall take `warnings` as "metoffice", "nws" or "none";
`warningRegion` is needed only for "metoffice". A file with
`warningRegion` and no `warnings` key reads as "metoffice", so a file
written before this change keeps working.
Acceptance: the present settings file (warningRegion "se", no `warnings`)
validates unchanged; `"warnings": "metoffice"` without a region names
warningRegion as the fault (FR-028).

Open question OQ-PLACE-1, settled 2026-12-21: which Scottish council areas
fall in each of the Met Office's six Scottish regions. Read from the Met
Office, not from memory, in two sources that agree: the items of its six
Scottish regional warning feeds (`/public/data/PWSCache/WarningsRSS/Region/`
plus the region's code), each naming the council areas a warning covers, in
the copies the Internet Archive holds from 2019 to 2026; and the region
lists on its UK warnings page as archived on 23 January 2025, during Storm
Éowyn. Together they hold all 32 council areas, none in two regions. The
names below are postcodes.io's; the Met Office writes Aberdeen, Edinburgh,
Dundee, Glasgow and Midlothian Council.

| Region | Council areas |
|---|---|
| dg SW Scotland, Lothian Borders | City of Edinburgh, Dumfries and Galloway, East Lothian, Midlothian, Scottish Borders, West Lothian |
| gr Grampian | Aberdeen City, Aberdeenshire, Moray |
| he Highlands & Eilean Siar | Highland, Na h-Eileanan Siar |
| os Orkney & Shetland | Orkney Islands, Shetland Islands |
| st Strathclyde | Argyll and Bute, East Ayrshire, East Dunbartonshire, East Renfrewshire, Glasgow City, Inverclyde, North Ayrshire, North Lanarkshire, Renfrewshire, South Ayrshire, South Lanarkshire, West Dunbartonshire |
| ta Central, Tayside & Fife | Angus, Clackmannanshire, Dundee City, Falkirk, Fife, Perth and Kinross, Stirling |

A Scottish council area the table does not hold is refused with the six
regions listed, so the user can choose one; `-region` takes it. It
also overrides the table for any place.

This amends NFR-PRIV-001: the tablet also sends its coordinates to the
National Weather Service when the settings name it. The lookup sends the
postcode or place name typed to the services above, from the computer
only, once.

### Units choice (2026-12-21)

Reason: a request that the forecast's temperatures say whether they
are C or F; also for a menu choice between metric and imperial units. A unit beside
every forecast value did not fit at 52 px. Decision: the forecast's numbers shrink until it does. Imperial means
°F, mph and inHg, as in the US; the sources' readings stay metric
internally, so the wind's band (FR-008) is unchanged.

**FR-054 Units setting** (Must)
The dashboard shall show temperatures, wind and pressure in the units the
settings file's `units` key names: "metric" (°C, km/h, hPa) or "imperial"
(°F, mph, inHg). A file without the key reads as "metric", so a file
written before this change keeps its readings.
Acceptance: the sample weather (7.4 °C, 18.2 km/h, 1012.4 hPa) shows "7",
"°C", "18 km/h" and "1012 hPa" in metric; "45", "°F", "11 mph" and
"29.90 inHg" in imperial; the outlook's line, axis and key are in the same
unit. `"units": "kelvin"` is refused naming `units` as the fault (FR-028).

**FR-055 Change units** (Must; amends FR-033)
When the user taps "Change units" in the menu, the dashboard shall show a
choice of "Metric: °C, km/h, hPa" and "Imperial: °F, mph, inHg" with the
one in use marked; a choice is written to the settings file's `units` key,
keeping every other key; the dashboard is drawn again in it at once.
Back (or a minute without a choice) returns to the dashboard unchanged.
Acceptance: choosing Imperial saves "imperial" and redraws; Back saves
nothing. On the fault screen (no readable settings) the button returns to
the fault, since there is no file to record the choice in.

**FR-055a Units not saved** (Must)
If the settings file cannot be written, then the dashboard shall still use
the chosen units until it closes and shall log why the save failed.
Acceptance: with a store that refuses the write, the dashboard redraws in
imperial and the log reads "saving the units: ".

FR-015 Amendment 1: every forecast temperature
carries its unit ("8°C", "46°F"). All ten are drawn at one size: the
largest up to 52 px at which the widest fits half its day's column, down
to no less than 36 px, the size of the readings' own unit marks. The five
columns lie inside the panel by 24 px each side, so the outer days' values
keep clear of its border; a day's two values sit 8 px apart and 16 px from
the next day's. This amends NFR-LEGIBLE-001 for the forecast's values only.
Acceptance (measured on the goldens): the sample forecast draws at 52 px
in both layouts; "104°F" and "-20°C" fit their column at no less than 36 px.

FR-015 Amendment 2 (with FR-044 Amendment 1): where
even 36 px will not fit a day's two values side by side, the maximum stands
above the minimum, centred in the column, both at the largest size up to
52 px at which the widest fits the whole column. Portrait's forecast beside
the air quality is such a case; landscape keeps the values side by side.
Acceptance: in portrait "104°F" and "-20°C" stack, fit their column at no
less than 36 px and stay inside the panel below the day's name; in
landscape they stay side by side; values that fit side by side stay at
52 px.

This amends NFR-UNITS-001: the units are the user's choice; mm, µg/m³ and
24-hour time stay as they were in both. It also amends FR-004 (the unit
beside the temperature follows the choice), FR-007 (wind in km/h or mph),
FR-009 (pressure in hPa or inHg) and FR-013 Amendment 1 (the axis labels
and the line's key name °C or °F).

### 3.2 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-UNITS-001 | Every quantity is in the units chosen (FR-054): metric °C, km/h, hPa or imperial °F, mph, inHg; mm, µg/m³ and 24-hour time in both | Inspection of a screenshot in each |
| NFR-LAYOUT-001 | Every panel in 3.1 fits on one screen with no scrolling, in either layout | Screenshot on the tablet |
| NFR-LEGIBLE-001 | Every reading and headline title is drawn with a glyph cell at least 52 px high (the size found comfortable at the viewing position), at the panels' scale beneath the banner (FR-048); descriptions, axis labels, the footer and the forecast's temperatures (FR-015 Amendment 1, never below 36 px) may be smaller | Pixel measurement of a rendered frame; read on the tablet at the viewing position |
| NFR-COLOUR-001 | Every reading is legible with the colour removed; colour encodes meaning, never carries it alone | Greyscale screenshot review |
| NFR-COLOUR-002 | Every hue drawn is one of the colour probe's pure ones: red ff0000, orange ff8000, yellow ffff00, green 00ff00, cyan 00ffff, blue 0000ff, purple 8000ff; greys, black and white aside | Inspection of the theme; compared on the tablet by eye |
| NFR-NET-001 | One refresh cycle makes at most five HTTP requests | Request count in the log |
| NFR-NET-002 | Each request times out after 20 seconds | Test against a stalled server |
| NFR-RATE-001 | Requests stay below 5% of the Open-Meteo free limit of 10,000 per day | Arithmetic: 96 cycles × 2 requests = 192 |
| NFR-BATT-001 | Battery drain per hour on battery power is measured and recorded before release | Percentage read at start and after 4 hours |
| NFR-STORE-001 | The application and its cache use under 50 MB of `/home` | `du -sh` on the tablet |
| NFR-LOG-001 | Every failed request is logged with source, time and reason to a log file under `/home`, capped in size | Planted failure, then read the log |
| NFR-RECOVER-001 | Closing and reopening the dashboard shows the cached data within 5 seconds, before the first new fetch completes | Stopwatch on the tablet |
| NFR-PRIV-001 | No data leaves the tablet beyond where the dashboard is: its coordinates and time zone to Open-Meteo, its coordinates to the National Weather Service for a US place, its warnings region to the Met Office for a UK one | Code review of every request |

Amendment 3 (2026-12-21, after the baseline) adds
NFR-COLOUR-002. The dashboard showed muted greys on the tablet,
while the probe card had shown every colour vivid. The probe drew pure hues;
the theme had taken the landscape drawing's darker shades (green 2e9d3a, for
one). The shared red moves with it, so the newspaper's icon and the feed
screen's note change too. Under FR-010's contrast rule the "Very high" badge
now takes black text, which contrasts more with pure red than white does;
only purple keeps white.

### 3.3 External interfaces

| Source | Endpoint | Key | Verified |
|---|---|---|---|
| Forecast | `https://api.open-meteo.com/v1/forecast` with `current`, `hourly`, `daily`, `wind_speed_unit=kmh`, `timezone=<zone>` (the settings file's) | None | Docs read 2026-12-21 |
| Air quality | `https://air-quality-api.open-meteo.com/v1/air-quality` with `current=european_aqi,pm2_5,pm10,nitrogen_dioxide,sulphur_dioxide` | None | Docs read 2026-12-21 |
| Warnings | `https://www.metoffice.gov.uk/public/data/PWSCache/WarningsRSS/Region/<region>`; an empty channel means no warnings | None | Fetched 2026-12-21 |
| News | `https://feeds.bbci.co.uk/news/<section>/rss.xml`; items carry title, description, link, guid, pubDate, media:thumbnail | None | Fetched 2026-12-21 |
| Geocoding (setup only) | `https://api.postcodes.io/postcodes/<postcode>` gives latitude and longitude | None | Fetched 2026-12-21 |
| UK reverse lookup (setup only) | `https://api.postcodes.io/postcodes?lon=<lon>&lat=<lat>` gives the nearest postcode with its region (England only) and council | None | Fetched for London and Edinburgh |
| Postcodes elsewhere (setup only) | `https://api.zippopotam.us/<country>/<postcode>` gives places with latitude, longitude and state; 404 when unknown; UK outward codes only | None | Fetched 2026-12-21 |
| Place names (setup only) | `https://geocoding-api.open-meteo.com/v1/search?name=<name>` gives matches with latitude, longitude, timezone, admin1, country_code | None | Fetched 2026-12-21 |
| US warnings | `https://api.weather.gov/alerts/active?point=<lat>,<lon>` (GeoJSON; a User-Agent is sent); each alert has event, severity, headline | None | Fetched 2026-12-21 |
| Battery | the sysfs files in 2.3 | n/a | Read over SSH 2026-12-21 |

### 3.4 Data requirements

- The last successful response from each source is cached under `/home` with
  its fetch time, so FR-023 and NFR-RECOVER-001 can be met.
- Nothing is retained beyond the latest response per source.

## 4. Other requirements

### 4.1 Legal

Open-Meteo data is CC BY 4.0 and free for non-commercial use; this is a
personal, non-commercial dashboard. Met Office warnings are Crown copyright.
The BBC encourages use of its feeds provided the content carries the
attribution "BBC News" (bbc.co.uk/news/10628494, read 2026-12-21). The
embedded DejaVu Sans font may be redistributed inside a larger program with
its copyright and permission notice; it may not be sold by itself.

### 4.2 Localisation

English only. UK date order. Times in the configured time zone, following
daylight saving changes (FR-029).

### 4.3 Risk

Personal utility; FMEA judged disproportionate. Main risk: a firmware update
disables xovi and with it the dashboard (A-4).

## Appendix B: Open questions

| ID | Question | Settled by | Due |
|---|---|---|---|

## Appendix C: Traceability

Each requirement against what verifies it: the test that fails when it
breaks; for a measure no test can take, the method in its own row.
Tests named "common" live in the `reMarkablePro-common` module.

| ID | Verified by |
|---|---|
| FR-001 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-002 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-003 | `TestComposeViewMarksStaleAndLowBattery` (`internal/application/view_test.go`); `TestPanelStaleness` (`internal/domain/rules_test.go`) |
| FR-004 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-005 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-006 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-007 | `TestWindBandsFollowBeaufort` (`internal/domain/rules_test.go`); `TestWindArrowPointsDownwind` (`internal/domain/rules_test.go`) |
| FR-008 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-009 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-010 | `TestTheTemperatureAndItsListClearTheWeatherIcon` (`internal/ui/paint/current_test.go`); `TestTheBandSitsBesideTheUVIndex` (`internal/ui/paint/current_test.go`) |
| FR-011 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-012 | `TestMoonPhaseNames` (`internal/domain/rules_test.go`); `TestMoonLitFraction` (`internal/domain/rules_test.go`) |
| FR-013 | `TestTheOutlookIsTheLocalDay` (`internal/application/view_test.go`); `TestTheRainScaleLabelsTheLinesTheBarsReach` (`internal/ui/paint/chart_test.go`); `TestHourLabelsAreEvenAndAsManyAsFit` (`internal/ui/paint/chart_test.go`); `TestTheScalesAndKeysAreTheirMeasuresColours` (`internal/ui/paint/chart_test.go`); `TestTheChartsKeysNameBothAndKeepApart` (`internal/ui/paint/current_test.go`); `TestTheChartsSideNamesItsUnitsInsideItsMargin` (`internal/ui/paint/current_test.go`); `TestMidnightIsLabelledClearOfTime` (`internal/ui/paint/current_test.go`); `TestTheLineIsDrawnInItsKeysColour` (`internal/ui/paint/current_test.go`) |
| FR-014 | `TestTheRainScaleLabelsTheLinesTheBarsReach` (`internal/ui/paint/chart_test.go`); `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`) |
| FR-015 | `TestForecastTemperaturesFitWithTheirUnits` (`internal/ui/paint/forecast_test.go`) |
| FR-016 | `TestAirBandColours` (`internal/ui/theme/theme_test.go`) |
| FR-017 | `TestWarnings` (`internal/infrastructure/metoffice/metoffice_test.go`); `TestWarningLevelFromTitle` (`internal/domain/rules_test.go`) |
| FR-018 | `TestComposeViewShowsTheLayoutsOwnNumberOfHeadlines` (`internal/application/view_test.go`); `TestChooseFeedSavesItAndDropsTheOldHeadlines` (`internal/application/refresh_test.go`); `TestAStoryToldTwiceLeavesThePanelFull` (`internal/application/refresh_test.go`); `TestWhatCountsAsARepeat` (common `domain/news/repeats_test.go`) |
| FR-019 | `TestFitWordsCutsAtAWordBoundary` (common `domain/text/text_test.go`); `TestWrapWordsFillsLinesThenEllipsises` (common `domain/text/text_test.go`) |
| FR-020 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-021 | `TestBatteryColourBands` (`internal/ui/paint/battery_test.go`) |
| FR-022 | `TestRunShowsCacheThenRefreshesOnTheInterval` (`internal/ui/app/app_test.go`); `TestTheTabletIsHeldAwakeWhileFetching` (`internal/ui/app/awake_test.go`); `TestAWaitWakesTheTablet` (common `infrastructure/awake/awake_test.go`) |
| FR-023 | `TestRefreshKeepsPreviousPanelWhenASourceFails` (`internal/application/refresh_test.go`); `TestRefreshSurvivesAPanickingSourceAndASaveFailure` (`internal/application/refresh_test.go`) |
| FR-024 | `TestComposeViewEmptySnapshotAndUnknownBattery` (`internal/application/view_test.go`) |
| FR-025 | Not built (Could). |
| FR-026 | `TestTheCreditsNameTheWarningsSourceOnlyWhenThereIsOne` (`internal/application/warnings_test.go`) |
| FR-027 | `TestSettingsLoadAppliesDefaultsAndZone` (`internal/infrastructure/filestore/filestore_test.go`); `TestValidateAcceptsValidSettings` (`internal/domain/settings_test.go`) |
| FR-028 | `TestValidateNamesTheBadField` (`internal/domain/settings_test.go`); `TestSettingsErrorsNameTheFileAndField` (`internal/infrastructure/filestore/filestore_test.go`) |
| FR-029 | `TestLocalFollowsDaylightSaving` (`internal/domain/settings_test.go`); `TestTheOutlookIsTheLocalDay` (`internal/application/view_test.go`) |
| FR-030 | `TestATurnRedrawsTheDashboardWithTheLayoutsOwnHeadlines` (`internal/ui/app/turn_test.go`); `TestFrameSizeIsTheLayouts` (`internal/ui/paint/paint_test.go`) |
| FR-031 | Retired. |
| FR-032 | `TestMenuClosesTheDashboard` (`internal/ui/app/menu_test.go`) |
| FR-033 | `TestMenuShowsAboutAndLicence` (`internal/ui/app/menu_test.go`) |
| FR-034 | `TestTappingAHeadlineOpensItsStoryAndPagesThrough` (`internal/ui/app/story_test.go`); `TestStoryPagesMatchGolden` (`internal/ui/paint/story_test.go`) |
| FR-035 | `TestTappingAHeadlineOpensItsStoryAndPagesThrough` (`internal/ui/app/story_test.go`); `TestStoryButtonsAndPageCountFit` (`internal/ui/paint/story_test.go`) |
| FR-036 | `TestTappingAHeadlineOpensItsStoryAndPagesThrough` (`internal/ui/app/story_test.go`) |
| FR-037 | `TestAStoryThatCannotBeFetchedShowsTheSummaryAndIsLogged` (`internal/ui/app/story_test.go`) |
| FR-038 | `TestAStoryLeftAloneReturnsToTheDashboardAndRefreshesRunMeanwhile` (`internal/ui/app/story_test.go`) |
| FR-039 | `TestSettingsFeedsDefaultAndChoose` (`internal/infrastructure/filestore/filestore_test.go`); `TestChooseFeedSavesItAndDropsTheOldHeadlines` (`internal/application/refresh_test.go`) |
| FR-040 | `TestChoosingAFeedByCategorySavesItAndRefreshesAtOnce` (`internal/ui/app/feeds_test.go`); `TestTheUsersFeedsComeFirstWithTheOneInUseMarked` (`internal/ui/app/feeds_test.go`) |
| FR-042 | `TestCatalogueFitsTheScreensAndEveryFeedIsUsable` (common `infrastructure/feeds/catalogue_test.go`) |
| FR-041 | `TestComposeViewFormatsEveryPanel` (`internal/application/view_test.go`) |
| FR-043 | `TestATurnRedrawsTheDashboardWithTheLayoutsOwnHeadlines` (`internal/ui/app/turn_test.go`); `TestATurnRedrawsTheMenuAndItsButtonsFollow` (`internal/ui/app/turn_test.go`) |
| FR-044 | `TestHourLabelsAreEvenAndAsManyAsFit` (`internal/ui/paint/chart_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-045 | `TestPortraitFillsItsHeadlinePanel` (`internal/ui/layout/layout_test.go`) |
| FR-046 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestPortraitDashboardMatchesGolden` (`internal/ui/paint/portrait_test.go`) |
| FR-047 | `TestDashboardMatchesGolden` (`internal/ui/paint/paint_test.go`); `TestTheCreditsNameTheWarningsSourceOnlyWhenThereIsOne` (`internal/application/warnings_test.go`) |
| FR-048 | `TestPanelsUndoesOnScreen` (`internal/ui/layout/banner_test.go`) |
| FR-049 | `TestFindGivesTheRequirementsExamples` (`application/lookup/lookup_test.go` in reMarkablePro-common); `TestSeveralMatchesAreListedForAPick` (`application/lookup/lookup_test.go` in reMarkablePro-common); `TestFailuresAreNamed` (`application/lookup/lookup_test.go` in reMarkablePro-common); `TestSavePlaceWritesWhereAndKeepsTheRest` (`internal/infrastructure/filestore/filestore_test.go`) |
| FR-050 | `TestZoneReadsTheAutomaticZone` (`infrastructure/geocoding/geocoding_test.go` in reMarkablePro-common) |
| FR-051 | `TestFindGivesTheRequirementsExamples` (`application/lookup/lookup_test.go` in reMarkablePro-common); `TestMetOfficeRegionReadsRegionThenCountry` (`domain/place/place_test.go` in reMarkablePro-common); `TestEveryScottishCouncilHasARegionOnOffer` (`domain/place/place_test.go` in reMarkablePro-common) |
| FR-052 | `TestTheCreditsNameTheWarningsSourceOnlyWhenThereIsOne` (`internal/application/warnings_test.go`); `TestWarningsReadsEachActualAlert` (`internal/infrastructure/nws/nws_test.go`); `TestNoAlertsIsAnEmptyListAndAFailureAnError` (`internal/infrastructure/nws/nws_test.go`) |
| FR-053 | `TestOnlyTheMetOfficeNeedsARegion` (`internal/domain/settings_test.go`); `TestSavePlaceWritesWhereAndKeepsTheRest` (`internal/infrastructure/filestore/filestore_test.go`); `TestWarningsByAsksTheSourceTheSettingsName` (`internal/application/warnings_test.go`) |
| FR-054 | `TestImperialConvertsEveryReading` (`internal/application/units_test.go`); `TestUnitsAreMetricUnlessTheFileSaysOtherwise` (`internal/infrastructure/filestore/units_test.go`); `TestImperialDashboardsMatchGoldens` (`internal/ui/paint/forecast_test.go`); `TestUnitsChoiceMatchesGoldenWithEveryMarkWhole` (`internal/ui/paint/paint_test.go`) |
| FR-055 | `TestChoosingUnitsSavesThemAndRedraws` (`internal/ui/app/units_test.go`); `TestUnitsChoiceMatchesGoldenWithEveryMarkWhole` (`internal/ui/paint/paint_test.go`) |
| NFR-UNITS-001 | `TestImperialConvertsEveryReading` (`internal/application/units_test.go`); `TestImperialDashboardsMatchGoldens` (`internal/ui/paint/forecast_test.go`) |
| NFR-LAYOUT-001 | `TestPanelsFitTheFrameWithoutOverlapping` (`internal/ui/layout/layout_test.go`) |
| NFR-LEGIBLE-001 | `TestLongestDateClearsTheSunTimes` (`internal/ui/paint/paint_test.go`); `TestTheTemperatureAndItsListClearTheWeatherIcon` (`internal/ui/paint/current_test.go`) |
| NFR-COLOUR-001 | By its method: Greyscale screenshot review. |
| NFR-COLOUR-002 | `TestEveryHueIsAProbeHue` (`internal/ui/theme/theme_test.go`) |
| NFR-NET-001 | By its method: Request count in the log. |
| NFR-NET-002 | `TestEveryRequestGivesUpAfterTheLimit` (`tests/stalled/stalled_test.go`); `TestARefreshEndsAtTheLimitWithEverySourceStalled` (`tests/stalled/stalled_test.go`) |
| NFR-RATE-001 | By its method: Arithmetic: 96 cycles × 2 requests = 192. |
| NFR-BATT-001 | By its method: Percentage read at start and after 4 hours. Measured: about 20% in 4 hours, so about 5% an hour, before the tablet was woken for refreshes (FR-022); to be measured again. |
| NFR-STORE-001 | By its method: `du -sh` on the tablet. |
| NFR-LOG-001 | `TestAStoryThatCannotBeFetchedShowsTheSummaryAndIsLogged` (`internal/ui/app/story_test.go`); `TestLogRotatesAnOversizedFile` (common `infrastructure/runtime/runtime_test.go`) |
| NFR-RECOVER-001 | By its method: Stopwatch on the tablet. |
| NFR-PRIV-001 | By its method: Code review of every request. |
