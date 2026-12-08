package service

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sajeremiah/foggy/internal/models"
)

var arrows = [8]string{"↓", "↙", "←", "↖", "↑", "↗", "→", "↘"}

func windSector(deg int) int {
	d := ((deg % 360) + 360) % 360
	return int(math.Round(float64(d)/45)) % 8
}

func parseTime(rawTime string) string {
	parsedTime, err := time.Parse("2006-01-02T15:04", rawTime)
	if err != nil {
		panic(fmt.Errorf("bruh, time parse: %w", err))
	}
	timeStr := parsedTime.Format("15:04")
	return timeStr
}

func (cr currentDTO) Display(city string) {
	time := parseTime(cr.Time)
	asciiArt := models.Art(cr.WeatherCode)
	windDirect := arrows[windSector(cr.WindDirection)]
	fmt.Printf("%s\t%s - %s \n", asciiArt[0], city, time)
	fmt.Printf("%s\tTemp: %.0f (%.0f)\n", asciiArt[1], cr.Temperature, cr.ApparentTemperature)
	fmt.Printf("%s\tWind: %.1f m/s %s\n", asciiArt[2], cr.WindSpeed, windDirect)
	fmt.Printf("%s\tHumidity: %d%%\n", asciiArt[3], cr.Humidity)
	fmt.Printf("%s\tWeather: %s\n", asciiArt[4], models.Description(cr.WeatherCode))
}

func (fr forecastDTO) Display(city string) {
	const (
		step      = 6
		perDay    = 4
		totalDays = 3
		colWidth  = 22
	)

	for day := 0; day < totalDays; day++ {
		rows := make([][]string, 5)

		for j := 0; j < perDay; j++ {
			i := day*perDay*step + j*step

			time := parseTime(fr.Time[i])
			emoji := models.Emoji(fr.WeatherCode[i])
			windDirect := arrows[windSector(fr.WindDirection[i])]

			rows[0] = append(rows[0], fmt.Sprintf("%s - %s", city, time))
			rows[1] = append(rows[1], fmt.Sprintf("Temp: %.0f (%.0f)", fr.Temperature[i], fr.ApparentTemperature[i]))
			rows[2] = append(rows[2], fmt.Sprintf("Wind: %.1f m/s %s", fr.WindSpeed[i], windDirect))
			rows[3] = append(rows[3], fmt.Sprintf("Humidity: %d%%", fr.Humidity[i]))
			rows[4] = append(rows[4], fmt.Sprintf("%s %s", emoji, models.Description(fr.WeatherCode[i])))
		}

		for _, row := range rows {
			for _, cell := range row {
				fmt.Print(padRight(cell, colWidth))
			}
			fmt.Println()
		}
		fmt.Println()
	}
}

func padRight(s string, width int) string {
	n := utf8.RuneCountInString(s)
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}
