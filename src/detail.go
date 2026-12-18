package main

import "strings"

func gridForScreen(s screen) (int, int) {
	if s.h == 45 {
		return 160, 45
	}
	return 120, 33
}

// All geometry is in sprite-local coordinates, independent of screen position.
var fineFish = func() [len(originalFish)]fishArt {
	var result [len(originalFish)]fishArt
	for i, f := range originalFish {
		var rows []fishRow
		w := 0
		for j, row := range f.rows {
			var shape, mask strings.Builder
			for k := range len(row.shape) {
				c, m := row.shape[k], row.mask[k]
				shape.WriteByte(c)
				mask.WriteByte(m)
				if k%3 == 1 && k+1 < len(row.shape) {
					if !strings.ContainsRune(" _-~?=", rune(c)) {
						c = ' '
						m = ' '
					}
					shape.WriteByte(c)
					mask.WriteByte(m)
				}
			}
			w = max(w, shape.Len())
			rows = append(rows, fishRow{shape.String(), mask.String()})
			if j%4 == 1 && len(f.rows) >= 6 && j+2 < len(f.rows) {
				// A separate band of scales without duplicating eyes or mouths.
				r := []byte(shape.String())
				colors := []byte(mask.String())
				for k, c := range r {
					if colors[k] == '4' || c == 'o' || c == 'O' {
						r[k] = ' '
						colors[k] = ' '
					}
					if c == ' ' && k > w/3 && k < 2*w/3 && k%3 == 0 {
						r[k] = '.'
						colors[k] = '3'
					}
				}
				rows = append(rows, fishRow{string(r), string(colors)})
			}
		}
		result[i] = fishArt{w, rows}
	}
	return result
}()

func wideAircraft(p aircraft) aircraft {
	// Extend the cabin ahead of the cockpit, preserve tail, label and nose.
	extra := p.width / 3
	rows := append([]string(nil), p.rows...)
	for i, line := range rows {
		pos := max(p.labelX+len(p.title), p.width-8)
		if len(line) <= pos {
			continue
		}
		fill := strings.Repeat("_", extra)
		if i == p.labelY {
			fill = strings.Repeat(" o", extra/2) + strings.Repeat(" ", extra%2)
		}
		if i > p.labelY+1 {
			fill = strings.Repeat(" ", extra)
		}
		rows[i] = line[:pos] + fill + line[pos:]
	}
	p.width += extra
	p.rows = rows
	return p
}
