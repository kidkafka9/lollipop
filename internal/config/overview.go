package config

import (
	"errors"
	"fmt"
)

// Weather is the [weather] section: where to show the forecast for. It is
// optional; without it Config.Weather is nil. For example:
//
//	[weather]
//	place     = "Berlin"
//	latitude  = 52.52
//	longitude = 13.41
type Weather struct {
	Place     string  `toml:"place"`
	Latitude  float64 `toml:"latitude"`
	Longitude float64 `toml:"longitude"`
}

// Errors for the overview's sections.
var (
	ErrLatitude  = errors.New("latitude must be between -90 and 90")
	ErrLongitude = errors.New("longitude must be between -180 and 180")
)

// checkOverview returns the problems in the overview's sections. A section
// that is nil isn't checked.
func checkOverview(cfg Config) []error {
	var errs []error

	if w := cfg.Weather; w != nil {
		if w.Latitude < -90 || w.Latitude > 90 {
			errs = append(errs, fmt.Errorf("weather: %w", ErrLatitude))
		}
		if w.Longitude < -180 || w.Longitude > 180 {
			errs = append(errs, fmt.Errorf("weather: %w", ErrLongitude))
		}
	}

	return errs
}
