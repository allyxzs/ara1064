package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func mustSim(t *testing.T, s Scenario) Projection {
	t.Helper()
	p, err := Simulate(s)
	if err != nil {
		t.Fatalf("Simulate(%+v): %v", s, err)
	}
	return p
}

func TestDemoProjection(t *testing.T) {
	p := mustSim(t, DemoScenario())
	if p.CarSharePct >= p.BaseCarSharePct {
		t.Fatalf("demo should cut car share: %+v", p)
	}
	if p.DeltaEmissionsKg >= 0 || p.DeltaTimeMin >= 0 || p.DeltaFluidity <= 0 {
		t.Fatalf("demo deltas should improve: %+v", p)
	}
	if p.RevenuePerDay <= 0 {
		t.Fatalf("charge should raise revenue: %+v", p)
	}
	sum := p.BusSharePct + p.BikeSharePct + p.CarSharePct
	if math.Abs(sum-100) > 0.3 {
		t.Fatalf("modal shares sum to %.1f", sum)
	}
}

func TestBaselineIsNeutral(t *testing.T) {
	p := mustSim(t, Scenario{BaseTripsPerDay: 50000, AvgTripKm: 6})
	if p.CarSharePct != 62 || p.BusSharePct != 30 || p.BikeSharePct != 8 {
		t.Fatalf("baseline split: %+v", p)
	}
	if p.DeltaTimeMin != 0 || p.DeltaEmissionsKg != 0 || p.RevenuePerDay != 0 {
		t.Fatalf("baseline deltas should be zero: %+v", p)
	}
}

// More bus lane: bus gets faster and emissions fall, step by step.
func TestBusLaneMonotonic(t *testing.T) {
	prev := mustSim(t, Scenario{BikeLaneKm: 20, CongestionCharge: 5, BaseTripsPerDay: 120000, AvgTripKm: 7.5})
	for km := 10.0; km <= 100; km += 10 {
		p := mustSim(t, Scenario{BusLaneKm: km, BikeLaneKm: 20, CongestionCharge: 5, BaseTripsPerDay: 120000, AvgTripKm: 7.5})
		if p.BusTripMin > prev.BusTripMin {
			t.Fatalf("bus time rose at %.0f km: %.1f > %.1f", km, p.BusTripMin, prev.BusTripMin)
		}
		if p.EmissionsKgDay > prev.EmissionsKgDay {
			t.Fatalf("emissions rose at %.0f km bus lane: %.1f > %.1f", km, p.EmissionsKgDay, prev.EmissionsKgDay)
		}
		if p.BusSharePct < prev.BusSharePct {
			t.Fatalf("bus share fell at %.0f km", km)
		}
		prev = p
	}
}

// More bike lane: bike share grows and emissions fall, step by step.
func TestBikeLaneMonotonic(t *testing.T) {
	prev := mustSim(t, Scenario{BusLaneKm: 20, CongestionCharge: 5, BaseTripsPerDay: 120000, AvgTripKm: 7.5})
	for km := 10.0; km <= 100; km += 10 {
		p := mustSim(t, Scenario{BusLaneKm: 20, BikeLaneKm: km, CongestionCharge: 5, BaseTripsPerDay: 120000, AvgTripKm: 7.5})
		if p.BikeSharePct < prev.BikeSharePct {
			t.Fatalf("bike share fell at %.0f km", km)
		}
		if p.EmissionsKgDay > prev.EmissionsKgDay {
			t.Fatalf("emissions rose at %.0f km bike lane: %.1f > %.1f", km, p.EmissionsKgDay, prev.EmissionsKgDay)
		}
		if p.BikeTripMin > prev.BikeTripMin {
			t.Fatalf("bike time rose at %.0f km", km)
		}
		prev = p
	}
}

// A higher congestion charge prices car trips down, step by step.
func TestChargeReducesCar(t *testing.T) {
	prev := mustSim(t, Scenario{BusLaneKm: 30, BikeLaneKm: 30, BaseTripsPerDay: 120000, AvgTripKm: 7.5})
	for charge := 3.0; charge <= 30; charge += 3 {
		p := mustSim(t, Scenario{BusLaneKm: 30, BikeLaneKm: 30, CongestionCharge: charge, BaseTripsPerDay: 120000, AvgTripKm: 7.5})
		if p.CarSharePct > prev.CarSharePct {
			t.Fatalf("car share rose at charge %.0f: %.1f > %.1f", charge, p.CarSharePct, prev.CarSharePct)
		}
		if p.EmissionsKgDay > prev.EmissionsKgDay {
			t.Fatalf("emissions rose at charge %.0f", charge)
		}
		prev = p
	}
	if prev.RevenuePerDay <= 0 {
		t.Fatal("charge should raise revenue")
	}
}

func TestSimulateValidation(t *testing.T) {
	bad := []Scenario{
		{BusLaneKm: -1, BaseTripsPerDay: 1000, AvgTripKm: 5},
		{BikeLaneKm: 101, BaseTripsPerDay: 1000, AvgTripKm: 5},
		{CongestionCharge: 31, BaseTripsPerDay: 1000, AvgTripKm: 5},
		{BaseTripsPerDay: 0, AvgTripKm: 5},
		{BaseTripsPerDay: 1000, AvgTripKm: 0},
		{BaseTripsPerDay: 1000, AvgTripKm: -2},
	}
	for _, s := range bad {
		if _, err := Simulate(s); err == nil {
			t.Errorf("expected error for %+v", s)
		}
	}
}

func TestDeterministicAndChart(t *testing.T) {
	a, b := mustSim(t, DemoScenario()), mustSim(t, DemoScenario())
	if a != b {
		t.Fatal("simulation not deterministic")
	}
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "ARA 1064") {
		t.Fatal("chart not deterministic")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1064-lang",
		`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "/api/simulate",
		`type="range"`, "s-bus", "s-bike", "s-charge"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as key:"
	keys := []string{"title", "subtitle", "lab", "hint", "buslane", "bikelane", "charge",
		"trips", "avgtrip", "projection", "avgtime", "bustime", "emissions", "fluidity",
		"revenue", "modal", "bus", "bike", "car", "vsbase", "reset", "minutes", "perday",
		"err", "limits"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md",
			"assets/demo.gif", "assets/print.png", "assets/grafico.svg", "assets/logo.svg"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
