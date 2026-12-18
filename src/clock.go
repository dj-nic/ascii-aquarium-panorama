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

func (s screen) closing(now time.Time, left, width, seconds int) {
	center, top := left+width/2, (s.h-22)/2
	s.timeFace(now, center, top, 3)
	label := fmt.Sprintf("Ende der Anzeigezeit um %s Uhr", now.Add(time.Duration(seconds)*time.Second).Format("15:04"))
	s.put(center-len(label)/2, top+17, cyan, label)
	unit := "Sekunden"
	if seconds == 1 {
		unit = "Sekunde"
	}
	countdown := fmt.Sprintf("Automatischer Standby in %d %s", seconds, unit)
	s.put(center-len(countdown)/2, top+19, white, countdown)
	s.put(center-15, top+21, gold, strings.Repeat("=", seconds*2))
}
