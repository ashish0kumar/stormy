// service package for work with open-meteo
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Settings struct {
	City string
	Mode bool // forecast mode: false - daily forecast, true - forecast for 3 daily
}

var (
	geoBaseUrl      string = "https://geocoding-api.open-meteo.com/v1/search?count=1&language=en&format=json"
	currentBaseUrl  string = "https://api.open-meteo.com/v1/forecast?current=temperature_2m,relative_humidity_2m,apparent_temperature,weather_code,wind_speed_10m,wind_direction_10m"
	forecastBaseUrl string = "https://api.open-meteo.com/v1/forecast?hourly=temperature_2m,relative_humidity_2m,apparent_temperature,weather_code,wind_speed_10m,wind_direction_10m&forecast_days=3&timezone=auto"
)

type geoResponse struct {
	Results []struct {
		Lat float32 `json:"latitude"`
		Lon float32 `json:"longitude"`
	} `json:"results"`
}

type Weather interface {
	Display()
}
type currentResponse struct {
	Current struct {
		Time                string  `json:"time"`
		Temperature         float32 `json:"temperature_2m"`
		ApparentTemperature float32 `json:"apparent_temperature"`
		WindSpeed           float32 `json:"wind_speed_10m"`
		WindDirection       int     `json:"wind_direction_10m"`
		Humidity            int     `json:"relative_humidity_2m"`
		WeatherCode         int     `json:"weather_code"`
	} `json:"current"`
}

type forecastResponse struct {
	Hourly struct {
		Time                []string  `json:"time"`
		Temperature         []float32 `json:"temperature_2m"`
		ApparentTemperature []float32 `json:"apparent_temperature"`
		WindSpeed           []float32 `json:"wind_speed_10m"`
		WindDirection       []int     `json:"wind_direction_10m"`
		Humidity            []int     `json:"relative_humidity_2m"`
		WeatherCode         []int     `json:"weather_code"`
	} `json:"hourly"`
}

type currentDTO struct {
	Time                string
	Temperature         float32
	ApparentTemperature float32
	WindSpeed           float32
	WindDirection       int
	Humidity            int
	WeatherCode         int
}

type forecastDTO struct {
	Time                []string
	Temperature         []float32
	ApparentTemperature []float32
	WindSpeed           []float32
	WindDirection       []int
	Humidity            []int
	WeatherCode         []int
}

func getGeo(ctx context.Context, client *http.Client, city string) (float32, float32) {
	var geo geoResponse
	u, err := url.Parse(geoBaseUrl)
	if err != nil {
		panic(err)
	}
	q := u.Query()
	q.Add("name", city)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		panic(fmt.Errorf("create request: %w", err))
	}
	resp, err := client.Do(req)
	if err != nil {
		panic(fmt.Errorf("client request: %w", err))
	}
	if err = json.NewDecoder(resp.Body).Decode(&geo); err != nil {
		panic(fmt.Errorf("decode response body: %w", err))
	}
	return geo.Results[0].Lat, geo.Results[0].Lon
}

func GetWeather(set Settings) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client := &http.Client{}
	lat, lon := getGeo(ctx, client, set.City)
	latS, lonS := fmt.Sprintf("%.2f", lat), fmt.Sprintf("%.2f", lon)
	if set.Mode {
		getForecast(ctx, client, latS, lonS).Display(set.City)
	} else {
		getCurrent(ctx, client, latS, lonS).Display(set.City)
	}
}

func getCurrent(ctx context.Context, client *http.Client, lat, lon string) currentDTO {
	var current currentResponse
	u, err := url.Parse(currentBaseUrl)
	if err != nil {
		panic(err)
	}
	q := u.Query()
	q.Add("latitude", lat)
	q.Add("longitude", lon)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		panic(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	if err = json.NewDecoder(resp.Body).Decode(&current); err != nil {
		panic(fmt.Errorf("decode response body: %w", err))
	}

	dto := currentDTO{
		Time:                current.Current.Time,
		Temperature:         current.Current.Temperature,
		ApparentTemperature: current.Current.ApparentTemperature,
		WindSpeed:           current.Current.WindSpeed,
		WindDirection:       current.Current.WindDirection,
		Humidity:            current.Current.Humidity,
		WeatherCode:         current.Current.WeatherCode,
	}

	return dto
}

func getForecast(ctx context.Context, client *http.Client, lat, lon string) forecastDTO {
	var forecast forecastResponse
	u, err := url.Parse(forecastBaseUrl)
	if err != nil {
		panic(err)
	}
	q := u.Query()
	q.Add("latitude", lat)
	q.Add("longitude", lon)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		panic(err)
	}

	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	if err = json.NewDecoder(resp.Body).Decode(&forecast); err != nil {
		panic(err)
	}
	dto := forecastDTO{
		Time:                forecast.Hourly.Time,
		Temperature:         forecast.Hourly.Temperature,
		ApparentTemperature: forecast.Hourly.ApparentTemperature,
		WindSpeed:           forecast.Hourly.WindSpeed,
		WindDirection:       forecast.Hourly.WindDirection,
		Humidity:            forecast.Hourly.Humidity,
		WeatherCode:         forecast.Hourly.WeatherCode,
	}

	return dto
}
