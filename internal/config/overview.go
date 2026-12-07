package config

import (
	"errors"
	"fmt"
	"strings"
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

// Activity is the [activity] section. Author of the commits the activity grid counts.
// For example:
//
//	[activity]
//	author = "jovana"
type Activity struct {
	// Author is matched by git log --author, ignoring case: part of a name
	// or an email.
	Author string `toml:"author"`
}

// Errors for the overview's sections.
var (
	ErrLatitude  = errors.New("latitude must be between -90 and 90")
	ErrLongitude = errors.New("longitude must be between -180 and 180")
	ErrAuthor    = errors.New("author is empty; every commit would count")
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

	if a := cfg.Activity; a != nil && strings.TrimSpace(a.Author) == "" {
		errs = append(errs, fmt.Errorf("activity: %w", ErrAuthor))
	}

	return errs
}
