// SPDX-License-Identifier: GPL-2.0-or-later
// Fischgrafiken und Bewegung nach Asciiquarium von Kirk Baucom.
// Copyright (C) 2003 Kirk Baucom (kbaucom@schizoid.com)
// ASCII art: Joan Stark. Weitere Fischmotive: Claudio Matsuoka.
// http://robobunny.com/projects/asciiquarium
// 15.12.2026: Go-Port der Fischanimation mit reduzierter Anzahl, Weihnachtsdekoration,
// Flügen, Uhr und Windows-Unterstützung. Lizenztext in COPYING.

// Panorama-Anpassung: saisonale Dekoration, gemeinsame Zeichenfläche.
package main

import (
	"math"
	"math/rand"
	"strings"
	"time"
)

const dim = 90
const (
	red   = 91
	green = 92
	gold  = 93
	blue  = 94
	pink  = 95
	cyan  = 96
	white = 97
)

var lights = [...]int{red, gold, green, cyan, pink}

type cell struct {
	char  byte
	color int
}

type screen struct {
	w, h   int
	pixels []cell
	winter bool
}

func (s screen) put(x, y, color int, art string) {
	if y < 0 || y >= s.h {
		return
	}
	for i := 0; i < len(art); i++ {
		if x+i >= 0 && x+i < s.w {
			s.pixels[y*s.w+x+i] = cell{art[i], color}
		}
	}
}

func (s screen) tree(x, tick int) {
	base := s.h - 2
	s.put(x, base, 33, "|")
	for i, r := range []int{1, 2, 1, 2, 3, 2, 3, 4} {
		y := base - 8 + i
		s.put(x-r, y, green, "/"+strings.Repeat("^", 2*r-1)+"\\")
		for j := 1 - r + i%2; j < r; j += 3 {
			s.put(x+j, y, lights[(tick+i+j+5)%5], "o")
		}
	}
	s.put(x, base-9, gold, string("*+"[tick%2]))
	for i, dx := range []int{-6, 2} {
		s.put(x+dx, base-1, gold, " >o< ")
		s.put(x+dx, base, []int{red, pink}[i], "[=|=]")
		s.put(x+dx+2, base, gold, "|")
	}
}

// Originale ASCII-Motive mit Farbmasken. Auf jede Rechtsansicht folgt die Linksansicht.
type fishRow struct {
	shape, mask string
}

type fishArt struct {
	width int
	rows  []fishRow
}

var originalFish = [...]fishArt{
	{6, []fishRow{
		{"   \\", "   1"},
		{"  / \\", "  1 1"},
		{">=_('>", "663745"},
		{"  \\_/", "  111"},
		{"   /", "   3"},
	}},
	{6, []fishRow{
		{"  /", "  2"},
		{" / \\", " 111"},
		{"<')_=<", "547366"},
		{" \\_/", " 111"},
		{"  \\", "  3"},
	}},
	{10, []fishRow{
		{"     ,", "     2"},
		{"     }\\", "     22"},
		{"\\  .'  `\\", "6  11  11"},
		{"}}<   ( 6>", "661   7 45"},
		{"/  `,  .'", "6  11  11"},
		{"     }/", "     33"},
		{"     '", "     3"},
	}},
	{10, []fishRow{
		{"    ,", "    2"},
		{"   /{", "   22"},
		{" /'  `.  /", " 11  11  6"},
		{"<6 )   >{{", "54 7   166"},
		{" `.  ,'  \\", " 11  11  6"},
		{"   \\{", "   33"},
		{"    `", "    3"},
	}},
	{23, []fishRow{
		{"            \\'`.", "            1111"},
		{"             )  \\", "             1  1"},
		{"(`.??????_.-`' ' '`-.", "111      11111 1 1111"},
		{" \\ `.??.`        (o) \\_", " 1 11  11        141 11"},
		{"  >  ><     (((       (", "  1  11     777       5"},
		{" / .`??`._      /_|  /'", " 1 11  111      333  11"},
		{"(.`???????`-. _  _.-`", "111       111 1  1111"},
		{"            /__/'", "            11111"},
	}},
	{23, []fishRow{
		{"       .'`/", "       1111"},
		{"      /  (", "      1  1"},
		{"  .-'` ` `'-._??????.')", "  1111 1 11111      111"},
		{"_/ (o)        '.??.' /", "11 141        11  11 1"},
		{")       )))     ><  <", "5       777     11  1"},
		{"`\\  |_\\      _.'??'. \\", "11  333      111  11 1"},
		{"  '-._  _ .-'???????'.)", "  1111  1 111       111"},
		{"      `\\__\\", "      11111"},
	}},
	{16, []fishRow{
		{"       ,--,_", "       22222"},
		{"__    _\\.---'-.", "66    121111211"},
		{"\\ '.-\"     // o\\", "6 6111     77 41"},
		{"/_.'-._    \\\\  /", "6661111    77  1"},
		{"       `\"--(/\"`", "       11113311"},
	}},
	{16, []fishRow{
		{"    _,--,", "    22222"},
		{" .-'---./_    __", " 112111121    66"},
		{"/o \\\\     \"-.' /", "14 77     1116 6"},
		{"\\  //    _.-'._\\", "1  77    1111666"},
		{" `\"\\)--\"`", " 11331111"},
	}},
	{14, []fishRow{
		{"       \\", "       2"},
		{"     ...\\..,", "     1112111"},
		{"\\  /'       \\", "6  11       1"},
		{" >=     (  ' >", " 66     7  4 5"},
		{"/  \\      / /", "6  1      3 1"},
		{"    `\"'\"'/''", "    11111311"},
	}},
	{14, []fishRow{
		{"      /", "      2"},
		{"  ,../...", "  1112111"},
		{" /       '\\  /", " 1       11  6"},
		{"< '  )     =<", "5 4  7     66"},
		{" \\ \\      /  \\", " 1 3      1  6"},
		{"  `'\\'\"'\"'", "  11311111"},
	}},
	{7, []fishRow{
		{"    \\", "    2"},
		{"\\ /--\\", "6 1111"},
		{">=  (o>", "66  745"},
		{"/ \\__/", "6 1111"},
		{"    /", "    3"},
	}},
	{7, []fishRow{
		{"  /", "  2"},
		{" /--\\ /", " 1111 6"},
		{"<o)  =<", "547  66"},
		{" \\__/ \\", " 1111 6"},
		{"  \\", "  3"},
	}},
	{16, []fishRow{
		{"       \\:.", "       222"},
		{"\\;,   ,;\\\\\\,,", "666   1122211"},
		{"  \\\\\\;;:::::::o", "  6661111111114"},
		{"  ///;;::::::::<", "  66611111111115"},
		{" /;` ``/////``", " 666 113333311"},
	}},
	{16, []fishRow{
		{"      .:/", "      222"},
		{"   ,,///;,   ,;/", "   1122211   666"},
		{" o:::::::;;///", " 4111111111666"},
		{">::::::::;;\\\\\\", "51111111111666"},
		{"  ''\\\\\\\\\\'' ';\\", "  113333311 666"},
	}},
	{5, []fishRow{
		{"  __", "  11"},
		{"><_'>", "61145"},
		{"   '", "   3"},
	}},
	{5, []fishRow{
		{" __", " 11"},
		{"<'_><", "54116"},
		{" `", " 3"},
	}},
	{9, []fishRow{
		{"   ..\\,", "   1121"},
		{">='   ('>", "661   745"},
		{"  '''/''", "  111311"},
	}},
	{9, []fishRow{
		{"  ,/..", "  1211"},
		{"<')   `=<", "547   166"},
		{" ``\\```", " 113111"},
	}},
	{6, []fishRow{
		{"   \\", "   2"},
		{"  / \\", "  1 1"},
		{">=_('>", "661745"},
		{"  \\_/", "  111"},
		{"   /", "   3"},
	}},
	{6, []fishRow{
		{"  /", "  2"},
		{" / \\", " 1 1"},
		{"<')_=<", "547166"},
		{" \\_/", " 111"},
		{"  \\", "  3"},
	}},
	{5, []fishRow{
		{"  ,\\", "  12"},
		{">=('>", "66745"},
		{"  '/", "  13"},
	}},
	{5, []fishRow{
		{" /,", " 21"},
		{"<')=<", "54766"},
		{" \\`", " 31"},
	}},
	{5, []fishRow{
		{"  __", "  11"},
		{"\\/ o\\", "61 41"},
		{"/\\__/", "61111"},
	}},
	{5, []fishRow{
		{" __", " 11"},
		{"/o \\/", "14 16"},
		{"\\__/\\", "11116"},
	}},
}

type swimmer struct {
	art         *fishArt
	x, velocity float64
	y, depth    int
	colors      [8]int
	hat         bool
}

type bubble struct {
	x       int
	y, born float64
}

type aquarium struct {
	rng     *rand.Rand
	fish    []swimmer
	bubbles []bubble
	last    float64
}

const maxFish = 12

func (s screen) waterline() int {
	if s.h >= 23 {
		return 10
	}
	return 4
}

func (s screen) population() int {
	if s.w < 31 || s.h < 13 {
		return 0
	}
	count := 1 + s.w*(s.h-s.waterline()-2)/800
	if count > maxFish*s.w/120 {
		return maxFish * s.w / 120
	}
	return count
}

// Wie in Asciiquarium werden Motiv, Richtung, Tiefe und Tempo erst
// nach dem Verlassen des Bildes neu bestimmt. Keine festen Bahnen.
func (a *aquarium) spawn(s screen, slot int) swimmer {
	r := a.rng
	top := s.waterline() + 1
	bottom := s.h - 1
	var f swimmer
	for {
		index := 8 + r.Intn(16)
		if r.Intn(4) == 0 {
			index = r.Intn(8)
		}
		f.art = &originalFish[index]
		if s.h == 45 {
			f.art = &fineFish[index]
		}
		if len(f.art.rows) > bottom-top {
			continue
		}
		// 0,25 bis 2,25 Zeichen pro ursprünglichem 100-ms-Schritt.
		f.velocity = 2.5 + 20*r.Float64()
		if s.h == 45 {
			f.velocity *= 4.0 / 3
		}
		f.x = float64(1 - f.art.width)
		if index%2 == 1 {
			f.x = float64(s.w - 2)
			f.velocity = -f.velocity
		}
		break
	}
	f.depth = 2
	if f.art.width >= 14 {
		f.depth = 0
		f.velocity *= 1.15
	} else if f.art.width >= 7 {
		f.depth = 1
	} else {
		f.velocity *= 0.80
	}
	palette := [...]int{36, cyan, 31, red, 33, gold, 34, blue, 32, green, 35, pink}
	for i := range f.colors {
		f.colors[i] = palette[r.Intn(len(palette))]
	}
	f.colors[4] = white
	for i, c := range f.colors {
		if f.depth == 2 && c >= 90 {
			f.colors[i] -= 60
		}
		if f.depth == 0 && c < 90 {
			f.colors[i] += 60
		}
	}
	f.hat = r.Intn(4) == 0 && len(f.art.rows)+2 <= bottom-top
	if f.hat && s.winter {
		top += 2
	}
	// Zufällige Höhe mit Abstand zu anderen Fischen, vor allem am Eintritt.
	best := -1
	for attempt := 0; attempt < 12; attempt++ {
		y := top + r.Intn(bottom-top-len(f.art.rows)+1)
		score := 0
		for i, other := range a.fish {
			if i == slot {
				continue
			}
			if y >= other.y+len(other.art.rows)+1 || other.y >= y+len(f.art.rows)+1 {
				score += 3
			} else if math.Abs(f.x-other.x) > float64(f.art.width+other.art.width) {
				score++
			}
		}
		if score > best {
			f.y, best = y, score
		}
	}
	return f
}

func (a *aquarium) reset(s screen, t float64) {
	a.last = t
	a.fish = a.fish[:0]
	a.bubbles = a.bubbles[:0]
	for len(a.fish) < s.population() {
		a.fish = append(a.fish, a.spawn(s, len(a.fish)))
	}
}

func (a *aquarium) advance(s screen, t float64) {
	dt := t - a.last
	if dt <= 0 {
		return
	}
	a.last = t
	alive := a.bubbles[:0]
	for _, b := range a.bubbles {
		b.y -= 10 * dt
		if int(b.y) > s.waterline() {
			alive = append(alive, b)
		}
	}
	a.bubbles = alive
	for i := range a.fish {
		f := &a.fish[i]
		f.x += f.velocity * dt
		x := int(math.Round(f.x))
		if x >= s.w || x+f.art.width <= 0 {
			*f = a.spawn(s, i)
			continue
		}
		// Zwei Prozent pro 100 ms, unabhängig von der Bildrate.
		if a.rng.Float64() < 1-math.Pow(0.98, 10*dt) {
			if f.velocity > 0 {
				x += f.art.width
			} else {
				x--
			}
			if x >= 0 && x < s.w {
				a.bubbles = append(a.bubbles, bubble{x, float64(f.y + len(f.art.rows)/2), t})
			}
		}
	}
}

func (a *aquarium) paint(s screen, t float64) {
	for _, b := range a.bubbles {
		frame := int((t - b.born) * 10)
		if frame > 2 {
			frame = 2
		}
		s.put(b.x, int(b.y), cyan, string(".oO"[frame]))
	}
	for depth := 2; depth >= 0; depth-- {
		for _, f := range a.fish {
			if f.depth != depth {
				continue
			}
			x := int(math.Round(f.x))
			if f.depth > 0 && absInt(x-sharkX(s, t/1.3)) < 30 {
				x += wave(t*6, 2)
			}
			for j, row := range f.art.rows {
				for k := 0; k < len(row.shape); k++ {
					if row.shape[k] == '?' {
						continue
					}
					if row.mask[k] == ' ' {
						if k >= strings.IndexFunc(row.mask, func(r rune) bool { return r != ' ' }) && k < len(strings.TrimRight(row.mask, " ")) {
							s.put(x+k, f.y+j, white, " ")
						}
						continue
					}
					s.put(x+k, f.y+j, f.colors[row.mask[k]-'0'], row.shape[k:k+1])
				}
			}
			if f.hat && s.winter {
				h := x + f.art.width/2 - 2
				s.put(h, f.y-2, white, "*")
				s.put(h+1, f.y-2, red, "/\\")
				s.put(h, f.y-1, white, "====")
			}
		}
	}

}

// Die Flüge laufen auf der Animationszeit. Eine Pause hält auch die Pakete an.
type flight struct {
	kind        byte
	start, next float64
	number      int
}

func (f *flight) update(t float64) {
	if t >= f.next {
		f.kind = 's'
		if f.number%5 == 2 {
			f.kind = 'l'
		}
		f.number++
		f.start = t
		f.next = t + 36
	}
}

func flightHeight(age float64) int {
	return 4 + int(math.Round(0.5+0.49*math.Sin(age*1.8)))
}

func (s screen) fly(f flight, t float64) {
	age := t - f.start
	if f.kind == 0 || age > 23 {
		return
	}
	y := flightHeight(age)
	if f.kind == 's' {
		x := int(age*float64(s.w+45)/11) - 45
		for i := 0; i < 5; i++ {
			s.put(x-2*i, y+3+i%2, gold, string(".*+"[(i+int(t*6))%3]))
		}
		s.put(x+7, y, red, "*/\\")
		s.put(x+6, y+1, white, "(o.o)")
		s.put(x+1, y+2, red, "(_)_/###\\_  /")
		s.put(x+6, y+2, white, "www")
		s.put(x, y+3, red, "\\___________/")
		s.put(x, y+4, gold, "==|=======|===J")
		s.put(x+12, y+2, gold, "----")
		for i := 0; i < 2; i++ {
			d := x + 16 + 13*i
			s.put(d+6, y, gold, "\\|/|/")
			s.put(d+6, y+1, 33, "(o  )")
			s.put(d+11, y+1, red, "o")
			s.put(d, y+2, 33, "~(____)/")
			if i == 0 {
				s.put(d+8, y+2, gold, "-----")
			}
			s.put(d+1, y+3, gold, []string{"/ /  \\ \\", "\\ \\  / /"}[(int(t*5)+i)%2])
		}
		return
	}
	x := int(age*float64(s.w+37)/9) - 37
	s.put(x, y, blue, "|\\")
	s.put(x, y+1, blue, "|LH\\________________________")
	s.put(x, y+2, white, " \\  Lufthansa Cargo    [] [] \\")
	s.put(x, y+3, white, "  '----------._____.---------->")
	s.put(x+10, y+4, blue, " __/___/ (o)")
	s.put(x+1, y+1, gold, "LH")
	// Ausklinken, sobald die Ladeluke die jeweilige Abwurfposition erreicht.
	if !s.winter {
		return
	}
	for i := 0; i < 5; i++ {
		target := (2*i + 1) * s.w / 10
		release := float64(target+30) * 9 / float64(s.w+37)
		dt := age - release
		if dt < 0 || dt > 12 {
			continue
		}
		top := flightHeight(release) + 5
		fall := math.Min(1, dt/4)
		py := top + int(float64(s.h-2-top)*fall*fall)
		px := target + int(2*math.Sin(dt*2+float64(i))*(1-fall))
		s.put(px-1, py-1, gold, ">o<")
		s.put(px-2, py, lights[i], "[=|=]")
		s.put(px, py, gold, "|")
	}
}

var digits = [...]string{
	" _ | ||_|", "     |  |", " _  _||_ ", " _  _| _|", "   |_|  |",
	" _ |_  _|", " _ |_ |_|", " _   |  |", " _ |_||_|", " _ |_| _|",
}

func (s screen) clock(now time.Time, x int) {
	clock := now.Format("15:04:05")
	date := now.Format("02.01.2006")
	width := 27
	if s.w < 72 {
		width = 12
	}
	x += 5
	for row := 0; row < 4; row++ {
		s.put(x-1, row, white, strings.Repeat(" ", width+1))
	}
	if width == 12 {
		s.put(x+2, 1, white, clock)
		s.put(x+1, 2, cyan, date)
	} else {
		s.put(x+(width-len(date))/2, 3, cyan, date)
		for _, c := range clock {
			if c == ':' {
				s.put(x, 1, gold, ".")
				s.put(x, 2, gold, ".")
				x += 2
				continue
			}
			d := digits[c-'0']
			for r := 0; r < 3; r++ {
				s.put(x, r, white, d[3*r:3*r+3])
			}
			x += 4
		}
	}
}

// Jede Silhouette ist von links nach rechts gezeichnet. Schrift bleibt beim Wenden lesbar.
