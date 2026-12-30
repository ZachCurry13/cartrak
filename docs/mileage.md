# Mileage log

**More, Mileage log** (admins) turns your trips into a day-by-day business mileage log you can copy and paste into a sheet. It matches this layout:

| Date | Origin City | Destination City | Description | Total Miles Driven |
|---|---|---|---|---|
| 2026-09-15 | Springfield | Rivertown, Port Lakeside, Oakdale | Customer Visits | 82 |

and a **Total Mileage Recorded** line underneath.

## Work, personal and the rest: the share of your driving
The **Trips** page has a **Where your driving goes** card: one bar and a row for each category (Work, Personal, Medical and any you made), with its share of the distance, in brackets its share of the trips and of the time spent driving, and about what a mile (or km) of it cost, for the range you picked at the top (7 days, 30 days, year or all). Pick one kind at the top, for example Work, and the energy, efficiency and **cost per mile** in the totals are for that kind alone. The totals start with the dates they cover; All time starts at the first recorded trip. The category buttons do not change it: it always compares every category. The same card is on **Insights**, with its own range (30 days, 90 days, year or all).

## How to use it
0. For the usual periods, tap **This week**, **Last week**, **This month** or **Last month** under *Which period*; the log is built straight away. When the period covers more than one calendar week, a line under the table gives the miles for each calendar week.
1. Open More, **Mileage log**.
2. Type the **calendar weeks**, for example `26-28` (or one week, `26`), and the year. Or leave weeks empty and choose a from and to date.
3. Check the **Description** (default "Customer Visits") and which trips: **work trips only** (default), all, or personal.
4. Press **Build the log**. Look at the table, then press **Copy rows to paste into your sheet** (just the rows, to paste under your own headings) or **Copy with headings and total**. The copy is tab-separated, so each value lands in its own cell.

## How each row is made
- **Miles:** each trip is counted in whole miles, **rounded up to the next mile** (0.1 mi counts as 1, 26.2 as 27), then the trips of the day are added. Under **Miles** you can choose to add the day first and round to the nearest mile instead. The choice is remembered on this device.
- One row per **day**, by the date each trip started, in the time zone where that trip started.
- **Origin City:** the city where the day's first trip started.
- **Destination City:** the city where the car was parked at the end of each trip, in the order you visited them, **each city once** (no repeats). Your origin city is left out, because ending the day back home is not a destination.
- **Total Miles Driven:** the day's trip distances added up, in miles, rounded to a whole number. The total at the bottom is the sum of the rows shown.
- Only finished trips count. Trips still in progress are skipped.
- Calendar weeks are ISO weeks: Monday to Sunday, week 1 is the week that holds January 4th. Weeks 26-28 of 2026 are June 22 to July 12.

CarTrak only has trips from the day it was linked to your car, so weeks before that come back empty. Label trips as **work** first (More, Trip rules, or by hand on each trip) or choose "All trips".

## Where the city names come from
Your trips store coordinates, not city names. To name the city, your CarTrak server asks **OpenStreetMap's Nominatim** service:
- When an admin builds a log, and in the background, a few places at a time, for the towns shown on Trips, the Day view and History.
- Each location is **rounded to about 100 m** before it is sent, and nothing else is sent: no name, account or trip details.
- Every answer is **remembered** in the database, so a place (home, a regular customer) is looked up once and a repeat run asks nobody.
- Lookups are spaced at least a second apart, as the service asks. A run looks up at most 40 new places; if more are needed the page says so and **Run again to finish** continues where it stopped.
- If you would rather not send locations anywhere, set **More, Settings, City names for trips and reports** to Off. Cities then appear only for places already remembered.
- You can point it at your own Nominatim server with **City lookup service** (under Advanced), or with `CARTRAK_GEOCODE_URL`.

Note that parking locations, including your home if a trip ends there, are sent to that service when you use it.

## Settings
| Setting | Environment variable | Meaning |
|---|---|---|
| City names for trips and reports | `CARTRAK_GEOCODE_ENABLED` | Empty is on; `off` never sends locations |
| City lookup service (advanced) | `CARTRAK_GEOCODE_URL` | Another Nominatim-compatible address (https, or http on localhost) |

## Good to know
- The place name is the city, town or village Nominatim reports. A spot that is inside a township with no town name may be named by its county.
- Names come from OpenStreetMap, so a few places may be spelled differently from your own list (for example "Pt. Lakeside" versus "Port Lakeside"). Edit the pasted text in your sheet if you need a particular spelling.
- Trips with no end location (the car had no GPS fix) are listed in a note, and their city is missing from the row.

## Does it add up? (the mileage check)
Under the log, a card compares the car's **odometer** with the trips CarTrak recorded for the same period. The odometer only moves when the car does, so the miles it moved are exact even if CarTrak missed a trip. The card says either **Matches** or how many miles are missing, and lists each stretch of driving that no trip covers, with its time window and the cities where the car was at each end (when they are already remembered).

Each stretch has a one-tap fix:
- **A whole missed trip:** **Add as work trip** or **Add as personal trip** creates the trip with the miles from the odometer, the start and end places and times, and the battery levels. It then counts in the log and in every other screen. Adding the same miles twice is refused.
- **Miles at the edge of a recorded trip:** when the stretch sits right before or after one trip (CarTrak noticed that trip a little late or closed it a little late), **Add to that trip** widens that trip instead of creating a new one.

Notes:
- The check counts work and personal trips together, because the odometer does not know the difference.
- Ford reports the odometer only when the car wakes, so the times inside a stretch are approximate. The total is exact.
- It needs at least two odometer readings in the period. Readings from before CarTrak was linked do not exist.
- Only admins can see and use it.

## When a drive's distance is wrong

The car's odometer sometimes updates late, so a drive can be recorded shorter than it was. Open the trip and use **Does the distance look wrong?**: **Check the road distance** asks the routing service for the length of a road between the positions the car reported, and **Use** puts that length on the trip; or type the real distance; or **Go back to the odometer**. The trip is marked as corrected, its road is drawn, and the mileage log, reports and efficiency use the corrected distance. A trip that the road estimate could not do because the road was a very different length shows a **Use** button for it right in that notice.

When the distance is **drastically** short (the start and end alone are much farther apart in a straight line than the odometer says), the trip page puts **This distance looks too short** near the top and asks straight away for two lengths: the road through the positions the car reported, and the drive straight from the start to the end, as a navigation app would plan it. Pick one, or type the real distance if you know it (when CarTrak noticed the trip late, both can still be short). Home lists such trips from the last 30 days under **Needs attention**. Nothing changes until you choose.

## Work stops: time parked between trips
Waiting in a customer's parking lot adds no miles, but it is time on the job. **More, Work stops** lists the time the car sat parked between trips, with how long, where, and a note.

- A **stop** is the gap between the end of one trip and the start of the next, from 10 minutes up to 8 hours. It begins when the car stopped moving, so waiting with the engine on before switching it off counts as part of the stop. It is worked out from the trips already recorded, so earlier days have stops too. Stops at Home, stops where the car charged, and parked time over 8 hours (overnight) are left out.
- A stop takes the **category of the trip that arrived there**, so a work drive to a customer makes a work stop. An admin can open **Label this stop** to set Work, Personal or another category, and to add a short note such as the customer's name.
- **Time parked** shows the work time and the total for 7, 30 or 90 days, and for each day. The **Day view** has a **Parked time** card with that day's stops. **Export CSV** gives the date, start, end, minutes, place, category and note for a spreadsheet.
- CarTrak knows the car was parked there, not whether you were sitting in it or inside the building.
- Notes stay on your server. Viewers can see the stops but not change them.

## The work day rule

**More, Trip rules, Work days** makes the first outing of a work day, from leaving Home until the car is back, count as work whatever the time. Later outings that day are personal. Getting home for lunch and leaving again within the chosen minutes keeps the work day going. A trip that carries on from another away from Home takes its category. Your own labels, vacation and trip modes win, and the time-of-day rules still apply where this rule has nothing to say.

A **Days off** list on the same card holds dates that are not work days even when the weekday is (a holiday): year-month-day, separated by commas. Trips on them are personal. Tap **Re-apply** to sort trips already recorded.

In the Day view, tap the purpose chip on a drive to change Work or Personal on the spot.

For a weekend concert or a happy hour on a non-work day, tap **Work** under **This outing** on Home. It relabels the trips so far and covers the rest of the outing until the car is back at Home. A place named Home (or Home 2) is needed.

## Matching another mileage app
A GPS mileage app and the car's odometer rarely agree: GPS reads a little short, an odometer a little long (a few percent either way is normal). Open a trip, **Does the distance look wrong?**, **Match another mileage app**, and type what the other app measured for that trip. CarTrak sets an **Odometer correction** (also under More, Settings) that multiplies every distance it takes from the odometer. New trips use it; **Fix a day** applies it to older ones. Distances you corrected by hand are not changed. The trip needs to be at least 2 miles.
