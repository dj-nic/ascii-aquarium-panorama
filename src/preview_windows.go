package main

import (
	_ "embed"
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

//go:embed preview.html
var page []byte

func preview() {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	scenes := map[int]*Scene{150: {}, 200: {}}
	var lock sync.Mutex
	lastHour := -1
	var since float64
	start := time.Now()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	http.HandleFunc("/frame", func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		defer lock.Unlock()
		value := func(k string) int { n, _ := strconv.Atoi(r.URL.Query().Get(k)); return n }
		n := value("n")
		if n < 1 || n > 8 {
			http.Error(w, "n", 400)
			return
		}
		t := time.Since(start).Seconds()
		scale := value("scale")
		if scale != 200 {
			scale = 150
		}
		scene := scenes[scale]
		scene.options = Request{Scale: scale}
		hour := value("hour")
		if lastHour != hour {
			since = t
			lastHour = hour
			*scene = Scene{options: Request{Scale: scale}}
		}
		if hour == 8 || hour == 14 || hour == 12 || hour == 16 {
			t -= since
		} else {
			t += float64(value("jump"))
		}
		date := func(h int) time.Time { return time.Date(2026, time.Month(value("month")), 15, h, 0, 0, 0, berlin) }
		if hour == 22 {
			scene.options.Mode = "airport"
		} else {
			scene.options.Mode = "auto"
		}
		now := date(hour).Add(time.Duration(int(t)%60) * time.Second)
		if hour == 0 {
			now = time.Time{}
		}
		sky := Weather{true, value("code"), float64(value("temp")), 16, 45, 2, 14, date(8).Unix(), date(17).Unix()}
		switch hour {
		case 7:
			now = now.Add(30 * time.Minute)
			scene.options.Morning = true
		case 15:
			rate, gs := -830., 155.
			scene.lastRead = now.Unix()
			scene.wasAirport = true
			scene.data = feed{list: []report{{example: true, Call: "EWG123", Type: "A320", Route: "DUS>FRA", Alt: 2500., Rate: &rate, Speed: &gs, stamp: now}}}
			t += 10
		case 16:
			scene.options.ClosingSeconds = 120 - int(t)%120
			now = date(16).Add(-time.Duration(scene.options.ClosingSeconds) * time.Second)
			scene.options.Farewell = "Schoenen Feierabend!"
			scene.options.NextOpen = date(7).AddDate(0, 0, 1).Add(30 * time.Minute).Format("02.01.2006 um 15:04 Uhr")
		case 11:
			scene.options.Warning = Warning{3, "BEISPIEL - GEWITTER", "heute 14:00"}
		case 12:
			sec := int(t) % 16
			if sec < 3 {
				now = date(12).Add(time.Duration(sec-3) * time.Second)
			}
		case 8, 14:
			width, _ := grid(scale)
			length := width + width/3
			duration := float64(width*n+length) / 18
			age := math.Mod(t+duration/2, duration)
			timer := event{start: t - age, next: t + 60}
			if hour == 8 {
				scene.extras.blueWhale = timer
			} else {
				scene.extras.jumbo = timer
			}
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		data := scene.draw(n, t, now, sky).packed()

		w.Write(data)
	})
	url := "http://" + listener.Addr().String()
	fmt.Println("Panorama-Vorschau", url, "  |  Strg+C beendet die Vorschau")
	if len(os.Args) < 2 || os.Args[1] != "--no-browser" {
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	}
	log.Fatal(http.Serve(listener, nil))
}
