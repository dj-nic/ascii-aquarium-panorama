package main

import (
	"math"
	"strings"
)

func tailCode(title string) string {
	if strings.HasPrefix(title, "Lufthansa") {
		return "LH"
	}
	switch title {
	case "BAW":
		return "BA"
	case "AFR":
		return "AF"
	case "KLM":
		return "KL"
	case "UAE":
		return "EK"
	case "UAL":
		return "UA"
	}
	return title[:2]
}
func tailColor(title string) int {
	for _, paint := range group {
		if paint.name == title {
			return paint.tail
		}
	}
	switch tailCode(title) {
	case "LH", "BA", "UA":
		return blue
	case "KL":
		return cyan
	case "EK", "AF":
		return red
	}
	return []int{green, pink, cyan, gold}[int(title[0])%4]
}
func (s screen) backdrop(t float64, y int) {
	theme := int(t/360) % 4
	for x := 0; x < s.w; x += 60 {
		switch theme {
		case 0:
			s.put(x+24, y-5, cyan, "[ GATE A ]=======[ ]")
			s.put(x+27, y-4, white, "||          ||")
		case 1:
			s.put(x+20, y-5, gold, "+---- CARGO ----+")
			s.put(x+20, y-4, white, "|[X][X] [X] [X] |")
		case 2:
			s.put(x+16, y-6, dim, "      ______________")
			s.put(x+16, y-5, white, " ____/  TECHNIK  04 \\____")
			for k := 1; k < 5; k++ {
				s.put(x+16, y-k, dim, "|///|                 |//|")
			}
		case 3:
			for j := 0; j < 6; j++ {
				h := 4 + (x/60+j*7)%6
				u := x + 9*j
				s.put(u, y-h, blue, ".----.")
				for i := 1; i < h; i++ {
					c := dim
					if (i+j)%3 == 0 {
						c = gold
					}
					s.put(u, y-i, c, "|: ::|")
				}
			}
		}
	}
	x := s.w/7 + 14
	s.put(x, y-9, green, []string{"( ))", " |) ", " || ", " (| ", "(( )", " (| ", " || ", " |) "}[int(t*4)%8])
	for i := 4; i < 9; i++ {
		s.put(x+1, y-i, dim, "||")
	}
}
func (s screen) traffic(t float64, kind string) {
	vehicles := []string{"[X]-[X]-[X]-[=]\\", "[o o o o BUS]\\", "( FUEL )-[=]\\", "[TUG]>", "[FOLLOW ME]\\", "[BAG]-[BAG]-[=]\\", "[o o o BUS]\\", "[112]==[FIRE]\\"}
	period := float64(s.w+26) / 9
	i := int(t/period) % len(vehicles)
	if kind == "Schnee" {
		vehicles[0] = "[PFLUG]=>"
		vehicles[2] = "[ENTEISER]--/"
	}
	v := vehicles[i]
	x := int(math.Mod(t, period)*9) - len(v)
	color := []int{gold, cyan, white, green, gold, gold, cyan, red}[i]
	s.put(x, s.h-2, color, v)
	s.put(x, s.h-1, dim, " o"+strings.Repeat(" ", len(v)-4)+"o ")
	if i == 4 && int(t*3)%2 == 0 {
		s.put(x+5, s.h-3, gold, "*")
	}
}
