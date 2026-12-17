package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders the demo experiment against its baseline: modal-share
// stacked bars plus emissions and fluidity. Deterministic byte-for-byte.
func ChartSVG() string {
	p, _ := Simulate(DemoScenario())
	baseBus, baseBike, baseCar := 30.0, 8.0, 62.0
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 480" role="img" aria-label="Modal share, baseline versus demo scenario">` + "\n")
	b.WriteString(`<rect width="880" height="480" fill="#060d18"/><text x="40" y="48" font-family="monospace" font-size="24" font-weight="700" fill="#eaf3ff">ARA 1064 — Urban Mobility Lab</text>` + "\n")
	b.WriteString(`<text x="40" y="76" font-family="monospace" font-size="15" fill="#9db9d9">Demo: 45 km bus lanes · 60 km bike lanes · charge 8 · 120000 trips/day · 7.5 km avg</text>` + "\n")

	bar := func(y int, label string, bus, bike, car float64) {
		x := 200.0
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#cfe2f7">%s</text>`, y+26, label))
		for _, seg := range []struct {
			v float64
			c string
			n string
		}{{bus, "#5aa9ff", "bus"}, {bike, "#34d399", "bike"}, {car, "#f59e0b", "car"}} {
			w := seg.v / 100 * 620
			b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%d" width="%.1f" height="40" fill="%s"/>`, x, y, w, seg.c))
			if w > 64 {
				b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="14" font-weight="700" fill="#06121f">%s %.1f%%</text>`, x+10, y+26, seg.n, seg.v))
			}
			x += w
		}
		b.WriteString("\n")
	}
	bar(116, "baseline", baseBus, baseBike, baseCar)
	bar(182, "scenario", p.BusSharePct, p.BikeSharePct, p.CarSharePct)

	metric := func(y int, label string, base, scen, max float64, unit string) {
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="16" fill="#cfe2f7">%s</text>`, y+20, label))
		b.WriteString(fmt.Sprintf(`<rect x="200" y="%d" width="%.1f" height="18" rx="7" fill="#475569"/>`, y, base/max*500))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="14" fill="#9db9d9">%.1f %s</text>`, 210+base/max*500, y+15, base, unit))
		b.WriteString(fmt.Sprintf(`<rect x="200" y="%d" width="%.1f" height="18" rx="7" fill="#5aa9ff"/>`, y+26, scen/max*500))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="14" font-weight="700" fill="#eaf3ff">%.1f %s</text>`+"\n", 210+scen/max*500, y+41, scen, unit))
	}
	metric(268, "emissions", p.BaseEmissionsKg, p.EmissionsKgDay, p.BaseEmissionsKg, "kg CO2/day")
	metric(352, "fluidity", p.BaseFluidity, p.FluidityIndex, 100, "/100")
	b.WriteString(fmt.Sprintf(`<text x="40" y="452" font-family="monospace" font-size="15" fill="#9db9d9">avg trip %.1f min (baseline %.1f) · revenue %.2f/day · illustrative model, not an official transport study</text>`,
		p.AvgTripMin, p.BaseAvgTripMin, p.RevenuePerDay) + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
