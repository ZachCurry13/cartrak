# Notifications (alerts)

CarTrak can send a notification to your phone or computer when something happens to the car. Open **More, Notifications** on each device you want alerts on, press **Turn on alerts here**, choose the alerts, and use **Send a test alert** to check it works.

## The alerts
| Alert | When it is sent |
|---|---|
| Charging complete | Charging stopped while the car is still plugged in (the battery reached its target or is full). Not sent when the level did not rise: a car that stays plugged in on a cold night draws power every few hours to keep itself warm |
| Plugged in / Unplugged | The charging cable was connected or removed |
| Low tire pressure | The car reports a tire as low (sent once, until the tire is fixed) |
| Charging interrupted / stopped early | A charge stopped while still plugged in, lower than your sessions usually end. Off by default |
| Bump while parked | Two values from a parked car's motion sensors differ by more than the bump level (More, Settings). What was measured on the road or in the five minutes after it does not count. Experimental: see Parked watch. Off by default |
| Car alarm | The car reports its alarm or panic alarm is going off. Off by default |
| Trips to review | Once a week while trips from the last 30 days still have the category CarTrak guessed. Opens the Review page. Off until you pick it |
| Data check | A nightly check of the last 90 days that tells you about new things that look wrong (an odometer that went back, overlapping or day-long trips). It never changes anything. Off until you pick it |
| Left open | The parked car says a door, the tailgate, the hood or a window is still open more than ten minutes after it was parked. Off by default. Most cars report their doors once, as you get out with a door open, and do not report that you closed it, so that report alone is never alerted about (the debug report's decision log says when one is held). It also means that a door really left open is only noticed when the car reports its doors again |
| Backup reminder | No backup has been downloaded in the last month. At most once a month, and only after CarTrak has been recording for two weeks |
| Low fuel | A gas or hybrid car's tank fell to 15% or less. Once, until it has been filled. Off by default |
| Filled up | The fuel gauge jumped up, so CarTrak kept a fill-up for you to complete with the gallons and the price per gallon. Off by default |
| Low battery | The battery fell to the car's **Battery reserve** (Charging, Charging settings; 20% unless chosen) while the car was not charging. Once, then again after it has recovered five points |
| Charging budget | This month's charging cost passed the budget an admin set under Charging, Charging settings. Once a month. Needs your price per kWh |
| Low disk space | The disk CarTrak stores its data on is nearly full (under 5 GB or 8 percent free). At most once every three days. Off by default |
| Achievement earned | A new badge in Insights, such as a 1,000-mile month or the 150 kW club. Off by default |
| Your month, wrapped | On the first of the month from 9 am, when last month's Wrapped is ready. Off by default |
| Weekly summary | On Sunday evening (6 pm, car time zone): distance, trips, charging and efficiency for the last seven days. Off by default |
| Service due | A reminder from More, Maintenance came due by distance or time |
| Arrived at / Left a named place | The car arrived at or left a place named under More, Places |
| Plug in tonight? | One reminder in the evening (9 pm by default) when the car is parked, not plugged in and below 60 percent. Off by default for each device: turn it on in Notifications. An admin can change the time and the level under Charging, Charging settings (Plug-in reminder). At most once a day, and only if the car has reported in the last two hours |
| Weather warning | The National Weather Service issued a road warning (winter storm, ice, flood, fog, high wind) where the car is. The service issues a warning anew every few hours: the same kind is sent at most once a day, and notices that a warning was replaced, canceled or has run out are not sent. Needs Weather warnings on under More, Integrations. Off by default |
| Tomorrow's appointments | At 7 pm, when the calendar has appointments tomorrow: the first one, the low temperature and snow there (with Weather on), any warnings at them, and how much battery the day takes. Off by default |
| Low 12 V battery | The 12 V battery is below 11.8 V or under 50 percent charge. At most once a day, and once for the same report: a sleeping car repeats its last one for days. The percent is ignored when it is 0 beside a healthy voltage (some cars never fill it in) and while the car is charging that battery (13 V or more) |
| Car left unlocked | The car says it is still unlocked more than 10 minutes after it was parked. As with Left open, the report it sends while you get out is not enough: the car has to report its locks again (once per time it happens: a car that stays unlocked is not announced again until it has been locked or driven, even when it reports again later). CarTrak cannot lock the car for you: Ford only lets it read the car, never send a command, so this alert is the nearest it can do |
| Trip started / Trip ended | CarTrak started or finished recording a trip; the end alert shows the distance. Some hybrids tell of a drive only once it is over: they get the second one alone |
| Ford connection trouble | No reading from the car for 4 hours. Open Status to see why |

A new device starts with Charging complete, Low tire pressure and Low 12 V battery. Each device has its own choices, and each can set **quiet hours** (for example 22:00 to 07:00) when nothing is sent. Quiet hours follow the car time zone from Settings.

**Quiet alerts:** the everyday alerts (trip started and ended, plugged in and unplugged, arrived at and left a named place, achievements, the monthly recap and the weekly summary) arrive silently, with no sound or buzz, and still show in the notification shade. Alerts that need action keep their sound.

### Holiday touches
Around a holiday (Halloween, Thanksgiving, Christmas, New Year, Valentine's, St. Patrick's, Easter and the Fourth of July, on the
same dates as the [seasonal themes](live-and-data-saver.md#seasonal-themes)), the friendly alerts start with the holiday's emoji, such
as **🎃 Charging complete**, and on the day itself they add "Happy Halloween!". The friendly ones are trips, charging done, plugging in
and out, arriving and leaving places, the weekly summary, Wrapped, achievements and service visits. Warnings (low battery, tires,
alarm, left open or unlocked, disk space, Ford trouble and the like) always stay plain.

On your birthday (set under Display and data) those alerts get a 🎂 instead, and from 9 in the morning each of your devices gets one
**🎂 Happy birthday!** alert, outside quiet hours; with several cars it still comes once. **Holiday touches** on the Notifications page
turns all of this off. It follows you to every device and is saved with **Save alert choices**.

Each alert is sent once. After CarTrak restarts it does not repeat what was already true, and it only announces things that change from then on.

## Where it works
- **Android (Chrome) and computers (Chrome, Edge, Firefox):** open the page over the secure address.
- **iPhone and iPad:** add CarTrak to the Home Screen first (Share, then Add to Home Screen) and open it from there. iOS 16.4 or newer is needed.
- **Secure address only.** Browsers allow notifications only on `https://` (for example your Cloudflare address) or `http://localhost`. Over plain `http://` on your home network the page says so.
- Allow notifications for the site when the browser asks. If you said no, change it in the browser's site settings.

## Privacy
- An alert is **encrypted** so only your device can read it, and CarTrak sends it through the push service of your browser's maker (Google for Chrome and Android, Mozilla for Firefox, Apple for iPhone). That service can see that a message was sent to your device and when, but not what it says.
- Alerts contain short text such as "Charging complete. Battery at 80%." and never a location.
- CarTrak only ever contacts the real push services (Google, Mozilla, Apple, Microsoft addresses), so nobody can aim it at another address.
- The server's identity key (VAPID) is made on first use and kept in the database. The private half never leaves the server.
- Removing a device (More, Notifications, Remove) stops its alerts at once. A device that has uninstalled the app or revoked permission is removed automatically when the push service says it is gone.

## Troubleshooting
- **Turn on alerts says blocked:** the browser's site notification permission is denied; allow it in the site settings and try again.
- **Test alert fails with "the push service answered HTTP ...":** the push service refused the message; try Turn off, then Turn on again on that device.
- **Nothing arrives on iPhone:** it must be opened from the Home Screen icon, and notifications allowed in iOS Settings for CarTrak.
- **No alerts for trips or charging:** they follow Ford's readings, which can be minutes apart and only update when the car wakes. Check Status.

## The inbox (the bell)

The bell in the header opens a list of every alert CarTrak has raised lately about the cars you can open, with the car's name when you have more than one. It does not depend on push: alerts are listed even when this device has notifications off, so nothing is missed. The red number counts alerts newer than the last time you opened the inbox on this device. It keeps the latest 200 alerts for each car.

## If your choices do not stay saved
Notifications are tied to the phone's registration with its push service. If that registration is lost (the app was reinstalled,
or the browser cleared its data), open More, Notifications: CarTrak registers the phone again by itself and says so, then tick
the alerts you want. **Refresh the app** keeps the registration.

### Holiday voices
With **Holiday voices** on (Notifications page, next to Holiday touches), the friendly alerts around a holiday talk in its voice: Santa at Christmas, a friendly ghost at Halloween, a leprechaun on St. Patrick's Day, the Easter bunny, Cupid on Valentine's Day, fireworks on the Fourth of July, a grateful turkey at Thanksgiving and a toast at New Year. The alerts for charging done, plugging in and out, and trips start and end get their own lines ("Ho ho ho! Fully charged"); the others get a short opener in front. Only the words change: the numbers and the facts are the same, and warnings never use a voice. It is off until you turn it on.

## When the car goes quiet
**Car stopped reporting** (optional, off until you choose it) tells you when the car has sent nothing new for more than a day: once each time it goes quiet, then once a week while it stays quiet. A parked car sleeps for hours, so a few hours of quiet is normal; a day or more often means a weak 12 V battery (the car's modem needs it) or no cell signal. Home also shows a note once that happens. The **Low 12 V battery** alert and the door and unlock alerts say how old the car's report is ("last reported this 15 hours ago"), because a sleeping car repeats the last thing it said. The same report of an open door is told about once, not again every twelve hours while the car sleeps.
