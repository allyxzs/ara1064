package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type labels struct {
	title, scenario, avgTime, busTime, carTime, bikeTime string
	emissions, modal, bus, bike, car, revenue, fluidity  string
	vsBase, min, kgDay, perDay                           string
}

var cliLabels = map[string]labels{
	"en": {"ARA 1064 — Urban Mobility Lab (demo, 2026-12-17)",
		"scenario: %.0f km bus lanes · %.0f km bike lanes · charge %.2f · %.0f trips/day · %.1f km avg trip",
		"avg trip", "bus trip", "car trip", "bike trip",
		"emissions", "modal share", "bus", "bike", "car", "revenue", "fluidity index",
		"vs baseline (no lanes, no charge)", "min", "kg CO2/day", "/day"},
	"pt": {"ARA 1064 — Laboratório de Mobilidade Urbana (demo, 2026-12-17)",
		"cenário: %.0f km de faixas de ônibus · %.0f km de ciclovias · pedágio %.2f · %.0f viagens/dia · viagem média %.1f km",
		"viagem média", "viagem de ônibus", "viagem de carro", "viagem de bike",
		"emissões", "participação modal", "ônibus", "bike", "carro", "arrecadação", "índice de fluidez",
		"vs cenário base (sem faixas, sem pedágio)", "min", "kg CO2/dia", "/dia"},
	"es": {"ARA 1064 — Laboratorio de Movilidad Urbana (demo, 2026-12-17)",
		"escenario: %.0f km de carriles bus · %.0f km de ciclovías · peaje %.2f · %.0f viajes/día · viaje medio %.1f km",
		"viaje medio", "viaje en bus", "viaje en coche", "viaje en bici",
		"emisiones", "reparto modal", "bus", "bici", "coche", "recaudación", "índice de fluidez",
		"vs escenario base (sin carriles, sin peaje)", "min", "kg CO2/día", "/día"},
}

func printProjection(p Projection, lang string) {
	l := cliLabels[lang]
	s := p.Scenario
	fmt.Println(l.title)
	fmt.Printf(l.scenario+"\n", s.BusLaneKm, s.BikeLaneKm, s.CongestionCharge, s.BaseTripsPerDay, s.AvgTripKm)
	fmt.Printf("%s %.1f %s · %s %.1f %s · %s %.1f %s · %s %.1f %s\n",
		l.avgTime, p.AvgTripMin, l.min, l.busTime, p.BusTripMin, l.min,
		l.carTime, p.CarTripMin, l.min, l.bikeTime, p.BikeTripMin, l.min)
	fmt.Printf("%s %.1f %s · %s: %s %.1f%% · %s %.1f%% · %s %.1f%%\n",
		l.emissions, p.EmissionsKgDay, l.kgDay, l.modal,
		l.bus, p.BusSharePct, l.bike, p.BikeSharePct, l.car, p.CarSharePct)
	fmt.Printf("%s %.2f%s · %s %.1f/100\n", l.revenue, p.RevenuePerDay, l.perDay, l.fluidity, p.FluidityIndex)
	fmt.Printf("%s: %s %+.1f %s (%+.1f%%) · %s %+.1f %s (%+.1f%%) · %s %+.1f pp · %s %+.1f\n",
		l.vsBase, l.avgTime, p.DeltaTimeMin, l.min, p.DeltaTimePct,
		l.emissions, p.DeltaEmissionsKg, l.kgDay, p.DeltaEmissionsPct,
		l.car, p.DeltaCarSharePP, l.fluidity, p.DeltaFluidity)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1064 1.0.0")
	case "demo":
		p, err := Simulate(DemoScenario())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printProjection(p, lang)
	case "simulate", "simular":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1064 simulate exemplo/cenario.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var sc Scenario
		if err := json.Unmarshal(raw, &sc); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		p, err := Simulate(sc)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printProjection(p, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | simulate <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
