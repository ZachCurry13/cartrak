# Changelog

## 0.99.0

### 🧾 Import charging prices from a spreadsheet
- **Charging, Import a log** (admins): download a sheet of the charges CarTrak recorded for the days you pick, type what each one cost, and upload it. You see what would change before anything is saved. A rate per kWh is used where the price is blank, and a price already entered is kept unless you choose to replace it.
- A sheet of your own works too, with Date, Arrival time and Price paid ($) columns. Charges CarTrak did not record are listed and skipped.

### 🚗 Drives are recorded more completely
- Drives from a car that reports the new odometer only once it is off are recorded. Drives are no longer cut in two at a light, and the first miles are not counted twice or dropped.
- The energy of the first miles of a drive noticed late is now counted, so average distance per kWh goes **down** to the true figure, by 15% or so for some cars. Old trips' energy is corrected once by itself; distances and times are not.
- Home offers **Fix a day** once, to bring back missing drives from the stored readings, up to 31 days at a time.

### 💵 Cost per mile
- **Trips** totals follow the kind and dates you pick, with **Work cost per mile** and the like.
- One price per kWh everywhere, with what is lost while charging included, so a trip page and the Day view read about 10% higher than before.

### 🔔 Fewer false alerts
- **Left open** and **Car left unlocked** go by the age of the door and lock report itself. A car that does not report closing and locking is no longer alerted about, and Home and Live say how old an "Unlocked" or "Open" is.
- No bump alert for readings taken while driving or unplugging. **Low 12 V** and **Car stopped reporting** come once per report or silence, weather warnings once a day per kind, and a warm-up on the charger is not "Charging complete".
- **Trip ended** is also sent for drives only known once they are over.

### 🔧 More fixes
- Charging times are shown in the zone where the car was plugged in, and Day trips works in the evening.
- After signing in, the page you asked for opens. An expired sign-in is shown instead of old numbers, and an update or a busy database no longer signs phones out.
- A failed save says so, the offline message is plain, searched addresses are not kept on the device, and one failing background job no longer stops the app.
- Home's cards stay in place while they refresh. Weather forecasts are kept a quarter of an hour, and some pages are faster.
- Live and the fuel planner show the car's fuel range, and the tank never reads above 100%.
- A network failure is retried sooner, and passwords are 10 to 72 characters, said plainly.

### 🔎 Plan a trip: company names find their address again
- A company name typed in the trip planner or the place search now asks Google Places first, when its key is saved, and then OpenStreetMap, which lists few small businesses. A list of places no longer waits for a lookup that is not working once for every line.
- When nothing is found because a lookup is failing (key refused, quota used up, no answer), the page now says which one and what to check, instead of only "not found". The name you typed stays in the box.
- If company names had stopped working for you, open **More, Integrations** and tap **Test connection** on the Google Places card.

### 🐢 Trips and other pages open faster
- A page no longer waits for the city-name lookup that is already running in the background.
- Reading a long history from the database is much quicker. A new index is built the first time the app starts after this update, so that one start takes longer: a minute or more on a hard disk, much less on an SSD. Later starts are normal. The container health check now allows ten minutes for it.
- Plan a trip asks for its data all at once, and pages show "Loading…" while they draw.
- A page you left while it was still loading could draw itself under the page you opened next. Each page now draws in an area of its own.

### 📏 Nothing is cut short any more
- Lists and exports no longer stop at a hidden limit. The mileage log (including one with more than 1,000 trips), the CSV exports, History, Insights, Reclassify and the "What costs you the most" card now count every trip.
- **Charging** and **Trips** show the newest ones first, with **Show older sessions** and **Show older trips** for the rest.
- A charging session costs the same on every page. Two pages could differ by a few cents because each worked out the charger's efficiency from a different set of sessions.

### 🧰 Fixes
- Some answers sent an empty list as "null", and the page reading it failed: Fuel by month, a trip's "Why this efficiency?" card, a day's calendar events and the months of the year summary. An empty list is now always sent as an empty list.
- A day off (More, Trip rules, Work days) now counts even when the car sent no position that day.
- **Efficiency details** no longer fails when a list in it is empty. When the difference from your usual driving is too small to show, it says so instead of "0.0 kWh more".
- The weekly summary works out efficiency only from trips whose energy the car reported, and counts charges the way the Charging page does (a battery that only warmed up is not a charge).
- Old trips drawn as a straight line are retried beyond the newest 300, and one that keeps failing no longer holds up the others.
- Backup copies left behind by an interrupted backup are removed when CarTrak starts.
- Long names are cut at a whole character, so one with an accent or an emoji never ends in a broken one.
- Charging sessions, journeys, the longest trip of the year and the trips listed on Efficiency details show their times in the same time zone as trips do.
- Money is written the same way on every page (a minus sign in front of the symbol, thousands separators, two decimals). Energy and counts of a thousand or more get separators too ("10,691 kWh", "2,014 trips"), and a count of one reads "1 trip", not "1 trips".
- A saving that turned out negative reads "$12 more than a gas car", not "$-12 saved".
- Opening **Field check** no longer shows a "Saved" message when nothing was changed. The Charging page no longer says "Checking the car…" for ever on a car with no readings yet.
- The distance field on a trip no longer shows its unit twice ("miles mi"), and the category buttons no longer touch the Notes field above them.

### 🔌 Integrations
- **Gas prices (EIA)** has its key field at last; before, the card had nowhere to type it.
- A new **National parks (National Park Service)** card with **Test connection**. Park alerts in Day trips use it, and say so when the key is missing or refused. US only; the key is free.
- A saved key can be removed with **Remove what is saved**, and the confirmation names the right setting (it always talked about Ford).
- A card that needs attention is marked in the full list under **More**, **All pages and settings**, and the directions in texts and guides point to where each thing really is (the charging prices are under Charging, Charging settings).

### 🧭 Everywhere else
- **Home** on Data saver shows Energy left, Battery temp and Time to full instead of dashes, and the last trip shows its category's name.
- **Trips to review** shows the town of each trip, and its buttons no longer assume only Work and Personal exist.
- Share links are listed where they were made, each with **Turn off**; a link that is turned off disappears from the card.
- A page has one main button; the others are lighter. This changed a trip's category choices, Help, Field check, Backup, Display, Vacation and a few more.
- Charge and plug states use plain words ("Charging", "Plugged in", "Not plugged in") on every page.
- The browser tab names the Home and Live pages "Home" and "Live" (they were "Battery" and "GPS from this phone").
- American spelling in the app and its guides.

### ✅ After updating
- Give the first start a few minutes. Open **Trips** and see how fast it loads now.
- Open **More, Integrations** and tap **Test connection** on the Google Places card, then try a company name in Plan a trip.

## 0.98.0

### 🏷️ Change a trip's purpose right in the Day view
- Each finished drive in the Day view shows its purpose (Work, Personal, ...). Tap it, pick another, and it is saved at once. Notes on the trip are kept.

### 🎄 Days off
- **More, Trip rules, Work days** has a new **Days off** list. Dates you list there (holidays, for example) are personal even on a work weekday. Tap **Re-apply** on that page to fix trips already recorded.

## 0.97.1

### 🤖 The lists now do update by themselves
- With **Update the lists by itself** on, a list could stay on "Update available". It now also updates when you tap **Check now** and when you turn the switch on.
- The daily check no longer waits for somebody to open the app.

## 0.97.0

### 🤖 More things CarTrak does by itself
Each of these is off until you switch it on, and each can be switched off again.
- **Data lists update themselves.** More, Integrations, Data updates: **Update the lists by itself**. After the daily check, the Supercharger, small town and Electrify America lists that have something newer are downloaded. A list that looks wrong (empty, or under 70 percent of the old size) is not used and the old one stays, whether it came by itself or from the Update button. The decisions log says what happened.
- **Old trip roads in the background.** On the banner about trips drawn as a straight line: **Do this by itself in the background**. Five trips every ten minutes, ten seconds apart, newest first, only with the road lookup on.
- **A weekly copy on the server.** More, Backup: **Weekly copy on the server** keeps the newest four copies in a backups folder beside the database. It is on the same disk, so keep downloading a backup now and then.
- **Name the places you stop at.** More, Places lists up to three unnamed spots where the car ended three or more trips in six months, so you can name each with one tap.
- **Two new alerts, off until you pick them** (More, Notifications): **Trips to review** (once a week while trips still have a guessed category) and **Data check** (a nightly check that tells you about new problems, such as an odometer that went back or overlapping trips; it changes nothing).

## 0.96.0

### 🔥 Cold-night "charges" at home are now warm-ups
- On a cold night the car can draw power from the home charger to warm its battery, and its energy reading rises with the heat. Those short sessions showed as a charge such as "+1.8 kWh" with the battery at 95% before and after, which added energy that never reached the battery and an inflated price.
- A slow-charger session where the battery percent did not change (less than 1 point) is now a **Warm-up**. It is priced by the power the charger delivered and is no longer counted as energy added.

### 🔕 Fewer false "Left open" and "Car left unlocked" alerts
- A car often falls asleep a minute after you park, before it reports that you closed the doors and it locked. CarTrak then counted ten minutes of silence as ten minutes open and unlocked. These two alerts are now held until the car reports something again at least ten minutes after it parked, and still shows the doors open or the car unlocked. A held alert is noted in the alert log.
- Downside: a door really left open on a car that then sleeps is no longer announced. Live still shows the last report, with its age.

## 0.95.1

### 📅 Trips says which dates the totals cover
- The totals on **Trips** now start with the dates they cover, such as "Nov 9, 2026 to Dec 9, 2026". **All time** says the date of the first recorded trip.
- **All time** now counts every trip. Before, the totals stopped at the newest 1,000 trips.

## 0.95.0

### 📊 Work, personal and the rest, now on Insights
- **Insights** shows **Where your driving goes**: the share of your distance in each category, for 30 days, 90 days, a year or everything. It is still on **Trips** too.

## 0.94.1

### 🗺️ Day trips: a search with no places no longer errors
- When nothing fit the day, reach or kinds of place picked, Day trips showed an error mentioning "null" in place of its explanation. It now says that nothing fits and what to try.

## 0.94.0

### 🌨️ Ready to go? includes weather warnings
- With **Weather warnings** on (More, Integrations), the **Ready to go?** card on the Road-trip planner lists road warnings (winter storm, ice, flood and the like) where the car is. Warnings along the route still show on the planned route itself.

## 0.93.0

### 💲 Cost by kind of trip
- **More, Efficiency details** has a new **Cost by kind of trip** card: for work, personal and your own labels, the cost per mile (or km) and the miles per kWh over the last 90 days. The energy each trip used is priced at what a kWh has cost you lately. It leaves out charging losses and kinds of trip with under 10 miles in total.

### ✅ Ready to go?
- **More, Road-trip planner** starts with a **Ready to go?** card: the charge against your target, and anything the Health page flags (12 V battery, tires, trouble codes), in one place. It does not look at the weather or the route.

## 0.92.5

### 🗺️ Plan a trip: ten places and the way home
- With ten destinations and **Return to Home** ticked, planning failed with "give a start and one to ten destinations", because Home counted as an eleventh destination. The way home is now planned on top of the ten.

### 🧹 Tidying
- Five unused bits of code were removed. Nothing changes on screen.

## 0.92.4

### 🧹 Housekeeping, nothing changes on screen
- Six source files that had grown past about 200 lines were split into smaller ones, with the same behavior: the bug-report links, the Data updates and integrations screens' request handlers, the trip charger-stop planner, the extra trophies (streaks, charging, fuel), and the app's start-up script (cars list, GPS button, seasonal effect). No setting, screen or number changes.

## 0.92.3

### 🏘️ Small town no longer quietly shows parks
- If you pick only **Small town** and the town list has not been downloaded yet, Day trips used to show state parks instead, with the explanation at the bottom. It now says what is missing at the top, shows no substitute places, and has a **Download the small-town list** button (about 14 MB, once) that fetches it and searches again. If you also picked other kinds, those are shown with the same message above them.
- The kind of place is not repeated when the name already says it ("Pine Ridge State Park state park").

## 0.92.2

### 🧭 Day trips offers only the kind of place you asked for
- A place found for Day trips is only offered when OpenStreetMap says it is that kind of thing (a beach is a beach, a zoo is a zoo), and never when its name says it is a power plant, a missile or test site, a landfill and the like. Before, the lookup matched on words in the name, so it could offer anything with "beach" or "site" in or near its name.
- Lakes were never found at all: the place lookup answers "lakes" and says nothing to "lake". Fixed.
- Answers kept from before are asked for again, so a wrong one is not kept for six months.
- Choosing "What can we do today?" late in the evening no longer sets the leaving time to midnight.

### 🎨 Day trips and Bug reports follow the design rules
- What to go and see on Day trips is a row of chips (tap to pick, tap again to drop), not eleven on/off switches.
- One filled button per screen: **Find day trips** on its tab, and the link on Bug reports. The other actions are tonal, and **Not this one** is a full-size text button (44 px).
- The Day trips fields use the same layout as the other forms, Keeping and clearing folds away the way other blocks do, and the gravel box on Places has its label above it.

## 0.92.1

### 🔔 A Cloudflare update takes you straight to the update button
- A new alert, **Cloudflare connector update**, is sent once for each newer version (More, Notifications to choose it). Tapping it, the More item for Remote access, and the About page's connector line all open **Remote access** at the Cloudflare connector card, outlined, with the **Update** button in view. Remote access also shows a banner at the top when a newer connector is waiting.
- The weekend alert now opens the **Day trips** tab, not the planner's first tab.
- A test now fails if any alert links to a page that does not exist.

### 🗜️ Backups come as a zip, and are made faster
- **More, Backup** now downloads a **zip** (about a tenth of the size: a 1 GB database comes down as roughly 100 MB). The page shows "Copying the database" and then "Compressing it". A plain .db file is still offered under the buttons, and **Restore** takes either.
- When several cars share the install, a backup was copied twice (the second time to scrub other people's passwords). It is copied once now, and sign-ins and password hashes are overwritten as they are removed, which also stops a sign-in token lingering in a one-car backup.
- CarTrak checks there is room for the backup before it starts, and says how much is needed.

### 🧹 Tidying
- Wording in the Day trips notes and tests made neutral, and the Day trips code split into smaller files.

## 0.92.0

### 🌦️ More weather
- **Home** has a new **Weather where the car is** card (with the Weather lookup on): now, the next twelve hours with the chance of rain or snow, and what the cold costs in range by your own trips.
- A heads-up on that card when a freezing night or a big fall in temperature is coming: warm the car while plugged in, and expect the tires to read lower.
- A planned route now says when leaving earlier or later would meet less rain, snow and wind over the day.

### 🧭 Day trips and a Friday heads-up
- **Plan a route** has a new **Day trips** tab: places up to three hours away that look fine on the day you choose, scored out of 100, with a park, beach or lake named when one is near. Each says the **charge to leave with**: the round trip plus a buffer you set (15% to start).
- **One charge** keeps to trips that fit a full battery with the buffer. **Longer** shows trips that need a charge at a charger near the far end, with how long.
- A new alert, **A better weekend a drive away** (off until you turn it on): on a Friday afternoon, when the weekend looks poor at home and a place within one charge is clearly better.

### 🧰 Safeguards and settings
- **Plan B charger**: a day trip that fits one charge also names the nearest charger to the far end (from the charger lists you have downloaded), because winter range is the likeliest thing to fall short.
- **How the estimates did**: when you tap Plan this trip, the estimate is kept; once the day is over the Day trips tab sets it against what that day's driving used of the battery.
- The **Heavy rain or snow tomorrow** alert now says how many appointments you have tomorrow and when the first one is.
- Two new settings under **More, Settings**: **Weekend heads-up looks at** (Saturday and Sunday, Saturday only or Sunday only) and **Pause weather and weekend heads-ups until** a date, for a vacation.
- **Field check** has new items for everything in this release, so each can be tried on the phone and marked Works or Problem.
- A test now fails if a page script has something other than its imports or a comment on its first line, the slip that broke the trip page in 0.91.0.

### 5️⃣ Five suggestions, then more
- Day trips shows the five best first. **Show more** brings the next five and **Not this one** drops a suggestion and brings the next one up, with no new search.

### ☀️ "What can we do today?"
- Day trips is for any day, not only a bad-weather one. Places that look wet, stormy, snowy, or too hot or cold are left out; cloudy is fine; the nicer places come first.
- Day trips start from **wherever the car is now**: Home as a rule, but on a trip away, wherever it is parked (Home is only the fallback when the car's position is unknown). The way back ends where the trip started.
- **What can we do today?** leaves from the next half hour. Leaving times now run to 4 pm.

### 🏘️ Small towns, what else is near, and is it open
- **Small town** is a new thing to go to on Day trips: a town of 1,000 to 15,000 people. The town list comes from GeoNames (geonames.org, CC BY 4.0), fetched once on request from **More, Data updates, Small towns** and then kept in CarTrak's database.
- Each suggestion has **What else is near?** (other kinds of place and small towns around it, from what is already kept), **Is it open?** (Google's status and that day's hours, on your own key, kept for a day), **Park alerts** for national parks (a free National Park Service key; kept for three hours) and **Look up closures**, a link to a web search for a lake's or beach's advisories.

### 🏠 Back to Home, not to the start
- **Return to the start** goes back to where the route began, which is where the car is when you plan it: planning from a work stop sent you back to that stop. When you have a place named Home and the start is somewhere else, a new tick, **Return to Home, not to the start**, ends the route at Home instead (on by default), and the Google Maps link ends at Home too.

### 🐞 Bug reports in one place
- **More, Bug reports** is now one tap from More (not inside Developer) and holds everything for sending a problem: the link and the message for Claude first, then Write a report, the list of reports with how many are open, and the **debug report** you can make, copy or download right there. Keeping and clearing is folded away at the bottom.
- Developer keeps Tracking, Field check and Field watcher, with one link to the Bug reports page.

### 🦁 Pick what to go and see, and the kind of road
- Day trips can be limited to what you feel like: state park, beach, lake, zoo, aquarium, museum, waterfall, national park, historic site or amusement park. Only places with one near them are suggested.
- **Roads**: the usual mix, mostly highways, or back roads. Back roads are slower, so an hour reaches less far. The planner has a new **Back roads in Google Maps** tick, which asks Google to avoid highways.
- **Places are remembered for six months** in CarTrak's own database, so the place lookup is not asked about the same corner of the map again until then.

### 🕘 Your usual leaving time
- **More, Settings** has **Usual leaving time for day trips**, on the hour or half hour (9:00 am to start). Day trips reads the forecast for the hours you would actually be out there, so leaving at 8 or at 10 can give different answers. The Day trips tab has a **Leaving at** choice too, and the planner is filled in for that time.

### 🌧️ Heavy weather tomorrow
- A new alert, **Heavy rain or snow tomorrow** (off until you turn it on): from 7 pm, if tomorrow's driving hours bring heavy snow, heavy rain, freezing rain or a thunderstorm where the car is, it says how much and when, and suggests staying home or leaving early.

### ❄️ Snow on the road and rough roads
- A route leg is flagged **Snow-covered roads** when snow lies on the ground and it is freezing, and it costs more energy.
- A trip can be tagged **Snow or ice on the road** or **Gravel or dirt road**. CarTrak measures what each costs your car from the tagged trips and uses it when planning.
- A place can say how much of the way to it is gravel or dirt; a route there adds that cost.

### 🖥️ Wide screens
- Tires, Places, Maintenance, Analytics, Trophies, Help and Service history flow their cards into two columns on a wide window instead of one very wide card on top of another.

### 🛠️ Fixes
- A trip's page no longer fails to open in 0.91.0: a line about new tires had been put in the wrong place in its script.
- On a vacation, Day trips and the two weather alerts use the time zone where the car is: "leaving at 9:00" is nine o'clock there, and "tomorrow" is tomorrow there. Without a position they use the Default time zone setting.
- On a phone the five Insights tabs wrap onto a second row, so the last one is no longer hidden off the edge of the screen (report 32).
- Insights, Driving, Efficiency by average speed no longer shows an impossible figure (report 32 had 13 mi/kWh at 68+ mph). A speed band needs at least a kilowatt-hour of energy in it, and an efficiency above 7.5 mi/kWh is treated as a bad reading and left out.
- The weather request falls back to the basics if the service refuses the extra figures, so wind, rain and temperature keep working.

### ✍️ Tires: your wheels are suggested as you type
- The **Wheels and size** box offers the ones you used before, so a second set does not need typing again.

### 🛞 Winter rims, all-weather tires
- **More, Tires** has a new kind, **All-weather** (all-season tires made for winter, with the mountain-and-snowflake mark), so they are not lumped in with ordinary all-seasons.
- Each set can say which **wheels and size** it is on. When the new set and the one it replaced are on different wheels, the new-tires card says part of any difference may be the wheels, not only the tires.

### 🗺️ Nine stops and the way home in one Google link
- The planner's **Open this route in Google Maps** no longer lists the start as a stop of its own: Google begins at Your location, so nine businesses plus the way back to the start fit in one link instead of being cut short.
- A new tick, **Start from a different place**, puts the start back in the link when the route begins somewhere you are not.

## 0.91.0

### 🎯 Your best tire pressure
- **More, Tires** now has **Which tire pressure gives you the best range?** It reads the tires before each trip, scales them to 68°F, and sets each trip's energy against other trips at the same temperature and speed. Then it shows how each pressure band (2 psi wide) compares with your average, and which was best so far.
- It can only compare pressures you have driven at. With one pressure it says what to try (a few psi higher or lower for a few weeks, never above the maximum on the tire), and if the best band is the edge of what you have tried it says something beyond may be better.
- Only trips on the tires now on the car count, so a new set starts its own picture.

### 🛞 Did the new tires change your range?
- When a second set of tires is logged (More, Tires, or New tires in a service visit), a new card compares the set on the car now with the one it replaced. It matches trips by outside temperature and city or highway driving, leaves out wet roads, and says "not enough matching driving yet" instead of guessing.
- If the two sets are different kinds, such as winter against summer, it says part of the difference is the kind.
- For the first two months on a new set, each trip's page notes that efficiency can differ a little from earlier trips because of the tires.

## 0.90.0

### 🛞 Service and tires
- A service visit now has a **Date of service**, so one logged late (new tires last week) lands on the right day. It can be changed afterwards too, and the service reminders count from that date.
- A visit also takes an optional **Odometer**. A visit from an earlier day no longer gets today's reading by mistake.
- Choosing **New tires** offers to add the set to **More, Tires** on the same date.
- On **Tires**, the winter and summer buttons ask for the date the tires went on instead of always using today.

### 🧾 Service history, tidier
- Each visit shows how long ago it was, and the list says how many visits and how much in all. Tap a job name to see only the visits that include it.
- A visit's place can be changed afterwards, and the place box suggests places you used before.
- **Delete this visit** is on the visit's page.
- The history reaches back further than five years.
- Logging **New tires** also starts the **Tire rotation** reminder over.
- A visit logged for an earlier day no longer moves a reminder back past a newer visit.
- A date in the future is refused with a message instead of quietly becoming today.

### 🔔 Slow trouble
- New alert: **Slow tire leak**, when one tire keeps losing pressure day after day while the others hold steady.
- New alert: **12 V battery weakening**, when the small battery has been sinking for weeks but is not low yet.
- Both check once a day and speak at most once every two weeks. Turn them on under Notifications.

### 🗺️ Route planner
- When a stop's set time cannot be made, the warning now says the earliest it can be reached and how much earlier to leave.
- Search finds the route planner and saved routes.

### 🔧 Behind the scenes
- A test that sometimes failed while cleaning up after itself now waits for the car's background work to stop.

## 0.89.0

### 💾 Save a route over the old one
- **Save this route** no longer pops up a box asking only for a name. A name box opens under the button instead.
- When you opened the route from **Saved routes**, or another saved route already has that name, it offers **Update** (saves your changes over that one) or **Save as new** (keeps both). No more "Monday" and a second "Monday".
- An updated route counts as saved that day, so it stays for another two weeks.

## 0.88.0

### 🕛 Stops that keep their time
- On the route planner, the clock button on a stop sets **Be here at** (lunch at 12:00) and how long you stay. **Best order** now rearranges the other stops around it instead of moving lunch to wherever is shortest, and the plan shows **wait 20 min** when you would be early.
- If a set time cannot be made with the stops before it, the plan says how late you would be instead of quietly moving it.
- Stops filled in from your calendar keep their appointment times and lengths.

### ⏱️ Time at each stop
- A new **Time at each stop** (30 minutes unless you change it) makes leaving and arriving times realistic. Each stop can have its own length, and each leg shows the time spent there.

### 🏁 End where you want
- With **Return to the start** off, tick **Finish at the last stop** to keep the last stop last (Costco on the way home). Before, Best order could move it to wherever the day ended quickest.
- **Save this route** keeps the times, the lengths and this tick.

## 0.87.0

### 🔋 Your car's whole life, estimated
- **Insights** and **Trophies** have a new card, **Since the car was new (estimated)**. From the odometer and the driving CarTrak has recorded, it estimates the electricity that went into the battery over the car's life, what came from chargers with charging losses, what that cost at the price a kWh has cost you, and what the same miles would have cost in your gas car.
- The energy is a range. CarTrak may only have seen cold months, so it runs from your tracked efficiency to what mild weather gives (measured once CarTrak has mild-weather trips, assumed 20% better until then). It narrows as more seasons come in.

### 🏆 Trophies from before CarTrak
- The distance trophies (100, 1,000 and 10,000 miles, Around the world) count the miles the odometer already had, and show "Already reached when CarTrak began".
- The energy trophies (1, 10 and 100 MWh) count the energy estimated before tracking, using the low end of the range so none is earned too early. One not reached yet says how much of its progress is estimated.
- Trophies about a moment (a 150 kW charge, an early start, a 1,000-mile month) still need CarTrak to see them.
- Reaching these does not send an Achievement alert: they are not news.

### 🖥️ One top bar on a computer
- From 1280 px wide, the name, the car picker, the tabs, the car's status and the icons share one row at the top instead of two stacked bars.
- From 1700 px wide, the first three pages of your More list join the tabs.

This release also has everything under 0.86.1 below, which was not released on its own.

## 0.86.1

### 🗺️ Trips your phone only half recorded get their road
- A trip with just a few phone GPS positions, from a phone that slept with the screen off, was drawn as straight lines between them. **Estimate the route** and **Choose a different road** were hidden, because any phone track counted as the real one.
- Now a phone track counts only when its positions are no more than about 2 miles apart. Fewer than that, and the road is estimated through those positions (they are exact, so the road follows where you went). The trip page, the Day view, the trips map and **Estimate their roads** all treat these trips the same way.

### 🔌 Warming up before a drive is priced
- On a cold morning the car warms its cabin and battery from the home charger just before you leave. The battery does not rise, so those few minutes showed as a charge with no price. They now show as a **Warm-up** with the power the car drew and what it cost at your home price.

### ✍️ Smaller fixes
- A short trip the car reported only after it was over no longer shows an impossible average speed (over 75 mph across a couple of miles).
- The debug report now says whether the calendar, the weather warnings and the Google key for free plugs are on.

## 0.86.0

### 📅 Your calendar in CarTrak
- **More → Integrations → Calendar**: paste your calendar's private ICS address (Google's "secret address in iCal format", or Outlook's published calendar). It stays on the server like a key.
- **Home** shows **Today** (from 6 pm, **Tomorrow**): your appointments, the place each one goes to, and **Plan today's route**.
- The route planner's **Stops** tab has **Today's appointments** and **Tomorrow's**, which fill the stops in the order of the day and set the leaving time to half an hour before the first one.
- Appointments find their place among **Your accounts** and your saved places first, then by an address search of their location.
- **Trips are named after the appointment they went to.** Choose **Work** under the calendar's settings to count those trips as work too.
- Repeating appointments are followed: daily, weekly (every other week too), monthly and yearly, with dates taken out and single ones moved or canceled.

### 🌨️ Weather warnings
- **More → Integrations → Weather warnings** turns on the US National Weather Service warnings (free, no account, only a rounded area is sent).
- Winter storms, ice, floods, fog and high wind show on Home where the car is, and on each planned route.
- A new **Weather warning** alert tells you about a road warning where the car is, once.
- A new **Tomorrow's appointments** alert at 7 pm gives the first appointment, the low and any snow there, the warnings at your stops, and how much battery the day takes (with what to charge to).

### 🔌 Free plugs now
- With the Google Places key, the **Charging** page has **Chargers near the car** and each planned charging stop has **Free plugs now?**: how many plugs are free right now, as the networks report it to Google.
- It only asks when you tap, since each check is a billed Google lookup, and keeps the answer for five minutes.

## 0.85.0

### 🗺️ Save a route and open it on your phone
- The route planner's **Stops** tab has a **Save this route** button next to **Plan the route**. It keeps the stops, the leaving time and the two ticks, named after the day unless you change it.
- **Saved routes** at the top of the Stops tab lists them on every device you sign in on, so a route made on a computer opens on the phone. Each is cleared two weeks after it was saved, or sooner with **Delete**.

### 🏢 Paste a list remembers your accounts better
- **Your accounts**, under Paste a list, shows every account number with the place it goes to. **Change** searches for the right place and **Forget** makes the next list ask again.
- A company you picked before is now recognized by its name too, when its line has no number or a new one. It shows as **Remembered by name**. Two branches of one company are still asked about.
- Fixed: choosing a different place for a company that was already remembered was not kept, so the next list put back the old one.

### 🚙 Smarter with gas and hybrid cars
- **Low 12 V battery** no longer goes off every day for a healthy battery. Some hybrid and gas cars always report the 12 V charge as 0%, which was read as empty. The voltage still counts, so a real low battery still alerts.
- **A drive that only shows on the odometer is recorded.** A car can report the ignition on, speed 0 and an odometer that stands still for several minutes, then jump kilometers ahead. That drive used to be lost until the car first reported a speed. It now counts from when the ignition went on.

### 🔕 Fewer repeated alerts
- **Left open** is told once for the same report from the car, not again every twelve hours while the car sleeps with that report.
- **Car left unlocked** is told once each time the car is left unlocked. It is news again after the car has been locked or driven, not each time a sleeping car checks in or CarTrak restarts.

### ⛽ Live gas prices
- When the gas price service drops a connection, CarTrak tries once more a few seconds later, and the status says whether it did not answer in time or could not be reached.

### 🔒 Security and upkeep
- **A way to crash the server is closed.** CarTrak is now built with Go 1.27.4, which fixes a fault in Go's own web server (a crafted request could stop it).
- **Two more browser protections.** Once you have opened CarTrak over https, your browser is told to always use https for it, and the page policy is a little stricter. Nothing changes on screen.
- **Remote access uses a newer Cloudflare connector (2026.10.7)**, and the database library is newer. After updating, look once at **More → Integrations → Remote access** to see it still says connected.

### 📜 Changelog
- **0.67.0 is back in this list.** Its notes had slipped under 0.68.0 when that version was written.

## 0.84.1

### 🖥️ Tabs across the top on a computer
- On a wide screen the tabs used to be a sidebar whose items were spread down the whole height of the screen. They now run across the top, lined up with the page, each with its icon beside its name, and the page you are on is highlighted. The red dot on More sits in the corner of its tab. Phones keep the bar at the bottom.
- The layout now fits any desktop size by itself (1280, 1920, 2560, ultrawide): the page column grows smoothly with the window (up to 1700 px) instead of jumping between fixed widths, and Home uses as many columns as fit. When the window change moves cards to a different number of columns, they glide to their new places.
- On the **Live** page, the **Battery and motor** readings spread across the width of a wide screen instead of being squeezed into one cramped line.

### ✍️ Clearer wording
- **Paste a list** now explains itself with an example (two made-up lines that become one search), what the account number is for (remembering which place you picked), and that the "last met" lines under a name are skipped.
- **Doors and locks** (and the **Car left unlocked** alert) say plainly that CarTrak can only read the car: Ford gives it no way to send a lock command, so it cannot lock the doors itself. The alert is the nearest it can do.

## 0.84.0

### 🗺️ Sending a route to someone, and a route that ends where the car is
- Next to **Open this route in Google Maps** there is now **Copy link** and, on phones that offer it, **Share**, on the route planner and the long-trip planner. Send the link to a family member or paste it anywhere.
- When a route returns to where the car is, Google Maps could leave out the way back, because a destination that is exactly the start is dropped. The way back now ends a few meters from the start so Google keeps it.
- The start no longer always reads "Where the car is". When the car is at one of your saved places, the planner names it ("Home (where the car is)", a friend's house) and the legs use that name.

## 0.83.2

### 📍 Change how wide a place is
- On **Places**, each place has a size menu (Small to Huge, about 1 km), so a church with a big car park can be widened without deleting it and adding it again.

### 🔴 The red dot on More says why
- Opening **More** now shows what the dot is for at the top (for example "Supercharger list has an update", "A newer CarTrak is available" or a service that needs setting up), with a link to Integrations. Before, the dot gave no hint.

## 0.83.1

### 📍 GPS from the phone can keep the screen on
- On the Live page, **GPS from this phone** has a new tick, **Keep the screen on while recording**. A browser stops sending the phone's position as soon as the screen turns off, which is why most trips had no GPS points. With the tick, the screen stays on while CarTrak is open and recording. It uses more battery and it does not help once another app (such as a map) is in front. For recording with the phone in a pocket, use an automation app (More, Phone tracking).

### 🔑 Fewer token requests to Ford
- CarTrak now keeps the access token Ford gave it, so an update or restart carries on with the token it still has instead of asking Ford for a new one for every car at once. A burst of token requests is what Ford turns away with "too many requests" (HTTP 429), sometimes for hours.

### ✍️ Smaller fixes
- The **Why** card's sentence about temperature now reads "At 43°F the temperature was outside the range where your car is most efficient. Heating or cooling the cabin and a cold battery use extra energy."
- Bug reports no longer list the map's tile pictures as wider than the window, or the map box as cutting off its credit. They are meant to run past the edge.

## 0.83.0

### 🔎 Finding companies the way Google does
- **More, Integrations, Google Places** takes a Google Places key. With it, a pasted company list and the "search by another name" box find businesses by name through Google, which knows far more small businesses than the map's own search. Only the company name and Home's rough area are sent. Without a key nothing changes. **Test connection** checks the key, and the key is shared by every car and never shown again.

### 🌎 A pasted list stays in your country and near Home
- With US units, company names are now searched only in the United States. A business name used to match places on other continents (a company in Ukraine, an agency in the Philippines), and the list showed them as if they might be the company.
- A match more than about 1,500 miles from Home is not offered at all, and one is only taken without asking when it is within about 500 miles. Anything further waits for you to pick it.

## 0.82.6

### 🔎 Finding the companies in a pasted list
- Names are now searched without the commas and without "Inc", "LLC", "Corp" and the like on the end. A map reads "Acme, Inc." as a place called Inc. inside something called Acme, so many companies were missed only because of how the name was written. If the cleaned name finds nothing, the name as written is tried too.
- A lookup that **failed** (the service did not answer or turned CarTrak away) now says **Lookup failed** instead of **Not found**, so a company is not taken to be missing when the service never answered.
- The map data behind the lookup (OpenStreetMap) simply does not list many small businesses. For those, use the search box under the company with the town or the street address.

## 0.82.5

### 🦃 Holiday voices no longer guess where you are
- The holiday wording for trip and unplug alerts said things like "Home for the feast: trip ended" or "Home safe" even when the trip ended at a customer or anywhere else. Those lines no longer name a place: they just say the trip started or ended.

### 🛣️ A simpler notice for a trip with no road
- The notice is now one plain question: "the odometer says 18.0 mi but the shortest road is 10.3 mi. Which is right?", with one button for each. Before, it had four buttons and a long sentence. A trip with only one of the two distances still offers **Choose the road** and **Dismiss**.

## 0.82.4

### 📋 Pasting a customer list
- A list copied from a customer system often has a line under each company that only says when you last met (like "12 - Visit"). Those lines used to count as companies, used up the ten places and came back as "not found". They are now ignored, so only the companies are looked up.
- A company that goes by another name on the map than on your list: each company that was not found has a **Search by another name or town** box. The one you pick is remembered by its account number, so the next list fills it in by itself.

## 0.82.3

### 🧹 Smaller fixes
- The **Use road** and **Keep odometer** buttons on the straight-line trip notice are a full-size tap target.
- Bug reports no longer list a screen-reader-only word (such as "Trips" at the top of a page) as cut off by its box: it is hidden on purpose.

## 0.82.2

### 🛣️ A trip that could not get a road: keep the odometer
- The notice about a trip drawn as a straight line now has one button for each distance: **Use road 10.3 mi** or **Keep odometer 18.0 mi**, next to **Choose the road** and **Dismiss**. Before, only the road's length could be picked, so when the odometer was the right one there was no button that said so.

### 🧭 The guide's highlight fits
- In the guide, the highlight ring around a page's title could be measured before the page had finished drawing, so it cut across the first letters and left the rest outside. It now surrounds the whole title row, and is measured again once the page has settled.

### ✍️ Clearer wording
- **Longest day on the road** now says it counts charging as well as driving.
- The Charging step of the guide says the car's **owner** can enter what they paid (it said administrators), and points to **Prices and settings** for what a kWh costs.

## 0.82.1

### 🔑 Outside services are set up once for every car
- The Electrify America (charger list) key and the uptime monitor address were kept on the one car they were entered under, so another car said a key was needed even though it had been entered. Every outside service setting is now shared by all cars: the charger list key, gas prices, weather, maps, place names, road estimates and the uptime monitor. Whichever car it is entered on, the others use it, and a car can still keep its own value. Anything entered before is shared the next time CarTrak starts. Ford sign-in details stay per Ford account.

## 0.82.0

### 🖥️ A tidier Home on a computer
- On a wide screen the Home cards now flow down the columns, so a short card no longer leaves a big empty gap beside a tall one, and the top bar lines up with the page instead of sitting at the far left of the screen. Phones are unchanged.

## 0.81.0

### 💾 Backups that say what they are doing
- **Download small backup** and **Download full backup** now make the copy as a job: the button says it is working (with the seconds so far), and the download starts when the copy is ready. Before, the page waited silently while a large database was copied, and the connection could give up first, so it looked as if nothing happened.

### ✍️ Clearer wording
- **How far a charge goes** says where the suggested longest leg comes from (about 10% spare on the shortest figure, rounded down to a round number in miles or kilometers) and why 90% to 20% goes further than 80% to 20% (the points of battery between them).
- **Free up space** says plainly that nothing is removed automatically; picking 30, 90, 180 or 365 days only shows what is older than that.

- The **Other charge levels** list no longer shows two levels that go the same distance (they covered the same points of battery). It now compares 80% to 20%, 90% to 20% and 90% to 10%.

### 🐞 Bug reports for everyone, in one place
- **Anyone signed in can send a bug report**, not only administrators (viewers do not get the debug report option). Only an administrator can read the reports, make the link and mark them fixed.
- **All cars share one set of reports and one link.** Before, each car kept its own, so a link made while another car was chosen could answer "not found". Public report and trip links now also find the car they were made on.
- Saving is faster, and the sheet says whether it is collecting the debug report or saving.

### 🐞 Bug reports save faster and say why they are slow
- Saving a report no longer reads every kept report just to count them. While saving, the sheet says whether it is collecting the debug report (the slow part, only when ticked) or saving, with the seconds so far.

### ⏱️ Finding out why a page is slow
- A debug report now also lists the slowest requests **as this phone saw them** (the connection included), next to the server's own times. Comparing the two says whether a slow page was the server or the connection. It is kept in memory only and shown nowhere else in the app.

## 0.80.0

### 📡 Know when CarTrak is down, and when it is back
- **CarTrak back online**: a new notification (More, Notifications) when CarTrak starts and finds it was last running over five minutes ago, saying how long it was gone and since when. A restart to update is shorter and does not trigger it.
- **An uptime monitor**: a program cannot announce that it has stopped, so under **More, Integrations, Uptime monitor** you can paste an address from a monitoring service (for example a free Healthchecks.io check). CarTrak asks it every five minutes; when that stops the service tells you CarTrak is down, and tells you again when it is back. **Test connection** checks the address, and the last result shows on the card. A short guide, including how to also watch the Cloudflare tunnel, is in [Knowing when CarTrak is down](docs/uptime.md).

### 🏎️ Highway pace on long trips
- The Long trip tab has a new **Highway pace over the limit** (5 mph by default, kept on that phone). It is added to the highway stretches of each leg, which makes the drive shorter, and the **energy of each leg now follows its own speed**, from how your car has actually driven at those speeds, instead of one fixed highway figure. Legs checked on real roads use each road's own speed, so a stretch of town driving is not sped up.
- The routing service gives its own speed for each road (from the map's speed limits where they are tagged, with its own allowances), not the posted limit itself, so "over the limit" is an approximation.

## 0.79.0

### 🔄 Data updates
- At the top of **More, Integrations**, **Data updates** lists the lists CarTrak downloads and keeps (the Supercharger list, the Electrify America list and the gas prices): where each comes from, when it was last updated and how many entries it has.
- CarTrak **checks by itself once a day** (when the app is opened) whether a newer one is out. A list with a newer version shows **Update available** and puts the red dot on **More**; tapping **Update** fetches it. Nothing changes until you tap. **Check now** looks straight away.
- It also shows whether a **newer CarTrak** is out, with what is new. CarTrak cannot install itself (it runs in a container you stop and start on your server), so it says so.

### 🔗 Share a trip plan
- **Share** on a saved trip (Long trip tab, Saved trips) makes a link anyone can open with no sign-in, showing the plan as a plain page: the times, each charger with the energy, charge time and cost, and an **Open in Google Maps** button. It works for 1, 7 or 30 days, shows how often it was opened, and can be stopped at any time.
- By default it **hides where the trip starts** (usually home) and leaves that out of the maps link; tick "Show where the trip starts" to include it.

### 📈 Car data, easier to use
- The top of **Car data** is new: arrows to change the day, the time in large type, a taller chart with a battery scale (0, 50 and 100%), and a **slider** to drag through the day. Letting go shows the car at that time. Tapping the chart still jumps there. The date and time boxes and the button are gone.

### 🔋 12 V battery at rest
- **Vehicle health** now shows the 12 V battery's **resting voltage**: the average of the readings taken after the car sat for at least 30 minutes without driving or charging, over the last 14 days, with how many readings it is from. The live reading is the charging system's (about 14 V) and says little about the battery. About 12.4 V or more reads as healthy, under 12 V as low; a shop test is still the better measure.

### 🏆 More records and trophies
- New personal bests: **Longest charging session**, **Most trips in a day** and **Farthest between charges**.
- The Trophies page shows **miles tracked with CarTrak** at the top.

### 🔌 Charging and long trips
- Charges that are not at a place you named or a known Supercharger or Electrify America site are now named for their **city** ("Public charging in …") instead of one lump, and a charger is recognized from a little further away.
- **How far a charge goes** is cleaner: one clear line for your settings, other levels folded away, and a button for the longest leg. It says that only Superchargers Tesla has opened to other cars are used (newer V3 and V4 stalls, never destination chargers or the older stalls the adapter does not work with).
- The paste-a-list help no longer shows an example you found confusing, and a long label no longer gets cut off.

### 🐞 Bug reports
- **Bug reports** is now on the Developer page, with how many are open.
- A new choice, **When a report is marked fixed**: clear it at once, after a day or after a week. With "at once", marking a report fixed (by you, or by whoever holds the link) removes it straight away.

## 0.78.0

### 🚦 This outing: any category
- On Home, **This outing** keeps **Automatic** as the default (the rules decide) with **Work** and **Personal**, and now has an **Another category** drop-down with every other category: Medical, Charity and any you added under Trip categories. Pick one and the trips of the outing so far are relabeled, and the ones to come until you are back at Home.

### 🔌 Long trips, clearer
- **Starting from**: the Long trip tab now has its own start. It begins as the car's position, and you can change it to one of your saved places or search for an address, so a trip can start somewhere the car is not.
- **Each place you add has three choices**: **Drive through it**, **Stop for the night here (a hotel)** (tick **The hotel has a charger** if it does), or **Find a charger here**, which stops at the closest charger you can use to that place.
- **Plain charger choices with real numbers.** Every open Supercharger that lets other cars charge has NACS plugs, so you need the NACS adapter for them; the Magic Dock sites have a CCS plug built into the stall and need no adapter. The choices are now **All open Superchargers (I have the adapter)**, **Magic Dock sites only (no adapter)** and **No Superchargers**, each with how many sites it offers, and Electrify America (CCS) is a separate tick with its count.

### 🛣️ Long trips: real roads, a map and your times
- **Checked on real roads.** A plan is first worked out with straight lines made longer, which is badly wrong across water or round a lake (a leg that looks 130 miles can be 220 by road, like crossing the Mackinac Bridge). CarTrak now asks the routing service for the real road of each leg it picked and plans again until every leg is real, so stops are not missing where the road goes the long way round, and the times and distances shown are the real ones. It says when it could not check.
- **A map** of the whole trip, with the stops numbered.
- **Leaving at** and **the time you want to arrive by**: choose the day and time to leave, or give an arrival time and it suggests when to leave (for a trip that fits in a day). Each day says when the sun rises and sets and how much of the drive would be after dark.
- **Out of date notice.** Change a place, the start or a limit after a plan is showing and it says the plan is out of date, with a button to find the chargers again.
- **How far a charge goes**: from your own driving at highway speed, between your charge target and reserve and a few other levels, with the cold and hot figures when you have driven in them, and a button to use it as the longest leg.
- The planner is now at the top of the **Road-trip planner** page; the quick distance estimate is below it. The paste-a-list box no longer shows a made-up example.

### 🐞 Leaner bug reports
- The link now opens a **short index**: the note, page, device and layout facts of each report, with where to open the rest. A report holds the note, layout facts and the page's words; the long **debug report** is at its own address and is only included when you tick it (it is off by default).
- **Mark fixed** on a report (and whoever holds the link can mark one fixed once it is dealt with). Fixed reports leave the index and clear themselves a week later; **Clear the fixed ones** does it now.

### 🔧 Smaller fixes
- The charging time on the Charging page no longer shows a long string of decimals ("41.01459357160248 min"), and it no longer makes Home wait: the learned estimate is read in the background after the first time.
- "Choose the road" and "Dismiss" on the Trips list are bigger to tap.
- Category labels (Medical, Charity or ones you add) keep readable text on any color.
- The app now remembers which file and line an error came from, so a problem seen on a phone can be found.

## 0.77.0

### 🔌 Integrations, all in one place
- **More, Integrations** lists every outside service CarTrak uses (Ford, Remote access, Phone GPS, Maps, City names, Road estimates, Weather, Gas prices, Superchargers, Electrify America, Push alerts), one card each: what it is for, **what it sends**, and whether it is on.
- Keys and switches are edited **right on the card** (the same settings as before, so nothing is lost), and a saved key is never shown again.
- **Test connection** on Weather, Road estimates, City names, Gas prices and Electrify America asks the service once and keeps the result on the card.
- A small **red dot on More** (administrators) shows when Ford is not set up or a service you turned on failed its last test.

## 0.76.0

### 🛞 Do the winter tires change your range?
- **A Tires page (More, Tires).** Log each set (summer, winter, all-season) and the day it went on, in the past or today; **Winter tires on today** is one tap. Every trip now says which tires it was on.
- **A comparison that does not blame the tires for the weather.** Cold costs energy on its own and winter tires go on when it turns cold, so CarTrak compares only trips at the same outside temperature (bands about 9°F wide) and the same kind of driving (city or highway), and leaves out trips on wet or snowy roads. It says "winter tires use about 6% more energy at the same temperature, about 6% less range", with the lowest and highest temperature group and how many miles it rests on.
- **Honest about what it cannot know yet.** Until both sets have driven enough at the same temperature it says "not enough overlap yet" and what is missing, and it flags a result bigger than tires usually make. A first winter has no cold driving on the old tires, so expect a first answer a few weeks after the swap and a better one next winter.
- **An optional reminder** (Notifications, Tire swap reminder; off until you pick it): once in autumn when the daily high has stayed under 45°F for three days, once in spring when it has stayed over 50°F for five days with winter tires on. It uses the car's own outside temperature and stays quiet unless you keep a tire log.

### 📋 Paste a list of companies
- In **Plan a route with stops**, **Paste a list of companies** takes names one per line, with or without a number and country on the end ("Name-1234567-U.S.A."). The number and country are read and dropped.
- Each name is found by its number if you confirmed it before, then among your saved places, then by an address search near Home. Sure matches are filled in; doubtful ones show the choices and wait for your pick. Anything can be skipped.
- Places you pick are remembered by the number, so the next list fills them in by itself. Up to 10 companies are used per list; paste the rest as another day.

### 🔌 Long trips: pick the chargers
- **The route planner is tidier**: one **Plan a route** card with three tabs, **Stops**, **Paste a list** and **Long trip**, so only one is open at a time.
- In the Road-trip planner, **Long trip: pick the Superchargers**: give a destination and set the **longest leg** (hours, or miles), the **longest day on the road** and which chargers your car can use (NACS plugs with the NACS adapter, a built-in CCS dock, or either). CarTrak picks the fastest set of stops where no leg is over your limits and the battery stays above your reserve.
- A trip longer than your day limit is cut into days, with the night spent at a charger. **Plan this day below** fills the day's stops into the route planner, which adds real roads, the forecast and your car's usual efficiency.
- **Places you insist on.** Add a town to take one road and not another (like a town on the scenic route), or a **hotel you already booked** to end a day there. Each can be a stop to plug in at or just a place to drive through.
- **Superchargers first, Electrify America if you want it.** Only open Superchargers that let other makes charge are offered, from supercharge.info. Tick **Also use Electrify America** (it needs a free charger list key, pasted in Settings) and it is used when it saves enough to matter. When you left it off, CarTrak says how much time adding it would have saved.
- **Reviews and avoiding.** Each charger links to its reviews on PlugShare, and **Avoid this charger** plans around it from then on (**Allow again** brings it back).
- **Open in Google Maps** for each day and for the whole trip, split into parts of ten stops, and **Save this trip** to open it again later.
- **Each day reads like the Day view**: a row for every drive and charge with clock times, the battery on the way in and out, the energy added and what it should cost. The cost uses what a kWh has actually cost you at Superchargers and at Electrify America (so a subscription discount is already in it), or your average away from home when there are too few charges yet. Set **Leaving at** in the Stops tab to set the clock.
- **A hotel night names the closest charger** and how far it is, to charge there that evening or first thing next morning.
- Lists are downloaded about once a week; nothing about you or the trip is sent. A site can still be full or down, so check it before you go.

### 🗺️ A tidier Day map when GPS comes on partway
- When the phone's GPS was switched on partway through a drive, the day map drew only the part it recorded, as if the drive were shorter. The part before (or after) is now filled in with a dotted line from the car's own positions, in the same color as the drive.

### 📍 Record GPS from the top bar
- A new button next to Search turns on GPS recording from this phone from any page, and lights up while it records. It stays on as you move between pages (a browser still cannot record once the app is closed or the screen locks). The card on the Live page is the same switch.

### 🐞 Bug reports kept in the app, as text
- **Send a bug report** now keeps the report inside CarTrak: your note, the page's words, your screen, **layout facts** (what scrolls sideways, is cut off, too small to tap or hard to read) and the debug report. No picture, and no GitHub repository or token to set up.
- **More, Bug reports** lists them, with **Keep reports** until cleared or for 30, 60 or 90 days, **Clear older than 30 days** and **Clear all**.
- **See the page as it looked**: each report also keeps a copy of the page's markup and styles (nothing that can run), so a layout problem can be seen again at the same window size, with no screenshot to take.
- **A link to read them**: make one on that page (1, 7 or 30 days), copy it (it stays on the page, with a ready-to-paste message), and whoever opens it sees every report as plain text without signing in. It can be stopped any time, shows how often it was opened, and a new link replaces the old one.

### 🔔 One unit in notifications
- "Trip ended" and the weekly summary now show miles only ("28.0 mi"), not miles and kilometers. If your fuel units setting is metric they show kilometers only.

### 👁️ Easier to read in dark mode
- The numbered stop badges on the Day view (and on a planned trip) used white text on a bright green or amber circle, which was hard to read in dark mode. They now use the theme's own dark-on-bright and white-on-deep text.

### 🏷️ Charges name themselves
- A charge near a known Supercharger or Electrify America site is named after it, and otherwise shows its city, instead of "Unnamed place".

## 0.75.0

### 🐞 Send a bug report from any page
- **A "Send a bug report" button at the foot of every page** (administrators). It captures what is on screen, you type a short note, and one tap sends it. No more screenshots in a chat.
- **It records the screen it came from:** a picture of the whole page, the page's text, its address, the app version, and the screen in words (a phone or a computer, its size, touch or mouse, installed app or browser tab, theme, browser).
- **The debug report goes along** (ticked by default, last 24 hours) so nothing needs copying.
- **It goes to your own private GitHub repository**, never the public CarTrak one, as an issue with the picture and report attached as files, so it can be read later with the gh tool. Set it up once under More, Settings (a repository name and a token that can write only to it); the token stays on the server. Until it is set up the button explains how. Steps: `docs/bug-reports.md`.

## 0.74.0

### 🔇 A quiet car, noticed
- **Home says when a car has gone quiet.** If the car has sent nothing new for more than a day, a note says so and points to Health for its last 12 V reading: a parked car sleeps for hours, but a day or more usually means a weak 12 V battery or no cell signal.
- **New optional alert: Car stopped reporting** (Notifications; off until you pick it), at most once a day.
- **Old readings say how old they are.** The Low 12 V alert, the left-open alert and the left-unlocked alert now say "last reported this 15 hours ago" (a clock time only when it was within two hours), so a sleeping car's last words are not mistaken for news.

### 🔧 Smaller fixes
- **Peak power reads the same everywhere.** A charge showed "peak 10.5 kW" while its charging curve said "11 kW". Both now use a tenth of a kW for home chargers and whole kW for fast ones.
- **A car stops asking for what Ford refuses.** A hybrid has no charge schedules or departure times, and Ford answers 403 every time; CarTrak now tries those again once a day, not every half hour.

## 0.73.0

### 🔋 A charging time that learns from your car
- **"Time until 80% / 90% / 100%" uses your earlier charges.** It tells a wall outlet from Level 2 from a fast charger, learns how charging slows near full from your own sessions, and for fast charging takes the battery temperature into account (a cold battery is slower; a warm one in cold weather was preconditioned). The line under it says what it rests on. With fewer than two earlier charges of the kind it carries on from the power right now, as before.

### 🌀 Live moves with the car
- **A quiet background and small movements that follow the car's state:** a moving light while driving, a green glow and rising lights while charging, slow breathing and drifting z while it is parked and has not reported for a while, a padlock when locked, and warm air or cool flecks during a remote start.
- **Honest about how fresh the car's data is:** the car reports every 30 seconds to 10 minutes, so nothing follows speed or power moment by moment, and an animation stops when the last reading is too old for its state. Off in Data saver and with "reduce motion".

### 📏 Match your other mileage app
- **An odometer correction.** Open a trip, **Does the distance look wrong?**, **Match another mileage app**, type what the other app measured, and every distance taken from the odometer is scaled to match (GPS reads a little short, an odometer a little long). New trips use it; **Fix a day** applies it to older ones. It is also a setting.

### 🗺️ Add a stop to a trip's route
- **Tell CarTrak where the car went.** On a trip with an estimated road, **Add a stop the car did not report** searches for a place (up to five) and draws the road through it again, so a detour the car did not record can be shown.

### 📍 Places, condensed
- One **Add a place** card (Search, or Where the car is now) replaces two, each place has a single folded line for its charging price and service kind, and the intro is a line.

### 🚗 Renaming a car
- **Rename this car…** is in the car picker at the top, and a rename that fails now says why.

### 🔧 Smaller fixes
- The "Time until" row no longer leaves an empty percent box beside it.

### 🛠️ Fixes held from 0.72.1

### 🛠️ Fixes
- **The road-trip planner's number fields read properly again.** Fields with a unit (miles, %, kW) had their label drawn over the number since 0.70.0. The label is back above the box, as on the other pages. The page sweep now also checks for a label separated from its field.
- **A light drizzle before a drive now counts as a wet road.** Trips showed "Dry" after as little as 0.4 mm of rain in the hours before. Now 0.2 mm in the three hours before is enough for "Wet roads" (a small energy cost, about 2%). It still cannot see a passing sprinkle on one stretch of road: the weather comes hourly for an area about 30 miles across.

## 0.72.0

### ⚡ Charging, easier to read
- **Past charging is right at the top.** Under Right now come your three most recent charging sessions; **Show all** opens the rest in the same place. The cost calculator and the monthly cost, tips and records come after them, so there is no long scroll to reach what you charged last.
- **Right now is calmer.** The status chips sit on one line, "Reading from 9 min ago" on its own, and the Power figure only shows while the car is charging (it was a dash the rest of the time, leaving a lone tile).
- **The links under the page title are tidy equal buttons** (two across on a phone) instead of a ragged row with one left over. The same goes for Trips and the other pages that have them.

### 🧼 Cleaner button rows
- **Rows of buttons look like rows of buttons again.** Since 0.68.0 every row of buttons (Suggested setup's **See all** and **Hide**, **Open today** and **Yesterday**, **Save**, **Copy link**) sat inside a pill track meant for switches such as Automatic, Work, Personal. The track now appears only when one choice is selected.

### 🔄 The efficiency unit changes everywhere
- **"Did you know" follows the unit.** Tap any efficiency figure and every one on the page changes together (mi/kWh, Wh/mi, mi/% of battery), including the ones inside the "Did you know" sentence on Home, which used to keep the old unit.

## 0.71.1

### 🚗 The new icon actually reaches your phone
- **Icons have a new address** (`/icons/v2/...`). The new icon kept the old file names, so the offline copy the app keeps, the browser, the installer or anything in front of CarTrak could keep serving the old picture, even after removing and re-adding the app. With new addresses every one of them has to fetch the new files. Change the icon again later and the folder name changes with it.
- **The web app manifest is served with the right type** (`application/manifest+json`; it went out as plain text).
- A test now checks that every icon the app names exists and sits in a versioned folder.
- **After updating, remove the app from your home screen and add it again.** If the icon is still the old one, open `/icons/v2/icon-512.png` in your phone's browser: it should show the white car on blue.

## 0.71.0

### 🔧 Fix a day, one change at a time
- **Every change is one row**, with what is stored now on the left and what it becomes on the right, and what changed written under it: a trip that starts or ends minutes off, a distance that moves, a trip split into three or three joined into one, a charge that was not in the readings, a trip that should not be there.
- **Untick the ones you do not want.** Each row has a box (all start ticked, and **Tick all** and **Untick all** are there). The Rebuild button says how many it will make ("Rebuild 3 of 5 changes"), and only those are applied. The rest stay exactly as stored.
- Rows that already match the readings are still left alone and counted, not listed.

### 🚗 A new app icon, and CarTrak blue
- **The icon is a car seen from above with two trails of tire tracks behind it**, white on a Ford-style blue with a pale roof panel. It fills the shape your phone uses (no more white edge), keeps everything inside the part that is never cropped, and comes with a one-color version so Android's themed icons can tint it. The icon is drawn by a small script (`scripts/gen-icons.mjs`), so changing it later is changing numbers. Your phone updates an installed icon on its own schedule; removing and re-adding the app puts it there at once.
- **CarTrak blue is the default look.** Outside the holidays, and when you turn holiday themes off, the whole app wears the blue (a lighter blue in dark mode, a deep blue in light mode). The four plain seasons are no longer put on by themselves; they are still there to pick under Display and data. Charging still shows green.

## 0.70.1

### 🌦️ A trip says why its weather is missing
- **The "Why this efficiency?" card no longer says weather is off when it is on.** A trip the car recorded with only a few positions has rain and snow but no wind figure (working out the wind needs the path the car took). The card now says "Wind is not included for this trip: the car recorded too few positions along the way to work out the wind. Rain and snow are." It only suggests switching on the weather lookup when it really is off, and says plainly when a trip's weather could not be looked up.

### 🖨️ Printing and Save as PDF
- **Nothing floats over the text.** Field labels, the "Tracking" pill and the leftover unit boxes no longer print, so the Share and Distance cards read cleanly.
- **The colored part of a bar prints** (battery left and used on a trip), instead of an empty outline.
- **Fewer half-empty pages.** A card may run onto the next page instead of being pushed whole to a new one.
- **The printed map is complete.** It used to redraw for the wider page and print with its right half blank; it now keeps the size it was drawn at.

## 0.70.0

### 🧩 Fields, top bar and a button for the main action
- **Text fields have a label that floats.** The label sits in the field and moves up to its top edge when you tap it or it has something in it; a focused field gets a thicker accent edge, an invalid one turns red. Color pickers and the file chooser keep their plain labels.
- **The top bar gets out of the way.** It lifts onto a tonal surface once the page has scrolled, leaves when you scroll down to read and comes back the moment you scroll up.
- **Floating action button.** Places has **Add a place** and Maintenance has **Add a reminder**: tap it and the page scrolls to the form and puts the cursor in the first field.
- **Pages rise in a little** as they replace the last one (not at all if your phone is set to reduce motion).

### 🧹 Housekeeping
- The README lists trip planning, weather and the Material design; the docs cover touch feedback and the draggable sheet.
- An example time zone in the docs and in the setting's hint was swapped for a neutral one.
- The rain-learning code moved out of `weather/conditions.go` into its own file.

### 🪟 The More sheet works like a Material sheet
- **Pull it down to close it.** Drag the handle or the title and the sheet follows your finger. Pull far, or flick, and it closes; pull a little and it springs back. The backdrop fades as you pull.
- **It fits the screen again.** 0.68.0 left the More sheet narrower than the screen, with the bottom bar showing around it; it is full width and sits on the bottom edge again.
- **Closing it returns you to the button you opened it from**, and screen readers are told it is a dialog.

### ✨ Material 3 Expressive
- **Rounder, bolder shapes.** Cards and sheets have larger corners, page titles are bigger and heavier, and cards carry a trace of your accent color instead of plain gray.
- **Controls that respond.** A pressed button squares off a little and springs back, the pill behind the chosen tab grows out of its icon, and a switch's thumb springs across and shows a check mark when it is on.
- **Fields show their state.** A focused field gets a thicker accent edge, and one holding something invalid turns red.
- **Dialogs keep your keyboard inside them.** Tab no longer wanders out of an open sheet to the page behind.

### 🧱 Easier to keep up to date
- **One place for the design's values** (`css/tokens.css`): corners, spacing, text sizes, motion and shades. The next design release is a change there, and `docs/DESIGN.md` lists the steps, the rules and what is not Material yet.
- **A test guards it:** components may not use raw sizes or colors, every token they use must exist, and every stylesheet and script must be in the offline list. `docs/design-check.js` is a script to paste into the browser that sweeps every page for sideways scroll, small tap targets and low contrast.

### 👆 Taps you can feel
- **A ripple spreads from your finger** on buttons, tabs, tiles and list rows.
- **A short vibration** when you flip a switch or press a button, a firmer one for Delete. Android only: iPhone does not let web pages vibrate. **More, Display and data, Touch feedback** turns it off, and it stays off if your phone is set to reduce motion.

### 📐 Small fixes
- A card that follows a row of number tiles (Trips) has a gap above it instead of touching the tiles.
- Small round buttons and the chips that filter lists are 44 px tall, easier to hit.

## 0.68.0

### 🎨 Material design, all the way through
- **Everything you tap now answers.** Buttons, rows, tabs and sheets darken a little under your finger (and on hover with a mouse), so a tap always feels received.
- **Four kinds of button, each with one job.** Filled for the main thing to do, tonal for another way forward, outlined for a safe choice beside it, and plain text for the quietest. All are pill shaped.
- **The bottom bar marks the page you are on** with a soft pill behind its icon, as Android shows it.
- **Cards, sheets, chips and the Saved message share one set of shapes, sizes and shades**, and headings use one text scale, so a heading means the same thing on every page. Cards inside cards sit a shade deeper, and anything worth a look is tinted with your accent color. It follows light, dark and the seasonal colors.

- **On and off settings are switches.** A checkbox that turns something on or off is now a Material switch; a list of things to pick from (days of the week, report columns) keeps its boxes.
- **Quiet buttons are plain text.** "Not now", "No", "Cancel" and "Hide" no longer look as heavy as the button beside them, and deleting something is an outlined button.
- **One set of shapes everywhere.** Buttons, fields, chips, cards, sheets and the segmented switches are defined once now, and the corners of the History, Trips, Charging and More cards use the same sizes.

- **Cards without outlines.** History, Trips, Insights lists and More now show a card by its shade, not a border; a trip or charge keeps its colored edge, which says what kind it is.
- **One text scale.** Small and medium text on every page snaps to the same few sizes instead of about twenty slightly different ones.
- **Sheets rise and fade in** the Material way (and stay still if your phone is set to reduce motion).
- **Contrast check.** Every text color on 34 pages was measured in light and dark; the one blue that fell just short in light mode is a little deeper, and the red of the Tracking pill and alert badge is now one shared color.

### 🧭 Small fixes along the way
- **Wrapped has a back arrow** at the top left that goes to the page you came from (it used to be a × that always went to Insights).
- **The links under the Trips title wrap** onto a second line instead of scrolling sideways and cutting off "Reports".
- **Shorter wording** on Backup, Field check, Trip rules, Car data and Health.

### 🛣️ Estimate the route, told straight
- **A trip with too few recorded positions says so** ("this trip has too few recorded positions to draw a road") instead of blaming the routing service, which was never asked. Your debug report showed the road lookup working (13 of 13 trips that had positions); the 14 failures were two trips with nothing to route between.

## 0.67.0

### 🧭 Getting to a page in fewer taps
- **The More sheet starts with "Find a page or setting".** Type what you want (Places, Fix a day, Notifications, a setting) and go straight there. Your logs showed More, then "Everything else", then a hunt through pages; "Everything else in More" is now **All pages and settings**.

### ✂️ Shorter help text
- **The help under 22 settings is about half as long**, with the same facts: the Ford redirect, time zone, battery size, city names, maps, the mileage rate, bump level, road estimate, service visit, vehicle type, the weather lookup, the home charger's efficiency, cheaper hours, the EIA key, battery reserve, charging budget and the plug-in reminder, and the sign-in, city lookup, map tile and routing server addresses.
- **Notifications is shorter too** (the intro, holiday voices, the alert list's note and the slow fast charge alert).
- A scan of every page as it is shown found 125 long text blocks; these were the wordiest pages. Health, Backup, Field check and Trip rules still have explanations of 110 to 250 characters.

### ✂️ A tidier, shorter route planner
- **Shorter wording** on the planner and the place search ("Up to 10 stops. Search a business or address, or pick a saved place", "Best order (least driving)", "Return to the start", "Not found. Add the town, or type the address").
- **Stops are tidier.** A chosen stop shows its name once (it showed "Where the car is" twice) with the address under it, and only the buttons that do something: the start cannot move, the first stop cannot move above it, and a single stop has no arrows. No more empty rows.

### 🩹 A road lookup that fails now says why
- **"CarTrak didn't answer just now. It may be restarting after an update" was the wrong message.** When the routing service (or the address search, or a test alert) failed, CarTrak answered with a code the app reads as "the server is restarting" and hid the real reason. They now show what actually went wrong, such as the routing service being busy.
- A lookup for the roads of a trip now gives up after 35 seconds and uses the one road the service gives for the whole trip, so it cannot run into the 100-second limit of the tunnel in front of CarTrak.

## 0.66.0

### 🧭 Getting where you want to be
- **A trip drawn as a straight line has an "Estimate the route" button.** One tap works out the road closest to the odometer between the places the car reported and draws it. A trip that already has a road offers "Choose a different road" instead.
- **Tapping a notification opens the page it is about.** Left open, car left unlocked and the other door alerts open Live; low battery opens Charging; arriving and leaving a place open the Day view; a new trophy opens Trophies; low disk space opens Status. The ones that already opened the right page (a trip, charging, service) are unchanged. Older entries in the notification list open the same pages.

### 🏠 A calmer Home
- **Home shows what you check every day and folds the rest away.** Up front: the battery, what needs attention, the day and the month, and the last trip. Behind one row, **More details**: charging (it comes forward by itself while the car is charging), the vehicle's readings, the map and location, tires (they come forward if there is a pressure warning), doors, and the vehicle health summary. The row stays open or shut the way you leave it.
- **The battery is the first thing on Home again**; the work-or-personal outing card moved under it.
- Chosen from what the tracking logs showed you opening most (Trips, Live, Charging, the trip pages) and what Home had that you never opened. If a card you want is folded, tell me which and I will move it up.

## 0.65.2

### 🧠 Uses your spare memory
- **The database now keeps up to 256 MB of itself in memory** (SQLite's own default is about 2 MB), so once it has warmed up, pages, charts and lists are read from RAM instead of the disk. It only fills as data is read, and `CARTRAK_DB_CACHE_MB` changes the size (8 to 4096) if you want more or less. The slow figures Home asks for are also reused for 45 seconds instead of 20, and still thrown away the moment anything is changed.

### 🧵 Pages no longer wait in line for each other
- **The database can now answer four requests at once** (it used one connection, so a page asking for a dozen things made each wait for the one before it while the processor sat idle). Reads run side by side; a change takes the write lock as soon as it starts, so two changes never collide, and a test hammers it with writers and readers together. `CARTRAK_DB_CONNS` changes the number (1 to 8; 1 is how it was). The memory cache is split between the connections, so the total stays what `CARTRAK_DB_CACHE_MB` says.

### ⏱️ Faster rebuilds, gentler road lookups
- **Fix a day is about two and a half times faster** here, and should gain more on a NAS disk: the scratch database it replays into no longer waits for the disk after every write. A month still says it can take up to a minute while it works.
- **Working out roads is gentler on the free routing service.** Choosing between roads makes a few requests for each trip, so they are spaced out to about one a second, and the road estimates run five trips at a time with a count of how many are left. It is slower, but it will not get your address blocked.

## 0.65.1

### 📐 The leftovers of the consistency pass
- **Every number you type now shows what it counts in**, in the same box as a price: the percentage and kW on the road-trip planner, the minutes, the speed and trip length, the distance and days of a service reminder, the kWh a charger reported, the distance of a trip and the minutes at Home. Miles or kilometers, mph or km/h follow your choice of units.
- **Less on the screen.** The More sheet has two fewer rows (the guided tour and Help are one tap away from the ? at the top, which opens Help), the red Tracking button steps aside while a sheet is open, and the "car reported" line shows only on Home (Live says it itself, so it was shown twice).
- **Battery and motor on Live is even**: three readings on each side. The battery power row now says "Idle" when nothing is flowing, instead of disappearing and leaving a gap.
- **Trips that could not get a road stay on the list.** The "Done, except these trips" list used to exist only on the page right after the estimates ran, so opening one trip and coming back lost the rest. They are now kept, and listed at the top of Trips with why and three choices each (**Choose the road**, **use the road's length**, **Dismiss**) until you have dealt with every one. Trips that were given up on before are listed again.
- **Wrapped has a title** (for the browser tab and screen readers), and **links inside list rows** (the "Open" of a trip to review) are finger-sized.

## 0.65.0

### 🎨 A steadier look (the first step of the cleanup)
- **One page header everywhere.** The "← More" line and the page title are now one header: a finger-sized back arrow with the title beside it, on every page that has a back link. (The arrow goes where Back goes, see below.)
- **Pages with a title but no back link of their own** (Notifications, Help, Year in review, Data check, All cars) get the same arrow, to the page you came from.
- **The bottom bar is five items: four pages and More.** It was seven, with tiny labels. The pages that no longer fit (Live, Health, Data and any others you had in the bar beyond the fourth) moved to the top of the More sheet, so nothing is lost; **Customize the bar** still lets you choose which four.
- **"Saved" and "Removed" read the same everywhere**: one short message above the bottom bar for every change you make, instead of each page finding its own words.
- **Every typed field is the same height and shape**, a number selects itself when tapped and brings up the number keypad, and **long help text is folded to two lines with a More button**, so the answer is not buried under the explanation.
- **Trips has one row of filters** (category, how far back, List or Map) instead of three stacked bars.
- **Links that stand alone on a line** are finger-sized rows without an underline, and **number tiles never leave one alone** on a phone: an odd one out spans the row.
- **"car reported just now"** shows on Home and Live only, not under every header.
- **Trips has a title**, like Charging.
- This follows Google's Material 3 ideas (consistent sizes, 48 px touch targets, a top bar with a back arrow, no stray link styles) without its component library, so it looks the same on a Samsung and an iPhone. Navigation (the bottom bar) and page-by-page cleanups come next.

### 📐 The same figure looks the same everywhere (the start of a full consistency pass)
- **One way to write money, times and dates.** Money is written `$1,000.00` (thousands separators and two decimals) and a drive is "1 h 5 min" on every screen. Before, the money and the hours-and-minutes were each written separately in about ten places, with small differences (some said "2 h 0 min", one showed decimal hours).
- **United States formatting by default.** Dates read 11/02/2026, times use the 12-hour clock and large numbers use commas, whatever language the phone is set to. **More, Display and data, Numbers and dates** offers Canada, United Kingdom, Australia and Germany, per device.
- **One box for a typed price or rate.** The price per kWh at a place and at a charger, what you paid for a charge, a service visit's cost and the mileage rate are now the same finger-sized box with the currency in front and what it is (per kWh, total, per mile) after, and the number selected when you tap it. Before each was its own size and wording.
- Still to come in this pass: the other number fields (minutes, percentages, kWh), dates and times typed in, and "Saved" feedback that reads the same everywhere.

### ⚡ A faster Home
- Home and the pages it shares asked for a dozen slow figures at once (records, day, gas today, charging summary, plan ahead, insights, the current outing), each waiting its turn on the one database connection. Each is now reused for 20 seconds, and thrown away the moment anything is changed, so a page you come back to is quick and a change shows at once.

### ◀️ Back goes where you came from
- **The phone's Back button no longer jumps to a random page.** A page's own "← More" link used to add a step to the history, so after using one, Back went somewhere odd. The app now keeps a note of the pages you opened, in order, and the "←" link at the top of a page goes to the page before it, exactly as Back does. Redirects (the getting-started page, adding a first car) and the Day view's previous and next day arrows replace the page instead of adding a step.
- **The "←" link names the page you came from.** Open Stats from Trips and it says "← Trips", not "← Charging". Opened from a bookmark or a notification, it keeps the name and place its page gave it.

### 🔎 Find a place by its business name
- **Type a business name, not just an address**, anywhere you add a place: "flexible circuits" finds it. Several places with the same name come back as a list, **nearest first**, each showing its name, what it is, a short address and how far away it is. Adding a place from the result fills in its name for you. It uses OpenStreetMap like the address search did, so a business has to be listed there; if not, add the town to the name or type the street address.

### 🛣️ Choose the road for a trip
- **A trip with no phone GPS now has a Choose the road button.** It works out the roads between the places the car reported, a stretch at a time, and shows each one's length next to what the odometer said: **the road closest to the odometer**, the quickest and the shortest. Pick one and it is drawn. New estimates now use the road closest to the odometer on their own (before, the quickest road through the places was taken), and a trip that was tried and given up on can be fixed by choosing a road.

### 🔔 Updates that wait for you
- **A notice at the top of every page while something needs updating**: CarTrak itself (with how to update it through TrueNAS) or any part with a newer version, such as the Cloudflare connector. It stays until it is updated or you tap **Hide** on that notice. A hidden notice comes back when something newer than the hidden version is out, and **Show them again** brings them all back. Admins only, and hiding is per device.

### 📊 Where your driving goes
- **Trips** shows each category (work, personal, medical, and so on) as a share of your driving: one bar with percentages, and for each category the miles, the trips and the time spent driving, as a share of the range you picked. The Trips page also has a title now.

### 🛠️ Fix a day
- **"Choose a stretch of seven days or less" for exactly seven days.** When the clocks go back, seven calendar days is 169 hours, and the limit counted 168. Fix a day now covers **up to 31 days**, with **Last 7 days** and **Last 30 days** buttons beside Yesterday, Today so far and Last 3 days, and **Pick a whole month** (any of the last twelve) to redo a month in one go. The old one-week limit was not needed: a rebuild only loads a few numbers per reading (not Ford's full raw detail) and replays them in a scratch database, so a month is small. You still see exactly what would change before anything does.

### 🧭 Route planner fixes
- **The legs said "undefined → undefined" and "NaN h NaN min".** The names and distances of each leg were sent under names the page did not read. Fixed, and a test now checks the exact names.
- **Address search is biased to where you are.** "Salon Innovations" found a place in Finland. The search now prefers matches around the car's position (a box about 300 miles wide, rounded to a whole degree, never the exact place).
- **A cleaner row for each stop.** A stop you chose shows its name with a **Change** button instead of a search box (tapping Find on "Where the car is now" searched those words as an address), and the move and remove buttons sit on one line.
- The temperature group reads "50 to 59 °F" instead of "10 to 20 °c".

## 0.64.0

### 📍 Add a place by its address
- **More, Places** has a new **Add by address** card. Type a street and town, tap Search, pick the right match, name it and save. The address is sent to OpenStreetMap to find the spot (the same service as city names, so it stops when **City names** is off) and only the spot is saved, never the address.

### 🔋 Battery health as a percentage
- Battery health now shows the latest battery size as a **percentage of new**, such as 96.1%. Enter the size when new under **Settings, Battery size when new** (Ford does not send it). With none entered it compares with the first weeks CarTrak saw.
- **The wandering estimate is smoothed.** Ford's capacity figure swings a few percent with the weather and charge level. The card now uses the middle reading of each day and the middle of a month of days, so a few odd readings no longer move it.
- **Trip energy no longer jumps with each report.** An estimated trip used the single latest capacity reading; it now uses the middle of the last three weeks, so the same trip gives the same kWh whenever you look.

### 🧾 Software version note
- Ford does not send the car's software version (checked against a full export of every field). **Health** has a new **Software version** card where you write down the version you see in the car and the first day on it, so a change in efficiency or battery size can be lined up with an update.

### 🌧️ Rain and snow in "Why this efficiency?"
- **Trip detail now has a Weather line**, such as "Light rain · 41°F · 12 mph headwind", and one sentence on what the temperature, wind and rain together cost the trip. **Rain** and **Snow** are listed as reasons beside speed, temperature and wind, with a chip on the trip, and they are taken out of "everything else". Home's "where did the energy go" list gets them too.
- **It learns your car.** The rain and snow figures start as rough fixed estimates (3 to 12 percent more energy by how hard it falls, 8 to 15 for snow). In the background CarTrak fills in the weather for your last four months of trips, a few days at a time, and once there are six wet and six dry trips it measures what rain really costs your car and uses that instead. The card says when the figure is measured.
- The optional wind lookup is now the **Weather lookup for trips** in Settings (wind, rain and snow, still off by default, still only a map cell about 30 miles wide and the date).
- Also fixed: the weather answers kept for a day are asked for again once, to get the rain figures; after that they are kept.

### 🧭 Plan a route with stops
- **The road-trip planner takes up to ten destinations**, not just a distance. Type an address and tap Find, or pick one of your named places. For each leg it shows the distance and time, the battery you would arrive with, the forecast for the hours you would be on it (rain, snow, temperature, sun, headwind or tailwind), and how much energy it uses. The energy is how your own car drives at that speed and in that temperature, plus the wind and rain effect. It adds a charging stop where the battery would fall below your reserve.
- **The answer comes first:** "Leave at 82% and you will be back at Home with about 24%", then a warning for each kind of weather on the way: **rain**, **snow**, **freezing weather** (and rain close to freezing, for ice), **strong wind** and **hot weather**, each naming the stops it is on the way to, and how much the wind and rain add to the energy for the whole route.
- **A day of customers:** tick **Find the best order** and the destinations are put in the order that takes the least driving (it checks every order, so it is exact, and says how much time it saves), and **Come back to the start** ends the day at home.
- **Open this route in Google Maps** sends the whole route, in order, to Google Maps. A route with more stops than Google accepts becomes parts, each carrying on from the last. Nothing is sent anywhere until you tap the link.
- The planner needs the **Weather lookup** (for the forecast) and **Road estimate** (for real roads) in Settings; without them it says so and uses the temperature now and straight lines made 30% longer.

### 🌦️ Wet roads and sun
- A road that is **still wet after the rain stops** now counts (about as much as a drizzle), so a trip just after a shower no longer looks dry. Trips that are neither clearly wet nor clearly dry are left out when CarTrak learns what rain costs your car.
- The Weather line also says **sunny or some sun** (information only, no energy effect claimed, because hot weather is already part of the temperature figure).

### 🎬 Wrapped file name
- The picture you share or download from Wrapped is named by its period, such as **2026.10 CarTrak Wrapped.jpg** (a year is **2026 CarTrak Wrapped.jpg**), so they sort in order in your photos and downloads.

## 0.63.3

### 🎬 Wrapped
- **An October Wrapped opened in November wore the November theme** (the turkey, the amber glow). A Wrapped now wears the theme of the month it is about: October is Halloween, December is Christmas, and so on. A theme you chose in Display, or Off, still wins.
- **Sharing the infographic sent a blank picture.** The picture is now shared as a JPEG (about 170 KB) instead of a PNG (about 1.5 MB, which some phones and apps hand over blank), and only the file is shared, with no title beside it, because some apps take the words and drop the picture.
- **New Download button** beside Share picture saves the picture to your device without going through the share sheet. If the share cannot send a file at all, Share picture falls back to saving it, as before.

## 0.63.2

### 🐞 Fixed in the trip purpose picker (from 0.63.1)
- **The row of category buttons showed on every trip card all the time** (Personal, Work, Medical, Charity), which made the list far too busy. It should have stayed hidden until you tap the purpose chip. The row is now hidden at rest: the card shows only the chip (Work ⌂), a tap opens the choices and a tap on one saves it and closes the row again.
- A page-wide rule now makes anything marked hidden stay hidden whatever else its style says, so this cannot happen on another screen.

### 🔌 A remote start while plugged in is not a charge
- When you remote start the car while it is plugged in, the car runs the heater or cooler from the charger and reports it as charging: a few minutes at a few kW that add nothing to the battery (for example "Charging, 8 min, 95% → 95%, no price"). Those sessions are now shown as **Remote start** on the Charging page, with "heating or cooling, not a charge" instead of "no price".
- The **Day view** no longer lists them as a charge (the remote start row is already there), so "You charged 2 times" counts only real charges, and the Charging page's monthly totals leave them out.
- A session counts as one only when it added less than half a kWh and a remote start was going on at the same time, so a real top-up is never hidden.

## 0.63.1

### ✏️ Change a trip's purpose right on its card
- On the **Trips** list, tap the purpose chip (Work, Personal and so on) on any finished trip and a row of your categories appears. Tap one and it is saved at once, with no need to open the trip. The chip then shows ✎ (set by you), the notes you wrote are kept, and the totals at the top update. Admins only; a trip still in progress has no picker.

### 🙈 Dismiss trips that cannot get a road estimate
- The "Some trips could not be estimated" box now has a **Dismiss** button on each trip and **Dismiss all**. A dismissed trip stays a straight line and is not offered again. A trip that the car reported too few positions for is now left alone automatically after the first try, since the car will never send more.

### 🐞 Fixed
- **A remote start showed twice in the Day view** (same times, same kWh). Every time CarTrak restarted, as it does with an update, a background pass went over readings that had already been seen live and recorded the same remote start again. A start that is already recorded is now never added twice, and a pair left by an earlier version is tidied the next time CarTrak starts.
- **Day headings sat in the middle of the grid on a wide screen.** On a computer the Trips list is laid out in columns, and a day's heading took one cell, so "Tuesday, Oct 27" could appear between Wednesday's cards. A heading now spans the whole row and each day starts on a new row.
- **The Charging page now has the same day headings** ("Tuesday, Oct 27 · 2 charges · 28.9 kWh") above its sessions.
- **Plan a trip from the Charging tab jumped to the More tab.** A page that belongs to no tab (Plan a trip, Trip rules and so on) lit up More even when you had opened it from Charging or Trips. It now keeps the tab you were on. Opening it from the More sheet or the More page still shows More, and a page opened directly by its address also shows More.
- **The cost row on a charging session was squeezed on a phone** ("Edi t", "$5.8 7", "$0.15/kW h"), because the gas line added in 0.63 made the row too wide. The row now wraps: the price, the price per kWh and the gas figure stay on one line when they fit, and the "home price" label drops below when they don't. The Edit button keeps its size.
- **A "Bump while parked" alert after a short drive.** The car is only asked about every ten minutes when parked, so a drive between two readings never showed the ignition on, and the jolt of parking looked like a bump (it fired at the same moment as the plug-in on Oct 29). An odometer that is further on than at the reading before now counts as the car being in use.
- **Home loaded slowly while a charge was going or right after a trip.** The page asks for a dozen things at once, and half of them each read and priced every charging session, one after another (the database answers one question at a time). The priced sessions are now shared for a few seconds between those requests and refreshed when you save a charge, a place or a setting.
- **The remote start icon was a box with an x** on phones whose font lacks the power character. It is now a drawn power symbol.

## 0.63.0

### 🔴 Track every car at once
- On **More → Developer**, an administrator of the whole installation with more than one car gets an **Every car, not only this one** box. With it ticked, Start, Add an hour, Stop and Download apply to every car. The zip then has a folder for each car (car-1, car-2 and so on), each with its own files. The requests and the pages and taps of the phone are recorded by the car that was on screen at the time.

### ⚡ Faster and steadier
- **What costs you the most** (Home) is worked out shortly after CarTrak starts, so the first visit after an update no longer waits ten seconds for it. If it is still being worked out, the card stays away until the next visit instead of holding the page up.
- The kilometers per kWh figure that the savings use is kept for a minute, so the Savings, Day view and Charging pages share one calculation.

### 🐞 Fixed
- **Insights** could stop with "Cannot read properties of null (reading 'reduce')" on a car with little data, because the driving, charging and battery reports sent a missing list as null. They now send empty lists, and the page also copes with a missing one. A test now checks every report for it.

### ⛽ Gas comparison on the Charging page
- Each charging session card shows what the same range would have cost in the gas car, under what you paid ("gas $9.20"), as the Day view already does.

### 🧭 Names, reading width and tap targets
- **Efficiency insights** is now **Efficiency details**, so it is not confused with the Insights tab.
- Paragraphs are no longer stretched across a wide screen: lines stop at about 70 characters.
- Links inside a sentence and the "Add a fill-up by hand" style rows have a larger tap area without moving the text.
- **app.js** is back under 200 lines (the update notice moved to its own file).
- Checked with awkward data: 150 trips over 30 days with very long place names and notes, a 14-trip day, 40 charges. Nothing overflowed on a phone.

## 0.62.3

### 🔍 From a review of the whole app
- **Trip labels explain themselves.** A trip labeled by the work day rule now shows a ⌂ mark, and one set by This outing shows ⇄ (like ✎ for your own label and ⚙ for a rule). The trip page said "Default. Choose to override." for them, which was wrong; it now says what set the label.
- **Easier to tap on a phone.** The back link at the top of every page (← Trips, ← More and so on) was 21 px tall and is now a full 44 px target, and the small ? help buttons on Car data grew from 32 to 40 px.
- **Private answers are never cached.** Every answer from the app's own API now says Cache-Control: no-store (map pictures still cache), so a browser or a proxy does not keep vehicle data.
- **The tracking export's README** says that the names of pages and buttons you tapped, which can include a place name, are kept even when positions are left out.
- Checked on all 56 pages at phone width: nothing scrolls sideways, there are no script errors, and every control has a name.

## 0.62.2

### ⛽ Each charge against gas, in the Day view
- Every charging row in the **Day view** now shows what the same range would have cost in the gas car next to what you paid ("27.0 kWh · gas $9.20"), and opening the charge says how much it saved. It uses what you paid when you entered it, the estimate from your price otherwise, and the gas price where the charge happened.

## 0.62.1

### ⛽ A day's charging against the gas car
- The **Day view summary** now says what the day's charging would have cost in the gas car: the distance the energy added would go, the gas price where each charge happened, and what that saved (or cost more). Before, only the month and year figures on Home and Charging made the comparison.
- The **Today** card on Home adds "saved $X against gas" next to what was charged.
- It is worked out charge by charge like the month figure, so a day with no charging shows nothing.

## 0.62.0

### 🛠️ Developer
- **More → Developer** is one place for the Debug report, Field check and the Field watcher. It replaces the separate Debug report and Field check links on the More page.
- **Field check answers are kept on the server** as well as on the phone, so the **Debug report now has a FIELD CHECK section** and nothing has to be pasted.

### 🔴 Tracking
- On the Developer page, **Start tracking**, use the app, then **Stop tracking** and **Download everything (.zip)**. While it is on, a red **Tracking** button shows on every page of the phone, and it stops by itself after the hours you choose (1 to 12, 4 by default; Add an hour extends it).
- The zip holds everything in that stretch: the Debug report, every reading the car sent with all its raw fields (and as columns), the trips and charging sessions, what CarTrak decided (including each settings change, by name and never the value), the alerts sent, every request the app made with its status and time (never the request itself), the pages opened, the buttons tapped by their label (never what was typed), errors on the phone, and the Field check answers.
- A checkbox decides whether positions and the VIN are included (on by default, since it is for you). The file says which it is.
- Tracking records the car on screen. Nothing is recorded when it is off.

## 0.61.2

### 📅 Day breaks in Trips
- The Trips list now has a heading each time the day changes, such as "Tuesday, Oct 27 · 8 trips · 70 mi", so a long list reads day by day. The counts are for the trips shown in the list.

### 🏙️ Fewer missing cities
- Trips made by Fix a day, or by the new hidden-hop detection, could show "…" as the start because the rebuild had no start position to give them. Fix a day and Re-apply now fill the start from where the car was last seen, as new trips always have.

### 🏷️ Fix a day labels trips knowing the whole day
- A rebuilt trip was classified without the day's trips that were left alone, so an evening trip after the work day (back at Home) could come out as Work. It now follows the trips of the day that stay, and comes out Personal. Tap Re-apply on Trip rules to correct trips already recorded. Hand labels are never changed.

## 0.61.1

### 🚗 The start of a drive is counted
- A parked car is asked about only every ten minutes, so the first reading that shows it moving can come a little after the drive began, and the first stretch (half a mile, say) was left out of the trip. A trip now starts from the odometer at the reading before it, when the rise is short and believable, so the day adds up. Day mileage no longer reports that stretch as missing. Fix a day applies it to earlier days.

## 0.61.0

### 🏠 The work day, from leaving home to getting back
- New **Work days** setting on **More → Trip rules** (off until you turn it on). On a work day (Monday to Friday unless you change it), everything from the first time the car leaves Home until it is back counts as work, whatever the clock says: 8 to 3:30, or 8 to 10 pm. Outings later that day count as personal, so a pizza run at 4:45 no longer needs relabeling. Getting home for lunch and leaving again within 45 minutes (you can change it) is still the same work day.
- A trip that carries on from another without the car being at Home in between takes that trip's category, so a drive from one customer to the next stays in the outing. Your hand labels, vacations and trip modes still win, and the old time-of-day rules apply wherever this rule has nothing to say (a weekend, no place named Home, or a trip with no end position). A place named Home or Home 2 counts as home.

### 🎫 This outing
- A **This outing** card on Home, for admins: **Work** or **Personal** relabels the trips of the outing so far (from leaving Home) and sets the ones to come, until the car is back at Home. For a weekend concert or a work happy hour, tap Work. **Automatic** goes back to the rules. A forgotten setting lapses after 18 hours.
- **Re-apply** on Trip rules, and Fix a day, now sort a day's trips oldest first so each follows the outing before it. Hand labels are never changed.

## 0.60.1

### 🧮 Does the day add up?
- The **Day view** now has a **Day mileage** card (admins): the miles the car's odometer moved that day against the miles the recorded trips cover, with **Matches** or how many miles are missing. Any gap lists where it was and can be added with one tap, as in the Mileage log. The odometer is exact, so this is the figure to trust for a working day, from leaving home to getting back.
- **Field check** shows the same check for today and yesterday at the top, and has a card for checking a working day at its end.

### 🔌 Fix a day works while the car is charging
- Fix a day used to refuse any stretch that touched a charge still in progress, which is most evenings. It now stops where that charge began and leaves it alone, so the day's drives can be rebuilt while plugged in. It still refuses when a trip is open, or when the stretch lies wholly inside a charge that is still going.

## 0.60.0

### ✅ Field check
- A new page, **More → Field check**, lists the things only a person with the car and a phone can try (alert sounds, the app icon badge, live gas prices on every car, a work stop, Fix a day, a restore). Each has what to do and what should happen. Tap **Works**, **Problem** or **Skipped**, add a note, then **Copy results** to paste them to whoever is helping.
- The top of the page also checks a few things for you: this version, whether alerts are set up on this device, how fast the Savings page is, whether live gas prices are on for this car, and how many work stops were found.

### 🚗 Short hops between stops are no longer lost
- A parked car is asked about only every ten minutes, so a short drive between two customers can start and end between two readings, with the car never reported moving. The odometer still shows it, so when the next reading is a kilometer or more past the highest one before it (at a speed a car can really do), a trip is now recorded for that drive, ending at the reading that showed it. The trip is placed as late as its distance allows inside the silence, so the parked time before it is kept. Fix a day recovers hops from earlier days the same way. The Debug report notes each one as `trip_late`.
- An old lower odometer on a single reading is still ignored.

### ⚡ Savings page is quicker
- The Savings figures are kept for 45 seconds and are worked out again straight away when you save a charge, a place or a setting. Prices still being fetched are never kept, so the page does not stay stuck on your own price.

### 🧹 Housekeeping
- Long files were split into smaller ones (no change in how anything works).

## 0.59.2

### 🔕 No more repeated "Car left unlocked" alerts
- Every update restarts CarTrak, and a sleeping car keeps repeating its last report for days, so an old "unlocked" report was announced again after each restart, with a sound. The same report is now announced once, and remembered across restarts. Locking the car and unlocking it again is still news.

### 🅿️ Work stops count the wait with the engine on
- A stop now begins when the car stopped moving, not when the engine was switched off. Waiting in a customer's lot with the engine running used to be counted as the end of the trip; it now counts as parked time. Distances and trip lengths are unchanged.

### 🔑 The EIA key reaches every car
- A key saved on the first car before it became shared is now copied to the installation when CarTrak starts, so the other cars find it. (Nothing is overwritten if the installation already has one.)

### 🛠️ Insights
- The driving insights no longer break when a list comes back empty.

## 0.59.1

### 🧰 Database library update
- The built-in database library moved to its newest release (SQLite 3.54.1), along with two small supporting libraries. Nothing changes in the app. It was checked with the full test suite, including the tests that upgrade older databases, and a security scan found nothing that affects CarTrak.

## 0.59.0

### 🅿️ Work stops
- **More, Work stops** shows the time the car sat parked between trips, such as in a customer's parking lot: how long, where, and a note. A stop is the gap between two trips (10 minutes to 8 hours). It takes the category of the trip that arrived there, so a work drive to a customer makes a work stop, and an admin can change it or add the customer's name under **Label this stop**.
- It works out earlier days too, because stops come from the trips already recorded. Stops at Home, while charging, or over 8 hours are left out.
- Totals of work time and all parked time for 7, 30 or 90 days and for each day, a **Parked time** card in the Day view, and an **Export CSV** for a spreadsheet. Notes in the export are never read as formulas.

### ⛽ Live gas prices stay current by themselves
- Twice a day CarTrak fetches again the live gas prices it has been using (when they are more than 12 hours old), so a new weekly average appears without anyone opening a page. The EIA publishes it each Monday.
- **Status** has a new **Live gas prices** line when an EIA key is set: when the prices were last updated, a clear message if the last update failed (for example a refused key), or why live prices are not working (city lookup off, or metric units).

### 🐞 Bug reports say how the gas price updates went
- The debug report now also says when live gas prices were last updated and why the last update failed, if it did (never the key), so a problem with them can be seen from the logs.

### 🏠 Gas today on Home
- When live gas prices are on, Home's **This month** card shows the current gas price where the car is. On the Charging page the savings card reads shorter: the explanation of how the saving was worked out is shown once, under this month, and the year keeps just its figures. The week is written as a date ("week of Oct 26").

### 🔑 One EIA key for every car
- The EIA key and the place adjustments are now shared: enter them once and every car uses them (a car can still set its own). The remembered prices are shared too, so two cars do not fetch the same thing twice.

### 🚗 Trip fuel cost on a gas or hybrid car
- A trip's fuel cost uses the price from your fill-ups when you have logged any. Until you do, it now uses the live average price where the drive started, that week, so trips get a cost from day one.

### 🛡️ Safer upgrades
- A new test upgrades a database that lacks each column added by a later version, one by one, and checks that the column comes back and the data is kept. A security scan of the code and its libraries found nothing that affects CarTrak (one note about an unmaintained library that CarTrak does not use).

### 🧪 More trip detection tests
- Two more replayed failures: a drive with no start position begins where the car was parked, and a stale position is not taken as the end of a drive until the car says where it is.

## 0.58.1

### 🐞 Bug reports know about live gas prices
- The **debug report** now says whether the gas car comparison is on, whether live gas prices are on, whether an EIA key is set (never the key itself), how many place adjustments there are (never the place names), and whether US units are in use, so a savings question can be answered from the report alone.

### 🧹 Tidying
- Two old changelog examples named a real town; they now use a made-up one.
- Two long server files were split into smaller ones (no change in behavior).

## 0.58.0

### 🔧 The EIA key box was missing
- **Charging settings now shows the EIA key and Gas price by place**, in a new "Live gas prices" box under "Compared with a gas car". In 0.57 they were added but never listed on the page, so there was nowhere to enter the key. The key box hides what you type and says "Saved" once set. These settings belong to each car, so a second car needs its own entry. A test now fails if a charging setting is left off that page.

### ⛽ Gas today
- With a live gas price key set up, the Charging page's savings card now opens with **Gas today**: what a gallon costs where the car is, how much it moved since last week, and what a mile costs in the electric car against the gas car you compare with.
- On a gas or hybrid car's **Fuel** page, each fill-up says how its price compared with the average that week where it was bought ("8¢ a gallon under the Minnesota average").
- Both come from prices CarTrak has already remembered, so they never slow a page down.

### 🧪 Safer trip detection
- Trip detection now has a set of replayed readings: small made-up sequences shaped like the real failures (an empty answer in the middle of a drive, an old odometer on the last reading, a quiet half hour, two drives in a row, sitting in the car with the engine on). A future change that splits, merges or loses a drive fails a test instead of reaching a car.

## 0.57.1

### 📖 Getting the EIA key
- The **EIA key** setting now says how to get the free key (eia.gov/opendata, Register, then paste the key), and the charging guide has the same steps.

## 0.57.0

### 💰 Savings are worked out charge by charge
- **What you save is now based on what you charged, not how far you drove.** For each charge, CarTrak takes the energy that went into the battery, turns it into the distance it would go at the car's own efficiency over the 30 days before that charge, works out the gas a gas car would burn for that distance, and compares its cost with what you paid. Add 37 kWh at 0.42 and it compares exactly that.
- A charge with no price is left out, never counted as free. A charge from before the car has any trips to judge its efficiency by is left out too, and the card says how many.
- The CO2 figure uses the same distance, so the cost and the CO2 always agree, on Charging, Home, the monthly recap and Wrapped.
- Under the figure, a line says how the saving was worked out, and what the old way (distance driven at your gas price) would have said, so you can see how much it moved.

### ⛽ Real gas prices where you charged (optional)
- With a free **EIA key** (More, Charging settings), CarTrak looks up the weekly average price of regular gas for the state where each charge happened, as of that week. States the EIA does not cover on their own use their region (for example the Midwest). Older charges are priced with the week they happened in, so earlier months are corrected too.
- Your own gas price stays as the fallback: no key, no place, or no answer yet, and it is used. Each figure says which price it used ("Minnesota average", "Midwest average", "your gas price").
- **Gas price by place** (optional) lets you add a percentage for somewhere that costs more or less than the average, for example "Springfield +15%".
- Needs city lookup on (it names the state) and US units. The key stays on the server and never reaches the browser or the logs.

### 🔔 Quieter everyday alerts
- Trip started and ended, plugged in and unplugged, arriving and leaving a named place, and achievements, the monthly recap and the weekly summary now arrive **without a sound or buzz**. They still show in the notification shade. Anything that needs you (charging complete, a low tire, the alarm, low battery, a fault, a door left open) keeps its sound.

## 0.56.4

### ⚡ Home opens sooner
- **Home draws as soon as the latest reading is in.** The cards under the battery (service, setup, the day, the month) fill in when they arrive, with "Updating the day and the month…" in the meantime, instead of the whole page waiting for the slowest one.
- The slowest question Home asks (**where the energy went**, about 4 seconds, up to 11) is now answered at once from the last result, and refreshed in the background for the next visit. Only the very first visit after CarTrak starts has to wait for it.

### 🗺️ Trips
- **"Around Buffalo":** a drive that stayed inside one city says "Around" that city, on the trip list, the trip page, Home and the Day view, even when one end is a place you named. Two named places still read "Home → Gym".
- **Estimated routes** now ask for the alternative roads and take the one closest to the odometer, instead of always the quickest, which could be the long way round.
- More routes are estimated in the background each time the trip list is opened (up to 20, not 3), so fewer trips stay a dashed straight line.
- A drive the car reported only after it was over (an impossible 900 mph average from a one-minute gap) no longer shows a time or speed, and says why. The distance stays the odometer’s.

## 0.56.3

### 🛠️ Redo the days recorded before the fixes
- This update changes how drives are found (an empty Ford answer no longer ends a drive, the highest odometer reading wins, a trip end the car never reported stays unknown), so **Home offers Fix a day once**. It redoes days recorded earlier from the stored readings, with a preview first.
- **Fix a day** now also has a permanent place in **More → Everything else → Help** (admins), so it no longer has to be found through Data check.

## 0.56.2

### 📦 The right car in the fields export
- **Export every field over time** now has a **Which car** choice (with more than one car), and the file name says the car and the date. Before, the download always came from the first car, which is why an export meant for the second car held the first one's data.

### ⛽ Gas and hybrid cars: no EV wording
- More, Reports, Setup, Status, History, Time, Statistics, the Day view and the Data page now speak of fuel for a gas or hybrid car: no kWh, charging stops, charging cost or battery efficiency, no "Charging" tab or chips, and the Data tab is called **Fuel and battery**.
- The Data timeline plots the fuel level for such a car, and the report column list leaves out the energy and battery columns.

## 0.56.1

### 🔔 Notifications and trips
- **Notification icon:** the small icon in the status bar is now a proper single-color car, so notifications no longer show a white square on Android.
- **A drive that ended with an old odometer reading** (0.0 mi but 59 mph top speed) now keeps its real distance: the highest odometer reading wins.
- **A trip whose end the car never reported** shows "→ …" instead of repeating where it began, and takes the first new position the car reports afterward.
- **Trip "why this efficiency" firmness** uses the accelerator pedal (far finer than the torque field) and counts regenerative braking, so "0% firm" readings should be rare.

### 🔒 Harder to sign out by accident
- **Sign out** is no longer in the More sheet, where a stray tap signed you out. It is at the bottom of **More → Everything else**, and takes two taps ("Tap again to sign out").

### 📍 Where a trip began
- When the car does not say where a trip began, it is now taken to have begun where the car was last seen parked, instead of leaving the start blank.
- Trips that already had no start position are filled in the same way, once, when CarTrak starts.

### 🐛 More fixes
- The Home "Did you know" and **Personal bests** now give the same most-efficient-drive figure (10 miles or more).
- The Home Charging card hides voltage and current when nothing is charging (an idle charger read "1 V" and "0 A").
- **Plan a trip** for a gas or hybrid car now plans fuel stops (from how far a tank goes in your own driving, keeping the low-fuel level in reserve) with nothing about charging or batteries, and the Home **Plan ahead** battery card no longer appears for such a car.

## 0.56.0

### 🐛 Fixes
- **FedEx report** came up blank when **All categories** was chosen and no drive was a work trip. All categories now means all drives; the report still defaults to work trips only when no category is chosen at all.
- **Debug report files** are now named after the car, the date and time, and how far back they look (for example `cartrak-debug-mustang-2026-10-23-0905-24h.txt`) instead of `cartrak-debug-report (3).txt`.
- **A drive split in two** when Ford answered once with nothing in it (a 10 minute gap at 69 mph ended one drive and began another). An empty answer is now ignored instead of being read as "the car stopped".
- **Leaving a place** is announced as soon as the odometer shows the car has gone, instead of when the car finally reports a new position (the old "Left X" alerts came an hour late, next to "Arrived at Y").
- **Most and least efficient trips** only use drives of 10 miles or more whose distance was not corrected, and drop impossible results (11.9 mi/kWh from a short hop), like the records and trophies already did.
- **The weather insight** said 19% more energy when it was 23%: it now gives the extra energy, not the range lost.
- **Wrapped** compares small distances honestly ("about 23% of a marathon", not "1 marathon"), says "1 day" and minutes instead of "0 hours", and its savings and CO₂ now come from the same sums as the Charging page, so the two agree.
- **Where the energy went** adds "From the battery" when the battery ended lower than it began, so the two sides add up.
- **Home charging card:** a fast charge shows the current worked out from power and voltage (the car reports 0 A there), "DC fast" is written properly, the empty box under the percent buttons only appears for Other, and distances over a thousand have a comma (89,599 mi).
- **Vehicle health 12 V:** a low charge reading from a parked car is a "Check", not "Act", once the car has charged the battery since. The chart's summary now matches the line it draws, its top gridline is never below the highest point, its label no longer runs under the axis numbers, and "0 days ago" says "today".
- **Day view:** the Charged and Stops tiles read cleanly ("5 Charging stops"); trophy alerts say "Trophy earned." before what the trophy asked for.

### 🔧 Housekeeping
- The maintenance protocol is in `docs/MAINTENANCE.md`, with a key-free weekly audit (`audit.yml`) that keeps one open "Weekly audit" issue.

### 🔒 Security update
- Built with Go 1.27.3, which fixes a certificate-checking flaw in the standard library, and a newer Cloudflare connector (2026.10.4) and JWT library. Nothing changes in how the app works.

### 🪜 Trophies that stack
- Trophies that are rungs of one climb are now **ladders**: you see the rung you are on in full, the ones you have passed are checked off above it, and finishing one opens the next. Distance driven (100 miles up to around the world), trips (up to 5,000), the odometer (50,000, 100,000, 150,000), energy charged (1, 10 and 100 MWh), driving streaks (7, 30, 100 days) and a regular place (20, 50, 100 visits). The collection is shorter and reads like a climb.
- Under a ladder, a line puts the rung in perspective: **"enough electricity to run a home for 11 months"**, and for the biggest rung also **"or New York City for about a minute"**; distance rungs compare with a marathon, Route 66, the Moon. (New York is roughly 5.7 GW on average, so it is approximate.)

### 📍 Where you earned it
- An earned trophy says where: a place you named, else the town, of the trip or charge that finished at that moment ("Long day · Oct 18, 2026 · Springfield"). Towns are the ones already looked up. Trophies already reached when CarTrak began have no place, and nothing about places goes into anything you share.

## 0.55.0

### 🏆 Trophies that explain themselves
- On the Trophies page every trophy is now a row that says **what it asks for** ("Drive 100 miles in all"), and **where you stand**: the date it was earned, or how far along you are and about when you will get it. Before, an earned one showed only a date and a locked one only a number.

### 🖨️ Printing and Save as PDF look clean
- Printing a page (or saving it as a PDF) now gives just the page on white: no header, no bottom tab bar repeating on every sheet, no buttons or pickers, and each card is kept whole instead of being cut across two pages.

### ⚖️ Better balanced Home and Live
- **Home**: the battery card's empty slot now holds **Until 20%** (how far you can go before the reserve) as a tile, instead of a loose line of text under it.
- **Live**, parked: the **Range** tile, which repeated the figure under the gauge, is replaced by **To reserve**.

## 0.54.0

### 🎅 Holiday voices for alerts (optional)
- On the Notifications page, **Holiday voices** makes the friendly alerts talk in the holiday's voice: Santa at Christmas ("Ho ho ho! Fully charged"), a friendly ghost at Halloween ("Boo-tifully charged"), a leprechaun on St. Patrick's Day, the Easter bunny, Cupid, fireworks on the Fourth of July, Thanksgiving and New Year. Only the words change, never the facts, and never a warning. It is off until you turn it on, and follows you to every device.

### 🏆 A trophy collection
- A new **Trophies** page (Insights, or More) shows every trophy your car can earn, the ones you have in color and the rest **grayed out with how far along you are**, plus **Next up** for the ones closest to done. Trophies that cannot apply are not listed: charging ones for a gas car, the tank ones for an electric car.
- **Fourteen new trophies** from your habits: Marathon day (300 miles in a day), Night rider, Low and slow, Winter warrior, Gentle month, Sunrise patrol, Weekend warrior, Regular (20 visits to one place), Triple threat, Round trip, Holiday cruiser, and 50,000, 100,000 and 150,000 miles on the clock. For charging: Quick charge, Loss detective (enter the charger's kWh on 10 sessions), Plugged-in streak, Gas station skipper. For the tank: Mile muncher (400 miles between fill-ups) and Thrifty fill. Efficiency trophies use only the odometer's own distances, so a corrected trip never counts.
- A milestone the odometer was **already past when CarTrak began** (50,000 miles on a car at 88,000) shows as earned with "Already reached when CarTrak began", not dated at your first trip. Trophies still to come that count distance or trips say **about when you will get them**, at the pace of your last 90 days of driving (once there is a week of it): the odometer milestones go by the odometer.
- **Most visited**: Insights, Highlights has a card with the places you named and the towns you went to most in the last 12 months, counted from the trips that ended there.

## 0.53.0

### ⚡ Home loads much faster
- Home used to ask for its pieces one after another (the battery, status, trips, the week, service, fuel, today, setup…), so a slow connection paid for each one in turn. It now asks for them all at once, and the page's code loads while the first answers travel. Over a slow connection it appears in about the time of two requests instead of a dozen.
- The debug report has a new **Slowest requests** section, so if a page is still slow the next report says which request is behind it.

### 🔎 The debug report shows what was changed by hand
- Each trip says when its distance was **corrected** (by hand, from the road or as the straight line) and what the odometer said. Corrections, category changes, deletions and closing a stuck trip are now logged as they happen, in the report's decisions section.

### 🚘 One car's numbers never shown under another car
- Every answer about a car now says which car it is, and the app refuses (with a message) an answer for a different car than the one on screen, instead of showing it. The remembered "last readings" are filed under the car that was on screen when the request was made, so switching cars while a refresh is on its way can no longer put one car's numbers under another's name. The debug report names the vehicle each car follows (the last six characters of its VIN) and the vehicles on the linked account, so a mix-up can be traced.

### 🧹 Consistency
- Every page now has its title in the same place and style, and the link rows on Home, Insights, journeys and the guide share one style instead of copies of the same inline settings.

### 🐛 Fixes
- A trip whose distance was corrected (by hand or from the estimated road) no longer counts toward **Most efficient drive**, the Hypermiler badge or the fuel economy record: its energy is real but the corrected distance is not the odometer's, which had doubled one drive to 6.27 mi/kWh.

## 0.52.0

### ⛽ Gas and hybrid cars, properly
- A new **Fuel** page (More, and in the bottom bar for a gas or hybrid car). When the fuel gauge jumps up, CarTrak keeps a **fill-up** and asks (an optional **Filled up** alert) for the **gallons** and the **price per gallon**, entered each time.
- CarTrak **works out the size of the tank by itself** from those fill-ups: 6 gallons that took the gauge from 30% to 70% is a 15 gallon tank. It gets better with every fill-up that starts well below full.
- **Trips** show the tank at each end and, once the tank size is known, the **fuel used, the economy (mpg or L/100 km) and the cost**. Older trips get it too, from the readings already kept. A drive with a stop at the pump in the middle is left without a number rather than a wrong one.
- **Insights, Fuel**: what you spent by month and the economy by month. **Records** adds best economy, the farthest between fill-ups, the biggest fill-up and the cheapest gas. **Wrapped** has a **Fuel** slide, and its infographic and the monthly recap speak gallons and dollars instead of kWh.
- A new **Low fuel** alert (15% or less). Home shows fill-ups still waiting for their gallons under **Needs attention**.
- Insights drops the Charging and Battery tabs, the energy flow and the charging achievements for a car that cannot plug in. Liters and a price per liter, for devices set to kilometers.
- The debug report gets a **FUEL** section.

### 📤 Export every car field
- **More, Data, All fields** has **Export every field over time**: a zip of spreadsheets with every field of the newest reading, the fields that never changed, and a table with a row each time anything changed (24 hours, 7, 30 or 90 days). Nothing is cut off, unlike printing the page. Positions and the VIN are left out unless you tick the box, so the file is safe to send. It is also under **Reports** (admins).

### 🧭 A half-circle gauge
- The battery ring on **Home** and **Live** is now a **half-circle gauge** (and the fuel tank is the same gauge for a gas or hybrid car). It takes about 40 px less height, so the chips and Needs attention rise up the screen. **Live** shows the tank, not an empty Charge gauge, for a car with no battery level.

## 0.51.0

### ▶️ Trip replay follows the road
- **Replay this trip** now follows the likely road the trip's map shows, instead of cutting straight across between the car's few reported positions. The car's own positions still set the pace, so it speeds up, slows down and waits where the car really did. Trips with a phone GPS track already played back along the real route and are unchanged.

### 🚙 Two vehicles on one Ford account, sorted out
- A car added for a Ford account that shares several vehicles now follows one that no other car already follows. Before, it followed the first vehicle on the account (so a new Escape could quietly record the F-150's readings and show up as electric). A vehicle you pick on the **Ford connection** page still wins, and the car added first keeps its vehicle.
- A car keeps following its vehicle when Ford lists the account's vehicles in a different order. Before, one reading could come from the other vehicle, with its alerts (an arrival, a low 12 V battery) sent under the wrong car.
- When a car changes which vehicle it follows, it forgets the vehicle type it learned and learns it again.
- A hybrid or gas car that reports no battery level opens Home on its **fuel tank** (level, range, oil life) instead of an empty battery ring.

### 🐛 Smaller fixes
- **Most efficient drive** (and the Hypermiler badge) now only counts drives up to 1.6 times what your car usually gets, so a drive with a stale battery reading at the end no longer shows an impossible figure.
- Percent charts, like **Battery level, day by day**, no longer run their axis up to 120%.
- **Left open** tells you about the same open door at most once every 12 hours, until the car reports it closed. A sleeping car that keeps repeating its last report no longer sends it again and again overnight.
- **Car left unlocked** says when the car last reported its locks if that was a while ago (a car in battery saver mode stops reporting), like Left open already does.
- **Slow fast charge** never judges a session whose end level is not known yet, so a charge that ran to 100% is not called slow.
- The birthday picker only offers days the chosen month has.

## 0.50.0

### 🚙 Several vehicles on one Ford account
- When the Ford account linked to a car shares more than one vehicle (an F-150 and an Escape, say), the car's **Ford connection** page asks **Which vehicle is this?** and lists them, naming any another car already follows. Each car now follows exactly one vehicle; before, two vehicles on one account could have their readings mixed.
- To add the second vehicle: **More, Cars, Add a car**, link the same Ford account, and pick it.

### 🚗🚙 All cars
- With two or more cars, the car picker at the top has **All cars**: every car side by side (battery or fuel, range, what it is doing, the last trip) and the month or the year **together**, with each car's share and how much of the driving was electric. **Trips** lists every car's trips in one list. Tap a car or a trip to open it.

### 🎂 Birthdays
- Set your birthday under **More, Display and data** (just the month and day). On that day CarTrak dresses up for you: party colors, a cake, confetti and **Happy birthday!** on Home, with a happy birthday alert on your phone in the morning. Only you see it, on every device you sign in on.

### 🎃 Holiday alerts
- Around a holiday, friendly alerts start with its emoji, such as **🎃 Charging complete** or **🎄 Trip ended**, and on the day itself they wish you a happy holiday. Home says so too. Warnings always stay plain. Turn it off with **Holiday touches** on the Notifications page.

### 🧭 Getting started, brought up to date
- New optional steps for adding another car (even one shared by the same Ford account) and your birthday. Places mentions dealerships and tire shops, and the electricity price step and search now open **Charging prices**, where those settings moved.

### 🔔 Notifications that save
- Alert choices no longer save on every tap. Tick what you want, then **Save alert choices** (a Save bar also appears at the bottom while there are changes). The page then shows what was really saved, and a phone that lost its registration is registered again with your choices.
- When a request hits a bug, CarTrak now answers with a message instead of a dropped connection (which showed as "HTTP 502"), and notes it in a new **Server errors** part of the debug report.

### 🇺🇸 US English
- The app and the guides now use US spelling throughout (color, kilometers, meters, center, canceled). Searching for "tyre" still finds tires.

### 🎃 Smaller fixes
- When CarTrak does not answer for a moment (for example while it restarts after an update), a save says so in words instead of "HTTP 502", and a page tries once more and then shows what the phone kept.
- On a narrow phone with the car picker showing, the seasonal ornament steps aside so the header stays on one line.

## 0.49.0

### 🔧 Service visits
- Mark a place as a **dealership, tire shop or repair shop** (More, Places). When the car stays there 20 minutes or more, CarTrak asks after you leave: **was it serviced?** Tap what was done (tire rotation, cabin filter, wipers and more, or your own), what it cost, and when each is due again.
- "Due again" sets your **service reminders** for you, and work that matches a reminder resets it.
- **Service history** (More, Maintenance) lists every visit with what was done, the cost and the odometer, and you can log one by hand. It downloads as a spreadsheet from Reports, Insights adds service to the year's running cost, and Wrapped gets a **Car care** slide.
- A new optional alert, **Service visit**, asks on your phone. The wait before asking can be changed in Settings, or turned off.

### 🎃 Seasonal themes
- CarTrak dresses up for the holidays: Halloween in October, Thanksgiving, Christmas (with twinkle lights), New Year's confetti, snow in winter, Valentine's, St. Patrick's, Easter and spring, the Fourth of July (fireworks), summer and autumn. Each changes the accent color and the battery ring, puts an ornament by the name, and plays a short effect on Home once a session, bigger on the holiday itself. Wrapped and its infographic take on the season's colors.
- Themes follow the dates around each holiday. Choose **Automatic**, a favorite, or **Off** in More, Display and data. The effect never plays with "reduce motion" or Data saver, and text keeps its contrast in light and dark.

### ✨ What's new, after every update
- The first time you open the app after an update, a sheet shows what changed in every version since you last opened it. **Got it** closes it until the next update.

### 🧭 Your own bottom bar and More
- **Customize** (in the More sheet) chooses the pages in the bottom bar and the tiles at the top of More, in any order. Turn on **Arrange by how often I use them** to keep both in order of the pages you open most. Saved to your account, so it follows you; **Reset** goes back to the start.
- The More tiles are now Insights, Reports, Day view, Places, Plan a trip and Settings. Things moved to where they belong: **charging prices** on the Charging page, **trip rules** on the Trips page, **alert settings** behind the bell (⚙ at the top of Notifications), and **people, cars and backups** under Settings and the Admin part of More.

### ✨ Wrapped: how you compare
- A new slide compares your driving with the average American driver (about 13,500 miles a year, from the US Department of Transportation): "1.8× the miles of the average American driver". CarTrak has no other drivers' data, so it compares with that published average rather than claiming a ranking.

### 💚 Charity
- A new **Charity** trip category, starting at the US charity mileage rate of 14 cents a mile, and a **Charity trip** mode that labels every trip of a stretch of days as Charity. Reports and the mileage log can include it.

### 🔐 Sign-ins and devices
- Admins see **everyone** at a glance: each account's signed-in devices, when it was last used, its last sign-in and failed attempts. Every device shows when it was last active.

### 🐞 Fixes
- **A day in the life** showed 100% parked for a year (or any stretch that began before CarTrak did). It now counts from the first day with data, and draws a short history clearly.
- The **cheapest kWh** record now only counts paid public charging, not home or free chargers.

## 0.48.0

### 🔔 Notifications that stay saved
- Choosing alerts sometimes did nothing: after **Refresh the app** (or reinstalling), the phone lost its notification registration, and the Notifications page then quietly ignored every tick. Refresh now keeps the registration, the page registers the phone again by itself when it finds this, and it says so when a choice cannot be saved.

### ⏻ Remote starts in the feed
- Remote starts now have rows in the **Day view** and **History**, like charges: when the car ran, for how long, the battery before and after, the energy it took and the temperature outside. The day's summary mentions them, History can show only remote starts, and Insights (Battery) adds them up.
- Remote starts from before this update are found in the stored readings, gently, in the background.

### ▶️ Trip replay
- Open a trip and press **Replay this trip**: a dot drives the route on the map while the clock, speed, battery and distance follow it. Drag the slider to jump, and play at 10×, 30×, 60× or 120×. A phone GPS track gives the smoothest replay.

### 💡 Tips from your charging
- The Charging page can show a few tips from your last two months, only when the numbers clearly back them up: charging to 100% for short daily driving, what the night rate would have saved, a fast charger that is slow for you, arriving at chargers very low, and what public charging costs on top of home.

### 🧭 Skip a suggestion
- Swipe a **Suggested setup** item to the left, or tap ×, to skip it. It leaves the Home card and shows as skipped under More, Setup checklist, with **Undo**.

### ✨ Wrapped
- The infographic lays itself out so nothing overlaps the footer, frames where most of your driving is, and draws a few trips brighter. Comparisons read properly ("2 drives across the USA, coast to coast").

## 0.47.0

### ✨ Insights
A new **Insights** section (More, Insights, and on the Reports page) makes your history fun to look at.
- **Wrapped**: your month or year as full-screen slides you tap through: the distance compared with something everyone knows, your car's **personality** (The Night Charger, The Road Tripper…), energy, cost and savings, where every kWh went, towns visited, highlights, achievements and a typical day.
- **Infographic**: Wrapped ends with one tall picture of the month or year that you can **share or save**.
- **Everywhere you've been**: every route you drove glowing on a dark map, brightest where you drive most.
- **Achievements**: 19 badges with progress rings, from a 1,000-mile month to the 150 kW club, Sub-zero and Explorer.
- **Where every kWh went** and **A day in the life**: an energy flow from the charger to city and highway driving, climate and losses, and a 24-hour clock of when the car drives and charges.
- Detailed charts in four tabs: **Charging** (energy by month, price per kWh, where it came from, when you plug in, fastest charges), **Driving** (efficiency against temperature with your own trend line, a calendar of miles, efficiency by speed, trip lengths, when you drive), **Records** (a recap for any month and your personal bests) and **Battery** (daily level, time at each level, capacity, 12 V).

### 🔔 Two new optional alerts
- **Achievement earned** when you earn a badge, and **Your month, wrapped** on the first of the month. Both also appear in the Inbox; for the first week of a month Home shows "Your September is ready".

### 🐞 Fixes
- The Low battery alert's description still said it was off until a level was chosen; it now names the Battery reserve.
- Line charts leave room for their title above the top label.

## 0.46.0

### ✨ A fresher, more consistent look
- **Charging sessions look like trips**: a battery picture filled from where the charge started to where it ended, what it added and how long, where, the battery bar, peak and average power, and the cost with where it came from (**receipt**, **place price**, **home price**, **public price**). Editing where it was, the charger's kWh and what you paid sits behind an **Edit** button.
- One color language everywhere: green is energy going in (charging), amber is energy going out (driving), gray is parked. Rows on the Day view and History now have the same colored edge as trip and charging cards.
- On a phone, trip cards give the town names the full width, with the label and share button underneath.
- The links at the top of Trips and Charging are a single row of small buttons instead of a stack.
- Fix: Home said **Charging** whenever the car was not driving. It now says Parked unless the car is really charging.

### 🧭 Suggested setup
- New people get a **Suggested setup** card on Home: install the app, take the tour, turn on alerts, and for admins name Home, set prices, compare with a gas car, price your usual chargers, phone tracking, a service reminder and a backup. Nothing is required. **Hide** takes the card away for you; the whole list stays under **More, Setup checklist**.

### 🛣️ Roads and distances
- Trips whose odometer reading was short now get their road drawn: the road is judged against the straight line from start to end, not only the odometer. Trips given up on before are tried once more.
- The Trips list finds a few missing roads in the background, and a share link finds the roads of its trips before it is made. A dashed thumbnail means the line only joins the few places the car reported.
- When a trip's distance is **drastically** short, its page says so near the top and offers the road through the recorded positions or the drive straight from start to end, or you can type the real distance. Such trips also appear under **Needs attention** on Home. Small differences are left alone, and nothing changes until you choose.

### 🧹 Clearer settings
- **One battery reserve per car** (More, Charging settings, 20% unless chosen). Home, Live, Plan ahead, the road-trip planner and the Low battery alert all use it; the separate per-phone road-trip reserve is gone.
- **City names for trips and reports** says what it really does: towns on Trips, the Day view, History and the mileage log, looked up a few at a time and remembered.
- Rarely changed service addresses fold into an **Advanced** section in Settings.
- **More** is tidier: Help has Status, Setup checklist, Help and tour, Data check and About.
- **Fix a day** is out of sight until it is needed: Home offers it once after an update that finds trips or charging differently, and Data check links to it.

### 🐞 Better debug reports
- Each charge says where its cost came from and the price per kWh.
- A **Time away** section lists modes and how each day's base was settled (chosen, or found from the nights), without positions.
- Fix a day runs are logged with what was replaced and what was left alone.
- The report adds the app version this phone loaded and its last few app errors.

## 0.45.0

### 🛣️ More for road-trip days
- The summary says how much of the day on the road went on charging ("On the road for 14 h 41 min, 3 h 33 min of it charging (24%)") and the longest stretch between charges.
- Open a public charge that is priced from your general price and you can say **what a kWh costs here**. It is saved as a place with its own price, so every charge there, past and future, is worked out with it.
- The car finishing its charge at home before you leave is no longer counted as one of the day's charges.
- **Stopped … in all** only appears when you stayed at least five minutes longer than the car charged.

## 0.44.0

### 🛣️ Road-trip days read better
- Each row of **Day view** and **History** shows the battery at its start and end (**98 → 51%**) instead of only the change: on a road trip, what you arrive with is what matters.
- Charges show **what a kWh cost**, marked **(receipt)** or **(estimate)**, so you can see which ones still need a receipt.
- A charge says how long the **whole stop** was when you stayed longer than it charged.
- When several drives come between two charges, a **Leg** line sums them up: how far, how long, and what you arrived with.
- The car finishing its charge at home just before you leave no longer has a row of its own: the first drive says **Left home at 98%**.
- Fixes: a home charge no longer reads **Home · Home**, a tiny top-up says **Top-up** instead of **about 0 kW**, slow charging shows a decimal (7.4 kW), and long durations no longer get cut off.

## 0.43.0

### 🏨 Trips away have a base
- When the car spends the nights away from home during a mode (a vacation or a work trip), CarTrak finds your **base** from where it sleeps. Time parked there is not counted as a stop, the same as home, and drives read **Base → Glen Arbor** or **Glen Arbor → Base**.
- The Day view adds **the trip so far**: how far you have driven since it began and what the driving cost per mile.
- In **Modes** you can choose one of your places as the base instead of the one CarTrak finds.
- While you are away, **Plan ahead** forecasts from your driving on the trip, up to its last day, instead of your weekdays at home.

### 💲 A fair cost per mile for a day
- The Day view used to divide the day's charging bill by the day's miles, so a charge that filled the battery for several days made one day look expensive. It now works it out from the energy the day's driving used and what a kWh has cost you (on a trip, what it cost on the trip).

## 0.42.2

### 🎨 What the colors mean
- The Trips list has a **What the colors mean** fold: the green bar is battery left after the drive and amber the part it used, a green badge is more efficient than your average and red less, the dots mark where a drive started (green) and ended (red), and the stripe on the left is the category color.
- The trip page now shows the same battery bar, with what its colors mean.
- A trip that started and ended in the same town reads **Around Traverse City** instead of just the town.

### 🪲 A clearer Debug report
- The locks-and-doors section is a few plain lines per change (when the car reported, the locks, which doors were open, hood and alarm) instead of every raw field, so the report is much shorter. The raw fields are still in the full list.
- **Alerts sent** now includes what each alert said, not only its title.

## 0.42.1

### 🔕 No false alarm when the car is just switched on
- The car reports its 12 V load as **accessory mode** when it is switched on without driving (sitting in it, or right after unplugging). CarTrak treated that as a problem and sent **The car reports a problem**. It is now counted as normal, in the alert and on the Health page; a real load problem is still reported.

## 0.42.0

### 📍 The day says where things happened
- Each row of **Day view** (and the **History** feed) now says where it was: a drive reads **Traverse City → Glen Arbor**, a stop or a charge shows its place, using a place you named or else the city. A drive that began and ended in the same town reads **Around** it.
- Drives also show their **average speed** and **efficiency**, and charges their **average power** ("about 9 kW on average"). A charge reads **Public · Springfield Super Charger** instead of just Public.

### 🧹 A tidy-up after a review of the whole app
- **What's new** shows **bold** text as bold instead of with asterisks around it.
- Checkbox rows (Notifications, Reports) are taller, so they are easier to tap on a phone.
- With no signal, the **Status** page now opens from what the device saved too (a pattern meant for other pages was catching it).
- The Trips list and the savings figures load faster: place names are read once per list instead of once per trip, and charging sessions are worked through once.

### 🔒 Safer sign-in
- Signing in with a name that does not exist now takes as long as a wrong password, so the answer does not reveal which names exist.
- The sign-in lockout forgets addresses that have gone quiet, so a flood of wrong share links cannot make it grow without end.
- First-time setup can only create one administrator, even if two people try at the same moment.

## 0.41.0

### 💰 Cost per mile, savings and CO2
- **Home → This month** and the **Charging** page now show what charging cost **per mile (or km)**, for the month and the year so far. Each trip page shows an estimated energy cost at your recent average price.
- In **Charging settings → Compared with a gas car**, give the gas price and your gas car's economy (US gallons and mpg, or liters and L per 100 km) to see **what you saved** against it and the **CO2 avoided**. Nothing is compared until you set both.

### 🐢 Slow fast charge is fairer
- A charge all the way to 100% tapers off near full on every charger, so its average is always lower. The **Slow fast charge** alert now only judges fast charges that stopped by about 85%, and only against your earlier charges that did the same.

### 🛠️ Fix a day leaves what did not change alone
- A rebuild now compares each trip and charging session with what it would record and only replaces the ones that come out different. The ones that are already right keep their identity, public links, notes and labels, and the preview says how many were left alone. If nothing differs, it says so and there is nothing to confirm.

### 🗓️ Plan ahead
- Once there are two weeks of driving, Home shows the **next seven days**: the distance you usually drive on each weekday, the energy it takes, and when the battery would fall below your low-battery level without charging ("plug in by Sunday").

### 🔌 Charges that start between two readings
- A parked car is only asked every ten minutes, so a charge that began just after a reading was first seen part-way through, and its session started too late: too high a battery level, too little energy, too short. CarTrak now moves the start back to the last reading before it when the battery had clearly risen, and estimates the start time from the charge power. Use **Fix a day** to correct older sessions.
- **kWh from the charger** now fills itself in when a session ends, from the car's own count of what the charger delivered, when that count fits what went into the battery. A figure you typed is never replaced.

### 🧑‍🏫 A guided tour
- The **?** at the top now starts a two-minute guided tour. Each step opens a page and lights up the part it explains (the Trips tab, a trip card, the More button, the search and inbox buttons), with a sheet showing the step, Back, Next and Skip. Administrators also get steps for Reports, Notifications and Cars. It is also under **More, How to use CarTrak**. The Help page (quick settings and a checklist) is still there, under **More, Help and quick settings**, and has a button to start the tour.

### 🔋 A steadier battery capacity chart
- The car's own capacity estimate moves a few percent with the battery temperature and the charge level. The chart on Health now shows the middle reading of each day instead of the average, so a few odd readings no longer pull the line around.

### 🧭 Trip places no longer cut off
- On the Trips list, the start and end now sit on two lines that wrap, so a long township name is never cut off with "…". A trip that ended where it began shows the place once.

## 0.39.1

### 🕒 Old door reports are labeled as old
- A parked car stops reporting, so a door shown as open can be the last thing the car said before it went to sleep. The **Doors** rows on the Body tab and the **Doors and locks** line now say when the car last reported them.
- The **Left open** alert says "The car last reported this at 9:29 am, so it may have been closed since", and it no longer repeats for the very same old report (for example after every trip).

## 0.39.0

### 📴 Works with no signal
- Every read-only screen (Trips, Day, Charging, Statistics, the mileage log, Health and the rest) now remembers its last answer on the device, so with no signal it opens with a small **"Offline. Showing what this device saved"** bar instead of an error. Home already did this.
- Screens that show a "last 7 / 30 days" window find their saved answer again even though the exact time has moved on.
- Map pictures you have looked at are kept on the device (up to 500), so a map you have seen before still draws offline.
- Changes (editing a trip, settings) say "You are offline" rather than failing silently. Nothing is queued.
- Screens with secrets or people (sharing, sign-in log, Ford link, backups, reports, the Debug report) are never kept. Everything saved on the device is wiped when you sign out.

## 0.38.3

### 🚪 Honest door names
- Ford reports the two front doors as a single "front" entry, labeled with the driver's side, so a passenger door that was open showed up as "Driver front". CarTrak now calls it **Front door (driver or passenger side)** on the Body tab, the Doors summary and the Left open alert, unless Ford ever reports the passenger door on its own. The rear doors are named as before.

## 0.38.2

### 📍 Where each trip began and ended
- Each trip in the Trips list now shows **where it started and where it stopped**: the place you named if one applies (Home, Work…), otherwise the city. Cities are looked up in the background a few at a time, so a long history fills in over the next few visits to the list; nothing waits for them.

## 0.38.1

### 🪲 Pick any car for the Debug report
- The Debug report now has a list of the cars you can open, by name, so you can make the report for any one of them (an administrator of the whole installation sees every car, marked "not yours" when it belongs to someone else), as well as the car on screen or every car together. The report itself still names no car and no person.

## 0.38.0

### 🛑 Stops are stops on the road
- **A charge at home is no longer counted as a stop.** The Day view's Stops tile and the numbered stops only count charging away from home, and the written summary says how many of the charges were at home ("7 times (6 fast and 1 slow; one at home)").

### ✨ A livelier Trips list
- Each drive is now a card with a **little picture of its route** (green where it began, red where it ended), a big distance, the time and place, a **battery bar** showing the level it ended at and the stretch it used, and an **efficiency badge** that turns green or red when the drive was clearly better or worse than the rest of the list. The category sits on the right with a round **Share** button, and a stripe down the left edge takes the category's color. The Day view's tiles have icons too.

## 0.37.1

### 🔧 Fixes
- **No more stray "null".** The share box showed the word "null" under the link once the link was made, and any other page that left a spot empty could do the same. One fix covers every page.
- **Plan a trip** is just "Plan a trip" now, without "70 vs 75" (the two speeds are still picked on the planner itself).

### 📏 Fix a drive's distance
- The car's odometer sometimes updates late, so a drive can be recorded much shorter than it was, and the road estimate then refuses it ("the road found was 11.2 mi but the odometer says 5.6 mi"). Each such trip in that notice now has a **Use 11.2 mi** button, and every trip has a **Does the distance look wrong?** card: check the road distance and use it, type the real distance, or go back to the odometer's. The road is drawn on the trip, the trip is marked as corrected, and reports and the mileage log use the corrected figure. Fix a day keeps a correction when the drive stays the same drive.

### 🪲 A fuller Debug report, for one car or every car
- The report is for the car on screen. Administrators of the whole installation can now choose **Every car** and get one report with each car under its own heading (by number, never by name).
- It now also lists where this car sits among the others, how many categories there are and today's mode, how CarTrak knows where home is, places with their own charging price, trips with a corrected distance, trips whose road could not be estimated, public links in use and custom reports. Still no positions, names, keys or VIN.

### 📈 Share the efficiency details
- A share link can now include **how it went**: top and average speed, the temperature, how much more or less energy the trip used than usual, and the reasons (cold weather, highway speed, stop and go…). It is a tick box in the share box, on by default, and works for a trip, a journey or a day (a single trip also gets the temperature and reasons). It never shows the trip's category or where it went beyond what you chose.

### 🔗 Shorter share links
- New share links are 12 letters and digits (for example `/s/k4m9q2x7t3ha`) instead of 64, and the share box has a **Share…** button beside Copy on phones. Links made before keep working.

## 0.37.0

### 📊 Reports and insights
- **More, Reports.** One page for everything that adds your driving and charging up: Year in review, Statistics, History, Time, Efficiency insights, Compare two trips, Day view, the road-trip planner, Charging cost and the Mileage log, each with a line of what it shows (and the year's distance, this month's charging). The spreadsheets (trips, charging, everything) are at the bottom. A **Reports** button is also on the Trips page.
- **Did you know (Home).** One thing worth knowing about how you drive, taken from your own history and changing each day: what cold weather costs you, your best month, your most efficient trip, or what driving fast used over the last 60 days. Tap it for all the efficiency insights.

### ⚡ Charging settings, and a price for each place
- **Charging, Charging settings.** The price per kWh at home and away, the currency, the cheaper night rate and its hours, the charger's efficiency, the plug-in reminder, the low-battery level and the monthly budget now have a page of their own under Charging (and in More), instead of being mixed in with the technical settings. The owner of each car sets them for that car. They no longer appear in the general settings list.
- **Where home is.** CarTrak now treats a place you named **Home** (More, Places) as home, so charging there is priced at the home rate and counts as home in the statistics. Before, it only knew home once you marked a session as Home by hand. The page says whether CarTrak knows where home is, and how.
- **A price for any place.** Under each place in More, Places, set what charging costs there (0 if it is free), or tick that it counts as home. A cabin, a relative's house or a workplace charger can have its own rate; every other place keeps the usual home or public price. A session you set to Home or Away by hand still uses that choice.

### 🧭 A More sheet
- The **More** tab now slides a sheet up from the bottom: tiles for Reports, Cars, Charging prices, Places, Trip rules, Notifications, Settings, People and Backup, then How to use CarTrak, Everything else in More, Report a problem or idea, and Sign out. The full More page is still one row down.

### 📑 Downloadable reports
- **More, Reports now has a report you can download.** The **standard report** is a mileage log like the ones other apps export: one row per trip with its value, a summary above it and a Totals By Label sheet, as an Excel file (or a CSV). Untick the columns you do not want.
- **FedEx report.** The mileage log in the layout it has always had (origin city, the cities parked in, description, miles, and the total), as Excel or CSV, from the same Reports page.
- **From and To are just the city**, and CarTrak names the cities first so the file has them.
- **Custom reports.** Save a layout with its own columns, headings and fixed columns (such as a company name), then run it whenever it is needed.
- Extra columns to add: **energy used (kWh)**, **efficiency** in the unit you prefer (mi/kWh, kWh per 100 km, Wh per mile, or distance per percent), **energy cost**, **cost per mile**, **MPGe** and **average speed**.
- Every time you run one, choose **all categories, some, or one**, and the **days** (first and last day, or calendar week numbers such as 26-28).
- See [docs/reports.md](docs/reports.md).

### 🏷️ Trip categories and modes
- **Medical, and categories of your own.** A trip can now be Personal, Work, **Medical**, or any category you add (More, Trip rules, Trip categories): a name, a color and an optional mileage rate for each. Trip rules, the trip filter, the review list, the year in review and the Mileage log all use them. Removing one of your own makes its trips Personal again.
- **Modes.** Vacation mode is now one of several: pick the days and a mode (Vacation, **Work trip**, **Medical**, or one of your categories) and every trip in them gets that label. If two modes cover the same day, the one you added last wins. Trips you set by hand keep what you chose.

### 🔗 Share a trip from more places
- **Share a whole day.** The Day view has a **Share this day** button: one public link for all of the day's trips, with the same choices as a trip (route trimmed or whole, or numbers only, cities, times, expiry). It never shows the trips' categories.
- A **Share** button on every trip in the Trips list, and **Share this trip** in a drive opened in the Day view (admins). Both open the trip with its share box ready. The Home Last trip card already had it.

## 0.36.0

### 🔔 A bell, a search and a help button in the header
- **Notifications (the bell).** Every alert CarTrak raises, for every car you can open, is kept in an inbox, newest first, grouped by day, with the car's name when you have more than one. Tap an alert to open the trip or page it is about. A red number on the bell counts what is new since you last looked, on this device. It works even when push notifications are off. If something needs a look (Status is not OK), the inbox says so at the top.
- **Search.** The magnifier opens a search box over any page, so a setting or a page is a word away instead of a trip through More.
- **Help (the ?).** One place for everyone: quick settings for units, theme and data use; a short getting-started checklist (connect the car, put CarTrak on the home screen, turn on notifications); what each part of the app is for; and links to the guide and Status. Admins also get a link to the full checklist.

### 🏠 More on Home
- **Today**: trips and distance so far today, what you charged and what it cost, with a way into the day's map and yesterday.
- **This month**: charging energy and cost so far this month, and the next service coming up. Tap it for statistics.
- **Share this trip** on the Last trip card opens the trip with its share box ready (admins).

### 🧰 Under the hood
- Fourteen source files that had grown past 200 lines were split by responsibility, and the list of pages moved out of the app's start-up file. Nothing you see changes.
- Alerts now remember the page they open, so the inbox can link to it (alerts from before the update are listed but do not open anything).

## 0.35.2

### 🧰 Under the hood
- Fourteen source files that had grown past 200 lines were split by responsibility, and the list of pages moved out of the app's start-up file. Nothing you see changes; it makes the code easier to read and to change safely.

## 0.35.1

### 🔧 Fixes
- **Fix a day now merges a paused charge.** A rebuild left the cable out of the readings it replayed, so it never joined a charge that paused and picked up again, and never joined a quick replug. Run **Fix a day** again over the days with split sessions.
- **Road estimates name the trips they could not do.** The message now lists each trip (tap it to open it) and why, for example that the road found was 11.2 mi but the odometer says 5.6 mi. A trip whose road came out a very different length is remembered and not asked for again, so the notice does not keep coming back.

### 📏 Miles and kilometers
- A hunt through every screen with the app set to miles found distances in kilometers in a few places. The **Data check** findings, the road-estimate message, the service reminder checks, the **Debug report** and the wind lookup help now follow the units set on the device. The Debug report names its units in its column headings.
- The **trips spreadsheet (CSV)** has two more columns at the end, distance in miles and top speed in mph.

## 0.35.0

### 🚗 Several cars and several people
- **More, Cars.** CarTrak can follow more than one car (up to 6). Each car has its own database, settings, alerts and Ford link, so one car's history can never show up in another's. A selector at the top switches cars; each browser tab remembers its own.
- **Each person sees only their cars.** Under **More, People** an administrator chooses, for each person, whether they see the first car and whether they may add a car of their own. A person who may add a car gives it a name and links it to their own Ford account. The owner of a car manages it (settings, Fix a day, backups, who can look) but not the people or remote access.
- **Administrators can open any car** to help, and the owner of that car is told that an administrator looked, and when.
- **Alerts go only to people who can see the car**, and name the car when you follow more than one.
- **Backups.** A car's backup holds that car and no accounts, and a restore replaces only that car. Administrators can download a zip of everything. Applying a restore stops CarTrak for everyone, so only an administrator of the installation can confirm it.
- **First start after updating.** CarTrak makes a shared database for the people, copies them in, and keeps a copy of your database from before, in the data folder under `backups`. Nothing else changes: you stay signed in and see the car you always did.
- Details in [docs/several-cars.md](docs/several-cars.md).

### 🔌 Charging
- **A quick unplug and replug is one stop.** A fast charger that stops and is plugged back in within 5 minutes, at the same place with the battery no lower, now continues the same session instead of starting a second one.
- **Slow-charging energy now counts what the car drew beyond the battery.** Overnight at home the car keeps drawing power at 100% (a top-up, warming the battery or cabin before leaving) that never shows as battery gain, so the energy and cost came out about a tenth low. CarTrak now adds up the power the car reports while plugged in and uses it when it is larger. Run **Fix a day** over older charging to apply it to past sessions. The Debug report lists it as "power kWh".

### 🛣️ Road estimates
- When some trips could not be estimated, the message now says why (the routing service answered an error, no route, or the road found was a different length from the odometer).

## 0.34.0

### 🗺️ Day view opens details in place
- Tap a drive or a charging session in the Day view and its details open right under it, so you stay on the day. A drive shows distance, average and top speed, energy, efficiency, battery and why the efficiency was what it was; a charge shows energy, cost, where, and its power curve. A link to the full trip or to Charging is still there when you want to edit.

### 🪲 Debug report
- The window now goes back **7 or 14 days** (it was 3), and lists more reading lines the longer the window.
- The per-session power line only lists battery levels the session actually climbed through; a session that began at 48% no longer shows "20%" and "40%".

## 0.33.0

### 🪲 A fuller Debug report
- **Power and energy on every reading.** Fast chargers report no power at all, so the report showed 0.0 kW for a whole fast charge. It now shows the power worked out from the battery's current and voltage (marked with a ~), and the energy left in kWh, so a charge can be checked against a receipt line by line.
- **Decisions that leave no trace.** A trip thrown away as a blip, a charging session picked up again after a pause, a charging stop and why it was called complete or interrupted, and a bump alert held back (and why) are now listed with their times. They used to vanish.
- **Polling.** How often CarTrak really asked Ford since it last started: the pace it planned, the actual time between answers, and each rate limit or error.
- **Settings snapshot.** The settings that shape behavior (poll intervals, prices, alert levels, whether the wind and road lookups are on, the time zone, the battery size and the named places) with no secrets and no positions.
- **Per-session detail.** Each charging session shows its charger type, what you paid if you entered it, and the power as the battery passed 20, 40, 60 and 80 percent.
- It lists up to 1100 reading lines instead of 700, so more of a three-day window fits.

### 🗺️ Day view
- **Trips → Day view** (and **Map of this day** on each day of the History feed, and **See the whole day** on a trip) shows a whole day on one map: every trip in its own color, the stops between them as numbered markers that match the numbers in the list underneath, and the day's totals.
- A written **Summary** says it in plain words: how long you drove over how many trips and how far, at what average and top speed; how many times you stopped and for how long in all (and the longest stop); how many times you charged (fast or slow), for how long, how many kWh were added, at what average and peak power, and what it cost. The cost says how much comes from receipts you entered and how much is worked out from a price, and sessions that could not be priced are called out. Below it: when you were out from and to, the battery at the start and the end, charging cost per mile, and the energy used driving.
- Routes use phone GPS first, then a kept estimated road, then the car's own positions.

### ✨ Estimated routes look better
- The estimated road is now drawn as a fine dotted line with a small **Estimated route** tag on the map, instead of long dashes, with a shorter note under it.

### 🔌 A paused charge is one session
- When a charger pauses and starts again (a fast charger handing over, or a hiccup), CarTrak used to close the session at the pause and start a new one, missing the energy that went in while it was between the two. A session that resumes within 20 minutes, at the same place, with the cable still plugged in, is now **one session**. Unplugging and plugging back in is still a new one. **Fix a day** applies this to older days.
- **Fast chargers are read at the charging pace.** Ford reports no power at a DC fast charger, only the charge state, and CarTrak was only speeding up when it saw power. With the ignition off it read the car every ten minutes for a whole fast charge, which made charging curves coarse. It now speeds up on the charge state too, and keeps the faster pace for 20 minutes after a pause while the car is plugged in, so a restart is seen when it happens.

### 🧾 What you really paid
- Each finished session on the Charging page can take the **kWh the charger reported** and **what you paid**, typed from the receipt. A session with a receipt cost shows "cost from your receipt" and its real cost goes into the monthly totals, the year in review and the CSV, instead of the flat price. The CSV has two new columns, whether the cost is from a receipt and the charger type.
- A rebuild (Fix a day) keeps the cost and kWh you entered.

### 🧭 Debug report: real route points
- The per-trip line now counts **different car positions**, not readings. The car repeats its last known position in every reading, so a trip with 283 readings can have only two distinct positions, which is why a car-only trip is a straight line.
## 0.32.0

### 🗺️ Estimated roads for trips without phone GPS (optional, off by default)
- A trip the car recorded with only its start and end is drawn as a straight line across the lake. Switch on **Road estimate for trips without phone GPS** in More, Settings and CarTrak asks a routing service for the likely road between the positions the car recorded, and draws it **dashed** with a note that it is an estimate. A phone GPS track always wins over it.
- **Older trips:** on the Trips page, **Estimate their roads** works through the older straight-line trips a few at a time. The answers are kept, so the routing service is asked once per trip.
- **Privacy:** it sends the start, the end and a few positions along the way to the routing service, which is why it is off by default. It uses the public OSRM demo server unless you give your own address (More, Settings, Routing service address), and a length check against the odometer drops any estimate that looks wrong.

### 🔒 Security
- **Go 1.27.2.** A scan of the project found 10 known vulnerabilities in the Go standard library (the web server and TLS code CarTrak is built on), all fixed in Go 1.27.2. CarTrak now builds with that version.
- **Automatic security scans.** A new weekly (and on every push to the main branch) check runs Go's official vulnerability scanner and GitHub's CodeQL code scanner for Go and JavaScript. Both are free for public projects; results appear in the repository's Security tab.

## 0.31.0

### 🔎 Field watcher
- **Car data → Field watcher** lists every kind of reading the car sends and what each one has been doing: its latest value, how many times it changed in the last 24 hours, 2 days or 7 days, and when it last changed. Each is marked with what CarTrak uses it for, **Car data only**, or **Not used**, so a field nobody is looking at stands out. Filter by Changing, Never changed or Not used, search by name, and tap one for its range and the car's own time for it. A new field Ford starts sending shows up here on its own.

### 🔋 Range at 100%
- Home shows the range the car expects on a full charge next to the energy left and the battery temperature.

### 🧭 Debug report: where a trip's route comes from
- Each trip in the **Debug report** now has a line saying how many readings the car sent during it, how many of them carried a position, and how many phone GPS points there were. It shows why one trip's route is a dense line (phone GPS) and another is a single straight line (the car sent only its start and end).

### 🔥 Remote start, on screen
- When the car is running from a **remote start**, **Home** and **Live** show a **Remote start · 12:30 left** chip that counts down each second, using the car's own countdown until it shuts itself off. It disappears when the countdown ends.
- Press the chip's area (hover or long-press) to see how many remote starts CarTrak has seen since the car was last driven. The car only allows a couple in a row, so this is a quick way to know where you stand. It is CarTrak's own count from the readings it saw, so a start that began and ended between two readings is missed.
- A remote start is still never recorded as a trip.
## 0.30.2

### 🐛 Fixes
- **Charging was cut off at the newest 100 sessions** in three places: the charging file in **Export everything**, the **History** feed for older months, and **Statistics** for a year. All three now include every session.
- **No more "Trip started" for things that are not trips.** A trip is announced only once it has gone somewhere (about 300 m or 8 km/h), so sitting in the car with the ignition on, or a blip that is thrown away, sends nothing, and neither does the "Trip ended" that used to follow. The first reading after the car wakes often has no speed; a trip now waits for the odometer to move before it starts.
- **No "Bump while parked" right after you park.** For five minutes after the car was last in use, jumps in the motion sensors are logged on the Parked watch page but do not send an alert: the door, the seat and the car settling look like a bump, and so does the sensor's first fresh reading after a drive.
- **Removed the car's regen counter.** It looked like energy in 0.30.0, but it barely moves between trips (99.5, then 98.2) while the range braking gave back falls by 40%, so it is not an energy count. The regen tiles go back to the range the car reports and the energy worked out from it, marked as an estimate.
- **Statistics and History pick the right month** whatever time zone the phone is in (the month and year are now named by the server, not worked out from the phone's clock).
## 0.30.1

### 🚗 Remote start is never a trip
- A trip only starts when the car is actually moving, so a remote start (ignition on, speed zero) was already ignored. One gap is now closed: if the car sends no speed at all during a remote start, the countdown until it shuts off tells CarTrak nobody is driving, so it still does not start a trip.

## 0.30.0

### 🔌 Charging alerts that tell the truth
- A charge that **stopped because of a fault**, or because the car **lost contact with the charger**, now sends **Charging interrupted** with the reason, instead of "Charging complete". The car's own charge state (FAULT, STATION_NOT_DETECTED) is used.
- A pause at a low level (46%, say) is no longer called complete. The session that has just ended was being counted as "where your sessions usually stop", which hid exactly this case.
- New alert **Slow fast charge**: when a fast charge that started below 60% averaged under 70% of your usual fast charges (needs three earlier ones), you hear it, so you can try a different charger next time. Off by default like the other alerts you pick.
- New alert **Car-reported problem**: the car does its own checks on the main battery, the tire pressure system and the 12 V load. Anything other than normal sends one alert a day for that check.

### ⚡ Level 2 or fast, from the car
- Each charging session now keeps what the car says the charger is (AC or DC). **Fastest and average for Level 2 and Level 3** use it, and fall back to the old peak-power guess for sessions recorded before this version.

### ♻️ The car's own regen energy
- The car keeps a count of the energy braking gave back. CarTrak now checks it against its own estimate on your recent trips, and when they agree on most trips it shows the car's number (marked "car") instead of the estimate (marked "estimate").

### 🔋 Range on a full charge
- **True battery level** now shows the range the car expects at 100%, with how it has moved over the history CarTrak has. It moves with the weather and how you drive, so it is a slow trend, a second battery-health signal next to the usable size.

### 🎛️ How firmly you drove
- **Why this efficiency?** says whether a trip was driven firmer or smoother than your usual, from the car's torque readings, with a short chip ("Firm driving", "Smooth driving"). There is no absolute scale in the readings, so firm means above what your own recent trips reached nine times out of ten.

### ⚖️ Speed comparison
- The two speed boxes and the trip length update as you type, and the comparison ends with a plain recommendation ("Driving faster saves time: 75 mph gets you there 20 min sooner…").
## 0.29.0

### 📜 History and statistics
- **History** (Trips, History feed): a month of driving, charging and parked time as one feed, newest first. Tabs for Charging, Driving, Parked or All; each row shows the time range, how long, the battery change on a thin bar, the place, and the cost or distance. Month totals sit on top and arrows move between months.
- **Statistics** (Charging, Statistics): bars by Day, Month or Year for distance, cost, kWh or driving time, with tap-to-read. Below it, **Where you charge** splits charging into Home, Work and Public as a ring and three tiles. A place named Work or Office (More, Places) counts as work.
- The segmented tabs are now rounded pills.

### ♻️ Regenerative braking on each trip
- **Why this efficiency?** shows **Range from regen** and **Energy from regen** as tiles. The energy is the range the car says braking gave back, valued at what that trip used per mile.

### ⚖️ Compare two speeds on Efficiency insights
- The **By speed** card on Efficiency insights now has **Compare two speeds** (70 and 75 mph to begin with, and you can type any speed). It shows **one hour at each speed**: how far you go, the energy used and how long it takes to fast charge that energy back. Choose a trip length (600 miles to begin with) and it also shows the driving time saved, the charging and stops added, whether the whole trip ends up quicker or slower, and how much more energy it uses, in kWh and as a percent per mile.

### 🧭 Easier to find
- **Plan a trip · 70 vs 75** buttons on the Trips and Charging pages open the planner, and searching for "70 vs 75" finds it.
## 0.28.0

### ⚡ 70 or 75 on a long drive, answered with your own charging
- The **Road-trip planner** now starts its charging speed from how long your own fast-charging sessions took to climb from your **reserve to your charge target** (for example 20% to 80%), instead of a whole-session average that includes the slow top end. The planner says how many sessions that came from, and you can still type your own number.
- **Best speed for this trip** has a **Compare** pair of pickers (70 and 75 mph to begin with, remembered on this device). It says what the faster speed saves in driving, what it adds in charging and stops, how much quicker or slower the whole trip ends up, and how much more energy it uses. On a 600-mile drive that is the answer to "is 75 really worth it?".

## 0.27.0

### ⏱️ The best speed for a trip
- The **Road-trip planner** has a **Best speed for this trip** card. Going faster saves driving time but uses more energy, and energy means charging time, so the fastest speed is not always the quickest trip. For your distance, starting charge, weather and charging speed it works out the total time (driving, charging and a few minutes lost at each stop) at each speed from 55 to 85 mph and names the one that gets you there soonest, for example "Going from 70 to 75 mph saves 6 min of driving but adds 9 min of charging, so it is 3 min slower overall and uses 11 kWh more." The energy at each speed comes from your own drives; speeds you have not driven are marked as estimates.

### 💨 Wind on your trips (optional, off by default)
- Switch on **Wind lookup for trips** in More, Settings and CarTrak asks a free weather service (Open-Meteo, no account) for the wind along each trip. A trip then says whether it had a **headwind**, a **tailwind** or a strong **crosswind** (with gusts), splits wind out of "Everything else" with a rough estimate of what it did to the energy used, and shows chips such as "Headwind +9%" and "Tailwind −7%". Wind also appears in **What costs you the most**.
- Privacy: it is off until you switch it on. It sends only a map cell half a degree wide (about 50 km), never your exact position, plus the date, and it remembers every answer so each place and day is asked once. The motion sensors cannot measure wind (they report the car's own movement in snapshots 30 seconds apart), which is why a weather service is used.

### 🎯 Your most efficient speed
- **Efficiency insights, By speed** now has a chart you can touch and drag along, with finer steps (about 6 mph apart), and says plainly **"Most efficient: 56–62 mph"** with how much more energy cruising faster used. Every speed range is under "Every speed range".

### 🧭 What costs you the most
- A new card adds up, across your last 60 days of trips, how much energy **speed**, **weather** and **everything else** (wind, hills, climate control, braking) cost or saved against your usual driving, in kWh.

### 🎨 Reason chips that tell the truth
- A reason chip is now red only when it really cost that trip energy. A short city trip full of stops and braking can be one of your most efficient (low speeds suit an EV), so there those chips are gray descriptions, not culprits. Speed and weather chips show how much they moved the result ("Highway speed +12%", "Low speeds −18%", "Mild weather −6%"), and a better-than-usual trip with no clear reason says by how much.

## 0.26.0

### 🧼 Old screens can no longer stick
- The app's files are now served from addresses that carry the version (such as /v0.26.0/js/app.js), and the page that points at them is never cached. A phone, a browser or a service such as Cloudflare in front of CarTrak can keep the files as long as it likes: a new version has new addresses, so an old copy can never be served for it. This was why some phones kept showing old screens even after clearing the app's data.
- **More, Display and data, If something looks old** shows the version of the screens on this phone next to the server's version, warns when they differ, and has a **Refresh the app** button that clears the saved app files and loads everything again.
- Nothing needs bumping by hand any more: the cache name follows the version.

### 📏 Feet in imperial
- The size of a place in **Trip rules** and **Places** was always in meters. It now follows your units (feet in imperial).

### 🔄 No more old screens after an update
- The **A new version is ready** bar now also appears when you come back to the app after it has been in the background and the server has been updated, not only while it is open. This is what was leaving a phone on old screens (Celsius in the road-trip planner) next to a new version number.

### 👆 Charts you can actually use on a phone
- Every chart now answers questions. **Touch and drag along a line** (the charging curve and the Health trends) and a readout shows the exact value at that spot, such as "48% · 105 kW" or "Oct 18 · 12.34 V". Labels are bigger, the axes say what they show (battery level, power in kW) and the highest point is marked. **Tap a bar** (Year in review months, battery size by month) and it tells you its value in words, such as "Oct: 700 mi in 40 trips".

### ⚡ Charging speed records
- **Charging** has a **Charging speed** card: your fastest charging power and your average charging speed for **Level 2** (slow, home or public) and **Level 3** (fast chargers, 30 kW or more at the peak), with the date and the named place of the fastest one. Average is the energy added over the time plugged in.

### 🕒 Driving today is more honest
- **Live, Driving today** no longer counts trips that went nowhere (sitting in the car with the ignition on), which made it read far too high.

### 🧹 Clear out empty trips
- **More, Data check** has an **Empty trips** card (admins) when there are finished trips that went nowhere (under 0.2 km, never over 8 km/h, no note, not in a journey), which older versions recorded when you sat in the car with the ignition on. One tap deletes them all, after a confirmation. For a whole day with several problems, **Fix a day** rebuilds it from the readings.

### 🔎 Smarter search on More
- The search box on **More** now suggests **where a thing is**, by name or by what it does. Type **vacation** and it points to Trip rules; **electricity price**, **quiet hours**, **tire**, **backup**, **dark**, **phone** or the name of any setting or alert and it says which page it is on, with a short description and a tap to open it. It knows the real names of your settings and alerts, and the menu below still narrows as you type.

## 0.25.0

### 📈 Charging curves
- Under each charging session, **Charging curve** draws power against battery level, with the peak, the average, how long 10 to 80 percent took, the power at 80 percent and the energy the car measured going in. **Fast chargers compared** on the Charging page lists your fast-charging places by name with their average power, and the road-trip planner now starts its charging power from what your own fast charges averaged. Fast-charger power comes from the battery's own current and voltage.

### 🚗 Speed against consumption
- **Efficiency insights** has a **By speed** card: your miles per kWh at each speed from your own drives, and how much more energy the fastest cruising uses than the band below it.

### 🧐 Why was this trip efficient (or not)?
- A trip now has **Why this efficiency?**, and the best and worst trips on Efficiency insights show short reason chips: **Freezing or cold weather, Hot weather, Highway speed, Stop and go, Idling and climate control, Hard braking, Quick starts**, or **Gentle driving** and **Mild weather** for a good one. It compares the trip with your own driving: how much of the difference the speeds explain, how much the weather explains, and what is left (wind, hills, climate control, braking). Hard braking and quick starts are inferred from big speed changes between readings, so they are a guide, not a measurement. The page also says how much range the car counted braking gave back (its own figure, in kilometers of range), with a **Regenerative braking helped** chip when that is a good share of the trip.

### 🔋 True battery level and tires
- **Health** shows the percentage the car displays next to the battery's own level, the usable battery size worked out from them (energy left divided by the true level), and its trend over the months.
- **Tire pressure and trend** shows each tire against the placard target the car reports and warns when one tire is losing air faster than the others, after allowing for the outside temperature.

### 🚪 Left-open alert and car-measured charging
- A new optional alert, **Left open**, warns once when the parked car has a door, the tailgate, the hood or a window open for ten minutes.
- **Right now** on Charging uses the car's own time to full and shows the energy the car counted going in this session.

### 🔄 A new version is ready
- When a new version is downloaded in the background, a bar says **A new version of CarTrak is ready** with a **Reload** button, so an old screen never sits next to a new server.

### 🏖️ Vacation mode
- **More, Trip rules** has a **Vacation** card. Choose the first and last day (and where, if you like) and every trip on those days counts as **Personal**, over your work rules, so you do not have to change a week of trips by hand. Trips already recorded in the stretch are relabeled at once, trips you set by hand keep your choice, and removing the vacation puts the rules back. Home shows "On vacation until …" while it is on, and the mileage log and exports follow the new labels.

### 🪑 Sitting in the car is not a trip
- Sitting in the car with the ignition or accessories on while it does not move no longer records a trip. A trip now starts when the car moves, and a finished trip with almost no distance and no real speed is dropped.

## 0.24.0

### ⚡ Fast-charger stops are now recognized
- Found in a real Debug report from a road trip: at a DC fast charger Ford reports the charge status **IN_PROGRESS** with 0.0 kW, and CarTrak only looked for the word "CHARGING" or an AC power figure. So fast-charger stops were never seen as charging: no charging sessions were recorded for them and the whole road trip stayed one long trip. CarTrak now treats IN_PROGRESS as charging, and when the onboard charger reports no power it works the power out from the battery's own current and voltage (about 41 kW in the report's example) while a cable is connected. This also fixes the Charging page, Live and Home showing "not charging" at a fast charger, and the Home Assistant feed.
- Run **More, Fix a day** over the road trip again after updating: it now splits the trip at each fast-charger stop and records the charging sessions.

### 🔔 Bump alerts that you can trust
- A bump is now a **change from the reading before it**, not the absolute reading. A car parked on a slope (or with a sensor offset) reads a steady value above the level, which used to send a "Bump while parked" alert every 10 minutes for hours.
- No bump alert while the **ignition is on** (someone is in the car, even while it charges), while the car is **unlocked**, or when a **paired phone** reported a position within 150 m of the car in the last 15 minutes. The motion is still listed on the Parked watch page.
- The **Car left unlocked** alert no longer counts a car you are sitting in with the ignition on while it charges.

### 🔌 Charging shows what is happening now
- **Charging** now starts with a **Right now** card: whether the car is plugged in, whether it is taking charge, the battery level, the power, and the time to 80, 90, 100 percent or your own target while it charges. It refreshes by itself every 30 seconds.

### 🌡️ Temperatures in your units
- The weather groups on **Efficiency insights**, the road-trip planner and the range line on Home were always written in Celsius ("0 to 10 °C") even when the rest of the app showed Fahrenheit. They now follow your units setting ("32 to 50 °F").

### ⚡ Battery and motor on Live
- **Live** has a **Battery and motor** panel with the battery temperature, pack voltage, battery power in or out, the coolant temperature, drive motor voltage and current, and the 12 V battery, updating with each reading. It shows only what the car reports, so a motor temperature appears if your car sends one and is left out if it does not (Ford's list has none for most cars; the Debug report lists every field your car sends).
- Values on Live are never cut short with "…" any more: text shrinks to fit its tile.

## 0.23.0

### 🩹 Fix a day
- **More, Fix a day** (admins) redoes the trips and charging of a stretch of time (Yesterday, Today so far, Last 3 days, or your own dates) from the readings CarTrak stored, using the current rules, which now split a road trip at the fast charger. It shows a **Now** and **After rebuilding** side by side first and changes nothing until you type REBUILD. Notes, categories you chose by hand and charger kWh you typed in are kept; public links to the old trips stop working. It will not touch a trip in progress, a stretch ending in the last 30 minutes, or trips that are part of a journey, and the swap happens in one step or not at all.

### 🧰 Debug report
- **More, Debug report** (admins) makes a plain-text report of the last 6 hours to 3 days: every reading (ignition, speed, plug, charge state, power, battery, odometer, lock), the raw lock and door fields the car sent each time the lock state changed, every field the car reports in its latest reading (so you can see everything the car offers), the trips and charging sessions CarTrak made, and the alerts it sent. Copy it or download it and send it when something looks wrong. It leaves out where the car was, sign-ins, keys and the VIN.

### 🔌 A road trip with the car left on
- A car that is taking charge and not moving now counts as parked even if the ignition was left on. Before, a road trip with the car left on at a fast charger was recorded as one long trip, and because the battery filled up during it the trip's energy use came out near zero (an absurd miles per kWh). It is now one trip before the charge and one after.

## 0.22.0

### 🐞 Fixes
- **More, Security** failed to open for admins ("Cannot access 'shares' before initialization") since 0.19.0. It opens again, with the sign-in log, signed-in devices and your shared links.
- A stray word "null" appeared on the **Backup** page (under Free up space and Restore a backup) and on a trip's **Route** card. Gone.

### 🔔 Two new alerts you can set a number for
- **Low battery**: pick a level under More, Settings (10 to 30 percent) and devices that turned the alert on are told once when the battery falls to it while the car is not charging. It resets once the battery is five points higher or the car charges, and stays quiet right after CarTrak restarts.
- **Charging budget**: enter a monthly amount under More, Settings and devices that turned the alert on are told once a month when that month's charging cost passes it. Needs your price per kWh.

### 🛠️ Fix a bad trip
- On a trip, admins now get **Fix this trip**: **Delete this trip** for a duplicate or junk one (any public link made from it stops working; odometer and battery history are unchanged), or **Close this trip** when it never ended (no readings for 30 minutes). A trip that is still in progress cannot be touched. Data check points you to these trips.

### 🔋 Battery health
- **Health** shows the car's own estimate of its battery size over the months, with a plain verdict (steady, a gentle decline, or worth watching) once there are at least two months of readings. The estimate moves with temperature, so only a lasting drop is flagged.

### 🧾 Mileage deduction estimate
- Set **Mileage deduction per mile** in More, Settings and the Mileage log shows an estimated deduction for the work miles, and Year in review shows it for the year. It is an estimate for planning, not tax advice.

### 🌙 Cheaper night rates
- If your plan has cheaper hours, set **Cheaper home price** and **Cheaper hours** (for example 22:00-06:00) in More, Settings. Home charging is then priced by how much of the session fell in those hours, and **What would a charge cost?** shows what charging in the cheaper hours would save.

### 📦 Export everything
- **More, Backup, Export to spreadsheets** downloads one zip with every trip, every charging session, your named places and your service reminders as CSV files. It is for reading elsewhere, not a backup.

### 🚗 Is this trip good?
- A trip now says how its efficiency compares with your average over the last year ("12% more efficient than your average"), once CarTrak has at least five trips with energy to compare against. Skipped on data saver.

### 💾 A gentle backup reminder
- A new optional alert, **Backup reminder**, tells you at most once a month when you have not downloaded a backup in the last month (and only once CarTrak has been recording for two weeks). It opens More, Backup.

### 👪 A simpler view for family
- Viewer accounts now see five tabs (Home, Trips, Live, Charging, More) and a short More page: the road-trip planner, efficiency insights, Year in review, Time, display settings, notifications and help. Admin tools such as Health, Data, maintenance, rules and connections stay out of the way. Viewers can still open any page by its address, and still cannot change anything.

## 0.21.0

### 🏠 A clearer Home
- Under the battery ring, small chips say at a glance whether the car is **Driving, Charging or Parked**, whether it is **plugged in**, and whether it is **locked**.
- A **Needs attention** card (only when there is something) lists service reminders that are due or coming up and trips waiting for a Work or Personal label, each one tap away.
- **Last 7 days** and **Last trip** (with its named places) now sit right under the battery instead of at the bottom.

### ✅ A fuller Getting started
- **Getting started** now has five optional steps after the basics: name your places, set your electricity price, turn on alerts, add a service reminder and make a backup, each with a button and a tick when done.

### 💵 Charging cost forecast
- **Charging** starts with **What would a charge cost?**: choose a start and end battery level (it begins at where the car is now, to 80 percent, with 80 and 100 buttons) and see the energy and the cost at home and at a fast charger, using your prices. Home includes the heat lost on slow charging.
- The Charging cost card shows **this month so far** and, after the third day, what the month is on pace for.

### ⚖️ Compare two trips
- On **Trips**, tap **Select trips**, tap exactly two and press **Compare 2** to see them side by side: route, distance, time, speeds, battery and energy used and efficiency, with a star on the better one and a line saying how much less energy one used.

### 🩺 Data check
- **More, Data check** looks through the last 90 days for things that seem wrong: a gap with no odometer readings, an odometer that went backwards, overlapping trips, trips that never closed, impossible speeds and trips with almost no distance. It only looks and never changes your data; each trip finding links to the trip.

### 📅 Year in review
- **More, Year in review** adds up a year: distance driven (from the odometer), trips, work and personal miles, energy used and efficiency, a bar for each month, your busiest month and longest trip, and charging (sessions, energy added, cost, share at home, and how much was lost as heat). Pick any year CarTrak has trips for, and **Copy summary** gives a few lines to paste.

### 🧭 Friendlier pages
- Empty lists (Trips, Charging, Places, Maintenance, Review) now say what to do next instead of a blank line.
- **More** has a search box that filters the pages and settings as you type.
- A trip now shows its average speed and has map links for both where it started and where it ended.
- Easier to use with a keyboard or screen reader: a Skip to content link, each page sets its title, bigger checkboxes, and animations are switched off if your device asks for less motion.

### 📤 More in the CSV exports
- **Charging** has an **Export CSV** button: every session with the energy added, the charger's own number and efficiency where entered, where it was, peak power and cost.
- The trips CSV now also has energy used, whether it is an estimate, and the named start and end places.

### 👁️ Easier to read in light mode
- A contrast check of every text and button color found that a few in light mode (links, green buttons and chips, amber and red labels) were slightly under the recommended contrast. They are a little deeper now. Dark mode already passed.

### 💽 Disk space
- **Status** now shows how much room is left on the disk CarTrak stores its data on (on the Docker image), warning when it is getting low and going red when it is nearly full, with a link to Free up space. A new optional alert, **Low disk space**, warns you at most once every three days. CarTrak adds readings all the time, so a full disk would stop everything.
- The **Car readings** line on Status now tells apart Ford answering from the car itself being asleep ("Ford is answering, but the car itself last reported 6 h ago. It is probably parked and asleep, which is normal.").

### 🔔 See what alerts were sent, and a guide to everything
- **More, Notifications** now ends with **Recent alerts** (admins): every alert CarTrak decided to send, and whether it reached a device, none had it turned on, or it was held back by quiet hours. If an alert you expected is not listed, CarTrak never decided to send it.
- **More, What CarTrak can do** lists every feature in one place with a line about each and a link, so nothing gets forgotten.

### 🚨 Parked watch (experimental)
- **More, Parked watch** uses the car's motion sensors to notice a bump on a parked car (another car's door, for example), and can alert you with **Bump while parked** and **Car alarm** (both off until you turn them on under More, Notifications). The bump level is a setting. Because the car only reports now and then, a short knock can be missed, so the page shows how many parked readings were checked, the strongest motion seen and what it noticed, to help you judge how well it works. See docs/places-and-maintenance.md.

### 📍 Trip rules can use your named places
- When you make a trip rule that applies only near a place, you can now pick one of the places you named under More, Places instead of typing coordinates.

### 🧾 Mileage log shortcuts
- **This week, Last week, This month** and **Last month** buttons build the log for that period in one tap.
- When a period covers more than one calendar week, the log also lists the miles for **each calendar week**, to check against a weekly sheet.

### ❄️ Range that knows about the weather
- The 20 to 80% line on Home now adds **"At today's 28°F: about 96 mi"** when today's temperature makes a noticeable difference from your recent average. It uses how far you really got on trips in that kind of weather (below freezing, 0 to 10, 10 to 20, and 20 °C and above).
- The **road-trip planner** has a **Weather** choice (today's temperature, your recent average, or any weather group), so you can plan a winter trip with winter range.
- **Trips** shows the range for each weather group next to the monthly table.

## 0.20.0

### 📺 Live fits one screen and follows what the car is doing
- The Live screen no longer needs scrolling. It shows the battery ring and six tiles that change with the car: **driving** (speed, this trip, trip time, miles to your reserve, range, driving today), **charging** (power, time to your target, energy added this session, range, energy left, outside temperature) or **parked** (range, energy left, doors, driving today, outside temperature, odometer). A small chip says which it is. The phone GPS tools moved into a collapsed section at the bottom.

### 🕐 Know when the car last reported
- The top of every page said "updated 6 minutes ago" even when that was just CarTrak asking Ford (for example after a server restart). It now says **car reported …**, using Ford's own update times, so it tells you when the car itself last sent something. A sleeping car simply shows an older time. Hover or press and hold it to see when CarTrak last checked Ford, and it says so if Ford is not answering. Live shows the same.

### 🧹 Free up space (optional)
- **More, Backup, Free up space** can remove the full raw Ford detail of older readings (you choose how many recent days to keep, and type TRIM to confirm) while keeping trips, charging, charts and each reading's main numbers. It works in small background steps, and the freed space is reused so the database stops growing for a while. See docs/backup.md.

### 🏠 Home: the last 7 days
- Home has a **Last 7 days** card: distance, trips, energy used and efficiency (tap it to change the unit).

### ♻️ Restore a backup from the app
- **More, Backup, Restore a backup:** upload a backup (or pick one you copied into the data folder's restore folder), see what is in it, type RESTORE, and CarTrak restarts with it. Your current data is kept beside it as `cartrak.db.before-restore-<time>`, so nothing is lost. See docs/backup.md.

### 🕒 Trip time and time driving today
- **Live** has two new tiles: **Trip time** (how long the current trip has been going, and when it started) and **Driving today** (all the time spent driving since midnight, including the trip in progress). Both keep counting between readings.

### ⏱️ Time: parked, driving and charging
- **More, Time** shows what share of the time the car was parked, driving or charging over the last 7 days, 30 days or year, a bar for each day, and where it was parked (Home, the office and other places you have named, or Elsewhere). It uses the trips and charging sessions CarTrak already recorded.

### 🗺️ Open the car in your map app
- The map on Home is now a link: tap it to open the car's spot in Google Maps. There are also **Open in Google Maps** and **Directions to the car** buttons (and **Open in Apple Maps** on iPhone), and the trip page has the same for where it ended. Nothing is sent to Google until you tap.

### 🔁 Tap an efficiency figure to change its unit
- Tap any efficiency number (on Trips, a trip, a journey or Efficiency insights) to switch all of them between miles per kWh, watt-hours per mile and miles per percent of battery. Metric devices get kWh per 100 km, Wh per km and km per percent. CarTrak remembers your choice.

### 🔌 Measure your charging loss
- On each charging session, admins can type in **kWh from the charger** (from your charger's app). CarTrak shows how much of it reached the battery, and after three sessions it uses your own measured average instead of a fixed 90% when it works out what charging cost.
- A new setting, **Slow-charging efficiency**, sets the number used until it has been measured.

## 0.19.0

### 🧳 Journeys
- On **Trips**, admins can select several trips and **combine** them into a journey (a road trip, or a work day with several stops). The journey page shows total distance, driving and elapsed time, the stops between legs (and how much you charged), energy used and efficiency, what charging cost, and a map of every leg. Trips stay as they are and can be removed from a journey at any time. See docs/road-trips-and-charging.md.

### 🔗 Share a trip or journey
- Admins can make a **public link** to a trip or a journey from its **Share** card. You choose the route (with the first and last quarter mile left out, the whole route, or numbers only), whether to show city names and the date and time, and when the link expires. The page needs no sign-in and shows only that, never your VIN, live position or other trips. The link is shown once; **More, Security, Shared links** lists every link and turns any of them off at once. See docs/sharing.md.

### 📍 Places, trip review and maintenance
- **More, Places:** name Home, the office and other places (from where the car is, or from a trip's start or end). Trips then read "Home → Office", and you can get an alert when the car arrives at or leaves a place.
- **Trips to review:** a banner on Trips and a quick screen to tap Work or Personal on trips that no rule could label.
- **More, Maintenance:** service reminders by distance, by time or both (tire rotation, cabin filter, brake fluid and so on), with an alert when one comes due and a Done button that starts the next interval.
- **Charging stopped early:** a new alert (off until you turn it on) for a charge that stops while plugged in at a lower level than your sessions usually end at. See docs/places-and-maintenance.md.

### 📈 Efficiency insights and a weekly summary
- **More, Efficiency insights:** your miles per kWh by outside temperature and by month, and your most and least efficient trips, so you can see what the cold really costs.
- **Weekly summary:** an optional Sunday evening notification with the week's distance, trips, charging and efficiency (turn it on under More, Notifications).

### 🧭 Road-trip planner
- **More, Road-trip planner:** enter a trip distance, your starting charge and your average charging power. It uses how far your battery really goes per percent (from your own driving), your reserve and your charge target, and says how many charging stops the trip needs, about how far in each one is, what to charge to, and about how long. It is a guide, not a route.

### 🏠 Home Assistant
- A read-only address for smart-home tools (`/api/ha/state`, read with a phone-tracking device token) gives the battery, range, plugged in, charging, locked and a few more values, with no location or VIN. See docs/home-assistant.md for sensor examples.

### ☁️ Update the Cloudflare connector from the app
- When Cloudflare publishes a newer connector, **More, Remote access** says so and has an **Update** button. It downloads the file from GitHub, checks it against the checksum GitHub publishes, runs it once, switches the tunnel over, and puts the old connector back on its own if the tunnel does not reconnect within 90 seconds.
- **More, About** now lists the versions of CarTrak, the connector, SQLite and Go, and which of them have an update.
- The repository gets a weekly Dependabot check for newer libraries and base images.

## 0.18.0

### 🅿️ Parked drain
- The Health page has a new **Parked drain** section for electric cars: how much charge the car loses while it sits (not driving, not charging) over the last 7 and 30 days, as a percent a day and in kWh, with a note on whether that is normal and a list of the recent parked stays. It needs about half a day of parked readings.

### 🔋 Charging history and cost
- The **Charging** tab now shows the energy each session added (in kWh), and a **Charging cost** card with every month: sessions, kWh, cost, miles driven and **cost per mile**.
- Set your price per kWh at home (and away from home, and a currency symbol) in More, Settings. Mark one session as **Home** and CarTrak recognizes home from then on. Slow chargers include about 10% lost as heat.

### 💾 Backup
- **More, Backup** downloads a copy of your data: a small backup without the raw Ford readings, or a full one. Sign-in sessions are never included. See docs/backup.md for restoring.

### 🔐 Security
- **More, Security** shows who is signed in right now, with a button to sign a device out, and a **sign-in log** of the last 100 attempts (name, success or failure, device, address). Passwords are never stored.

### 📱 Phone shortcuts
- On Android, press and hold the CarTrak icon to jump straight to Live, Charging, Trips or Health.

## 0.15.0

### 🔌 Plug in tonight?
- A new alert, off until you turn it on under More, Notifications: one reminder in the evening (9 pm by default) if the car is parked, not plugged in and the battery is below 60 percent. An admin can change the time and the level in Settings. It is sent at most once a day, and only if the car has reported in the last two hours.

### 🧾 Mileage log rounding
- The mileage log now rounds **each trip up to the next whole mile** before adding the day, so 0.1 mi counts as 1 and 26.2 as 27. You can switch to the old way (add the day, then round to the nearest mile) with the new **Miles** choice on the Mileage log page.

## 0.14.0

### 🎨 A new look
- CarTrak now has a darker, calmer look with one green accent. Light mode follows the same design with deeper colors, and it still follows your phone or your choice under More, Display and data.
- **Home** shows the battery as a ring with the percentage and range inside, then Energy left and Battery temp, your reserve and the 20 to 80% figure. Charging and Vehicle statuses now read as plain words (for example Not ready, Disconnected, Park) instead of Ford's capital letters.
- **Live** uses the same ring on its big Charge tile. The ring turns amber at 20% or less and red at 10% or less.
- The bottom bar has an icon above each label, and on a wide screen the left sidebar has them too.
- Cards, buttons, chips, the Trips filters, the More menu and the Health and Data pages share one set of colors, sizes and corners. The day chart on Data follows the theme.
- Nothing about what CarTrak records or how it works has changed.

## 0.13.0

### ✅ Mileage check
- The **Mileage log** now has a **Does it add up?** card. It compares the car's odometer, which is exact, with the trips CarTrak recorded for the same weeks or dates, and says **Matches** or how many miles are missing.
- Every stretch of driving that no trip covers is listed with its time window and where the car was. **Add as work trip** or **Add as personal trip** fills it in from the odometer in one tap. When the miles sit right before or after a recorded trip (it was noticed or closed a little late), **Add to that trip** widens that trip instead.
- Admins only. See docs/mileage.md.

## 0.12.0

### 🔎 Car data, explained
- The **Car data** page now sorts everything the car reports into tabs: Summary, Battery and charging, Driving, Body and security, Settings and schedules, and Car. Every value has a plain-English name, and a **?** next to it explains what it means and shows Ford's own name for it. **All fields** still lists every raw value, with search.
- **Look back in time.** Pick any day and time (or step Earlier and Later) to see the car as it was then. A chart of the day shows the battery, with bands for driving and charging; tap it to jump to that moment.
- Values that Ford updates only when the car wakes now say how old they are.

### 🧭 How far between two charge levels
- Home now shows how far a stretch of battery goes, for example **20 to 80%: 142 mi**, worked out from how you have really been driving lately (so it follows the seasons), not just from the car's guess. The low end is your road-trip reserve and the high end is your charging target.
- **Trips** has a **Range by month** table, so you can see the winter drop and the summer recovery. It fills in as trips build up.

### 🔋 Calmer 12 V battery warnings
- A parked car often shows a middling 12 V reading (around 12 V and 50 to 70 percent) until it wakes and recharges, so the Health page now explains that instead of flagging it. Real problems (below 11.9 V or 50 percent) are still flagged.
- If a shop has tested the battery and it is fine, an admin can tap **It was tested and is fine** to pause its warnings and alert for 90 days.
- Clearer wording on the main battery's hidden top and bottom buffer, and a note that the 12 V percentage is the car's own estimate.

## 0.11.0

### ⚡ Road trips and charging
- **Energy left** is now on the Live screen (kWh, and about how much the battery holds when full).
- **Miles until your reserve:** set the level you do not want to go below (default 20%) under More, Display and data. Home and Live show how far you can go before the battery reaches it.
- **Time until a charge level:** while charging, pick 80%, 90%, 100% or any percent and see how long it will take and around what time. For 100% it uses the car's own figure; otherwise it is an estimate from the charging power, allowing for fast chargers slowing down above 80%. On Live, tap the tile to switch between 80, 90 and 100.
- **Trip efficiency:** every trip shows the energy it used and its miles per kWh (or kWh per 100 km if your units are metric), in the trip, in the trips list and as a total for the period. Trips from before this update are estimated from the battery percentage and marked as approximate. While a trip is in progress, Live shows its efficiency so far.

### 📍 GPS in the background
- CarTrak now accepts the **OwnTracks** app (iPhone and Android) and the docs have step-by-step settings for **GPSLogger** (Android), so your phone can send its position while the app is closed, with nothing to keep open. The phone sign-in also accepts a user name and password (the token is the password), which these apps use. See docs/phone-tracking.md.

## 0.10.1

### 🛠 Health tab fix
- Fixed the Health tab seeming to do nothing on a phone. Every reading carries a large block of raw data, and on an install that had been running for a few days the charts read through all of it, which was slow enough to stall the whole app. The charted values now live in a small table of their own: new readings add to it as they arrive, and readings from before the update are copied across quietly in the background (the charts fill in as it goes, and the app stays responsive).
- The Health page now says "Loading vehicle health…" while it works, and shows a clear message with a Try again button if something goes wrong, so it never looks dead.
- Trip routes, the trip distance check and the Trips map read only positions and speed instead of every field, so they open faster too.

## 0.10.0

### 🔔 Alerts on your phone
- New More, Notifications: turn alerts on for this phone or computer and get a notification for charging complete, plugged in, unplugged, a low tire, a low 12 V battery, the car left unlocked, a trip started or ended, and no readings from the car for hours. Each device chooses its own alerts and can set quiet hours, and a button sends a test alert.
- Each alert is sent once, and a restart does not repeat what was already true.
- Private: alerts are encrypted for your device, say things like "Charging complete" and never include a location. They go through your browser maker's push service, which can see that one was sent but not what it says. CarTrak only contacts real push services.
- Needs the secure address (for example your Cloudflare address). On iPhone, add CarTrak to the Home Screen first. See docs/notifications.md.
- Status shows an Alerts line.

## 0.9.1

### 🛠 When Ford's servers return an error
- If Ford answers a request with a server error such as HTTP 500, CarTrak now shows what Ford said alongside it (with any vehicle ID removed) instead of only the number, so the cause can be seen on the Status page and in the log.
- It is treated as Ford having trouble, not as a problem with your setup: Status says so in plain words, and CarTrak tries again after a minute, then 2, 4 and 8 minutes, never waiting more than 10. Before, it waited for the normal parked interval, which could be much longer.
- When Ford answers normally again the message clears by itself.

## 0.9.0

### 🩺 A Status screen that says what to do next
- A new Status page (More, then Status) checks the whole setup in plain language: Ford settings entered, Ford linked, last reading and how old it is, remote access, and whether an update is available. Each line says what is wrong and has a button to fix it.
- Home shows a short strip with the same result, so a problem is visible without opening any menu. Anyone signed in can see it; it never shows keys or passwords.

### 🚗 A dashboard built from the real car data
- New Doors and locks card: whether the car is locked and which doors, the tailgate or the hood are open.
- New Health card: warning lights the car reports and low tire pressure alerts, or "No warnings".
- Tire pressures and the lock state now read Ford's real layout (a list per wheel and per door), so the Tires card and the Locks line fill in with a linked car.
- The built-in demo car now uses the same layout, so these cards can be previewed without a car.

### 🧾 Mileage log
- New More, Mileage log: pick calendar weeks (for example 26-28) or dates and get a business mileage log in your sheet's layout: Date, Origin City, Destination City, Description, Total Miles Driven, plus Total Mileage Recorded. One row per day; the destination list is the city where you parked after each trip, each city once and in order, without your starting city.
- One-tap copy, tab-separated so it pastes cell by cell, with or without the headings and total.
- City names come from OpenStreetMap's Nominatim service, asked by your server only when you build a log, with locations rounded to about 100 m, and every answer is remembered. It can be switched off in Settings (then only remembered places are named). See docs/mileage.md.

### 🗺️ Maps
- Trip pages now show the route on a real map with start and end markers (your phone's GPS track when there is one). Home shows a small map of where the car is, and Trips has a new Map view with every trip in the chosen range, work in amber and personal in blue; tap a route to open the trip.
- Drag to move, + and − buttons, mouse wheel or two-finger pinch to zoom.
- Private by design: your phone or computer never contacts the map provider. CarTrak's server downloads the tiles from OpenStreetMap, keeps a copy on disk and passes them on, so repeat views are fast. Only signed-in people can load tiles, and only real map images are passed on.
- Settings: Maps can be switched off (plain route lines, no map requests), and a different tile server and credit line can be set. See docs/maps.md.

### 🩺 Vehicle health tab
- New Health tab: voltages, battery health, oil and fuel, tires, trouble codes, Ford alerts and warning lights, with a "Needs a look" list at the top and small daily trends for the 12 V battery, the main battery's estimated capacity and oil life.
- Built for each kind of car. CarTrak now knows whether the car is electric, plug-in hybrid, hybrid or gas: it reads Ford's vehicle record first, falls back to the data the car reports, and you can choose the type under Settings, Vehicle type. Oil life and fuel show for cars with an engine; the main battery shows for electric and hybrid cars. Battery cars never show oil, even though Ford lists an oil life of 100 percent for them.
- Home follows the type too: gas and regular hybrid cars have no Charging tab or card, a gas car has no Battery card, and cars with an engine get a Fuel and oil card.
- Each value says how old it is when it is more than two hours old (a parked car sends some values only when it wakes). The Home battery card says so as well.
- Fixed: Home showed the outside temperature as 32 °F on the real car because Ford's ambient temperature field reads 0; the real outside temperature is used now. Door names no longer say "Unknown".
- The demo car now uses the real data layout and can act as an electric, gas, hybrid or plug-in hybrid car (CARTRAK_DEMO_POWERTRAIN).

### 📱 Phone tracking (optional)
- New More, Phone tracking page: pair a phone, get a one-time token, and copy ready-made request examples. A test button confirms the phone can reach CarTrak, and the page lists the latest messages so you can see an automation fired.
- When a phone says a trip started, CarTrak asks Ford right away and checks more often until Ford reports the trip; when it says the trip ended, CarTrak checks again so the trip closes promptly. Ford still decides what counts as a trip, so odometer and battery numbers stay exact.
- GPS points from the phone are drawn on the trip page, a finer route than Ford's readings.
- Live page: Record GPS from this phone sends the phone's location while the page is open (with a queue so a dropped signal loses nothing).
- Step-by-step recipes for Tasker, MacroDroid and iPhone Shortcuts are in docs/phone-tracking.md.
- Tokens are stored only as a hash and can be removed any time. Optional setting: delete phone GPS points after a number of days (off by default; trips are never deleted).
- Status shows a Phone tracking line.

### ✨ Tidier Home and sidebar
- The tabs in the left sidebar on a computer or wide tablet were stretched to fill the whole column. They are now compact, normal-sized rows.
- The Getting started card on Home now only shows while Ford is not linked yet. Once you are set up it is gone; the checklist stays available under More, Getting started.

### 🧹 Under the hood
- The Ford tests were split into smaller files.

## 0.8.2

### 🐢 Playing by Ford's request limit
- Ford only allows about one request per endpoint every 30 seconds, and answers HTTP 429 ("too many requests") to anything faster. CarTrak was making a burst of six requests right after linking and your Test Ford connection added six more, so every endpoint was refused. CarTrak now never asks the same endpoint more than once per 30 seconds, reuses a recent answer instead of asking again, adds only one of the slower endpoints per reading, and after a 429 stops sending anything and waits (30 s, then 1 min, 2 min, up to 10 min).
- Road trip mode now means a reading every 30 seconds (it was 10, which Ford would refuse). All polling intervals have a 30 second minimum.
- Test Ford connection says "Rate limited" with how long to wait, instead of a plain red error.

## 0.8.1

### 🔗 Connecting Ford (the real fix)
- CarTrak now starts the sign-in at Ford's real sign-in address (the same one other FordConnect Query apps use), so Ford shows its own sign-in and vehicle-consent pages. Earlier versions started at a back-end address that always failed with "RESTApiCallForUserInfo".
- The sign-in link now carries a short `state` (Ford rejects a long one) and no extra scope fields.
- The token step tries Ford's documented form and, if Ford refuses it with a 400, again without the scope field.
- CarTrak now understands the real telemetry layout (battery, range, odometer, location, ignition, plug and more), so the dashboard fills in once Ford is linked.

## 0.8.0

### ✨ A cleaner More page
- More is now a short grouped menu (Connections, Trips, This device, Admin, Help) with status chips, instead of one long page of cards. Each row opens its own page: Ford connection, Remote access, Display and data, People, Settings, Getting started, About and updates.
- On tablets and computers the menu uses two columns.
- Slightly darker gray text in light mode for easier reading.

### 🧹 Under the hood
- Source files were split so none is over 200 lines; behavior is unchanged.

## 0.7.3

### 🔗 Connecting Ford
- CarTrak now asks Ford which redirect address is registered on your app and uses one Ford accepts. Pressing Connect Ford checks first, so Ford is never sent an address it will reject (the repeating redirect_uri_mismatch error). The Connect Ford page shows what Ford said for each address.
- Clearer message when Ford accepts the address but reports its own sign-in problem.
- The Ford sign-in address setting accepts a link copied from Ford documentation, with {client_id}, {redirect_uri}, {state} and {scope} placeholders.

## 0.7.2

### 🔗 Connecting Ford
- The Connect Ford page now shows the exact address CarTrak asks Ford to return to, with one-tap choices: your site address, the address with /ford/callback, or http://localhost. Tap the one that matches what is registered on your Ford app. If the value is fixed by an environment variable or config.yaml, it says so.

## 0.7.1

### 🔗 Connecting Ford
- Ford apps registered with just the site address (no /ford/callback path) now work: CarTrak finishes the link when Ford returns to the site root.
- The Remote access and Admin pages have buttons for the address with and without the path, so it can match exactly what is registered on your Ford app.

## 0.7.0

### 🕒 Time zones that follow the car
- Each trip now uses the time zone where it **starts**, worked out from its location (no internet needed). "Weekdays 8am to 5pm" means 8 to 5 wherever you are driving, so a trip in New York is judged on New York time even if your server is in Minnesota.
- Trip times are shown in that local time with the zone name (for example "10:16 PM EDT") when it differs from your device. A per-device setting (More, Show trip times in) switches to your own device time.
- The time zone setting is now the **default**, used only when the car location is unknown. The CSV export gains local start time and time zone columns.

### 📴 Works without signal
- Home keeps the last readings on your device and shows them with an "offline" banner when there is no connection. Your server keeps collecting from Ford while your phone is offline, so nothing is lost; open the app again to see it all.

## 0.6.0

### ☁️ Remote access inside CarTrak
- A new Remote access page (More): paste your Cloudflare tunnel token and public address, switch it on, and CarTrak runs the connector for you, with a status and a connector log. The Docker image now includes cloudflared.

### 🔗 Connecting Ford
- Ford sending the code after a # in the address is now handled: the callback is a page that reads the whole address, and the paste box understands it too.
- Getting started now puts remote access before linking Ford, and the Connect Ford page warns when the redirect is a plain http address that Ford will refuse.

## 0.5.1

### 🔗 Connecting Ford
- A new **Connect Ford** page with two steps. If your Ford app was registered with the redirect `http://localhost`, you can now finish linking by pasting the address Ford sends you to. Ford apps registered with CarTrak's own address still connect automatically.
- Clear messages when Ford refuses: the Azure error is explained in plain words, and the "redirect not registered" mistake tells you exactly what to fix.
- The Admin page has buttons to fill in the redirect URL.

## 0.5.0

### 🔌 FordConnect 2.0
- CarTrak now uses Ford's current FordConnect 2.0 API: telemetry (the live vehicle data), your garage, health alerts, home charger, departure times and charge schedules. Version 0.4 and earlier used the older API, which is why connecting could fail.
- You only need your Ford client ID and secret now. No Application-Id.
- A new **Ford diagnostics** tool on the Admin page tests every Ford endpoint and can copy the answers with location and VIN removed, so problems are easy to report.
- An optional "Ford sign-in address" setting, in case Ford documents a different one.
- The older API is still available as the provider `fordconnect1`.
- The docs now spell out that everyone installing CarTrak registers their own Ford developer app; no Ford credentials are included or shared.

## 0.4.0

### 📡 Live and on the road
- A new **Live** tab: a full-screen dashboard of big tiles (charge, range, speed, charging power, this trip) that updates the moment a new reading arrives. It keeps the screen awake and has a Full screen button.
- **Road trip mode** asks Ford for readings more often while you drive, and turns itself off after 12 hours. If Ford asks CarTrak to slow down, it waits as long as Ford says and tells you.

### 📱 Phone, tablet and desktop
- Wider screens get a multi-column home page, multi-column lists, and a sidebar. Phones keep the single column.
- A per-device **Data use** setting (More): Auto, Normal, Live or **Data saver**. Data saver shows the essentials, refreshes every 5 minutes, and downloads the trip route and the full field list only when you tap. It only affects the device you set it on.
- Pages are compressed and refreshes with nothing new cost almost nothing.

### 📚 Docs
- A new guide for the live view, road trip mode and data saver.

## 0.3.1

### 🐛 Fixes
- Connect Ford now opens Ford's real sign-in page. Version 0.3.0 sent you to the wrong Ford address and showed "Not Found".

## 0.3.0

### ⚙️ Settings in the app
- A new Admin settings page (More -> Admin settings) for your Ford client ID, secret, Application-Id, redirect URL and time zone. Changes apply right away and the secret is never shown again. Settings in config.yaml or environment variables still work and win, and show as locked.
- Getting started and the home page send you to Admin settings until the Ford details are filled in.

### 🔒 Safer sign-in settings
- New settings for whether to trust proxy headers (on by default behind Cloudflare) and how many days a sign-in lasts.

### 📚 Docs
- The GitHub front page and a new field-by-field guide follow TrueNAS's Install Custom App form, with a table of every setting. The one-file YAML install is still available.

## 0.2.0

### 👋 Easier to start
- A Getting started guide opens the first time you sign in: connect Ford, install on your phone, add a work rule, add family. It stays available in More.
- The home page reminds you until setup is finished.

### 🔔 Versions and updates
- The version is always shown at the top of the screen and in More -> About.
- CarTrak tells you when a new version is out (you can turn this off) and how to install it. After an update, a note points you to what changed.
- A "What's new" page shows every release's changes inside the app.

### 🗂 Settings and storage
- Settings can live in a `config.yaml` file in a mapped `config` folder, next to the `data` folder, so both survive updates.
- TrueNAS: the YAML now maps both folders and downloads the newest release when you Stop then Start the app.
- A password recovery switch for the admin account.

### 📚 Docs
- Step-by-step guides on GitHub for TrueNAS, Cloudflare tunnels, Ford setup, settings, updating and troubleshooting.
- We now recommend a separate FordPass account for CarTrak, in the guides and in the Getting started page, so your main account is never at risk.

## 0.1.0

### 🚗 Your car's data
- Connects to Ford's FordConnect API: sign in once on Ford's own page, then CarTrak keeps itself updated.
- Dashboard cards for battery, charging, vehicle status, location and tires. A searchable "All data" page shows every field Ford returns.
- A built-in demo car lets you try everything without a Ford account.

### 🧭 Trips and charging
- Trips and charging sessions are found automatically, with distance, battery used and top speed.
- Label trips personal or work yourself, or let rules do it (for example weekdays 8am-5pm = work). Your own choice always wins.
- Work and personal mileage totals, and CSV export.

### 📱 On your phone
- Install it like an app from your phone's browser. Light and dark themes, in a Ford-inspired blue.
- Login with an admin account and read-only family accounts.

### 🛠 Running it
- Docker image, TrueNAS YAML and Cloudflare tunnel instructions.
