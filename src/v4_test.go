package main

import (
	"strings"
	"testing"
	"time"
)

func TestV4(t *testing.T) {
	if easterDay(2026).Format("01-02") != "04-05" {
		t.Fatal("Easter")
	}
	var scene Scene
	scene.options = Request{Mode: "aquarium", Fish: 4, Speed: 1.3}
	for _, n := range []int{1, 2, 3, 8} {
		for _, sec := range []float64{2, 62, 109, 168, 2880, 14800} {
			frame := scene.draw(n, sec, time.Date(2026, 12, 31, 13, 0, 0, 0, berlin), Weather{Valid: true, Code: 95, Wind: 40})
			if len(scene.tank.fish) != 4*n || len(detail(frame.packed(), n)) != 14400*n || strings.Contains(text(frame), "FRANKFURT") {
				t.Fatal(n, sec)
			}
		}
	}
	s := screen{120, 33, make([]cell, 120*33), true}
	s.fly(flight{kind: 'l'}, 11)
	if !strings.Contains(text(s), "[=|=]") {
		t.Fatal("gift lifetime")
	}
	scene.options.Mode = "airport"
	if !strings.Contains(text(scene.draw(1, 15100, time.Now(), Weather{})), "FRANKFURT") {
		t.Fatal("override")
	}
}
