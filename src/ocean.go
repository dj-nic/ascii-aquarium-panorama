package main

import (
	"math"
	"math/rand"
	"strings"
	"time"
)

func (s screen) art(x, y, c int, lines ...string) {
	for i, line := range lines {
		s.put(x, y+i, c, line)
	}
}
func wave(t float64, r int) int { return int(math.Round(float64(r) * math.Sin(t))) }
func travel(t, period float64, w, pad int) int {
	return int(math.Mod(t, period)/period*float64(w+2*pad)) - pad
}

// Intervals are drawn once per sighting, independently of the frame rate.
type event struct{ start, next float64 }

func (e *event) age(t, lo, hi float64) float64 {
	if e.next == 0 {
		e.start = -10000
		e.next = t + lo + rand.Float64()*(hi-lo)
	}
	if t >= e.next {
		e.start = t
		e.next = t + lo + rand.Float64()*(hi-lo)
	}
	return t - e.start
}

type extras struct{ jumbo, blueWhale, ufo, whale, balloon, zeppelin, treasure, eventSea event }

func (s screen) reef(t float64, w Weather, now time.Time) {
	floor := s.h - 2
	for i := 0; i < s.w/6; i++ {
		y := 12 + i*7%(floor-12)
		x := (i*41 + int(t*(1+w.Wind/20)) + wave(t*.5+float64(y), 2)) % s.w
		s.put(x, y, 34, ".")
	}
	if w.Valid && w.kind() == "Klar" && w.light(now) == 1 {
		for i := 0; i < 4; i++ {
			for j := 0; j < 8; j++ {
				s.put(s.w*4/5+i*4-j+wave(t*.35, 2), 11+j, 33, "/")
			}
		}
	}
	for x := 83; x < s.w; x += 210 {
		s.art(x, floor-3, pink, "    .---.", "   (o o )", "  _/vvv\\_")
		for j := 0; j < 6; j++ {
			s.put(x+j*2, floor-1+wave(t*3+float64(j), 1), pink, []string{"(", "~", ")"}[j%3])
		}
		s.put(x+3, floor, dim, "/^^^^\\")
	}
	for i := 0; i <= s.w/180; i++ {
		x := (34 + 180*i + wave(t*.3, 9)) % s.w
		y := 15 + wave(t*.45+float64(i), 3)
		c := lights[(int(t/4)+i)%5]
		if s.h == 45 {
			s.art(x, y, c, []string{"  .---.  ", "  .~~~.  "}[int(t*2)%2], " / o o \\", "(_______)", []string{" ) ) ( ( ", " ( ( ) ) "}[int(t*3)%2], "  ~   ~")
		} else {
			s.art(x, y, c, []string{" .-. ", ".___."}[int(t*2)%2], "("+"..."+")", []string{" )(( ", " ()) "}[int(t*3)%2])
		}
	}
}

func (s screen) school(t float64, shark int) {
	phase := math.Mod(t, 54) / 54 * 2 * math.Pi
	cx := int((1-math.Cos(phase))*.5*float64(s.w+20)) - 10
	for i := 0; i < 9; i++ {
		x := cx + (i%3)*6 + (i/3)*2
		y := 16 + i/3*2 + wave(t*.9+float64(i%3)*.35, 2)
		if absInt(x-shark) < 29 {
			y += []int{-4, 5}[i%2]
		}
		fish := "><>"
		if phase > math.Pi {
			fish = "<><"
		}
		s.put(x, y, []int{cyan, blue, white}[i%3], fish)
	}
}
func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func sharkX(s screen, t float64) int {
	if int(t/48)%4 != 3 {
		return -500
	}
	return travel(t, 48, s.w, 25)
}
func (s screen) visitors(t float64, e *extras, freq float64) {
	period := 48.0
	cycle := int(t/period) % 4
	x := travel(t, period, s.w, 25)
	y := s.h - 11 + wave(t*.33, 2)
	switch cycle {
	case 0:
		s.art(x, y, green, "   __.--.__", "  /_/__\\__\\_ (o)", " <__________)/")
		s.put(x+3, y+3, green, []string{"_/    \\_", " \\    / "}[int(t*2)%2])
	case 1:
		for i := 1; i < 13; i++ {
			s.put(x+16+i, y+2+wave(t*.5, i/4), 33, ".")
		}
		h := 2 + wave(t, 1)
		s.put(x+6, y-h, gold, ".__o")
		for i := 1; i <= h; i++ {
			s.put(x+6, y-i+1, gold, "|")
		}
		s.art(x, y+1, gold, "   __________", "X=( o  o  o  )=>", "   ----------")
	case 2:
		y = s.h - 7 + wave(t*.6, 1)
		s.art(x, y, cyan, "   [o]", " [#]/|", "   / |", " _/   \\_")
		s.put(x+6, y+1, white, []string{"/", "|", "\\"}[int(t*4)%3])
	case 3:
		s.art(x, y-2, white, "          /|", " |\\______/ |________", " >  ____    ___  o  \\", " |/     \\  /    \\vvv/", "         \\/")
	}
	if age := e.whale.age(t*freq, 1800, 3600); age < 42 {
		x = travel(age, 42, s.w, 38)
		s.art(x, 12+wave(age*.4, 1), blue, "                   \\ | /", "                    .|.________", "  \\  /    _________/           \\", "   ><____/                o     |", "  /  \\_________    ____________/", "               \\__/")
	}
	age := e.treasure.age(t*freq, 2700, 2700)
	x = s.w/2 - 4
	y = s.h - 4
	s.art(x, y, 33, ".-------.", "|===@===|", "|_______|")
	if age < 24 {
		s.art(x, y-2, gold, ".-------.", "|_______|", " *$*$$$* ")
		for j := 0; j < 6; j++ {
			s.put(x+j+wave(t+float64(j), 1), y-3-(int(age*3)+j*3)%10, gold, string("o$."[j%3]))
		}
	}
}
func easterDay(y int) time.Time {
	a, b, c := y%19, y/100, y%100
	h := (19*a + b - b/4 - (b-(b+8)/25+1)/3 + 15) % 30
	l := (32 + 2*(b%4) + 2*(c/4) - h - c%4) % 7
	n := h + l - 7*((a+11*h+22*l)/451) + 114
	return time.Date(y, time.Month(n/31), n%31+1, 0, 0, 0, 0, time.UTC)
}
func (s screen) skyEvents(t float64, e *extras, now time.Time) {
	u := e.ufo.age(t, 7200, 14400)
	b := e.balloon.age(t, 1200, 2400)
	z := e.zeppelin.age(t, 1800, 1800)
	switch {
	case u < 26:
		x := travel(u, 26, s.w, 16)
		s.art(x, 5, green, "    .---.", " __/_____\\__", "(o_o_o_o_o_o)")
		if u > 8 && u < 18 {
			for j := 0; j < 7; j++ {
				s.put(x+6-j, 8+j, cyan, "/"+strings.Repeat(" ", j*2)+"\\")
			}
		}
	case b < 46:
		s.art(travel(b, 46, s.w, 10), 5+wave(b*.4, 1), red, " .---.", "( | | )", " \\___/", "  [_]")
	case z < 38:
		s.art(travel(z, 38, s.w, 22), 6, cyan, "   .------------.", "|= (  AIRSHIP    )", "    '---[__]----'")
	}
	if now.IsZero() {
		return
	}
	m, d := now.Month(), now.Day()
	days := int(time.Date(now.Year(), m, d, 0, 0, 0, 0, time.UTC).Sub(easterDay(now.Year())).Hours() / 24)
	x := travel(t, 40, s.w, 14)
	if math.Mod(t, 180) < 40 {
		if days >= -2 && days <= 1 {
			s.art(x, 6+wave(t*4, 1), white, "(\\_/)", "(o.o)", "> o <")
		}
		if m == 10 && d >= 25 {
			s.art(x, 6+wave(t, 1), white, " .-. ", "(o o)", "/ ~ \\", "vvvvv")
		}
	}
	if (m == 12 && d >= 30 || m == 1 && d <= 2) && math.Mod(t, 60) < 15 {
		r := int(t*4) % 6
		for j := 0; j < 12; j++ {
			a := float64(j) * math.Pi / 6
			s.put(s.w/2+wave(a, 2*r), 10+wave(a+math.Pi/2, r), lights[j%5], "*")
		}
	}
}
