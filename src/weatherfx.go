package main

import (
	"math"
	"strings"
	"time"
)

func (s screen) atmosphere(t float64, w Weather, now time.Time, air bool) {
	light := w.light(now)
	if air {
		x := s.w - 18
		s.art(x, s.h-11, white, "|", "|", "|", "|", "|", "|")
		s.put(x+1, s.h-11, red, strings.Repeat("=>", 1+min(5, max(0, int(w.Wind/8)))))
		if w.kind() == "Regen" || w.kind() == "Gewitter" {
			for i := 0; i < s.w; i += 19 {
				s.put(i+wave(t, 1), s.h-3, blue, "~._.~")
				s.put(i+2, s.h-3, cyan, "'")
			}
		}
		if light == 3 {
			for i := 1; i < s.w; i += 6 {
				s.put(i, s.h-4, lights[(i/6+int(t*2))%5], "*")
			}
		}
	}
	if w.kind() == "Gewitter" && math.Mod(t, 31) < .22 {
		for x := 0; x < s.w; x += 11 {
			s.put(x, 5, white, "(____)")
		}
	}
	if w.Valid && !now.IsZero() && w.Sunrise > 0 {
		rise := float64(now.Unix()-w.Sunrise) / 3600
		level := math.Min(rise, float64(w.Sunset-now.Unix())/3600)
		if level > -1 && level < 1 {
			for i, p := range s.pixels {
				if i/s.w >= 5 && p.char > 0 && float64((i*17)%100) > 50+level*50 {
					if level < 0 {
						s.pixels[i].color = 35
					} else {
						s.pixels[i].color = 33
					}
				}
			}
		}
	}
}
