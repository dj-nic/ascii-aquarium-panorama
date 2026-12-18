package main

import (
	"math"
	"strings"
)

// Use one continuous waterline across the full row. The airport is live above it.
func (s screen) drain(old []cell, t float64) {
	progress := t / 10
	height := (float64(s.h)+4)*progress - 2
	for x := 0; x < s.w; x++ {
		line := int(math.Floor(height + math.Sin(float64(x)/9+t*2) + .4*math.Cos(float64(x)/4-t)))
		for y := max(0, line); y < s.h; y++ {
			i := y*s.w + x
			if y == line {
				s.pixels[i] = cell{"~_~~-"[(x+int(t*8))%5], cyan}
			} else {
				s.pixels[i] = old[i]
			}
		}
	}
}

func (s screen) giant(t, freq float64, width int, air bool, e *extras) {
	timer := &e.blueWhale
	if air {
		timer = &e.jumbo
	}
	age := timer.age(t*freq, 1200, 2400) / freq
	length := width + width/3
	x := int(age*18) - length
	if x >= s.w || age < 0 {
		return
	}
	y := s.h/2 + wave(age*.25, 1)
	if air {
		y -= 2
	}
	for j := 0; j < length; j++ {
		u := float64(j) / float64(length)
		col := x + j
		if col < 0 || col >= s.w {
			continue
		}
		if air {
			// The 747 upper deck ends just behind the forward cabin.
			h := min(3, min(j/7, (length-j)/4))
			roof := h + max(0, min(2, (j-length*61/100)/3, (length-7-j)/3))
			for k := -roof; k <= h; k++ {
				mark, c := " ", white
				switch {
				case k == -roof:
					mark = "_"
				case k == h:
					mark, c = "=", 37
				case k == 2:
					mark, c = "-", blue
				case u > .91 && k == -2:
					mark, c = "#", gold
				case j%4 == 0 && (k == -4 || k == 0) && h >= 2:
					mark, c = "o", white
				}
				s.put(col, y+k, c, mark)
			}
		} else {
			// Tail flukes move around the narrow peduncle.
			h := int(7 * math.Sqrt(math.Max(0, 1-math.Pow((u-.62)/.38, 2))))
			h = max(h, 1+int(5*math.Max(0, 1-u*8)))
			offset := wave(age*1.6, int(3*math.Max(0, 1-u*3)))
			for k := -h; k <= h; k++ {
				mark, c := " ", blue
				switch {
				case k == -h:
					mark, c = "_", cyan
				case k == h:
					mark, c = "~", cyan
				case k >= 3 && j%3 == 0:
					mark, c = "/", 37
				case k < 0 && (j+7*k)%19 == 0:
					mark = "."
				}
				s.put(col, y+offset+k, c, mark)
			}
		}
	}
	if air {
		// Classic blue fin with a gold ASCII roundel and stylised bird.
		for r := 0; r < 8; r++ {
			s.put(x+3+r, y-10+r, blue, "/"+strings.Repeat("#", 14+2*r)+"\\")
		}
		s.art(x+10, y-9, gold,
			"    .------.   ",
			"  /   __    \\ ",
			" (   \\\\ '--.  )",
			" ( ---\\____> )",
			"  \\        /  ",
			"    '------'   ")
		s.put(x+length/4, y-1, white, " Boeing 747-8 ")
		s.put(x+length/4, y, blue, "  - LH -  ")
		label := x + length*3/4
		s.art(label-19, y-3, blue,
			"|   | | |-- --- | |  /\\  |\\ | /--  /\\ ",
			"|   | | |-   |  |-| /--\\ | \\| '-- /--\\",
			"|__ |_| |    |  | | |  | |  | __/ |  |")
		s.put(label-5, y+1, white, " Lufthansa ")
		for r := 0; r < 6; r++ {
			s.put(x+length/2-r*5, y+1+r, white, "/"+strings.Repeat("=", 29-r*4)+"\\")
		}
		for _, dx := range []int{-16, -4} {
			s.art(x+length/2+dx, y+5, blue, ".======.", "(______)")
		}
		s.put(x+length-7, y, red, "*")
	} else {
		s.put(x+length-21, y-1, white, "(o)")
		s.put(x+length-19, y+1, cyan, "\\______________/")
		s.art(x+length/2, y+2, blue, "   _______/", "  /     /", " /_____/")
		if math.Mod(age, 7) < 3 {
			s.art(x+length*3/4, y-11, cyan, " .  |  .", "  \\ | /", "   \\|/", "    |", "    |")
		}
	}
}
