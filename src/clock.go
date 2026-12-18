package main

import (
	"fmt"
	"strings"
	"time"
)

// Four columns per digit, with a one-column gap and narrower separators.
var clockFace = [10][5]string{
	{"####", "#  #", "#  #", "#  #", "####"},
	{"  # ", " ## ", "  # ", "  # ", " ###"},
	{"####", "   #", "####", "#   ", "####"},
	{"####", "   #", " ###", "   #", "####"},
	{"#  #", "#  #", "####", "   #", "   #"},
	{"####", "#   ", "####", "   #", "####"},
	{"####", "#   ", "####", "#  #", "####"},
	{"####", "   #", "  # ", " #  ", " #  "},
	{"####", "#  #", "####", "#  #", "####"},
	{"####", "#  #", "####", "   #", "####"},
}

func (s screen) timeFace(now time.Time, center, top, scale int) {
	x := center - 33*scale/2
	for _, c := range now.Format("15:04:05") {
		rows, col, step := [5]string{" ", "#", " ", "#", " "}, gold, 2
		if c != ':' {
			rows, col, step = clockFace[c-'0'], white, 5
		}
		for y, row := range rows {
			for j, ch := range row {
				if ch == ' ' {
					continue
				}
				for k := 0; k < scale; k++ {
					s.put(x+j*scale, top+y*scale+k, col, strings.Repeat("#", scale))
				}
			}
		}
		x += step * scale
	}
}

func (s screen) clock(now time.Time, x int) {
	for y := 0; y < 6; y++ {
		s.put(x, y, white, strings.Repeat(" ", 38))
	}
	s.timeFace(now, x+19, 0, 1)
	s.put(x+14, 5, cyan, now.Format("02.01.2006"))
}

func (s screen) closing(now time.Time, left, width int, r Request) {
	seconds := r.ClosingSeconds
	center, top := left+width/2, (s.h-26)/2
	s.timeFace(now, center, top, 3)
	label := fmt.Sprintf("Ende der Anzeigezeit um %s Uhr", now.Add(time.Duration(seconds)*time.Second).Format("15:04"))
	s.put(center-len(label)/2, top+17, cyan, label)
	countdown := fmt.Sprintf("Automatischer Standby in %02d:%02d", seconds/60, seconds%60)
	s.center(center, top+19, white, countdown)
	s.put(center-30, top+20, gold, strings.Repeat("=", (seconds+1)/2))
	s.center(center, top+22, gold, r.Farewell)
	if r.NextOpen != "" {
		s.center(center, top+24, white, "Wieder da am "+r.NextOpen)
	}
}

func (s screen) center(x, y, c int, label string) { s.put(x-len(label)/2, y, c, label) }

func (s screen) morning(now time.Time, left, width int, w Weather) {
	x, y := left+width/2, s.h/2
	day := [7]string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}
	s.center(x, y-12, gold, "*   G U T E N   M O R G E N   *")
	s.center(x, y-10, cyan, day[now.Weekday()]+", "+now.Format("02.01.2006"))
	s.timeFace(now, x, y-7, 2)
	if w.Valid {
		s.center(x, y+5, gold, fmt.Sprintf("OLDENBURG   /   %s   /   %.0f C", w.kind(), w.Temp))
		s.center(x, y+7, white, fmt.Sprintf("Heute   %.0f bis %.0f C    |    Regen jetzt %.0f %%    |    Wind %.0f km/h", w.Min, w.Max, w.Rain, w.Wind))
		s.center(x, y+9, cyan, "Prognose  Open-Meteo")
	} else {
		s.center(x, y+6, cyan, "Oldenburg   /   Wetterdaten noch nicht verfuegbar")
	}
}

func (s screen) warning(left, width int, w Warning) {
	if w.Level < 1 || w.Level > 4 || w.Event == "" {
		return
	}
	label := fmt.Sprintf(" DWD  |  Oldenburg  |  Stufe %d  |  %s  |  bis %s Uhr ", w.Level, w.Event, w.Until)
	if len(label) > width-2 {
		label = label[:width-2]
	}
	s.center(left+width/2, s.h-2, [5]int{0, 33, gold, red, pink}[w.Level], label)
}
