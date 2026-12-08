// main package of foggy utility
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sajeremiah/foggy/internal/config"
	"github.com/sajeremiah/foggy/internal/service"
)

type flagSet struct {
	city        string
	displayMode bool // true if forecast, false if current
}

func parseFlags() flagSet {
	city := flag.String("city", "", "a city, u know")
	displayMode := flag.Bool("forecast", false, "if true - u get a full forecast for 3 days")
	flag.Parse()
	return flagSet{
		city:        *city,
		displayMode: *displayMode,
	}
}

func main() {
	flags := parseFlags()
	if flags.city == "" {
		cfg, err := config.LoadConfig()
		if err != nil {
			fmt.Println("load config:", err)
			os.Exit(1)
		}
		flags.city = cfg.City
		if flags.city == "" {
			fmt.Println("config is empty, plz set --city for first configuration")
			os.Exit(0)
		}
	}
	settings := service.Settings{
		City: flags.city,
		Mode: flags.displayMode,
	}
	service.GetWeather(settings)

	if err := config.SaveConfig(settings.City); err != nil {
		panic(fmt.Errorf("failed to write config: %w", err))
	}
}
