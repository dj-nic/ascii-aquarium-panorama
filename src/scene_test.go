package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func text(s screen) string {
	var b strings.Builder
	for _, p := range s.pixels {
		if p.char == 0 {
			b.WriteByte(' ')
		} else {
			b.WriteByte(p.char)
		}
	}
	return b.String()
}
func TestAllScenes(t *testing.T) {
	for _, n := range []int{1, 2, 3, 8} {
		for _, month := range []time.Month{1, 2, 3, 6, 9, 12} {
			var scene Scene
			for i := 0; i < 200; i++ {
				hour := 10
				if i >= 100 {
					hour = 12
				}
				now := time.Date(2026, month, 12, hour, 0, i%60, 0, berlin)
				f := scene.draw(n, float64(i)*1.5, now, Weather{Valid: true, Code: []int{0, 3, 45, 61, 71, 95}[i%6]})
				if len(f.packed()) != n*160*45*2 {
					t.Fatal(n)
				}
				if i == 100 {
					continue
				}
				data := text(f)
				if strings.Contains(data, "OLDENBURG") != (now.Second() >= 45) {
					t.Fatal("Wetter", i)
				}
				if strings.Contains(data, "FRANKFURT") != (hour == 12) {
					t.Fatal("Flughafen", i)
				}
				if strings.Contains(data, "Weihnachten") != (month == 12 || month <= 2) {
					t.Fatal("Winter", month, i)
				}
			}
		}
	}
}
func TestNoTime(t *testing.T) {
	var scene Scene
	frame := text(scene.draw(2, 2, time.Time{}, Weather{}))
	if strings.Contains(frame, "FRANKFURT") || strings.Contains(frame, ".0001") {
		t.Fatal("Zeit unbekannt")
	}
}
func TestLive(t *testing.T) {
	now := time.Now()
	data := readReports(strings.NewReader(fmt.Sprintf("{\"now\":%d,\"ac\":[{\"flight\":\"DLH123\",\"seen_pos\":0,\"t\":\"A359\"}]}", now.Unix())), now)
	a := airport{data: data}
	if p, _ := a.current(now); p.Call != "DLH123" {
		t.Fatal(p)
	}
	if p, _ := a.current(now.Add(1801 * time.Second)); p.Call != "" {
		t.Fatal(p)
	}
}
