package main

import (
	"strings"
	"testing"
	"time"
)

func TestOpeningAndClosing(t *testing.T) {
	for _, scale := range []int{150, 200} {
		a := Scene{options: Request{Scale: scale, Morning: true, Warning: Warning{3, "GEWITTER", "18.12. 09:00"}}}
		now := time.Date(2026, 12, 18, 7, 30, 0, 0, berlin)
		s := text(a.draw(3, 0, now, Weather{Valid: true, Temp: 5, Min: 0, Max: 9}))
		for _, word := range []string{"G U T E N", "Freitag", "0 bis 9 C", "GEWITTER"} {
			if strings.Count(s, word) != 3 {
				t.Fatal(word, scale)
			}
		}
		a.options.Morning = false
		a.options.ClosingSeconds = 120
		a.options.Farewell = "Schoenes Wochenende!"
		a.options.NextOpen = "Montag, 21.12.2026 um 07:30 Uhr"
		s = text(a.draw(3, 1, now.Add(508*time.Minute), Weather{}))
		for _, word := range []string{"02:00", "16:00", "Wochenende", "21.12.2026", "GEWITTER"} {
			if strings.Count(s, word) != 3 {
				t.Fatal(word, scale)
			}
		}
	}
}

func TestWaterAndGiants(t *testing.T) {
	for _, scale := range []int{150, 200} {
		w, h := grid(scale)
		s := screen{2 * w, h, make([]cell, 2*w*h), false}
		old := make([]cell, len(s.pixels))
		for i := range old {
			old[i] = cell{'~', blue}
			s.pixels[i] = cell{'A', white}
		}
		s.drain(old, 5)
		if !strings.HasPrefix(text(s), strings.Repeat("A", s.w*5)) || !strings.HasSuffix(text(s), strings.Repeat("~", s.w*5)) {
			t.Fatal("water")
		}
		for _, air := range []bool{false, true} {
			clear(s.pixels)
			timer := event{start: 0, next: 999}
			s.giant(float64(w+w*2/3)/18, 1, w, air, &extras{blueWhale: timer, jumbo: timer})
			if air {
				for _, label := range []string{"Lufthansa", "Boeing 747-8", "LH"} {
					if strings.Count(text(s), label) != 1 {
						t.Fatal(scale, label)
					}
				}
			}
			for _, x := range []int{w - 1, w} {
				visible := false
				for y := 0; y < h; y++ {
					if s.pixels[y*s.w+x].char > 32 {
						visible = true
					}
				}
				if !visible {
					t.Fatal("seam", scale, air, x)
				}
			}
		}
	}
}
