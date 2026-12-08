<h1 align="center">foggy</h1>

<p align="center">
A tiny, dependency-free weather CLI for the terminal, written in Go.<br>
Current conditions and a 3-day forecast with ASCII art, straight from
<a href="https://open-meteo.com/">Open-Meteo</a> — no API key needed.
</p>

<div align="center">
  <img src="./assets/fog.png" alt="foggy current weather" width="70%">
</div>

## About

`foggy` is a minimal command-line weather tool. It looks up a city with the
Open-Meteo geocoding API, fetches the weather, and prints a compact report next
to ASCII art for the current conditions. The city is remembered between runs in
a small TOML config file, so after the first setup a bare `foggy` is enough.

- No API key, no account, no runtime dependencies
- Current weather or a 3-day forecast (`--forecast`)
- ASCII art icons for clear, cloudy, foggy, rainy, snowy and stormy weather
- Wind direction arrows, feels-like temperature and humidity
- City saved to `~/.config/foggy/foggy.toml`
- Single static binary built with the Go standard library

## Installation

### With `go install`

```bash
go install github.com/sajeremiah/foggy@latest
```

### From source

```bash
git clone https://github.com/sajeremiah/foggy.git
cd foggy
make build          # binary at ./bin/foggy
make install        # copies to ~/.local/bin/foggy
```

Or simply:

```bash
go build -o bin/foggy .
```

## Usage

```bash
foggy                          # weather for the saved city
foggy --city "New York"        # set / change the city
foggy --forecast               # 3-day forecast
foggy --city "Tokyo" --forecast
foggy --help
```

On the very first run there is no saved city, so pass one explicitly:

```bash
foggy --city "Berlin"
```

The city is written to the config file automatically, and later runs can omit
the flag.

## Screenshots

| Current weather | 3-day forecast |
| --- | --- |
| <img src="./assets/current.png" alt="current weather output"> | <img src="./assets/forecast.png" alt="3-day forecast output"> |

## Output format

### Current weather

The left column is a 15×5 ASCII art icon for the current weather code. The
right column shows the report:

```
     \   /     Berlin - 14:30
      .-.      Temp: 12 (10)
  -- (   ) --  Wind: 4.2 m/s ↗
      '-'      Humidity: 78%
     /   \     Weather: Clear Sky
```

| Field | Meaning |
| --- | --- |
| `<city> - <time>` | City name and observation time (`HH:MM`) |
| `Temp: <t> (<feels>)` | Temperature and apparent (feels-like) temperature, °C |
| `Wind: <speed> m/s <arrow>` | Wind speed and direction |
| `Humidity: <n>%` | Relative humidity |
| `Weather: <text>` | Human-readable condition, e.g. `Overcast` |

### Forecast

`--forecast` prints three blocks — one per day — with four time slots per day
(00:00, 06:00, 12:00, 18:00). Each slot is a column of five lines:

```
Berlin - 00:00        Berlin - 06:00        Berlin - 12:00        Berlin - 18:00
Temp: 9 (7)           Temp: 8 (6)           Temp: 13 (12)         Temp: 11 (10)
Wind: 3.1 m/s →       Wind: 2.8 m/s ↗       Wind: 4.6 m/s ↑       Wind: 3.9 m/s ↖
Humidity: 88%         Humidity: 90%         Humidity: 71%         Humidity: 79%
☁️ Overcast           🌦️ Light Drizzle      ⛅ Partly Cloudy      🌧️ Moderate Rain
```

The forecast uses emoji icons instead of ASCII art so that three days fit in a
narrow terminal.

## Configuration

The config is a plain TOML file created on first run:

- Linux/macOS: `~/.config/foggy/foggy.toml`
- Windows: `%USERPROFILE%\.config\foggy\foggy.toml`

```toml
city = "Berlin"
```

You normally don't need to edit it by hand — `foggy --city "..."` updates it for
you.

## Project structure

```
.
├── main.go                  # CLI entry point: flags, config, dispatch
├── internal/
│   ├── config/config.go     # load/save ~/.config/foggy/foggy.toml
│   ├── models/models.go     # weather codes: ASCII art, emoji, descriptions
│   └── service/
│       ├── service.go       # geocoding + Open-Meteo requests
│       └── display.go       # current / forecast rendering
├── assets/                  # README screenshots
└── Makefile                 # build, run, install, uninstall
```

## Data sources

- [Open-Meteo](https://open-meteo.com/) — forecast and geocoding APIs
- [wttr.in](https://github.com/chubin/wttr.in) — inspiration for the ASCII
  weather icons

## License

No license file is present yet. All rights belong to the author.
