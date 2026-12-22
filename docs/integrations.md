# Integrations

**More, Integrations** lists every outside service CarTrak uses, one card each, so keys and switches are in one place.

Each card says what the service is for, **what it sends** (so you can decide), and whether it is **On**, **Off**, **Set up** (needed and missing) or on **its own page**. A service that has settings shows them on the card: tap **Settings**, change them and **Save**. A key is never shown again once saved (leave the box blank to keep it), and a value set in an environment variable or `config.yaml` shows as locked.

| Card | What it is for | Needs |
| --- | --- | --- |
| Ford (the car) | The car's readings, trips and charging | Ford client ID and secret (its own page) |
| Remote access (Cloudflare) | Reaching CarTrak away from home, and the address links use | Its own page |
| Phone GPS | The exact route of a drive | Its own page |
| Maps (OpenStreetMap) | Map tiles under routes | On or off |
| City names (OpenStreetMap) | Naming places, address search | On or off |
| Road estimates | Real road distance and time | On or off |
| Weather (Open-Meteo) | Wind, rain and temperature, the Home forecast and when to leave | On or off |
| Gas prices (EIA) | Comparing charges with gas prices | A free key |
| Superchargers (supercharge.info) | Which Tesla sites other cars can use | Nothing: the public list is downloaded |
| Electrify America (NLR charger list) | Adds Electrify America chargers to long trips | A free key from developer.nlr.gov/signup |
| Google Places (companies and free chargers) | Finding companies and addresses in the planner and under Places the way Google does, how many plugs are free at a charger right now, and whether a day-trip place is open | A Google Places API key (optional; without it the map's own search is used and there is no live charger check) |
| Calendar (ICS link) | Today's appointments on Home and in the route planner, trips named after them, the evening heads-up ([details](calendar-and-weather.md)) | The calendar's private ICS address |
| Weather warnings (National Weather Service) | Road warnings where the car is, on planned routes and at tomorrow's appointments | On or off (US only) |
| National parks (National Park Service) | The current closures and alerts at a national park among the day trips, when you tap **Park alerts** | A free key from the Park Service (US only) |
| Uptime monitor | Telling you when CarTrak itself is down and when it is back ([guide](uptime.md)) | An address from a monitoring service |
| Push alerts | Alerts on this phone | Its own page |

## Data updates
**Update the lists by itself** (off by default, admin) lets CarTrak download a newer list right after its daily check (also after **Check now** and when you switch it on), for lists you have downloaded before. A list that looks wrong, empty or under 70 percent of the old size, is not used and the old one stays; this is also true of the Update button. What happened is in the decisions log.

At the top of the page, **Data updates** lists the lists CarTrak downloads and keeps: the small-town list (GeoNames, fetched only when you tap Update), the Supercharger list (supercharge.info), the Electrify America list (the NLR charger list, needs its key) and the weekly gas prices (EIA, needs its key). Each shows when it was last updated and how many entries it holds. CarTrak checks once a day, when the app is opened, whether something newer is out: the Supercharger list is compared with the server's own identifier for the file, the others by age (a month for chargers, eight days for gas prices). A list with something newer shows **Update available** and puts the red dot on More; **Update** fetches it and **Check now** looks immediately. Nothing is fetched until you tap, except the Supercharger list refreshing itself when you plan a long trip and it is over a week old.

The same card says whether a newer CarTrak is out (this uses the update check switch in More, About). CarTrak cannot update itself: stop and start it on the server.

## Test connection
Weather, road estimates, city names, gas prices, Electrify America, Google Places, the calendar, weather warnings and national parks have **Test connection**: it asks the service once and says whether it answered and the key works. The last result stays on the card.

## Needs attention
A small red dot appears on the **More** tab (administrators only) when Ford is not set up, or when a service that is on did not work the last time: a **Test connection** that failed, or a Google Places search or Park alerts that the service refused (an expired key, a used-up quota, billing switched off) or did not answer. It clears when a new test or a new search works.
