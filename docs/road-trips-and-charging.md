# Road trips, charging and efficiency

## Energy left
The **Live** page has an **Energy left** tile in kWh (and about how much the battery holds when full), and Home shows the same in the Battery card. It is the car's own reading, so it changes only when Ford sends a new one, not every second.

## Miles until your reserve
The **Battery reserve** is the level you like to keep in hand. An admin sets it once for the car under **Charging, Charging settings** (default 20%). Home (Battery card), Live, Plan ahead and the road-trip planner all use it, and phones that turned on the **Low battery** alert are told when the battery falls to it. Home and Live show how far you can still go before the battery reaches it, for example "Until 20%: 142 mi".

How it is worked out: the car's own range estimate, scaled to the part of the battery above your reserve (range x (charge - reserve) / charge). So it follows how the car expects to be driven right now. A hard climb, headwind or cold weather can use the battery faster than the estimate.

## Time until 80%, 100% or another percent
While the car is charging, the Charging card on Home and the **Time to target** tile on Live show how long until the battery reaches a target.
- On Home choose **80%**, **90%**, **100%** or **Other** and type any percent. On Live, tap the tile to switch between 80, 90 and 100. The choice is kept on this device.
- For **100%** it uses the car's own "time to full" when it reports one.
- Otherwise it is an **estimate** from the current charging power and the battery size. Home or other AC charging is steady, so this is usually close. Fast (DC) chargers slow down sharply above 80 percent, so for fast charging the estimate assumes about a third of the speed above 80 percent. Treat it as a guide, not a promise.
- It needs a reading while charging, so after you plug in it appears at the next update from the car.

## Trip efficiency (miles per kWh)
Each trip now shows **Energy used** and **Efficiency**: miles per kWh, or kWh per 100 km if your units are metric (More, Display and data). The trips list shows efficiency on each trip, and the totals show the energy used, the efficiency and the cost per mile, for all trips or for the kind you picked (Work, for example).
- For new trips the energy used is the drop in the car's own **energy left** reading from the start to the end of the trip.
- For trips recorded before this was added, it is **estimated** from the battery percentage drop times the battery's estimated capacity, and shown with "about" or an approximate sign.
- A figure appears only when there is a real distance (over 1 mile) and a real amount of energy (over 0.3 kWh), and never when the battery gained charge (for example a long downhill).
- Ford updates some battery values only when the car wakes, so a very short trip can look odd. Longer trips are more reliable.
- While a trip is in progress, the **This trip** tile on Live shows its efficiency so far.

## Range between two battery levels
Home (under the battery) shows how far a stretch of battery goes, for example "20 to 80%: 142 mi from your last 30 days of driving". The two levels are your **road-trip reserve** (the low end) and your **charging target** (the high end, 80% unless you changed it on Live).

How it is worked out: from your own trips. CarTrak adds up the distance and the battery percent used over your finished trips in the last 30 days (trips of at least 2 km that used at least 1 percent; it needs a couple of trips and at least 8 percent in total), which gives the real distance per percent. That already includes the weather, your speeds and the car's hidden top and bottom buffer, so it needs no battery capacity. When there is too little driving it says it is using the car's own range figure instead.

The **Trips** page has a **Range by month** table with the same figure for each month, so you can see how it drops in winter and recovers in summer. It fills in as trips build up.

## Charging history and cost
The **Charging** tab lists each session with the energy that went into the battery, the battery levels, how long it took and the peak power. The energy is the difference in the car's own energy-left reading; for older sessions without it, it is estimated from the battery percent and marked "(estimate)".

A short session on a slow charger where the battery percent did not change is a **Warm-up**, not a charge: the car drew power from the charger to warm itself (common on cold nights). It is priced by the power the charger delivered and not counted as energy added.

To see what it costs, an admin sets **Price per kWh at home** (and, if you like, a price away from home and a currency symbol) under Charging, Charging settings. Then each session shows its cost and the top of the tab shows each month: sessions, kWh, cost, miles driven and **cost per mile**. On a slow (AC) charger some of the wall energy is lost as heat, so the cost is the energy added divided by the charging efficiency, times the price. Until CarTrak has measured your efficiency it uses the **Slow-charging efficiency** setting on the same page (90% by default). Fast (DC) sessions use the energy added.

**Cost per distance, savings and CO2:** Home's **This month** card and the Charging page show what charging cost per mile (or km), for the month and the year so far, when every session has a price. Under **Charging, Charging settings, Compared with a gas car**, give the gas price and the economy of the gas car you would otherwise drive (US gallons and mpg, or liters and L per 100 km), and they also show what you saved against it and the CO2 you avoided (a liter of gas makes about 2.35 kg; your electricity is counted at 0.37 kg per kWh unless you set yours). Nothing is compared until both numbers are set. Each trip page shows an estimated energy cost, at your average price per kWh lately: what you paid for charging in the last 120 days divided by the energy that reached the battery, so what is lost while charging is in it. The Day view, the totals on Trips and the cost by kind of trip use the same price.

**How the saving is worked out:** charge by charge, not by distance driven. For each charge CarTrak takes the energy that went into the battery, converts it to distance at the car's efficiency over the 30 days before the charge (all earlier trips when there is less than about 50 km in that window), works out the fuel the gas car would burn for that distance, and prices it. The saving is that gas cost minus what the charge cost. Charges with no price are left out (not counted as free), and so are charges before the car has trips to judge its efficiency by; the card says how many.

**Getting the free EIA key:** open eia.gov/opendata, choose **Register** in the API section, fill in the short form (it asks you to accept EIA's terms of service), and EIA gives you a key. If you lose it, the same page has a **Forgot API Key** link. Paste the key under **Charging, Charging settings, EIA key**. It costs nothing.

**Live gas prices (optional):** under **Charging, Charging settings**, add a free key from the US Energy Information Administration (eia.gov/opendata). CarTrak then prices each charge's gas at the weekly average for the state where it happened, or for its region where the EIA gives no state figure (the Midwest, for example), and uses the week of the charge, so earlier months are corrected as well. It needs city lookup switched on (to name the state) and US units. **Gas price by place** adds a percentage for somewhere that runs above or below the area average ("Springfield +15%"). **Gas today** at the top of the savings card shows the current price where the car is, how it moved this week, and the cost per mile of the electric car against the gas car. On a gas or hybrid car, the Fuel page compares each fill-up's price with that week's average where the car was. CarTrak fetches the prices it uses again twice a day (when they are over 12 hours old), and **Status** shows when they were last updated or why they could not be. On a gas or hybrid car, a trip's fuel cost uses your fill-up prices, or the live local price until you have logged some. Without a key, or while a price is still being fetched, your own gas price is used, and each figure says which it used. The key stays on the server.

**Plan ahead:** once there are two weeks of driving, Home shows the next seven days: the distance you usually drive on each weekday, the energy that takes at your recent efficiency, and when the battery would fall below your low-battery level if you did not plug in ("plug in by Sunday"). It is an estimate from your habits and assumes no charging.

**Measuring your real charging loss:** the car reports what went into the battery, and your charger reports what it delivered. On each session, admins can type the charger's kWh (from the charger's app or a meter) into **kWh from the charger**. The session then shows how much of it reached the battery, for example 87%. Once at least three slow-charging sessions have the number, CarTrak uses your measured average (weighted by energy) instead of the setting, and the Charging cost card says so. A number lower than the battery received is refused as a typing mistake, and clearing the box removes the entry. When a session ends, CarTrak also fills in this number itself from the car's own count of what the charger delivered, but only when that count fits the energy that went into the battery (a charger delivers a little more than the pack gains). A figure you typed is never replaced.

**A charge that started between two readings:** a parked car is only asked every ten minutes, so a charge that begins right after a reading is first seen part-way through. When the battery is clearly higher than at the reading before, CarTrak moves the session's start back to that reading's level and energy, and estimates the start time from the charge power. Use **Fix a day** on an older day to correct sessions recorded before this.

**Home or away:** pick **Home** on one session you charged at home. CarTrak remembers that place and treats later sessions within about 150 m as home; everything else is priced as away from home. You can change any session by hand, and **Automatic** returns it to CarTrak's guess. Until you mark one, every session uses the home price.

## Road-trip planner
**More, Road-trip planner** tells you how many charging stops a trip needs. Enter the distance, your starting charge (it starts at the car's current charge) and the average charging power you get over a stop (many cars average well below their peak; 100 kW is a starting guess and is remembered on this device). It uses how far your battery goes per percent, from your own recent driving (or the car's range figure when there is too little driving), your road-trip reserve and your charge target from Display and data and Live.
On the same page, **Ready to go?** shows the charge against your target and anything the Health page flags (12 V battery, tires, trouble codes). With Weather warnings on, it also lists road warnings where the car is; it does not check along the route.


It lists each stop: about how far into the trip, what charge you arrive with (your reserve), what to charge to (only as much as the rest of the trip needs, up to your target), and about how long it takes, then the charge you arrive with. It is a guide, not a route: hills, highway speed, wind and cold use more battery, and fast chargers slow down above 80%.

## Long trips: pick the Superchargers
Above the route card, **Long trip: pick the Superchargers** chooses charging stops for a trip. Find the destination, set the **longest leg** (2.5 hours by default, or a distance), the **longest day on the road** (12 hours) and which chargers you can use: NACS plugs (your car needs the NACS adapter), a built-in CCS dock (a "Magic Dock"), or either. CarTrak keeps only Superchargers that are open and let other makes charge, and finds the fastest set of stops where every leg is inside your limits and the battery stays above your reserve. When the trip is longer than your day limit it is cut into days, sleeping at a charger. **Highway pace over the limit** (5 mph unless you change it) is how much faster than the road's own speed you drive on highway stretches. It is added to the highway part of each leg only, so the drive is shorter and each leg's energy is worked out from how your car has driven at that speed. The routing service's speed for a road stands in for the posted limit, so this is an approximation.

The trip begins at **Starting from** (the car's position unless you change it to a saved place or an address). Each place you add can be **Drive through it**, **Stop for the night here** (a hotel) or **Find a charger here** (the closest charger you can use to that place becomes the stop). For chargers: every open Supercharger that lets other cars charge has NACS plugs and needs the NACS adapter; Magic Dock sites have a CCS plug built in and need no adapter; Electrify America is CCS. The choices show how many sites each offers.

Tap **Plan this day in the planner** to fill a day into the Stops tab for real roads, weather and charging time, or **Open in Google Maps** for that day (long days are split into parts of ten stops). The planner is one card with four tabs: **Stops**, **Day trips**, **Paste a list** and **Long trip**.

**Searching a company on the Stops tab:** type the name ("Inc." and the like may stay), tap **Find**, and pick the right match. You can type all the stops first and tap **Plan the route**: it looks up the ones not searched yet and asks you to pick. The search asks Google when a **Google Places** key is set, then OpenStreetMap, which lists few small businesses; when the key has stopped working, the search says so and why.

**Save this route** (next to **Plan the route** on the Stops tab) keeps the stops, the leaving time and the two ticks on the server, named after the day unless you change it. **Saved routes** at the top of the Stops tab lists them on every device you sign in on, so a route made on a computer opens on the phone. Each is cleared two weeks after it was last saved; **Delete** removes one sooner. **Save this route** opens a name box under the button. When the route was opened from a saved one, or another saved route already has that name, it offers **Update** (one copy, the changes saved over it) or **Save as new** (keep both). Long trips keep their own **Save this trip** list.

**Paste a list** remembers the place you pick for each account number. A company you picked before is also recognized by its name when its line has no number or a new one (only when the name points to one place, so two branches of one company are still asked about). **Your accounts**, under the list, shows each number with its name and address: **Change** searches for the right place and **Forget** makes the next list ask again.

**Places you insist on** are passed in the order you add them: a town to take one road and not another, or a hotel you already booked, which ends that day there. Tick **Plug in here** when it has a charger. Superchargers come first; tick **Also use Electrify America** to add its chargers (it needs the free charger list key from developer.nlr.gov, pasted in Settings) and CarTrak will say how much time that would save when it is off. Each day is laid out like the Day view, with times, battery, energy added and an estimated cost per charge (from what you paid before at Superchargers and Electrify America, so discounts are included); a hotel night names the closest charger. **Avoid this charger** keeps one out of every future plan, **Reviews on PlugShare** opens its reviews, and **Save this trip** keeps a plan to open again.

The list of sites comes from supercharge.info. It is downloaded the first time and then about weekly, and only the list is fetched: nothing about you or the trip is sent. Distances while choosing stops are estimates (a straight line made longer), and a site can still be full or out of service, so check it before you go.

## Share a trip plan
Save a trip (Long trip tab), then open **Saved trips** and tap **Share** on it. **Make a link** (1, 7 or 30 days) gives an address anyone can open with no sign-in: a plain page with the plan, the times, each charger with its energy, charge time and cost, and an Open in Google Maps button. It shows how often it was opened and **Stop sharing** ends it. The start is hidden by default, because it is usually home; tick **Show where the trip starts** to include it.

## Plan a route with stops (and a day of customers)
On **More, Road-trip planner**, admins get a **Plan a route with stops** card. Add a start and up to **ten destinations**: type an address and tap **Find**, or pick one of your named places (the start can be "Where the car is now"). Tick **Find the best order** and CarTrak puts the destinations in the order that takes the least driving time (it checks every order, so it is exact), and says how much time that saves over the order you typed. Tick **Come back to the start** to end the day at home. 

**Set times, time at each stop and where the day ends.** The clock button on a stop sets **Be here at** (lunch at 12:00) and how many minutes are spent there. **Time at each stop** (30 minutes unless you change it, kept on this device) applies to every stop that does not say its own. **Best order** then finds the order that ends the day soonest while every set time is kept: the other stops are moved around a timed one, never the timed one away from its time, and the plan waits when you would be early (**wait 20 min**). When a set time cannot be made, the stops go in the order that is least late, and a warning says how late. Without **Come back to the start**, tick **Finish at the last stop** to keep the last stop last (the shop on the way home); otherwise the day may end at whichever stop is quickest. Stops filled in from the calendar keep their appointment times and lengths, and **Save this route** keeps the times, the lengths and the finish tick. Set the time you are leaving and tap **Plan the route**.

The card opens with the answer: **"Leave at 82% and you will be back at Home with about 24%"** (or arrive at the last stop), and a warning for each kind of weather on the way: rain, snow, freezing weather (and rain close to freezing, for ice), strong wind and hot weather, each naming the stops it is on the way to, plus how much the wind and rain add to the energy for the whole route. For every leg you see the distance, the time you would leave and arrive, the battery percentage at arrival, and the weather expected on it: rain or snow, temperature, sun and the wind along your heading, from the free forecast (this needs the **Weather lookup** in Settings). The energy each leg uses is how your own car actually drives at that speed and in that temperature, plus the wind and rain effect (measured from your own wet trips once there are enough). Where the battery would fall below your reserve, a charging stop is added before that leg (to your charge target, covering the next legs if they fit), using the charging power you set above. Road distances and times come from the routing service when **Road estimate** is on in Settings; otherwise a straight line made 30 percent longer is used and the card says so.

**Return to the start** drives back to where the route began (by default, where the car is when you plan it). If your start is somewhere else, such as a work stop, and you have a place named **Home**, tick **Return to Home, not to the start** and the route, its energy and the Google Maps link end at Home. **Open this route in Google Maps** opens the whole route in Google Maps (or its app on a phone) with your stops and destination in this order. The first link leaves the start out, so Google begins at **Your location**: tap it where the route starts and nine stops plus the way back fit in one link. If the route starts somewhere you are not, tick **Start from a different place** and the start is put back as the first point. Google takes up to nine stops between the first and last point of a link, so a longer day becomes parts, each carrying on from where the previous one ended. Google does not know about the charging stops CarTrak suggests, so add a charger to its route where you plug in. Nothing is sent anywhere until you tap the link.

## Day trips
**Plan a route → Day trips** suggests where to go for a day, whatever the weather at home (it is as useful on a nice Sunday as in a rainy week). Places that look wet, stormy, snowy, or too hot or cold on the day are left out, cloudy is fine, and the nicer places come first. Times are those of where the car is (a trip's 9:00 am on a vacation is nine o'clock there). Trips **start from wherever the car is now**: usually Home, but on a trip away it is wherever the car is parked, and the way back ends there too. (If CarTrak does not know where the car is, it uses your Home place.) **What can we do today?** is the quick way: today, leaving from the next half hour. Or pick the day (up to a week ahead), when you leave (any half hour from 5 am to 4 pm), how far (one to three hours each way) and a **buffer** (the charge you want left when you get home, 15% to start with), then **Find day trips**.

CarTrak looks at points one, two and three hours' drive from the car in eight directions, checks the forecast at each for the four hours you would be out there after leaving (set your **Usual leaving time for day trips** under More, Settings, on the hour or half hour; the tab starts from it and you can change it per search), and scores them out of 100 for being dry, mild, sunny and not windy. For the best few it looks up the named park, beach or lake near the point, and shows the weather, how it compares with Home, and the **charge to leave with**: the round trip's energy (from the forecast and how your car drives in that weather) plus the buffer. It shows five at first, best first; **Show more** brings the next five, and **Not this one** drops a suggestion and brings the next. **Plan this trip** fills the route planner with it, leaving at the time you chose with the way home ticked.
- **One charge** only shows places where there and back, plus the buffer, fits a full battery.
- **Longer: charge at the far end** shows places that do not fit, but have a charger within about 20 miles of them and a way out that fits; it says where and for how long to charge on the way home. It needs the Supercharger list (More, Integrations, Data updates).

What is sent: only the kind of place ("state park", "beach", "lake") and a box about 50 miles wide around each point, rounded to a tenth of a degree, to the same place lookup the city names use. Nothing is sent when City names are off, and the places are then a direction and a time ("about 2 hours northwest"). Distances and energy are estimates until the trip is planned.

**What to go and see.** (A place is only offered when OpenStreetMap says it is that kind of place, and never one whose name says it is industrial or military, such as a power plant, a missile or test site, or a landfill.) Pick what you feel like (state park, beach, lake, zoo, aquarium, museum, waterfall, national park, historic site, amusement park) and only places with one near them are suggested. With nothing ticked, it names a park, beach or lake if one is near. **Roads** says what kind of driving it is: the usual mix, mostly highways, or back roads. Back roads are slower, so an hour reaches less far, and **Plan this trip** ticks **Back roads in Google Maps**, which asks Google to avoid highways.

**Small towns.** Tick **Small town** and the destination is a town of 1,000 to 15,000 people (the biggest within about 20 miles of the point), such as a Main Street weekend away. The list of towns is from GeoNames (geonames.org, CC BY 4.0). It is not downloaded until you ask: tap **Download the small-town list** when Day trips offers it, or **More, Integrations, Data updates, Small towns, Update** (about 14 MB, once; towns hardly change, so it only suggests a refresh after a year). It is then kept in CarTrak's database and searches never ask the internet for towns.

**What to look at before going.** Each suggestion has buttons that ask only when you tap:
- **What else is near?** lists the other kinds of place (zoo, lake, museum and so on) and small towns around that spot, from what is kept for six months, asking the place lookup only about kinds it does not know yet.
- **Is it open?** asks Google (with your Google Places key; one billed lookup) for the place's status and its hours that day, including "temporarily closed" and "permanently closed". The answer is kept for a day. Hours can be out of date, and a place that shuts for the season may not say so.
- **Park alerts** (national parks only) shows the National Park Service's current closures and alerts. It needs a free key from the Park Service (More, Integrations); the answer is kept for three hours.
- **Look up closures** opens a web search for the place's closures and advisories (a lake's water warnings, say). CarTrak has no single source for those, so this is a plain link, opened only when you tap it.

**Plan B and how the estimates did.** A suggestion that fits one charge also names the nearest charger to its far end (from the Supercharger and Electrify America lists, when downloaded), in case the range falls short. When you tap **Plan this trip** the estimate is kept, and once that day is over the tab shows **How the estimates did**: the estimate beside what that day's driving used of the battery (all of the day's trips, so a busy day reads higher).

**How long things are kept.** Places found near a corner of the map: six months. Hours and closures: a day. Park alerts: three hours. The town list: until you refresh it.

**Remembered for six months.** What the place lookup finds near each corner of the map is kept in CarTrak's database, "none here" included, so the same area is not asked about again for six months (then it is refreshed). The first search for a new kind of place takes a while, because the lookup answers about one question a second and one search asks up to fourteen; searching again carries on from what is already known.

The **Weekend heads-up** alert (More, Notifications, off until you pick it; **More, Settings, Weekend heads-up looks at** chooses Saturday, Sunday or both) looks on a Friday afternoon: if the weekend is poor at Home and a place within one charge is clearly better, it says where, and what to charge to tonight.

## Journeys: combining trips
A road trip or a work day with several stops is many trips. On **Trips**, admins can tap **Select trips**, tap the trips that belong together (finished trips that are not already in a journey), name it and press **Combine**. The journey has its own page with:
- total distance, driving time and elapsed time;
- the energy used and the efficiency (estimated for trips recorded without the car's energy reading);
- the stops between legs, with how long the car was parked and how much it charged;
- what charging cost: the cost of the charging sessions during the journey when they have a price, otherwise an estimate from the energy used at your price per kWh (set under Charging, Charging settings);
- a map with every leg.

You can remove a trip from a journey, rename it, or **Ungroup trips**. The trips themselves are never deleted, and they keep counting in the mileage log and every total as before.

## Efficiency details
**More, Efficiency details** shows what changes your miles per kWh, from the last year of finished trips of at least 3 miles that have an energy reading:
- **By temperature:** below freezing, 0 to 10 °C, 10 to 20 °C and 20 °C and above, each with its efficiency and a bar.
- **By month:** efficiency and average outside temperature, so you can see the winter dip and summer recovery.
- **Most and least efficient trips** (needs at least six trips), each linking to the trip.
- **Cost by kind of trip:** for each trip label (work, personal, your own), the cost per mile and miles per kWh over the last 90 days. The energy is priced at what charging has cost lately, with what is lost on the way into the battery. For other dates, pick them on **Trips**: its totals show the cost per mile of each kind too.

Cold weather, heating, highway speed and wind use more energy. Trips from before CarTrak recorded the car's energy reading use the battery percent and are less exact.

## Time: parked, driving, charging
**More, Time** splits the last 7 days, 30 days or year into time driving (from trips), charging (from charging sessions) and parked (everything else), with a bar for each day and the parked time by place. Places come from More, Places: parked time is counted where the previous trip ended, so name your usual places to see Home and the office instead of Elsewhere. Time before CarTrak's first reading is not counted.

## Efficiency units
Tap any efficiency figure to cycle all of them: **mi/kWh** (kWh per 100 km on a metric device), **Wh/mi** (Wh/km) and **mi/%** (km/%), which is how far a percent of battery takes you. The per-percent view uses your battery's size as the car reports it. The choice is kept on this device.

## Open the car in a map app
The Location map on Home is a link, and Home and each trip have buttons to open the spot or get directions in Google Maps (and Apple Maps on iPhone). Directions use your phone's own position as the start. Nothing is sent to Google until you tap one of them.

## Range and the weather
Cold weather can take a third or more off the range. CarTrak groups your finished trips by the average outside temperature during each (below freezing, 0 to 10 °C, 10 to 20 °C, 20 °C and above) and works out how far a percent of battery went in each group, using the last year of driving. A group needs a couple of trips and at least 8 percent of battery used before it shows. Home adds a line for today's temperature when it differs from your recent average by 5% or more, the Trips page lists every group, and the road-trip planner can use any of them.

## What would a charge cost?
At the top of **Charging**, pick a start and end battery level to see the energy and cost of that charge at your home and fast-charger prices. It starts at the car's level now and 80 percent, and the 80 and 100 buttons are shortcuts. Home counts the heat lost on slow charging (measured from your own sessions once you have typed in the charger's kWh on a few, otherwise the setting). It needs your price per kWh (Charging settings) and the battery size, which CarTrak learns from the car.

The Charging cost card also shows this month's bill so far and, from the fourth day of the month, roughly what it is on pace for.

## Compare two trips
On **Trips**, admins can tap **Select trips**, tap exactly two finished trips and press **Compare 2**. You get both side by side: route, distance, time, average and top speed, battery and energy used, and efficiency, with a star on the better one, and a line saying how much less energy one used per mile. Tap a date to open that trip.

## Year in review
**More, Year in review** adds up a calendar year. Driving: distance from the odometer, trips, work and personal distance, energy used and efficiency (trips under a mile are left out of efficiency), bars for each month, the busiest month and the longest trip. Charging: sessions, energy added, cost where your price is set, the share at home and, where known, the share lost as heat. The current year shows totals so far. **Copy summary** puts a few lines on the clipboard.

## Cheaper night rates
If your electricity plan has cheaper hours, set **Cheaper home price** and **Cheaper hours** (for example `22:00-06:00`, which may cross midnight) under Charging, Charging settings. Home charging is priced by the share of each session that fell inside those hours (a session from 8 pm to midnight at 0.20 and 0.10 is priced at the average, 0.15). The **What would a charge cost?** card gains a row for the cheaper hours and what waiting for them would save. Away-from-home charging is not affected.

## Mileage deduction estimate
Set **Mileage deduction per mile** in More, Settings. The Mileage log then shows an estimated deduction under the work-trip total, and Year in review shows it for the year. It is an estimate for your own planning, not tax advice.

## Charging curves, speed and the reasons behind a trip
Under a charging session, **Charging curve** shows power against battery level. **Fast chargers compared** (Charging page) groups sessions that reached 40 kW by named place; name a place under More, Places to see it by name. The road-trip planner starts its charging power from your own fast-charge average. **Efficiency details, By speed** shows your efficiency at each speed. A trip's page has **Why this efficiency?** and the best and worst trips show reason chips (cold weather, highway speed, stop and go, idling and climate, hard braking, quick starts, or gentle driving). The reasons compare the trip with your own driving; braking and starts are inferred from speed changes between readings and are a guide only.

## What you paid, and paused charges
On the Charging page each finished session has boxes for the **kWh the charger reported** and **what you paid**. Fill them from the receipt (the Tesla, Electrify America and Red E apps all show both) and CarTrak shows the real cost and, from the kWh, how much of the energy reached the battery. A session with a receipt cost is marked, and its cost replaces the flat price in the totals. Fast charging often costs more or less per kWh than your flat price, so this is where the true monthly cost comes from.

A charge that pauses and resumes within 20 minutes, at the same place with the cable still connected, is one session. Unplugging ends it.

## Best speed for a trip
Under the plan, **Best speed for this trip** gives the total time at each cruising speed: driving, charging for the extra energy a faster speed needs, and a few minutes lost at each stop (you can change that, five minutes by default). The speed with the shortest total is named, and the next faster speed is compared with it, so you can see when five more miles an hour stops paying for itself. The energy use at each speed is fitted to your own drives (it needs a few speed ranges with some distance in each), and the weather you picked in the plan carries over. Speeds you have not driven are estimates.

The same comparison is on Efficiency details, under By speed, with a trip length you can change.

The **Compare** boxes put any two speeds side by side (70 and 75 mph to begin with; type any speed), with one hour of driving at each: distance, energy and the fast-charging time to replace it. The charging speed the planner starts from is measured from your own fast-charging sessions between the reserve and the charge target, so a trip that charges from 20% to 80% is judged on how quickly your car really climbs between those levels, not on its peak power.

## Weather on a trip (optional)
Switch on **Weather lookup for trips** in More, Settings. CarTrak then asks Open-Meteo (free, no account) for the hourly wind, rain and snow for the places a trip passed through. Trip detail then starts its "Why this efficiency?" card with a **Weather** line such as "Light rain · 41°F · 12 mph headwind", says in one sentence what the temperature, wind and rain together cost the trip, and lists rain or snow as a reason beside speed and temperature. The rain and snow figures start as rough fixed estimates (about 3 to 12 percent more energy depending on how hard it falls, 8 to 15 for snow). In the background CarTrak also fills in the weather for your last few months of trips, a few days at a time, and once there are at least six wet and six dry trips it measures what rain actually costs your car and uses that instead (the card says so). The wind part is worked out using the direction you drove to split it into **headwind or tailwind** and **crosswind**, and estimating what the wind did to the energy used. It sends only a map cell half a degree wide (about 30 miles) and the date, never your exact position, and keeps every answer, so a place and day is asked once. A trip with a lot of ground to cover fills in over a few visits. The estimate treats about 30 to 70 percent of the energy at speed as air resistance, so it is a guide. The motion sensors cannot measure wind.

## Vacation
**More, Trip rules, Vacation**: pick the days and every trip on them is Personal, over your rules; trips you set by hand keep your choice, and removing the vacation puts the rules back.

**A trip away and its base:** when the car spends the nights away from home during a mode (a vacation or a work trip), CarTrak finds your **base** from where it sleeps, one base per stretch of nights in the same place. Time parked at the base is not counted as a stop, the same as home; drives read "Base → Glen Arbor" or "Glen Arbor → Base"; and the Day view sums up the trip so far: how far you have driven and what the driving cost per mile. Charging at the base is shown as such but priced as public charging, unless you give the place its own price. In **Modes** you can choose one of your places as the base instead. While you are away, **Plan ahead** forecasts from your driving on the trip, up to its last day, not from your weekdays at home. A mode you spend at home has no base.

**Cost per mile on a day:** the Day view works out what the day's driving cost from the energy it used and what a kWh has cost you (on a trip away, what it cost on the trip). A charge that fills the battery for several days is no longer billed to the day it happened.

## How firmly you drove, and regen
On a trip, **Why this efficiency?** also says whether it was driven firmer or smoother than your usual, using the car's torque readings. The readings have no stated unit, so firm means above what your own last dozen trips reached nine times out of ten. The regen tiles show the range braking gave back, as the car reports it, and the energy that range is worth at the trip's own use per kilometer (an estimate, marked as one).

## How the energy of a slow charge is worked out

For a home or level 2 charge, CarTrak takes the larger of two figures: the rise in the battery divided by the charging efficiency, and the power the car reported while plugged in, added up and divided by the same efficiency. The second one also sees energy the car used itself while plugged in, such as warming the battery before you leave. If you enter what the charger delivered, that number is used instead. Fast charging is unchanged.

A fast charge that stops and is plugged back in within 5 minutes at the same place, with the battery no lower, continues the same session.

## Remote starts
When the car is started remotely (from the FordPass app or the key fob), it counts down until it shuts off by itself. CarTrak
notices that countdown and records each remote start: when it ran and for how long, the battery before and after, the energy it
took and the outside temperature. They appear as rows in the Day view and History (which can show only remote starts), the day's
summary mentions them, and Insights, Battery adds them up. Home and Live show a chip while one is running, with the number of
remote starts since the car was last driven. The car reports only every few minutes while parked, so times are close, not exact.

## How long until 80%, 90% or 100%
While the car charges, **Time until** is worked out from your own earlier charges: the kind of charger (a wall outlet, Level 2 or a fast charger, from the car's station type and the power seen), how the power fell away near full in those sessions, and for a fast charger how warm the battery is (a cold battery charges slower; a battery that is warm for the weather was preconditioned). It needs at least two earlier charges of the same kind; until then it carries the power right now on to the target, as before. The line under it says what it is based on.

## Importing charging prices

**Charging, Import a log** (admins only) enters what you paid for many sessions at once. Pick the days and **Download template**: a spreadsheet of the charges CarTrak recorded. Type the price in the yellow **Price paid** column, or a **Rate** per kWh, which is used only where the price is blank and is multiplied by the energy CarTrak worked out. Upload the file, look at what would change, then save.

- Keep the **CarTrak ID** column; it says which session each row is. Without it, a row is matched by date, arrival time (within two hours) and arrival battery level.
- A sheet of your own works with **Date**, **Arrival time** and **Price paid ($)** headings; **Time zone** (such as CT or ET), **Arrived (%)**, **Rate** and **Charging location** are used when present.
- Only the price is saved. Notes and other columns are ignored, and rows with no recorded session are skipped.
- A price entered before is kept unless **Replace prices already entered** is ticked.
