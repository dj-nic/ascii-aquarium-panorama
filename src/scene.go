package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"time"
	_ "time/tzdata"
)

func grid(scale int) (int, int) {
	if scale == 200 {
		return 120, 33
	}
	return 160, 45
}

var berlin = func() *time.Location {
	z, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		panic(err)
	}
	return z
}()

type Weather struct {
	Valid                      bool
	Code                       int
	Temp, Wind, Rain, Min, Max float64
	Sunrise, Sunset            int64
}

func (w Weather) light(now time.Time) int {
	if now.IsZero() {
		return 1
	}
	if !w.Valid || w.Sunrise == 0 {
		if now.Hour() < 6 || now.Hour() >= 21 {
			return 3
		}
		if now.Hour() < 8 || now.Hour() >= 18 {
			return 2
		}
		return 1
	}
	n := now.Unix()
	if n < w.Sunrise-1800 || n > w.Sunset+1800 {
		return 3
	}
	if n < w.Sunrise+1800 || n > w.Sunset-1800 {
		return 2
	}
	return 1
}
func (w Weather) kind() string {
	switch {
	case w.Code >= 95:
		return "Gewitter"
	case w.Code >= 85 || w.Code >= 71 && w.Code <= 77:
		return "Schnee"
	case w.Code >= 51:
		return "Regen"
	case w.Code >= 45:
		return "Nebel"
	case w.Code >= 2:
		return "Bewoelkt"
	default:
		return "Klar"
	}
}
func (s screen) info(now time.Time, w Weather, t float64, x int) {
	if now.IsZero() {
		return
	}
	if !w.Valid || now.Second() < 45 {
		s.clock(now, x)
		return
	}

	for y := 0; y < 4; y++ {
		s.put(x, y, white, strings.Repeat(" ", 38))
	}
	icon := []string{"   .--.", " _(    )_", "(________)"}
	c := cyan
	switch w.kind() {
	case "Klar":
		icon = []string{"  \\ | /", " -- O --", "  / | \\"}
		c = gold
		if w.light(now) == 3 {
			icon = []string{"   .-.", "  ( (", "   '-'"}
			c = white
		}
	case "Nebel":
		icon = []string{" -------", "  -------", " -------"}
	case "Schnee":
		icon = []string{"   \\|/", "  --*--", "   /|\\"}
		c = white
	case "Gewitter":
		icon[2] = "  /_/ /_/"
		c = gold
	case "Regen":
		icon[2] = " / / / /"
	}
	for i, line := range icon {
		s.put(x+int(t*2)%2, i, c, line)
	}
	s.put(x+11, 0, white, "OLDENBURG")
	if now.Second() < 53 {
		s.put(x+11, 1, gold, fmt.Sprintf("%.0f C  %s", w.Temp, w.kind()))
		s.put(x+11, 2, cyan, fmt.Sprintf("Regen %.0f%%", w.Rain))
	} else {
		s.put(x+11, 1, cyan, fmt.Sprintf("Wind %.0f km/h", w.Wind))
		s.put(x+11, 2, white, fmt.Sprintf("Min %.0f / Max %.0f C", w.Min, w.Max))
	}
	s.put(x+11, 3, dim, "Prognose  Open-Meteo")
}

func (s screen) decor(now time.Time, t float64, w Weather, air bool) {
	bottom := s.waterline()
	if air {
		bottom = s.h - 5
	}
	kind := w.kind()
	light := w.light(now)
	if !air && w.Valid {
		if kind == "Klar" {
			sky := []string{"", "\\ | /", " .-. ", " ( ' "}
			s.put(s.w*4/5, 5, gold, sky[light])
			if light == 1 {
				s.put(s.w*4/5, 6, gold, "- O -")
				s.put(s.w*4/5, 7, gold, "/ | \\")
			}
		} else {
			for i := 0; i < s.w; i += 56 {
				s.put((i+int(t*(1+w.Wind/10)))%(s.w+15)-15, 5, white, "_(  '---. )_")
			}
		}
	}
	if kind == "Nebel" {
		for i, p := range s.pixels {
			if i/s.w >= 5 && p.char != 0 {
				s.pixels[i].color = dim
			}
		}
	}
	for i := 0; i < s.w*(bottom-5)/26; i++ {
		x := (i*37 + int(t*w.Wind/6)) % s.w
		y := 5 + (i*19+int(t*(5+float64(i%6))))%(bottom-5)
		switch kind {
		case "Regen", "Gewitter":
			s.put(x, y, 34, "/")
		case "Schnee":
			s.put(x, 5+(i*7+int(t*1.6))%(bottom-5), white, "*")
		case "Nebel":
			s.put(x, y, dim, "--")
		}
	}
	if kind == "Gewitter" && int(t*4)%41 == 0 {
		s.put(s.w/3, 6, gold, "_/")
		s.put(s.w/3-1, 7, white, "/")
	}
	if now.IsZero() || s.winter {
		return
	}
	for i := 0; i < s.w; i += 48 {
		x := i + int(2*math.Sin(t*(1+w.Wind/25)))
		switch {
		case now.Month() <= 5:
			s.put(x+7, bottom-2, pink, "*o*")
			s.put(x+8, bottom-1, green, "|")
			s.put(x+21, 6+int(t)%2, gold, []string{"><", "\\/"}[int(t*3)%2])
		case now.Month() <= 8:
			if !air {
				bx := (i+int(t*3))%(s.w+10) - 10
				s.put(bx+3, 7, white, "|\\")
				s.put(bx+3, 8, white, "|_\\")
				s.put(bx, 9, cyan, "\\______/")
			} else {
				s.put(x+25, bottom-1, green, "^^^ ^^^")
			}
		default:
			for j := 0; j < 6; j++ {
				s.put(x+j*7, 5+(j*13+int(t*2))%(bottom-5), []int{33, red, gold}[j%3], "~")
			}
		}
	}
}

type Scene struct {
	closingAt  time.Time
	options    Request
	extras     extras
	tank       aquarium
	flight     flight
	lastWidth  int
	wasAirport bool
	transition float64
	old        []cell
	data       feed
	lastRead   int64
	trip       int
	selected   feed
	shown      map[string]time.Time
}

func (a *Scene) draw(n int, t float64, now time.Time, w Weather) screen {
	winter := !now.IsZero() && (now.Month() == 12 || now.Month() <= 2)
	width, height := grid(a.options.Scale)
	s := screen{width * n, height, make([]cell, width*n*height), winter}
	if !now.IsZero() && a.options.ClosingSeconds > 0 && a.options.ClosingSeconds <= 120 {
		a.closingAt = now.Add(time.Duration(a.options.ClosingSeconds) * time.Second)
		for i := 0; i < n; i++ {
			s.closing(now, i*width, width, a.options)
			s.warning(i*width, width, a.options.Warning)
		}
		return s
	}
	// Allow the TV to enter standby without flashing the aquarium first.
	if !a.closingAt.IsZero() && !now.Before(a.closingAt) && now.Sub(a.closingAt) < 10*time.Second {
		return s
	}
	a.closingAt = time.Time{}
	if !now.IsZero() && a.options.Morning {
		for i := 0; i < n; i++ {
			s.morning(now, i*width, width, w)
			s.warning(i*width, width, a.options.Warning)
		}
		return s
	}
	start, end := a.options.AirportStart, a.options.Close
	if end == 0 {
		start, end = 720, 960
	}
	minute := now.Hour()*60 + now.Minute()
	air := (!now.IsZero() && minute >= start && minute < end && a.options.Mode != "aquarium") || a.options.Mode == "airport"
	rate := a.options.Speed
	if rate <= 0 {
		rate = 1.3
	}
	freq := a.options.Events
	if freq <= 0 {
		freq = 1
	}
	population := s.population()
	if a.options.Fish > 0 {
		population = n * a.options.Fish
	}
	if a.lastWidth != s.w || len(a.tank.fish) != population {
		if a.lastWidth == 0 {
			a.tank.rng = rand.New(rand.NewSource(time.Now().UnixNano()))
			a.tank.reset(s, t*rate)
			for len(a.tank.fish) < population {
				a.tank.fish = append(a.tank.fish, a.tank.spawn(s, len(a.tank.fish)))
			}
			a.tank.fish = a.tank.fish[:population]
			for i := range a.tank.fish {
				a.tank.fish[i].x = a.tank.rng.Float64() * float64(s.w)
			}
			a.flight = flight{next: t*rate + 6}
		} else {
			keep := a.tank.fish[:0]
			for _, fish := range a.tank.fish {
				if fish.x < float64(s.w) && len(keep) < population {
					keep = append(keep, fish)
				}
			}
			a.tank.fish = keep
			for len(a.tank.fish) < population {
				fish := a.tank.spawn(s, len(a.tank.fish))
				start := min(a.lastWidth, s.w-width)
				fish.x = float64(start) + a.tank.rng.Float64()*float64(s.w-start)
				a.tank.fish = append(a.tank.fish, fish)
			}
		}
		a.old = nil
		a.lastWidth = s.w
	}
	if air {
		if now.Unix()/5 != a.lastRead/5 || !a.wasAirport {
			a.lastRead = now.Unix()
			if f, err := os.Open("/run/aquawall/flights.json"); err == nil {
				next := readReports(f, now)
				f.Close()
				if len(next.list) > 0 || len(a.data.list) == 0 {
					a.data = next
				}
			} else {
				a.data = feed{status: "Flugplan"}
			}
		}
		idx := int(t / duration)
		if a.trip != idx+1 || !a.wasAirport {
			a.trip = idx + 1
			a.selected = a.nextFlight(idx, now)
		}
		s.runway(airport{index: idx, elapsed: math.Mod(t, duration), time: t, data: a.selected}, now, w)
	} else {
		speed := t * rate
		for x := 0; x < s.w; x++ {
			if winter {
				y := int(1 - math.Cos(float64(x)*math.Pi/10))
				s.put(x, y, 32, "-")
				if x%4 == 2 {
					s.put(x, y, lights[(x/4+int(t*2))%5], "O")
				}
			}
			s.put(x, s.waterline(), blue, string("~~-~_~"[(x+int(t*(2+w.Wind/8)))%6]))
			s.put(x, s.h-1, white, string("_.-.__"[(x+x/7)%6]))
		}
		for x := 3; x < s.w; x += 17 {
			for j := 0; j < 4; j++ {
				s.put(x+int(math.Round(math.Sin(t*(1+w.Wind/20)+float64(x+j)))), s.h-2-j, 32, string(")(})"[j]))
			}
		}
		s.decor(now, t, w, false)
		if winter {
			s.tree(s.w*3/4, int(t*2))
		}
		if a.wasAirport {
			a.tank.last = speed
		}
		s.reef(t, w, now)
		s.school(t, sharkX(s, t))
		a.tank.advance(s, speed)
		a.tank.paint(s, speed)
		s.visitors(t, &a.extras, freq)
		a.flight.update(speed)
		if !winter && a.flight.kind != 0 {
			a.flight.kind = 'l'
		}
		s.fly(a.flight, speed)
	}
	s.skyEvents(t*freq, &a.extras, now)
	s.atmosphere(t, w, now, air)
	if w.light(now) != 1 {
		for i, p := range s.pixels {
			if p.color >= 90 && i/s.w >= 5 && (w.light(now) == 3 || i%2 == 0) {
				s.pixels[i].color -= 60
			}
		}
	}
	if n > 1 {
		s.giant(t, freq, width, air, &a.extras)
	}
	if air != a.wasAirport {
		a.transition = t
		a.wasAirport = air
	}
	elapsed := t - a.transition
	if air && len(a.old) == len(s.pixels) && elapsed >= 0 && elapsed < 10 {
		s.drain(a.old, elapsed)
	} else if air {
		a.old = nil
	} else {
		a.old = append(a.old[:0], s.pixels...)
	}
	for i := 0; i < n; i++ {
		x := i*width + (width-38)/2
		if i == 0 {
			x = 1
		} else if i == n-1 {
			x = i*width + width - 39
		}
		if winter && (i == 0 || i == n-1) {
			center := i*width + width/2
			s.center(center, 1, gold, " Frohe Weihnachten! ")
			if air {
				s.center(center, 2, green, " *   *   *   *   * ")
			}
		}
		s.info(now, w, t, x+int(t/90)%3-1)
		s.warning(i*width, width, a.options.Warning)
	}
	return s
}
func (s screen) packed() []byte {
	data := make([]byte, len(s.pixels)*2)
	for i, c := range s.pixels {
		if c.char != 0 && c.char != ' ' {
			data[2*i] = c.char
			data[2*i+1] = byte(c.color)
		}
	}
	return data
}
