package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestFetch(t *testing.T) {
	body, err := os.ReadFile("testdata/berlin.json")
	if err != nil {
		t.Fatal(err)
	}

	// A fake Open-Meteo on a random local port that always answers with the
	// saved file, so the test needs no network and always gets the same data.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("latitude") != "52.52" {
			t.Errorf("latitude = %q, want 52.52", r.URL.Query().Get("latitude"))
		}
		w.Write(body)
	}))
	defer srv.Close()

	f, err := Fetch(context.Background(), srv.Client(), srv.URL, 52.52, 13.41)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if len(f.Hours) != 24 || len(f.Days) != 6 {
		t.Errorf("got %d hours and %d days, want 24 and 6", len(f.Hours), len(f.Days))
	}
}

func TestFetchServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	if _, err := Fetch(context.Background(), srv.Client(), srv.URL, 0, 0); err == nil {
		t.Error("Fetch() error = nil, want an error for a 503")
	}
}

func TestDescribe(t *testing.T) {
	tests := map[int]string{0: "clear", 3: "cloud", 45: "fog", 61: "rain", 81: "rain", 73: "snow", 95: "storm"}
	for code, want := range tests {
		if got := Describe(code); got != want {
			t.Errorf("Describe(%d) = %q, want %q", code, got, want)
		}
	}
}
