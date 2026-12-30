# Places, trip review and maintenance

## Places
**More, Places** lists the places you have named, such as Home or the office. To add one by its address, use **Add a business or address**: type a business name (such as "flexible circuits"), or a street and town, tap **Search**, and pick the right match from the list (nearest first, with its short address and distance). Give it a name, or keep the business's, and save. With a **Google Places** key (More, Integrations) Google is asked first, and it knows most companies; when it finds nothing or does not work, and when there is no key, OpenStreetMap is asked (the same service as city names, and it stops when **City names** is off in Settings). OpenStreetMap lists few small businesses: if one is not found, add the town to the name or type the street address. When Google refuses the key the search says so, and why. What you type is sent to the service that is asked, and only the spot is saved, not the address. Or do it while the car is there (**Save this place** uses the car's last reported position), or open any trip and use **Name the start** or **Name the end**. Pick how close counts as being there (100 m to 600 m).

Named places do three things:
- **Trips read "Home → Office"** in the trip list and on the trip page, wherever a trip started or ended inside a place.
- **Alerts** when the car arrives at or leaves a place (turn on *Arrived at a named place* and *Left a named place* under More, Notifications). The first reading after CarTrak starts only sets the starting point, and the car must get about a quarter farther than the place's size before it counts as left, so a position that wobbles at the edge does not repeat.
- They are for you: the public share links and the mileage log do not use them (the mileage log names cities, as before).

**Places you stop at often:** under Your places, up to three unnamed spots where the car ended three or more trips in the last six months are listed (admins). Type a name and tap **Add** to save the spot as a place (the usual size), or ignore it.

## Trips to review
Trips that no rule matched and that you have not labeled show as **N trips to review** at the top of Trips, however old they are. The review screen lists them with **Work** and **Personal** buttons (admins). Labeling a trip here is the same as choosing it on the trip page: your choice is never changed by rules.

## Maintenance
**More, Maintenance** keeps service reminders by distance, by time, or both, for example a tire rotation every 6,000 miles or 6 months, or a cabin air filter every 2 years. The preset buttons are only starting points: use the intervals in your car's service schedule.

Each reminder counts from when you add it, using the car's odometer then. It shows how much is left and turns **soon** (under about 300 miles or 30 days) and **due**. When it becomes due you get one alert (turn on *Service due* under More, Notifications); **Done** starts the next interval from the current odometer. Reminders by distance need CarTrak to have an odometer reading.

## Charging stopped early
*Charging stopped early* is an alert for a charge that stops while still plugged in at a lower level than your recent sessions ended at (below 70% and not within 3 points of where earlier sessions stopped). That can mean a loose cable or a charger fault. If you always charge to the same limit, that level is learned and never flagged. It replaces *Charging complete* for that session. When the car itself reports a **fault** or that it **lost contact with the charger**, the alert says so and does not wait for the level to be low. The session that has just ended is not counted as one of the earlier sessions.

## Slow fast charge and car-reported problems
*Slow fast charge* fires when a fast charge that started below 60% and stopped by about 85% (every charger slows down near full, so a charge to 100% is not judged) averaged under 70% of the median of your earlier fast charges (at least three of them, each at least ten minutes). *Car-reported problem* fires, at most once a day for each check, when the car reports something other than normal for the main battery, the tire pressure system or the 12 V load (accessory mode, when the car is switched on without driving, counts as normal).

## Slow trouble
*Slow tire leak* fires when one tire keeps losing pressure (about 0.2 psi a day or more, after allowing for the temperature) while the others hold steady, and *12 V battery weakening* when the small battery has sunk about 0.3 V over three weeks but is not low yet. Both look once a day and speak at most once every two weeks.

## Parked watch (experimental)
Ford no longer gives the Mach-E an alarm that reports to apps, but the car's motion sensors are in the data CarTrak receives. **More, Parked watch** is a trial of using them. A parked car reads close to zero; CarTrak compares each value the car measured at rest with the one before it and, for devices that turned on **Bump while parked**, alerts when it jumped by more than the level set under More, Settings (Normal 1.0, Sensitive 0.6, Hard knocks only 2.0, or Off). A value the car still repeats from the drive is not used, and nothing is sent while the car is unlocked, when it was just plugged in or unplugged, or when a paired phone is beside it. **Car alarm** alerts when the car reports its alarm or panic alarm going off.

The honest limit: CarTrak only sees what the car reports, and a parked car reports now and then, not continuously. A knock lasts a fraction of a second, so it is only caught if a reading happens to land during or just after it. The Parked watch page shows how many parked readings were checked, the strongest motion seen, and every reading above a light touch, so after a week or two you can see whether it catches anything useful. **Start a fresh trial** clears the list. It does not replace a dash cam with parking mode, which records what happened; if you use one, the time of an alert tells you which clip to look at. If someone drives or tows the car away, the existing *Trip started* alert covers it.

## Charging prices at a place

Open a place under **More, Places** and set **Price per kWh here**: a rate for charging there that replaces your usual home or public price (enter 0 if it is free). Tick **Counts as home charging** to treat the place like home. Leave the price empty and charging there uses the usual prices. A place named Home counts as home without any setting. A charging session you set to Home or Away by hand still uses your choice. The usual prices, the cheaper night rate and the charging alerts are under **Charging, Charging settings**.

## Service visits
Mark the places where the car is serviced: on **More, Places**, set a place to **Dealership**, **Tire shop** or **Repair shop**. When
the car then stays there for 20 minutes or more (change it, or turn it off, with **Settings, Ask about a service visit after**),
CarTrak asks once the car has left whether it was serviced: on Home, and on phones that turned on the **Service visit** alert.

Tap what was done (the usual jobs are there to tap, or add your own), the cost, and when each job is due again, in distance or
months. "Due again" creates or changes the service reminder of the same name, and work that matches an existing reminder resets it,
so the reminders stay right without a second step. Or tap **It was not a service visit**.

Every visit has a **Date of service** (change it any time, for one logged late or one CarTrak found) and an optional **Odometer**. A visit logged for an earlier day does not take today's odometer. Choosing **New tires** offers to log the set under **More, Tires** on that date.

**More, Maintenance, Service history** lists every visit with what was done, the cost and the odometer, and **Log a service**
adds one CarTrak did not see. The history downloads as a spreadsheet from **Reports** (Service history), Insights counts service in
the year's running cost, and Wrapped has a Car care slide for a month or year with service in it.

## Adding a place
On **Places** one card adds a place: **Search** for a business or address, or **Where the car is now** to save the car's last position. Each place has one folded line for its charging price and whether it is a service place.
