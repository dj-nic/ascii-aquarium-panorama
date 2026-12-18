// Adaptiert aus lufthansa.go und lufthansa_xmas.go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"strings"
	"time"
)

type aircraft struct {
	model, title                 string
	width, labelX, labelY, gearX int
	rows                         []string
}

var fleet = []aircraft{
	{"Boeing 747-8", "Lufthansa", 46, 8, 2, 23, []string{
		"  __                       ______________",
		" |LH\\_____________________/ [] [] [] []  \\",
		" |___\\  Lufthansa   [] [] [] [] [] []  [==]\\",
		"  `-.________________\\       \\______________)>",
		"                (o)  \\_______\\  (o)",
		"                      (o)  (o)",
	}},
	{"Airbus A320neo", "Lufthansa", 30, 7, 2, 15, []string{
		"  __",
		" |LH\\______________________",
		" |___\\ Lufthansa  o o o [=]\\",
		"  '-._________\\     \\_______)>",
		"              \\_____\\",
		"               (o) (o)",
	}},
	{"Airbus A380", "Lufthansa", 46, 10, 3, 23, []string{
		"  ___",
		" |LH \\____________________________________",
		" |    \\  o o o o o o o o o o o o o o o o  \\",
		" |_____\\  Lufthansa  [] [] [] [] [] [] [==]\\",
		"  '-._________________\\       \\_____________)>",
		"                  (o)  \\_______\\ (o)",
		"                        (o) (o)",
	}},
	{"Boeing 777F", "Lufthansa Cargo", 38, 15, 2, 19, []string{
		"  ___",
		" |LH \\_____________________________",
		" |    \\ [===]  Lufthansa Cargo [==]\\",
		"  '-.___________\\       \\___________)>",
		"                 \\_______\\",
		"                  (O)  (O)",
	}},
	{"Airbus A350-900", "Lufthansa", 41, 9, 2, 20, []string{
		"   __",
		"  /LH\\_______________________________",
		" /____\\  Lufthansa  o o o o o o  [###]\\",
		"   '-._____________\\      \\____________)>",
		"                    \\______\\/",
		"                     (O) (O)",
	}},
	{"Boeing 787-9", "Lufthansa", 36, 9, 2, 18, []string{
		"   __",
		"  |LH\\___________________________",
		"  |___\\  Lufthansa  O O O O O [=]\\",
		"   '-.___________\\      \\_________)>",
		"                  \\______\\__",
		"                   (W) (W)",
	}},
	{"Airbus A340-600", "Lufthansa", 49, 7, 2, 24, []string{
		"  __",
		" |LH\\_________________________________________",
		" |___\\ Lufthansa  o o o o o o o o o o o o  [=]\\",
		"  '-.__________________\\      \\________________)>",
		"                   (o)  \\______\\ (o)",
		"                         (o) (o)",
	}},
}

func init() {
	fleet = append(fleet,
		aircraft{"Embraer 190", "Lufthansa", 26, 6, 2, 12, []string{" __", "|LH\\__________________", "|___\\ Lufthansa o o [=]\\", "  '--._______\\    \\_____)>", "             \\_____\\"}},
		aircraft{"Boeing 737", "Lufthansa", 32, 7, 2, 16, []string{"  _", " /LH\\______________________", "|____\\ Lufthansa [] [] [] [=]\\", "  '---.__________\\    \\_______)>", "          (o)     \\____\\"}})
}

const duration = 21.0

// Quelle: https://www.adsb.lol/docs/open-data/api (ODbL 1.0)
// https://opendatacommons.org/licenses/odbl/1-0/
// Fester Suchkreis um Frankfurt, 40 nautische Meilen. Keine Standortermittlung.
type report struct {
	example         bool
	Rate            *float64 `json:"baro_rate"`
	Geom            *float64 `json:"geom_rate"`
	Distance        *float64 `json:"dst"`
	Bearing         *float64 `json:"dir"`
	Route, Observed string
	Call            string      `json:"flight"`
	Type            string      `json:"t"`
	Alt             interface{} `json:"alt_baro"`
	Speed           *float64    `json:"gs"`
	Track           *float64    `json:"track"`
	Seen            *float64    `json:"seen_pos"`
	stamp           time.Time
}

type feed struct {
	waiting bool
	list    []report
	status  string
}

var callPattern = regexp.MustCompile("^[A-Z]{3}[0-9][A-Z0-9]{0,4}$")
var typePattern = regexp.MustCompile("^[A-Z0-9]{2,4}$")

func readReports(r io.Reader, now time.Time) feed {
	var payload struct {
		Now float64  `json:"now"`
		AC  []report `json:"ac"`
	}
	if json.NewDecoder(io.LimitReader(r, 4<<20)).Decode(&payload) != nil || payload.Now <= 0 {
		return feed{status: "Datenformat"}
	}
	if payload.Now > 1e11 {
		payload.Now /= 1000
	}
	stamp := time.Unix(int64(payload.Now), 0)
	if now.Sub(stamp) > 30*time.Minute || stamp.Sub(now) > time.Minute {
		return feed{status: "Daten zu alt"}
	}
	out := feed{status: "kein Signal"}
	for _, p := range payload.AC {
		p.Call = strings.TrimSpace(p.Call)
		if !callPattern.MatchString(p.Call) || p.Seen == nil || *p.Seen < 0 || *p.Seen > 60 {
			continue
		}
		p.stamp = stamp.Add(-time.Duration(*p.Seen * float64(time.Second)))
		if now.Sub(p.stamp) > 30*time.Minute {
			continue
		}
		if !typePattern.MatchString(p.Type) {
			p.Type = "----"
		}
		if p.airline().name == "" {
			continue
		}
		if !routePattern.MatchString(p.Route) {
			p.Route = ""
		}
		// Callsigns can be reused. Suppress conflicting route matches near FRA.
		if p.Observed == "" && p.Distance != nil && *p.Distance < 20 {
			if (strings.HasPrefix(p.Route, "FRA>") && p.vertical() < -700) || (strings.HasSuffix(p.Route, ">FRA") && p.vertical() > 700) {
				p.Route = ""
			}
		}
		if (p.Observed == "START" && !strings.HasPrefix(p.Route, "FRA>")) || (p.Observed == "LANDUNG" && !strings.HasSuffix(p.Route, ">FRA")) {
			p.Route = ""
		}
		out.list = append(out.list, p)
	}
	return out
}

func (p report) silhouette() aircraft {
	if strings.HasPrefix(p.Call, "GEC") {
		return fleet[3]
	}
	switch p.Type {
	case "E190", "E195", "CRJ9", "E170":
		return fleet[7]
	case "B738", "B38M", "B739":
		return fleet[8]
	case "B748", "B744":
		return fleet[0]
	case "A388":
		return fleet[2]
	case "A359", "A35K":
		return fleet[4]
	case "B789", "B788", "B78X":
		return fleet[5]
	case "A346", "A343":
		return fleet[6]
	}
	return fleet[1]
}

func (s screen) festive(t float64) {
	base := s.h - 5
	bulbs := [...]int{gold, red, green, cyan, white}
	tick := int(t * 2)
	for i := 0; i < s.w; i += 13 {
		h := 2 + (i/13*7)%3
		s.put(i, base+1-h, white, "_.-__.-__.-._")
		for j := 1; j < 13; j += 3 {
			s.put(i+j, base+2-h, bulbs[(i+j+tick)%5], "o")
		}
	}
	for x := s.w - 10; x > s.w/3; x -= 46 {
		s.put(x, base, 33, "|")
		for j, radius := range []int{1, 2, 1, 2, 3, 4} {
			y := base - 6 + j
			s.put(x-radius, y, green, "/"+strings.Repeat("^", 2*radius-1)+"\\")
			for k := 1 - radius; k < radius; k += 3 {
				s.put(x+k, y, bulbs[(j+k+5+tick)%5], "o")
			}
		}
		s.put(x, base-7, gold, string("*+"[tick%2]))
		s.put(x-6, base-1, gold, ">o<")
		s.put(x-7, base, red, "[=|=]")
		s.put(x+2, base, cyan, "[+]")
	}
}

type airport struct {
	data feed

	index         int
	elapsed, time float64
}

func (s screen) landscape(t float64, light int, sky Weather) {
	runway := s.h - 4
	if light == 3 {
		for i := 0; i < s.w*(s.h-9)/55; i++ {
			x := (i*37 + i*i*3 + 9) % s.w
			y := 5 + (i*19+i*i+2)%(s.h-10)
			c := dim
			if (i+int(t*2))%11 == 0 {
				c = white
			}
			s.put(x, y, c, ".")
		}
	}
	sun := []string{"", "\\ | /", " .-. ", "  _  "}
	disc := []string{"", "- O -", "(   )", " ( ' "}
	rays := []string{"", "/ | \\", " '-' ", "  ~  "}
	color := gold
	if light == 3 {
		color = white
	}
	x := s.w * 4 / 5
	if sky.Code > 1 && light != 3 {
		x = -10
	}
	s.put(x, 5, color, sun[light])
	s.put(x, 6, color, disc[light])
	s.put(x, 7, color, rays[light])
	for i := 0; sky.Code > 0 && i <= s.w/45; i++ {
		x := (i*43+int(t*(1+sky.Wind/8+float64(i%2)))+24)%(s.w+19) - 18
		y := 5 + (i*3)%(s.h-12)
		s.put(x+3, y, dim, " .--.  _")
		s.put(x, y+1, dim, " _(    '-( )_")
		s.put(x, y+2, dim, "(___.._______)")
	}
	// Terminalfassade mit beleuchteten Fenstern und Tower.
	for x := 0; x < s.w; x += 13 {
		h := 2 + (x/13*7)%3
		s.put(x, runway-h, dim, ".-----------.")
		for j := 1; j < h; j++ {
			s.put(x, runway-j, dim, "| [] [] []  |")
			if light != 1 {
				s.put(x+2+3*((x+j)%3), runway-j, gold, "[]")
			}
		}
	}
	s.backdrop(t, runway)
	tx := s.w / 7
	beacon := red
	if int(t*2)%2 == 0 {
		beacon = dim
	}
	s.put(tx+5, runway-9, beacon, "*")
	s.put(tx+5, runway-8, dim, "|")
	s.put(tx, runway-7, dim, " .-------. ")
	s.put(tx, runway-6, cyan, " \\[=|=|=]/ ")
	s.put(tx, runway-5, dim, "  '-----'  ")
	for j := 1; j <= 4; j++ {
		s.put(tx+3, runway-j, dim, "|   |")
	}
	s.put(tx+3, runway-3, gold, "|FRA|")
	s.put(0, runway, dim, strings.Repeat("=", s.w))
	for x := 0; x < s.w; x += 10 {
		s.put(x, runway+1, white, " ---- ")
		s.put(x, runway+2, blue, "*")
		s.put(x+5, runway+2, cyan, ".")
	}
	for i := 0; i < 5; i++ {
		s.put(2*i, runway, green, "o")
		s.put(s.w-1-2*i, runway, red, "o")
	}
	s.put(0, runway+1, gold, " 25  ")
	s.put(s.w-5, runway+1, gold, " 07  ")
}

func (s screen) aircraftAt(p aircraft, x, y int, left, gear bool, t float64) {
	// Alle Koordinaten beziehen sich auf das nach rechts gerichtete Flugzeug.
	at := func(col, row, color int, text string) {
		if left {
			col = p.width - col - len(text)
		}
		s.put(x+col, y+row, color, text)
	}
	for r, line := range p.rows {
		start := len(line) - len(strings.TrimLeft(line, " "))
		for j := start; j < len(line); j++ {
			c := line[j]
			color := white
			if j < 6 && r <= p.labelY {
				color = tailColor(p.title)
			} else if c == 'o' || c == 'O' || c == 'W' || c == '[' || c == ']' {
				color = cyan
			}
			if left {
				if k := strings.IndexByte("<>()/\\[]", c); k >= 0 {
					c = "><)(\\/]["[k]
				}
			}
			at(j, r, color, string(c))
		}
	}
	tail := strings.Index(p.rows[1], "LH")
	code, accent := tailCode(p.title), gold
	for _, paint := range group {
		if paint.name == p.title {
			code, accent = paint.code, paint.accent
			if code != "LH" {
				at(1, 0, paint.tail, "___")
				at(1, p.labelY, accent, "===")
			}
			break
		}
	}
	at(tail, 1, accent, code)
	at(p.labelX, p.labelY, white, p.title)
	if int(t*4)%6 == 0 {
		at(p.width/2, p.labelY-2, red, "*")
		at(1, 0, white, "+")
	}
	nose := ")"
	if left {
		nose = "("
	}
	at(p.width-2, p.labelY+1, gold, nose)
	if gear {
		for _, j := range []int{p.gearX - 7, p.width - 6} {
			for r := p.labelY + 2; r < len(p.rows); r++ {
				at(j, r, dim, "|")
			}
			at(j-1, len(p.rows), white, "(o)")
		}
	}
}

func (s screen) runway(a airport, now time.Time, sky Weather) {
	light := sky.light(now)
	s.landscape(a.time, light, sky)
	s.decor(now, a.time, sky, true)
	if s.winter {
		s.festive(a.time)
	}
	s.put(0, 4, 32, strings.Repeat("-", s.w))
	for i := 1; s.winter && i < s.w; i += 4 {
		s.put(i, 4, []int{red, gold, green, white}[(i/4+int(a.time*2))%4], "o")
	}
	if a.data.waiting {
		s.traffic(a.time, sky.kind())
		s.flightPanels([4]string{"FRANKFURT", "Lufthansa Group", "Warte auf neuen Flug", ""}, true, a.time)
		return
	}
	live, reason := a.current(now)
	// Ein entfernter Überflug mit Kondensstreifen für hohe Fenster.
	if live.Call == "" && s.h >= 28 {
		d := int(math.Mod(a.time*5, float64(s.w+90))) - 20
		for k := 0; k < 32; k++ {
			if k < 12 || k%2 == 0 {
				c := dim
				if k < 7 {
					c = white
				}
				s.put(d-1-k, 7, c, string("--.."[k/8]))
			}
		}
		s.put(d, 6, blue, "|LH\\_________")
		s.put(d, 7, white, " \\____\\___\\__)>")
		s.put(d+6, 8, cyan, " \\__\\")
	}
	p := fleet[a.index%len(fleet)]
	if s.h == 45 {
		p = wideAircraft(p)
	}
	arrival := a.index%2 == 1
	// Die Landung ist das zeitliche Gegenstück zum beschleunigten Start.
	u := a.elapsed / duration
	if arrival {
		u = 1 - u
	}
	progress := u * (0.62 + 0.38*u)
	x := int(math.Round(progress*float64(s.w+p.width))) - p.width
	ground := s.h - 5 - len(p.rows)
	climb := math.Max(0, (progress-0.42)/0.58)
	ceiling := 5
	if s.h >= 28 {
		ceiling = 10
	}
	y := ground - int(math.Round(float64(ground-ceiling)*math.Pow(climb, 1.18)))
	gear := climb < 0.32
	if live.Call != "" {
		p = live.silhouette()
		if s.h == 45 {
			p = wideAircraft(p)
		}
		if paint := live.airline(); paint.name != p.title {
			p.rows = append([]string(nil), p.rows...)
			p.rows[p.labelY] = strings.ReplaceAll(p.rows[p.labelY], p.title, strings.Repeat(" ", len(p.title)))
			p.title = paint.name
		}
		movement, _ := live.movement()
		inbound := strings.HasPrefix(movement, "AN FRA") || movement == "LANDUNG"
		outbound := strings.HasPrefix(movement, "AB FRA") || movement == "START"
		arrival = inbound || (!outbound && live.Track != nil && *live.Track > 180)
		progress = a.elapsed / duration
		if arrival {
			progress = 1 - progress
		}
		x = int(math.Round(progress*float64(s.w+p.width))) - p.width
		ground = s.h - 5 - len(p.rows)
		gear = live.Alt == "ground"
		y = ground
		rate := live.vertical()
		if movement == "LANDUNG" || movement == "START" {
			lift := math.Max(0, (progress-.35)/.65)
			if rate != 0 {
				lift *= math.Min(1, math.Max(.35, math.Abs(rate)/2000))
			}
			y -= int(math.Round(lift * float64(ground-ceiling)))
			gear = lift < .35
		} else if !gear {
			alt, ok := live.Alt.(float64)
			if !ok {
				alt = 6500
			}
			// Center the simulated pass on the measured height and vertical rate.
			alt += (a.elapsed - duration/2) * rate / 60
			fraction := math.Min(1, math.Max(.08, (alt-364)/12000))
			y -= int(math.Round(fraction * float64(ground-ceiling)))
			gear = alt < 1800 && (inbound || outbound)
		}
	}
	if live.Call == "" && arrival && a.index%17 == 3 {
		phase := a.elapsed / duration
		y = ground - 2 - int(float64(ground-ceiling-2)*math.Pow(math.Abs(phase-.58)/.58, 1.3))
		gear = phase > .38 && phase < .74
		s.put(x+3, y-1, gold, "GO AROUND")
	}
	s.aircraftAt(p, x, y, arrival, gear, a.time)
	if live.Call == "" && a.index%13 == 4 {
		for j := 1; j < p.width-2; j++ {
			s.put(x+j, y+p.labelY+1, lights[(j/4+a.index/13)%5], "=")
		}
		s.put(x+6, y+p.labelY+1, white, "* SKY *")
	}
	if light == 3 {
		for j := 6; j < p.width-5; j += 3 {
			s.put(x+j, y+p.labelY-1, gold, ".")
		}
	}
	if gear {
		if arrival {
			s.put(x-2, y+p.labelY+1, gold, "<*")
		} else {
			s.put(x+p.width, y+p.labelY+1, gold, "*>")
		}
	}
	s.traffic(a.time, sky.kind())

	routes := [...]string{"JFK", "MUC", "LAX", "ORD", "HND", "YVR", "BOS"}
	city := routes[a.index%len(routes)]
	route, phase := "FRA > "+city, "START"
	if arrival && a.index%17 == 3 {
		phase = "DURCHSTARTEN"
	} else if arrival {
		route, phase = city+" > FRA", "LANDEANFLUG"
		if climb == 0 {
			phase = "AUSROLLEN"
		}
	} else if climb > 0 {
		phase = "STEIGFLUG"
	}

	number := fmt.Sprintf("LH %03d", 400+(a.index*17)%500)
	if p.title == "Lufthansa Cargo" {
		number = "LH 8402"
	}
	if live.Call != "" {
		s.flightPanels(live.flightLines(now), true, a.time)
	} else {
		s.flightPanels([4]string{p.title + " / FRANKFURT", "DEMO / " + reason, number + "   " + route, p.model + "  " + phase}, false, a.time)
	}
}
