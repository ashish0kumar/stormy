package models

const (
	ArtWidth  = 15
	ArtHeight = 5
)

var WeatherArt = map[int][]string{
	0: { // Clear sky
		`     \   /     `,
		`      .-.      `,
		`  -- (   ) --  `,
		`      '-'      `,
		`     /   \     `,
	},
	1: { // Mainly clear
		`     \   /     `,
		`      .-.      `,
		`  -- (   ) --  `,
		`      '-'  .-. `,
		`     /   \(___)`,
	},
	2: { // Partly cloudy
		`   \  /        `,
		` _ /"".-.      `,
		`   \_(   ).    `,
		`   /(___(__)   `,
		`               `,
	},
	3: { // Overcast
		`               `,
		`      .--.     `,
		`   .-(    ).   `,
		`  (___.__)__)  `,
		`               `,
	},
	45: { // Fog
		`               `,
		` _ - _ - _ -   `,
		`  _ - _ - _    `,
		` _ - _ - _ -   `,
		`               `,
	},
	48: { // Depositing rime fog
		`               `,
		` _ * _ * _ *   `,
		`  _ - _ - _    `,
		` _ * _ * _ *   `,
		`               `,
	},
	51: { // Drizzle: light
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`     .   .     `,
		`   .   .   .   `,
	},
	53: { // Drizzle: moderate
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`    . . . .    `,
		`   . . . .     `,
	},
	55: { // Drizzle: dense
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`   . . . . .   `,
		`  . . . . . .  `,
	},
	56: { // Freezing drizzle: light
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`    . * . *    `,
		`   * . * .     `,
	},
	57: { // Freezing drizzle: dense
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`   . * . * .   `,
		`  * . * . * .  `,
	},
	61: { // Rain: slight
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`    '   '      `,
		`   '   '   '   `,
	},
	63: { // Rain: moderate
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`    ' ' ' '    `,
		`   ' ' ' '     `,
	},
	65: { // Rain: heavy
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`   ,',',','    `,
		`  ,',',','     `,
	},
	66: { // Freezing rain: light
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`    ' * ' *    `,
		`   * ' * '     `,
	},
	67: { // Freezing rain: heavy
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`   ' * ' * '   `,
		`  * ' * ' * '  `,
	},
	71: { // Snow fall: slight
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`    *   *      `,
		`  *   *   *    `,
	},
	73: { // Snow fall: moderate
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`    *  *  *    `,
		`   *  *  *     `,
	},
	75: { // Snow fall: heavy
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`   * * * * *   `,
		`  * * * * * *  `,
	},
	77: { // Snow grains
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`    o . o .    `,
		`   . o . o     `,
	},
	80: { // Rain showers: slight
		` _ /"".-.      `,
		`   \_(   ).    `,
		`   /(___(__)   `,
		`    '   '      `,
		`   '   '   '   `,
	},
	81: { // Rain showers: moderate
		` _ /"".-.      `,
		`   \_(   ).    `,
		`   /(___(__)   `,
		`    ' ' ' '    `,
		`   ' ' ' '     `,
	},
	82: { // Rain showers: violent
		` _ /"".-.      `,
		`   \_(   ).    `,
		`   /(___(__)   `,
		`   ,',',','    `,
		`  ,',',','     `,
	},
	85: { // Snow showers: slight
		` _ /"".-.      `,
		`   \_(   ).    `,
		`   /(___(__)   `,
		`    *  *  *    `,
		`   *  *  *     `,
	},
	86: { // Snow showers: heavy
		` _ /"".-.      `,
		`   \_(   ).    `,
		`   /(___(__)   `,
		`   * * * * *   `,
		`  * * * * * *  `,
	},
	95: { // Thunderstorm: slight or moderate
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`   /_ ' ' /_   `,
		`    /  ' ' /   `,
	},
	96: { // Thunderstorm with slight hail
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`   /_ o ' /_   `,
		`    /  ' o /   `,
	},
	99: { // Thunderstorm with heavy hail
		`     .-.       `,
		`    (   ).     `,
		`   (___(__)    `,
		`   /_ o o /_   `,
		`    /  o o /   `,
	},
}

var unknownArt = []string{
	`     .--.      `,
	`    (    )     `,
	`       .'      `,
	`      |        `,
	`      o        `,
}

var WeatherEmoji = map[int]string{
	0:  "☀️",   // Clear sky
	1:  "🌤️",   // Mainly clear
	2:  "⛅",    // Partly cloudy
	3:  "☁️",   // Overcast
	45: "🌫️",   // Fog
	48: "🌫️",   // Depositing rime fog
	51: "🌦️",   // Drizzle: light
	53: "🌦️",   // Drizzle: moderate
	55: "🌧️",   // Drizzle: dense
	56: "🌧️❄️", // Freezing drizzle: light
	57: "🌧️❄️", // Freezing drizzle: dense
	61: "🌦️",   // Rain: slight
	63: "🌧️",   // Rain: moderate
	65: "🌧️",   // Rain: heavy
	66: "🌧️❄️", // Freezing rain: light
	67: "🌧️❄️", // Freezing rain: heavy
	71: "🌨️",   // Snow fall: slight
	73: "🌨️",   // Snow fall: moderate
	75: "❄️",   // Snow fall: heavy
	77: "🌨️",   // Snow grains
	80: "🌦️",   // Rain showers: slight
	81: "🌧️",   // Rain showers: moderate
	82: "🌧️",   // Rain showers: violent
	85: "🌨️",   // Snow showers: slight
	86: "❄️",   // Snow showers: heavy
	95: "⛈️",   // Thunderstorm: slight or moderate
	96: "⛈️",   // Thunderstorm with slight hail
	99: "⛈️",   // Thunderstorm with heavy hail
}

var WeatherDescription = map[int]string{
	0:  "Clear Sky",
	1:  "Mainly Clear",
	2:  "Partly Cloudy",
	3:  "Overcast",
	45: "Fog",
	48: "Depositing Rime Fog",
	51: "Light Drizzle",
	53: "Moderate Drizzle",
	55: "Dense Drizzle",
	56: "Light Freezing Drizzle",
	57: "Dense Freezing Drizzle",
	61: "Slight Rain",
	63: "Moderate Rain",
	65: "Heavy Rain",
	66: "Light Freezing Rain",
	67: "Heavy Freezing Rain",
	71: "Slight Snow Fall",
	73: "Moderate Snow Fall",
	75: "Heavy Snow Fall",
	77: "Snow Grains",
	80: "Slight Rain Showers",
	81: "Moderate Rain Showers",
	82: "Violent Rain Showers",
	85: "Slight Snow Showers",
	86: "Heavy Snow Showers",
	95: "Thunderstorm",
	96: "Thunderstorm With Slight Hail",
	99: "Thunderstorm With Heavy Hail",
}

const unknownDescription = "Unknown"

func Description(code int) string {
	if s, ok := WeatherDescription[code]; ok {
		return s
	}
	return unknownDescription
}

const unknownEmoji = "❓"

func Art(code int) []string {
	if a, ok := WeatherArt[code]; ok {
		return a
	}
	return unknownArt
}

func Emoji(code int) string {
	if s, ok := WeatherEmoji[code]; ok {
		return s
	}
	return unknownEmoji
}
