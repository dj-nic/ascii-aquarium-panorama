package main

import (
	"io"
	"os"
	"strings"
)

// Expand outlines in console space but preserve labels, faces and small symbols.
func detail(src []byte, n int) []byte {
	out := make([]byte, n*160*45*2)
	for i := 0; i < n; i++ {
		for y := 0; y < 33; y++ {
			row := src[(y*n+i)*240:][:240]
			for x := 0; x < 120; x++ {
				// Keep words and numbers contiguous on the finer grid.
				if isLetter(row[2*x]) {
					end := x + 1
					for end < 120 && (isLetter(row[2*end]) || strings.ContainsRune(".:-", rune(row[2*end]))) {
						end++
					}
					if end-x >= 3 {
						offset := x*4/3 + (end-x)/6
						dest := ((y*45/33*n+i)*160 + offset) * 2
						copy(out[dest:], row[x*2:end*2])
						x = end - 1
						continue
					}
				}
				ch := row[2*x]
				if ch == 0 {
					continue
				}
				xx := x * 4 / 3
				yy := y * 45 / 33
				put := func(j, k int, c byte) { idx := ((k*n+i)*160 + j) * 2; out[idx] = c; out[idx+1] = row[2*x+1] }
				put(xx, yy, ch)
				if (x+1)*4/3-xx > 1 && x < 119 && row[2*x+2] != 0 {
					if strings.ContainsRune("_-=~.\\/", rune(ch)) {
						put(xx+1, yy, ch)
					} else if strings.ContainsRune("_-=~", rune(row[2*x+2])) {
						put(xx+1, yy, row[2*x+2])
					}
				}
				if (y+1)*45/33-yy > 1 && y < 32 && strings.ContainsRune("|/\\()", rune(ch)) {
					if src[((y+1)*n+i)*240+2*x] != 0 {
						put(xx, yy+1, '|')
					}
				}
			}
		}
	}
	return out
}
func isLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
func enlarge() {
	buf := make([]byte, 7920)
	for {
		if _, err := io.ReadFull(os.Stdin, buf); err != nil {
			return
		}
		if _, err := os.Stdout.Write(detail(buf, 1)); err != nil {
			return
		}
	}
}
