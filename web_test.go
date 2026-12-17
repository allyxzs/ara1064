package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1064"`) ||
		!strings.Contains(rec.Body.String(), `"porta":10640`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndSimulate(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"car_share_pct"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"bus_lane_km":45,"bike_lane_km":60,"congestion_charge":8,"base_trips_per_day":120000,"avg_trip_km":7.5}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"delta_emissions_pct"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate",
		strings.NewReader(`{"bus_lane_km":-5,"base_trips_per_day":1000,"avg_trip_km":5}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("out of range should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/simulate", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET simulate should 405")
	}
}

func TestIndexServesPage(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1064") {
		t.Fatal("index")
	}
}
