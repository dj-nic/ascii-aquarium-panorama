package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

type Warning struct {
	Level        int
	Event, Until string
}
type Request struct {
	Morning             bool
	Farewell, NextOpen  string
	Warning             Warning
	Count, Scale        int
	Mode                string
	Speed, Events       float64
	Fish                int
	AirportStart, Close int
	ClosingSeconds      int
	Now                 int64
	Weather             Weather
}

func main() {
	if len(os.Args) == 1 || os.Args[1] != "render" {
		preview()
		return
	}
	scenes := map[int]*Scene{150: {}, 200: {}}
	start := time.Now()
	decoder := json.NewDecoder(os.Stdin)
	for {
		var r Request
		if err := decoder.Decode(&r); err != nil {
			return
		}
		if r.Count < 1 || r.Count > 8 {
			log.Fatal("Ungültige Bildschirmzahl")
		}
		var now time.Time
		if r.Now > 0 {
			now = time.Unix(r.Now, 0).In(berlin)
		}
		if r.Scale != 200 {
			r.Scale = 150
		}
		scene := scenes[r.Scale]
		scene.options = r
		data := scene.draw(r.Count, time.Since(start).Seconds(), now, r.Weather).packed()
		if _, err := os.Stdout.Write(data); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
	}
}
