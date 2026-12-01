# Tires and winter tires

**More, Tires** keeps a log of the tire sets the car has worn, and compares winter tires with the others at the same temperature.

## The log
Add each set with a name, a kind (winter, all-weather, summer, all-season, other), the wheels and size it is on (optional, for example "19 in winter rims, 245/45R19") and the day it went on; the date can be in the past. A set stays
on until the next one is added. **Winter tires on today** and **Back to summer tires today** add a set with one tap. Every trip then
says which tires it was on (under its date). Removing a set puts the one before it back on for those dates. Each car has its own log.

## Do the winter tires change the range?
Cold air costs energy by itself, and winter tires go on when it turns cold, so a plain before and after would measure the season. The
comparison avoids that:
- Trips on winter tires and on other tires are put in groups by **outside temperature** (bands about 9 F wide) and by **kind of
  driving** (city, or highway at an average of 45 mph or more).
- Only groups where **both** kinds of tire have at least 20 miles and two trips are compared.
- Trips on wet or snowy roads are left out, because winter tires meet more of them (this needs the weather lookup to be on).
- The result is the winter tires' energy use against the other tires' in those groups, weighted by how much each group has driven,
  with the lowest and highest group shown.

It says **not enough overlap yet** until the matched driving reaches about 100 miles, and calls the answer **fair** until it reaches
about 250 miles across three or more temperatures, then **good**. A result more than 15% either way is flagged, because tires rarely
change efficiency that much.

Honest limits: CarTrak's log starts when you start using it, so a first winter has no cold-weather driving on the old tires to compare
with; the overlap comes from the days around the swap, and next winter is much better. Tire pressure falls in the cold and wind, load
and route also move efficiency, so a few percent either way is noise.

## The reminder
**Tire swap reminder** (Notifications, off until you pick it) tells you once a year in autumn when the daily high has stayed under
45 F for three days and winter tires are not logged as on, and once in spring when it has stayed over 50 F for five days with winter
tires on. It uses the car's own outside temperature, and stays quiet unless you keep a tire log.

## New tires against the old set
When a second set is logged, **More, Tires** also shows **Did the new tires change your range?**: the set on the car now against the one it replaced, by the same method as the winter comparison. Trips are grouped by outside temperature and by city or highway driving, only groups both sets have driven enough in are compared, and wet roads are left out, so the weather and the season are not blamed on the tires. With too little matching driving it says so instead of giving a number. If the two sets are different kinds (winter against summer), it says part of the difference is the kind. If the two sets are on different wheels (write them in each set's wheels and size), it also says part of the difference may be the wheels.

For the first 60 days of a new set, a trip's page also notes that efficiency can differ a little from earlier trips because of the tires. Logging **New tires** in a service visit adds the set on the visit's date.

## Which tire pressure is best
**More, Tires** also answers "which tire pressure gives me the best range?" from your own trips, not a general rule. CarTrak reads the four tires just before each trip, averages them and scales the result to 20 C (68 F), so a summer fill and a winter fill can be compared. Each trip's energy per kilometre is set against the average of trips at the same outside temperature and the same kind of driving (city or highway), wet roads are left out, and only trips on the tires now on the car count once tires are logged. The pressures are then grouped in bands of 2 psi, and each band shows how much more or less energy it used than your average.

It can only compare pressures you have actually driven at, so with one pressure it says what to try: a few weeks a few psi higher or lower, never above the maximum printed on the tire. If the best band is the highest or lowest you have tried, it says something beyond it may be better. A few percent is within the noise of load, wind and route.
