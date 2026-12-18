package main

import (
	"strings"
	"testing"
	"time"
)

func TestClosingClock(t *testing.T) {
	for _, scale := range []int{150, 200} {
		for _, n := range []int{1, 3, 8} {
			var a Scene
			a.options.Scale = scale
			end := time.Date(2026, 12, 17, 16, 30, 0, 0, berlin)
			for _, sec := range []int{121, 120, 60, 15, 1, 0} {
				a.options.ClosingSeconds = sec
				now := end.Add(-time.Duration(sec) * time.Second)
				s := a.draw(n, 150-float64(sec), now, Weather{Valid: true})
				raw := text(s)
				if sec == 0 && strings.TrimSpace(raw) != "" {
					t.Fatal("standby flash")
				}
				if sec == 0 || sec == 121 {
					if strings.Contains(raw, "Standby") {
						t.Fatal(sec)
					}
					continue
				}
				if strings.Count(raw, "Ende der Anzeigezeit um 16:30 Uhr") != n || strings.Count(raw, "Automatischer Standby") != n || strings.Contains(raw, "OLDENBURG") {
					t.Fatal(scale, n, sec)
				}
				if sec == 1 && !strings.Contains(raw, "in 00:01 ") {
					t.Fatal("singular")
				}
				width := s.w / n
				for y := 0; y < s.h; y++ {
					line := raw[y*s.w : (y+1)*s.w]
					if line != strings.Repeat(line[:width], n) {
						t.Fatal("panel mismatch")
					}
				}
			}
		}
	}
}
