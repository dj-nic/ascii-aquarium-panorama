package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestOutsidePanels(t *testing.T) {
	for _, scale := range []int{150, 200} {
		w, _ := grid(scale)
		for _, n := range []int{1, 2, 3, 8} {
			for _, hour := range []int{9, 14} {
				for _, sec := range []int{10, 50} {
					scene := Scene{options: Request{Scale: scale}}
					now := time.Date(2026, 12, 17, hour, 0, sec, 0, berlin)
					s := scene.draw(n, 182, now, Weather{Valid: true})
					raw := text(s)
					for i := 0; i < n; i++ {
						first := raw[i*w : (i+1)*w]
						second := raw[s.w+i*w : s.w+(i+1)*w]
						outer := i == 0 || i == n-1
						if strings.Contains(first, "FRANKFURT") != (outer && hour == 14) {
							t.Fatal(n, i, first)
						}
						if strings.Contains(second, "Frohe Weihnachten") != outer {
							t.Fatal(n, i, second)
						}
						if outer && !strings.Contains(second[w/2-11:w/2+11], "Frohe Weihnachten") {
							t.Fatal("center")
						}
						if hour == 14 && outer && ((i == 0) != strings.Contains(first[w-40:], "FRANKFURT")) {
							t.Fatal("corner", first)
						}
						if sec == 50 && !strings.Contains(first, "OLDENBURG") {
							t.Fatal("weather", first)
						}
					}
				}
			}
		}
	}
}
func TestFraSelection(t *testing.T) {
	now := time.Now()
	raw := fmt.Sprintf(`{"now":%d,"ac":[
 {"flight":"UAL12","seen_pos":1,"route":"JFK>FRA"},
 {"flight":"DLH123","seen_pos":1,"alt_baro":35000},
 {"flight":"EWG7CD","seen_pos":0,"alt_baro":1700,"track":70,"dir":250,"dst":6,"baro_rate":-750,"t":"A320","route":"FRA>DUS"}]}`, now.Unix())
	data := readReports(strings.NewReader(raw), now)
	if len(data.list) != 2 {
		t.Fatal(data)
	}
	a := airport{data: data}
	p, _ := a.current(now)
	if label, _ := p.movement(); label != "AN FRA?" || p.Call != "EWG7CD" {
		t.Fatal(p, label)
	}
	p.Route = "DUS>FRA"
	lines := p.flightLines(now)
	if !strings.Contains(lines[2], "DUS>FRA") || !strings.Contains(lines[3], "-750 ft/min") {
		t.Fatal(lines)
	}
	for _, track := range []float64{90, 270} {
		p.Track = &track
		if label, _ := p.movement(); label != "AN FRA" {
			t.Fatal(label)
		}
	}
	for _, call := range []string{"EWG123", "SWR123", "AUA123", "OCN123", "BEL123"} {
		p.Call = call
		s := screen{160, 45, make([]cell, 160*45), false}
		s.runway(airport{elapsed: 10, time: 10, data: feed{list: []report{p}}}, now, Weather{})
		if strings.Count(text(s), p.airline().name) < 2 {
			t.Fatal(call)
		}
	}
}

func TestNoFlightReplay(t *testing.T) {
	now := time.Date(2026, 12, 17, 13, 0, 0, 0, berlin)
	first := report{Call: "DLH123", stamp: now, Route: "FRA>HAM"}
	a := Scene{data: feed{list: []report{first}}}
	if got := a.nextFlight(0, now); len(got.list) != 1 {
		t.Fatal(got)
	}
	for i := 1; i <= 100; i++ {
		at := now.Add(time.Duration(i) * 21 * time.Second)
		first.stamp = at
		first.Alt = float64(i * 100)
		a.data.list = []report{first, first}
		got := a.nextFlight(i, at)
		if !got.waiting || len(got.list) != 0 {
			t.Fatal("replay", i)
		}
	}
	second := report{Call: "EWG456", stamp: first.stamp}
	a.data.list = append(a.data.list, second)
	if got := a.nextFlight(101, second.stamp); len(got.list) != 1 || got.list[0].Call != second.Call {
		t.Fatal(got)
	}
	first.stamp = first.stamp.Add(31 * time.Minute)
	a.data.list = []report{first}
	if got := a.nextFlight(102, first.stamp); len(got.list) != 1 {
		t.Fatal("new visit", got)
	}
}

func TestNoDemoWhileWaiting(t *testing.T) {
	for _, scale := range []int{150, 200} {
		now := time.Date(2026, 12, 17, 13, 0, 0, 0, berlin)
		a := Scene{options: Request{Scale: scale}, wasAirport: true, lastRead: now.Unix()}
		a.data.list = []report{{Call: "DLH123", stamp: now}}
		for _, sec := range []int{0, 10, 20, 21, 30, 42} {
			at := now.Add(time.Duration(sec) * time.Second)
			a.lastRead = at.Unix()
			raw := text(a.draw(2, float64(sec), at, Weather{}))
			if strings.Contains(raw, "DEMO") || strings.Contains(raw, "DLH123") != (sec < 21) || strings.Contains(raw, "Warte auf neuen Flug") != (sec >= 21) {
				t.Fatal(scale, sec)
			}
		}
		a.data = feed{status: "kein Signal"}
		at := now.Add(63 * time.Second)
		a.lastRead = at.Unix()
		if !strings.Contains(text(a.draw(2, 63, at, Weather{})), "DEMO") {
			t.Fatal("fallback")
		}
	}
}

func TestBackgroundFlight(t *testing.T) {
	now := time.Date(2026, 12, 17, 13, 0, 0, 0, berlin)
	for _, scale := range []int{150, 200} {
		w, h := grid(scale)
		for _, data := range []feed{{list: []report{{Call: "DLH123", stamp: now}}}, {waiting: true}, {status: "Flugplan"}} {
			s := screen{2 * w, h, make([]cell, 2*w*h), false}
			s.runway(airport{time: 10, elapsed: 10, data: data}, now, Weather{})
			frame := text(s)
			if !strings.HasPrefix(frame[6*s.w+30:], "|LH\\_________") || !strings.HasPrefix(frame[7*s.w+26:], "----") {
				t.Fatal(scale, data)
			}
		}
	}
}

// Measure the rendered cabin, excluding the live telemetry in the header.
func TestRunwayCurve(t *testing.T) {
	now := time.Date(2026, 12, 17, 13, 0, 0, 0, berlin)
	for _, scale := range []int{150, 200} {
		w, h := grid(scale)
		for _, count := range []int{1, 2, 8} {
			pos := func(p report, phase float64) (int, int) {
				s := screen{count * w, h, make([]cell, count*w*h), false}
				s.runway(airport{time: 10, elapsed: phase * duration, data: feed{list: []report{p}}}, now, Weather{})
				at := strings.Index(text(s)[5*s.w:], "Lufthansa")
				if at < 0 {
					t.Fatal("missing cabin", scale, count, p.Route, phase)
				}
				return at % s.w, 5 + at/s.w
			}
			rate := 32.
			p := report{Call: "DLH123", Type: "A320", Route: "FRA>HAM", Alt: 450., Rate: &rate, stamp: now}
			x0, y0 := pos(p, .4)
			x1, y1 := pos(p, .85)
			if x1 <= x0 || y0-y1 < 7 || y0 != h-5-len(p.silhouette().rows)+p.silhouette().labelY {
				t.Fatal("takeoff", scale, count, x0, y0, x1, y1)
			}
			for _, alt := range []any{"ground", nil, 850., 11000.} {
				p.Alt = alt
				rate = 3000
				if x, y := pos(p, .85); x != x1 || y != y1 {
					t.Fatal("telemetry changed takeoff")
				}
				p.Route = "HAM>FRA"
				rate = -2300
				xa, ya := pos(p, .15)
				xb, yb := pos(p, .6)
				if xa <= xb || ya != y1 || yb != y0 {
					t.Fatal("landing", scale, count, xa, ya, xb, yb)
				}
				p.Route = "FRA>HAM"
			}
		}
	}
}

func TestTowerAndRadar(t *testing.T) {
	for _, scale := range []int{150, 200} {
		w, h := grid(scale)
		for _, count := range []int{1, 2, 8} {
			s := screen{count * w, h, make([]cell, count*w*h), false}
			s.landscape(0, 1, Weather{})
			frame := text(s)
			for _, check := range []struct {
				x, above int
				label    string
			}{
				{5, 10, "*"}, {0, 8, " .-------. "}, {3, 5, "|   |"}, {3, 4, "|FRA|"}, {3, 1, "|   |"},
				{14, 9, "( ))"}, {15, 8, "||"}, {15, 4, "||"},
			} {
				at := (h-4-check.above)*s.w + s.w/7 + check.x
				if !strings.HasPrefix(frame[at:], check.label) {
					t.Fatal(scale, count, check)
				}
			}
		}
	}
}
