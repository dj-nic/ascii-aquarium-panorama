package main

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

type livery struct {
	name, code   string
	tail, accent int
}

var group = map[string]livery{
	"DLH": {"Lufthansa", "LH", blue, gold}, "GEC": {"Lufthansa Cargo", "LH", blue, gold},
	"EWG": {"Eurowings", "EW", pink, cyan}, "EWL": {"Eurowings", "EW", pink, cyan},
	"SWR": {"SWISS", "LX", red, white}, "AUA": {"Austrian", "OS", red, white},
	"BEL": {"Brussels", "SN", blue, red}, "OCN": {"Discover", "4Y", cyan, blue},
	"CLH": {"CityLine", "CL", blue, gold}, "LHX": {"LH City", "VL", blue, white},
	"DLA": {"Dolomiti", "EN", cyan, green}, "EDW": {"Edelweiss", "WK", red, white},
	"ITY": {"ITA", "AZ", blue, green},
}

func (p report) airline() livery {
	if len(p.Call) < 3 {
		return livery{}
	}
	return group[p.Call[:3]]
}

var routePattern = regexp.MustCompile("^[A-Z]{3,4}>[A-Z]{3,4}$")

func (p report) vertical() float64 {
	if p.Rate != nil {
		return *p.Rate
	}
	if p.Geom != nil {
		return *p.Geom
	}
	return 0
}

// Ground transitions take precedence over callsign routes and approach estimates.
func (p report) movement() (string, int) {
	if p.Observed == "START" || p.Observed == "LANDUNG" {
		return p.Observed, 0
	}
	if strings.HasSuffix(p.Route, ">FRA") {
		return "AN FRA", 1
	}
	if strings.HasPrefix(p.Route, "FRA>") {
		return "AB FRA", 1
	}
	if p.Route != "" || p.Distance == nil {
		return "REGION", 4
	}
	d := *p.Distance
	if p.Alt == "ground" && d <= 2.5 {
		return "FRA BODEN", 3
	}
	alt, ok := p.Alt.(float64)
	if ok && alt < 12000 && d < 25 && p.Track != nil && p.Bearing != nil {
		radial := math.Cos((*p.Track - *p.Bearing) * math.Pi / 180)
		if radial < -.55 && p.vertical() < -200 {
			return "AN FRA?", 2
		}
		if radial > .55 && p.vertical() > 200 {
			return "AB FRA?", 2
		}
	}
	return "REGION", 4
}

// Only a new observation advances the last sighting. Reading the same
// cached report for another animation must not prolong its lifetime.
func (a *Scene) nextFlight(index int, now time.Time) feed {
	if a.shown == nil {
		a.shown = make(map[string]time.Time)
	}
	const absence = 30 * time.Minute
	for call, last := range a.shown {
		if now.Sub(last) > absence {
			delete(a.shown, call)
		}
	}
	available := feed{status: a.data.status}
	for _, p := range a.data.list {
		if now.Sub(p.stamp) > absence || p.airline().name == "" {
			continue
		}
		if last, seen := a.shown[p.Call]; seen {
			if p.stamp.After(last) {
				a.shown[p.Call] = p.stamp
			}
			available.waiting = true
			continue
		}
		available.list = append(available.list, p)
	}
	if len(available.list) == 0 {
		return available
	}
	flight, _ := (airport{index: index, data: available}).current(now)
	a.shown[flight.Call] = now
	return feed{list: []report{flight}}
}

func (a airport) current(now time.Time) (report, string) {
	if len(a.data.list) == 0 {
		return report{}, a.data.status
	}
	start := now.Add(-time.Duration(a.elapsed * float64(time.Second)))
	for _, age := range []time.Duration{2 * time.Minute, 30 * time.Minute} {
		var pools [5][]report
		for _, p := range a.data.list {
			if p.airline().name == "" || start.Sub(p.stamp) > age {
				continue
			}
			_, rank := p.movement()
			pools[rank] = append(pools[rank], p)
		}
		// Rotate within a class. A recent observation gets priority, but
		// other nearby group flights should remain visible too.
		var local []report
		for i := 0; i < 4; i++ {
			local = append(local, pools[i]...)
		}
		if len(local) > 0 {
			if a.index%3 == 0 {
				for i := 0; i < 3; i++ {
					if len(pools[i]) > 0 {
						return pools[i][a.index/3%len(pools[i])], ""
					}
				}
			}
			return local[a.index%len(local)], ""
		}
		if len(pools[4]) > 0 {
			return pools[4][a.index%len(pools[4])], ""
		}
	}
	return report{}, "keine LH-Daten"
}

func (p report) flightLines(now time.Time) [4]string {
	alt, speed, rate := "-- ft", "-- kt", ""
	if p.Alt == "ground" {
		alt = "BODEN"
	} else if v, ok := p.Alt.(float64); ok {
		alt = fmt.Sprintf("%.0f ft", v)
	}
	if p.Speed != nil {
		speed = fmt.Sprintf("%.0f kt", *p.Speed)
	}
	if p.Rate != nil || p.Geom != nil {
		rate = fmt.Sprintf("  %+.0f ft/min", p.vertical())
	}
	label := "ADS-B " + p.stamp.In(berlin).Format("15:04:05")
	if age := now.Sub(p.stamp); age > 2*time.Minute {
		label = fmt.Sprintf("Archiv %d min", int(age.Minutes()))
	}
	movement, _ := p.movement()
	label += "  adsb.lol / ODbL"
	if p.example {
		label = "DEMO / Beispielroute"
	}
	return [4]string{p.airline().name + " / FRANKFURT", label, strings.TrimSpace(p.Call + " " + p.Type + "  " + movement + "  " + p.Route), alt + "  " + speed + rate}
}

func (s screen) flightPanels(lines [4]string, live bool, t float64) {
	width, _ := gridForScreen(s)
	margin := int(t/90) % 3
	colors := [4]int{gold, green, cyan, white}
	if !live {
		colors[1] = gold
	}
	for _, x := range []int{width - 38 - margin, s.w - width + margin} {
		for i, line := range lines {
			if len(line) > 38 {
				line = line[:38]
			}
			s.put(x, i, colors[i], line+strings.Repeat(" ", 38-len(line)))
		}
		if width == s.w {
			break
		}
	}
}
