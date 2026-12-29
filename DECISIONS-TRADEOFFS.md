# Decisions and trade-offs

The deliberate choices InkBoard rests on: what was chosen, over what, what it gains and what it
costs. The detail is in [ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares is
recorded once, in reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md);
only InkBoard's own choices are here.

## What it is

**A panel for the shelf, read at a glance.** Everything is on one screen, which goes back to itself
when a menu or a story is left open. It suits a tablet on a shelf; a reading that does not fit has
no place to go.

**One place, held in a settings file.** The dashboard shows a single location rather than a list to
move between. That keeps the whole screen for one set of readings; anyone who follows two places has
to choose.

**A narrow subject, on purpose.** Finance, health figures and indoor readings are left out, as are
the reader's own notebooks. An indoor reading would also need a sensor in the room. What is left can
be shown large; it will not grow into a panel for everything.

**No ticking clock.** The only time of day on the screen is when the data was last fetched, so
nothing is redrawn between refreshes for the sake of a minute. The tablet does not replace a clock.

## Setting it up

**The place is found on a computer, never on the tablet.** A town, a postcode or coordinates are
looked up once and the answer is written into the settings file. The tablet needs no typing and
never sends out what was typed; moving the dashboard to another place means going back to the
computer.

**Coordinates decide the rest.** However a place was given, its time zone and its warnings follow
from where it is, rather than from lists of codes the reader has to search. A place given by bare
coordinates carries no country, so its country has to be stated for it to have warnings.

**A bad setting stops the dashboard and is named.** The screen says which value is wrong and in
which file, rather than guessing and showing somebody else's weather. The cost is that one bad value
hides every panel until it is put right.

## The weather

**One service for weather and air.** Open-Meteo gives the forecast, the sun, the moon and the air
quality with no key. The cost is dependence on one provider, whose free service is for
non-commercial use only: a business needs its own plan and a change to the code, whatever licence it
holds for InkBoard.

**Today, from midnight to midnight.** The chart shows the whole of the local day rather than the
next twenty-four hours, so its shape stays put while the day passes. Late in the evening most of it
is already over and tomorrow's hours are not there to see.

**Temperature and rain on one chart.** A line lies over bars, each with its own scale in its own
colour. One glance answers both questions and the hours are written once. There are two scales to
tell apart; the line can cross the bars.

**Metric or imperial, each as a set.** One choice covers temperature, wind and pressure, so no
screen mixes systems. The readings are held in metric and turned only when they are written, so a
wind keeps its colour in either. A reader who wants Celsius with miles an hour cannot have it.

**The European air index everywhere.** One scale is used for every place, with a face for a first
glance and the band's name beneath. A reader in a country with its own index sees a different figure
from the one published there; neighbouring bands share a face and only the name tells them apart.

## Warnings

**Only the official services measured to work: the UK's and the US's.** A place in either gets its
own country's warnings; elsewhere there are none and the strip is not drawn. A quiet screen outside
those two countries says nothing about the danger there.

**The first warning only.** One strip shows the first active warning, coloured by its level, with
the headlines taking the space when there is none. A second one in force is not shown.

## The headlines

**One feed at a time.** The panel shows the feed in use under its publisher's name rather than a
mixture, which is the job of the newspaper app. It is plain where the headlines come from; the
reader sees one editor's choice of news.

**A built-in list of feeds, each one measured.** A feed is listed only when its headlines and the
text of its stories could be read, rather than searched for by typing or taken from an online
directory. What is offered worked when it was added; adding to the list takes a new version, though
the reader can put feeds of their own in the settings file.

**A story opens on the dashboard.** Its text and pictures are drawn as pages from the publisher's
own page, rather than shown as a web page or left as a headline. It depends on how each publisher
builds its pages; when no text can be found, the feed's summary is shown with the reason. A tap made
while a story is being fetched waits for it.

**Portrait shows what fits; landscape shows what was asked for.** The number of headlines in the
settings applies to landscape alone, while portrait always fills its two columns. No headline is
squeezed; the setting has no effect on a tablet that stands upright.

## Refreshing

**Every quarter of an hour unless told otherwise, asleep or not.** The tablet is woken when a
refresh falls due and kept awake until it ends, since a sleeping tablet stops the dashboard
altogether. The readings keep up overnight. It costs battery and the drain with the tablet being
woken has not been measured, so a power supply is the safer companion.

**Every source at once, each on its own.** They are asked together, each with a time limit, so one
slow service cannot hold up the rest for long. Panels can then be of different ages, while the time
at the foot is that of the newest.

**A failed source keeps its last answer.** The panel stays as it was and its border turns red once
the data is too old, rather than going blank. The reader always has something; for a while it is out
of date with nothing yet marked.

**The last data first.** On opening, the kept readings are drawn before anything is fetched, so
there is no empty screen and it still opens without a network. What is seen for the first moments
may be old.

**The whole screen redrawn each time.** One full redraw replaces an update of each panel by itself,
since nearly everything changes together. The screen flickers for about half a second at every
refresh.

## The screen

**The source on every panel's border.** Each panel names where its data came from, rather than
leaving it to a line of small print. Nobody has to guess who said what; every border is broken by a
name.

**A banner, paid for by the panels.** The app's name and logo stand across the top so the screen
says what it is. Every panel is drawn a little smaller to make the room, its text included.

## Privacy

**What leaves the tablet is where, never who.** The weather service receives the coordinates and the
time zone. The warnings service receives a region in the UK and the coordinates in the US. The
publishers are asked for their feeds, pages and pictures. No name or account goes with any of it;
those services can still see roughly where the dashboard is.
