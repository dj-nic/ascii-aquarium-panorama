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
