package main

import (
	"strings"
	"testing"
	"time"
)

func TestCrossing(t *testing.T) {
	s := screen{240, 33, make([]cell, 240*33), false}
	near := swimmer{x: 117, y: 12, depth: 0, art: &fishArt{7, []fishRow{{" (< >)?", " 11 11 "}}}}
	far := swimmer{x: 117, y: 12, depth: 2, art: &fishArt{7, []fishRow{{"XXXXXXX", "1111111"}}}}
	for _, order := range [][]swimmer{{far, near}, {near, far}} {
		a := aquarium{fish: order}
		a.paint(s, 0)
		i := 12*240 + 117
		if result := text(s)[i : i+7]; result != "X(< >)X" {
			t.Fatal(result)
		}
	}
}
func TestPanels(t *testing.T) {
	for _, n := range []int{1, 2, 3, 8} {
		var scene Scene
		for _, sec := range []int{2, 49, 56} {
			now := time.Date(2026, 12, 17, 13, 0, sec, 0, berlin)
			s := scene.draw(n, float64(sec), now, Weather{Valid: true})
			for i := 0; i < n; i++ {
				x := 160 * i
				if i > 0 {
					if i == n-1 {
						x += 121
					} else {
						x += 61
					}
				} else {
					x++
				}
				start := x
				key := "OLDENBURG"
				if sec < 45 {
					key = "17.12.2026"
					start += 3 * s.w
				}
				if !strings.Contains(text(s)[start:start+38], key) {
					t.Fatal(n, i, sec)
				}
			}
			if !strings.Contains(text(s)[:160], "FRANKFURT") {
				t.Fatal("panel collision")
			}
		}
	}
}
func TestSelection(t *testing.T) {
	now := time.Now()
	a := airport{data: feed{list: []report{{Call: "UAL100", stamp: now}, {Call: "DLH123", stamp: now.Add(-time.Minute)}}}}
	for i, want := range []string{"DLH123", "UAL100", "DLH123", ""} {
		r, _ := a.current(now.Add([]time.Duration{0, 90 * time.Second, 5 * time.Minute, 31 * time.Minute}[i]))
		if r.Call != want {
			t.Fatal(i, r.Call)
		}
	}
}
