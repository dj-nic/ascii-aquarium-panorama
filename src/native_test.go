package main

import (
	"bytes"
	"testing"
	"time"
)

func TestNativeMotion(t *testing.T) {
	for _, scale := range []int{150, 200} {
		var scene Scene
		scene.options.Scale = scale
		w, h := grid(scale)
		for _, n := range []int{1, 2, 3, 8} {
			s := scene.draw(n, 5, time.Now(), Weather{})
			if s.w != n*w || s.h != h || len(s.packed()) != n*w*h*2 {
				t.Fatal("grid")
			}
		}
	}
	for i := range fineFish {
		f := swimmer{art: &fineFish[i], y: 20, colors: [8]int{31, 32, 33, 34, 35, 36, 37, 97}}
		var before []byte
		for x := 120; x < 170; x++ {
			f.x = float64(x)
			s := screen{320, 45, make([]cell, 320*45), false}
			a := aquarium{fish: []swimmer{f}}
			a.paint(s, 0)
			raw := s.packed()
			var box []byte
			for y := 20; y < 20+len(f.art.rows); y++ {
				start := (y*320 + x) * 2
				box = append(box, raw[start:start+f.art.width*2]...)
			}
			if before != nil && !bytes.Equal(before, box) {
				t.Fatal(i, x)
			}
			before = box
		}
	}
}
