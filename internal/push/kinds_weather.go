package push

// The alerts that come from the calendar and the weather service.
const (
	WeatherWarning  = "weather_warning"
	DayAhead        = "day_ahead"
	WeekendTrip     = "weekend_trip"
	HeavyWeather    = "heavy_weather"
	ConnectorUpdate = "connector_update"
)

func init() {
	Kinds = append(Kinds,
		Kind{WeatherWarning, "Weather warning", "The National Weather Service issued a warning for the roads (winter storm, ice, flood, fog, high wind) where the car is. Needs Weather warnings switched on under More, Integrations."},
		Kind{DayAhead, "Tomorrow's appointments", "At 7 pm, when your calendar has appointments tomorrow: the first one, the weather and warnings at them, and how much battery the day needs. Needs the calendar link under More, Integrations."},
		Kind{WeekendTrip, "A better weekend a drive away", "On Friday afternoon, when the weekend looks poor at home and a place within one charge is clearly better: where it is and what to charge to tonight. Needs the Weather lookup, a Home place and some recorded trips."},
		Kind{HeavyWeather, "Heavy rain or snow tomorrow", "From 7 pm, when tomorrow's driving hours (6 am to 8 pm) bring heavy rain, heavy snow, freezing rain or a thunderstorm where the car is: how much and when, so you can stay home or leave early. Needs the Weather lookup."},
		Kind{ConnectorUpdate, "Cloudflare connector update", "Once for each newer version of the Cloudflare connector (the part that makes remote access work). Tapping it opens the update button on Remote access."})
}
