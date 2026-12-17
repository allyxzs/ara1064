package main

import (
	"fmt"
	"math"
)

// Scenario is one urban-mobility experiment: how much dedicated bus lane and
// bike lane the city builds, what congestion charge it levies per car trip,
// and the demand it serves. All fields are plain numbers so the same struct
// drives the CLI, the JSON API and the web sliders.
type Scenario struct {
	BusLaneKm        float64 `json:"bus_lane_km"`
	BikeLaneKm       float64 `json:"bike_lane_km"`
	CongestionCharge float64 `json:"congestion_charge"`
	BaseTripsPerDay  float64 `json:"base_trips_per_day"`
	AvgTripKm        float64 `json:"avg_trip_km"`
}

// Projection is the deterministic outcome of a Scenario, plus deltas against
// the no-intervention baseline (same demand, zero lanes, zero charge).
type Projection struct {
	Agent             string   `json:"agent"`
	Date              string   `json:"date"`
	Scenario          Scenario `json:"scenario"`
	AvgTripMin        float64  `json:"avg_trip_min"`
	BusTripMin        float64  `json:"bus_trip_min"`
	CarTripMin        float64  `json:"car_trip_min"`
	BikeTripMin       float64  `json:"bike_trip_min"`
	EmissionsKgDay    float64  `json:"emissions_kg_co2_day"`
	BusSharePct       float64  `json:"bus_share_pct"`
	BikeSharePct      float64  `json:"bike_share_pct"`
	CarSharePct       float64  `json:"car_share_pct"`
	RevenuePerDay     float64  `json:"revenue_per_day"`
	FluidityIndex     float64  `json:"fluidity_index"`
	BaseAvgTripMin    float64  `json:"base_avg_trip_min"`
	BaseEmissionsKg   float64  `json:"base_emissions_kg_co2_day"`
	BaseCarSharePct   float64  `json:"base_car_share_pct"`
	BaseFluidity      float64  `json:"base_fluidity_index"`
	DeltaTimeMin      float64  `json:"delta_time_min"`
	DeltaTimePct      float64  `json:"delta_time_pct"`
	DeltaEmissionsKg  float64  `json:"delta_emissions_kg"`
	DeltaEmissionsPct float64  `json:"delta_emissions_pct"`
	DeltaCarSharePP   float64  `json:"delta_car_share_pp"`
	DeltaFluidity     float64  `json:"delta_fluidity"`
}

// Illustrative emission factors, kg CO2 per passenger-km. A car trip is
// charged per vehicle divided by a typical occupancy, folded into one
// constant; a bus spreads its emissions over many passengers; a bike is 0.
const (
	carKgPerPaxKm = 0.150
	busKgPerPaxKm = 0.028
)

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round1(v float64) float64 { return math.Round(v*10) / 10 }

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (s Scenario) validate() error {
	switch {
	case s.BusLaneKm < 0 || s.BusLaneKm > 100:
		return fmt.Errorf("bus_lane_km must be between 0 and 100")
	case s.BikeLaneKm < 0 || s.BikeLaneKm > 100:
		return fmt.Errorf("bike_lane_km must be between 0 and 100")
	case s.CongestionCharge < 0 || s.CongestionCharge > 30:
		return fmt.Errorf("congestion_charge must be between 0 and 30")
	case s.BaseTripsPerDay <= 0 || s.BaseTripsPerDay > 10000000:
		return fmt.Errorf("base_trips_per_day must be between 1 and 10000000")
	case s.AvgTripKm <= 0 || s.AvgTripKm > 100:
		return fmt.Errorf("avg_trip_km must be between 0 and 100")
	}
	return nil
}

// raw holds unrounded intermediate values so deltas stay consistent.
type raw struct {
	avgMin, busMin, carMin, bikeMin float64
	emissions                       float64
	busShare, bikeShare, carShare   float64
	revenue, fluidity               float64
}

// projectRaw is the model itself. Modal split starts from a car-heavy
// baseline (62/30/8) and each intervention reweights the modes: dedicated
// lanes make their mode faster and more attractive, a congestion charge
// prices car trips down and pushes travellers to bus and bike. Speeds then
// follow from the split (fewer cars, faster streets) and from the lanes.
func projectRaw(s Scenario) raw {
	wCar := 62 * math.Exp(-0.045*s.CongestionCharge) *
		math.Exp(-0.004*s.BusLaneKm-0.003*s.BikeLaneKm)
	wBus := 30 * (1 + 0.009*s.BusLaneKm) * (1 + 0.010*s.CongestionCharge)
	wBike := 8 * (1 + 0.022*s.BikeLaneKm) * (1 + 0.008*s.CongestionCharge)
	total := wCar + wBus + wBike
	carShare := wCar / total * 100
	busShare := wBus / total * 100
	bikeShare := wBike / total * 100

	carSpeed := clamp(16+14*(1-carShare/100)-0.015*s.BusLaneKm, 8, 38) // km/h
	busSpeed := clamp(13+0.11*s.BusLaneKm-0.03*math.Max(0, carShare-40), 8, 30)
	bikeSpeed := clamp(11+0.05*s.BikeLaneKm, 8, 20)

	carMin := s.AvgTripKm / carSpeed * 60
	busMin := s.AvgTripKm / busSpeed * 60
	bikeMin := s.AvgTripKm / bikeSpeed * 60
	avgMin := (carShare*carMin + busShare*busMin + bikeShare*bikeMin) / 100

	emissions := s.BaseTripsPerDay * s.AvgTripKm *
		(carShare/100*carKgPerPaxKm + busShare/100*busKgPerPaxKm)
	revenue := s.BaseTripsPerDay * carShare / 100 * s.CongestionCharge
	fluidity := clamp(18+(1-carShare/100)*72+0.06*s.BusLaneKm+0.03*s.BikeLaneKm, 0, 100)

	return raw{avgMin, busMin, carMin, bikeMin, emissions,
		busShare, bikeShare, carShare, revenue, fluidity}
}

// Simulate projects a scenario and compares it with the baseline city that
// has the same demand but no lanes and no charge.
func Simulate(s Scenario) (Projection, error) {
	if err := s.validate(); err != nil {
		return Projection{}, err
	}
	r := projectRaw(s)
	base := projectRaw(Scenario{BaseTripsPerDay: s.BaseTripsPerDay, AvgTripKm: s.AvgTripKm})
	p := Projection{
		Agent: "ara1064", Date: "2026-12-17", Scenario: s,
		AvgTripMin: round1(r.avgMin), BusTripMin: round1(r.busMin),
		CarTripMin: round1(r.carMin), BikeTripMin: round1(r.bikeMin),
		EmissionsKgDay: round1(r.emissions),
		BusSharePct:    round1(r.busShare), BikeSharePct: round1(r.bikeShare),
		CarSharePct: round1(r.carShare), RevenuePerDay: round2(r.revenue),
		FluidityIndex:    round1(r.fluidity),
		BaseAvgTripMin:   round1(base.avgMin),
		BaseEmissionsKg:  round1(base.emissions),
		BaseCarSharePct:  round1(base.carShare),
		BaseFluidity:     round1(base.fluidity),
		DeltaTimeMin:     round1(r.avgMin - base.avgMin),
		DeltaEmissionsKg: round1(r.emissions - base.emissions),
		DeltaCarSharePP:  round1(r.carShare - base.carShare),
		DeltaFluidity:    round1(r.fluidity - base.fluidity),
	}
	if base.avgMin > 0 {
		p.DeltaTimePct = round1((r.avgMin - base.avgMin) / base.avgMin * 100)
	}
	if base.emissions > 0 {
		p.DeltaEmissionsPct = round1((r.emissions - base.emissions) / base.emissions * 100)
	}
	return p, nil
}

// DemoScenario is the fixed, fictional experiment used by the demo, the
// chart and the assets: a mid-size city that builds 45 km of bus lanes and
// 60 km of bike lanes and charges 8 per car trip.
func DemoScenario() Scenario {
	return Scenario{BusLaneKm: 45, BikeLaneKm: 60, CongestionCharge: 8,
		BaseTripsPerDay: 120000, AvgTripKm: 7.5}
}
