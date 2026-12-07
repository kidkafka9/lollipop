// Package weather reads a forecast from Open-Meteo (https://open-meteo.com),
// a free weather API that needs no account or key.
package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// BaseURL is Open-Meteo's forecast endpoint. Tests pass their own server's
// URL to Fetch instead.
const BaseURL = "https://api.open-meteo.com/v1/forecast"

// Forecast is the weather now, the next hours and the next days.
type Forecast struct {
	Temp     float64 // °C
	Feels    float64 // °C
	Wind     float64 // km/h
	Humidity int     // %
	Code     int     // a WMO weather code; see Describe
	Hours    []Hour
	Days     []Day
}

// Hour is the temperature at one hour.
type Hour struct {
	Time time.Time
	Temp float64
}

// Day is one day's highest and lowest temperature and its weather.
type Day struct {
	Date     time.Time
	Max, Min float64
	Code     int
}

// response is the part of Open-Meteo's JSON that Fetch reads. The struct tags
// name the JSON keys; keys without a field are skipped.
type response struct {
	Current struct {
		Temp     float64 `json:"temperature_2m"`
		Feels    float64 `json:"apparent_temperature"`
		Humidity int     `json:"relative_humidity_2m"`
		Wind     float64 `json:"wind_speed_10m"`
		Code     int     `json:"weather_code"`
	} `json:"current"`
	Hourly struct {
		Time []string  `json:"time"`
		Temp []float64 `json:"temperature_2m"`
	} `json:"hourly"`
	Daily struct {
		Time []string  `json:"time"`
		Code []int     `json:"weather_code"`
		Max  []float64 `json:"temperature_2m_max"`
		Min  []float64 `json:"temperature_2m_min"`
	} `json:"daily"`
}

// Fetch returns the forecast for a place from the API at baseURL, usually
// BaseURL.
func Fetch(ctx context.Context, client *http.Client, baseURL string, lat, lon float64) (Forecast, error) {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(lat, 'f', -1, 64))
	q.Set("longitude", strconv.FormatFloat(lon, 'f', -1, 64))
	q.Set("current", "temperature_2m,apparent_temperature,relative_humidity_2m,wind_speed_10m,weather_code")
	q.Set("hourly", "temperature_2m")
	q.Set("daily", "weather_code,temperature_2m_max,temperature_2m_min")
	q.Set("timezone", "auto")
	q.Set("forecast_days", "6")
	q.Set("forecast_hours", "24")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"?"+q.Encode(), nil)
	if err != nil {
		return Forecast{}, fmt.Errorf("weather: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return Forecast{}, fmt.Errorf("weather: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Forecast{}, fmt.Errorf("weather: %s", resp.Status)
	}

	var r response
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Forecast{}, fmt.Errorf("weather: read answer: %w", err)
	}
	return r.forecast()
}

// forecast turns the JSON's parallel lists (all times in one list, all
// temperatures in another) into one value per hour and per day.
func (r response) forecast() (Forecast, error) {
	f := Forecast{
		Temp:     r.Current.Temp,
		Feels:    r.Current.Feels,
		Wind:     r.Current.Wind,
		Humidity: r.Current.Humidity,
		Code:     r.Current.Code,
	}

	for i, s := range r.Hourly.Time {
		t, err := time.Parse("2006-01-02T15:04", s)
		if err != nil || i >= len(r.Hourly.Temp) {
			return Forecast{}, fmt.Errorf("weather: hour %d: %q is not a time", i, s)
		}
		f.Hours = append(f.Hours, Hour{Time: t, Temp: r.Hourly.Temp[i]})
	}

	d := r.Daily
	for i, s := range d.Time {
		t, err := time.Parse(time.DateOnly, s)
		if err != nil || i >= len(d.Max) || i >= len(d.Min) || i >= len(d.Code) {
			return Forecast{}, fmt.Errorf("weather: day %d: %q is not a date", i, s)
		}
		f.Days = append(f.Days, Day{Date: t, Max: d.Max[i], Min: d.Min[i], Code: d.Code[i]})
	}

	return f, nil
}

// Describe returns one word for a WMO weather code, such as "rain".
// https://open-meteo.com/en/docs lists the codes.
func Describe(code int) string {
	switch {
	case code == 0:
		return "clear"
	case code <= 3:
		return "cloud"
	case code == 45 || code == 48:
		return "fog"
	case code >= 51 && code <= 57:
		return "drizzle"
	case code >= 61 && code <= 67, code >= 80 && code <= 82:
		return "rain"
	case code >= 71 && code <= 77, code == 85 || code == 86:
		return "snow"
	case code >= 95:
		return "storm"
	default:
		return "?"
	}
}
