package main

import (
	_ "embed"
	"fmt"
	"log"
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
		t := time.Since(start).Seconds() + float64(value("jump"))
		scale := value("scale")
		if scale != 200 {
			scale = 150
		}
		scene := scenes[scale]
		scene.options.Scale = scale
		hour := value("hour")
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
