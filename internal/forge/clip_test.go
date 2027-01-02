// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"strings"
	"testing"
)

// clipRef : Cohen-Sutherland au calcul entier identique à clip.inc (division tronquée vers zéro).
func clipRef(xmin, xmax, ymin, ymax, x0, y0, x1, y1 int) (int, int, int, int, bool) {
	code := func(x, y int) int {
		c := 0
		if x < xmin {
			c |= 1
		} else if x > xmax {
			c |= 2
		}
		if y < ymin {
			c |= 4
		} else if y > ymax {
			c |= 8
		}
		return c
	}
	c0, c1 := code(x0, y0), code(x1, y1)
	for n := 0; n < 8; n++ {
		if c0|c1 == 0 {
			return x0, y0, x1, y1, true
		}
		if c0&c1 != 0 {
			return 0, 0, 0, 0, false
		}
		cc, w := c1, 0
		if c0 != 0 {
			cc, w = c0, 1
		}
		dx, dy := x1-x0, y1-y0
		var nx, ny int
		switch {
		case cc&8 != 0:
			ny, nx = ymax, x0+dx*(ymax-y0)/dy
		case cc&4 != 0:
			ny, nx = ymin, x0+dx*(ymin-y0)/dy
		case cc&2 != 0:
			nx, ny = xmax, y0+dy*(xmax-x0)/dx
		default:
			nx, ny = xmin, y0+dy*(xmin-x0)/dx
		}
		if w == 1 {
			x0, y0, c0 = nx, ny, code(nx, ny)
		} else {
			x1, y1, c1 = nx, ny, code(nx, ny)
		}
	}
	return 0, 0, 0, 0, false
}

func TestClip(t *testing.T) {
	cas := []struct {
		xmin, xmax, ymin, ymax int
		x0, y0, x1, y1         int
	}{
		{0, 255, 0, 255, 10, 10, 100, 100},     // dedans
		{0, 255, 0, 255, -50, 10, -10, 100},    // dehors à gauche
		{0, 255, 0, 255, -20, 50, 100, 50},     // coupe le bord gauche
		{0, 255, 0, 255, 50, 100, 50, 300},     // coupe le haut
		{0, 255, 0, 255, -50, -50, 300, 300},   // diagonale, deux coins
		{0, 255, 0, 255, 100, -40, 160, 300},   // traverse bas puis haut
		{50, 200, 50, 200, 0, 100, 255, 100},   // fenêtre réduite, coupe gauche+droite
		{50, 200, 50, 200, 120, 120, 130, 130}, // fenêtre réduite, dedans
		{50, 200, 50, 200, 0, 0, 40, 40},       // fenêtre réduite, dehors
		{0, 255, 0, 255, 200, 20, 20, 240},     // diagonale inverse
		{0, 255, 0, 255, 300, 10, 280, 100},    // entièrement à droite (rejet trivial)
		{0, 255, 0, 255, 10, 300, 100, 280},    // entièrement en haut (rejet trivial)
		{0, 255, 0, 255, 10, -30, 100, -10},    // entièrement en bas (rejet trivial)
		{50, 200, 50, 200, 210, 60, 230, 190},  // fenêtre réduite, entièrement à droite (rejet trivial)
	}
	var prog strings.Builder
	prog.WriteString("        INCLUDE \"depart.inc\"\ndebut\n")
	var voulus []int
	ordres := []string{"300"}
	for k, c := range cas {
		buf := 0xC700 + 8*k
		fmt.Fprintf(&prog,
			"        LDD #%d\n        STD clip_xmin\n        LDD #%d\n        STD clip_xmax\n        LDD #%d\n        STD clip_ymin\n        LDD #%d\n        STD clip_ymax\n        LDX #sg%d\n        JSR clip_line\n        LDA clip_vis\n        STA $%04X\n        LDD clip_seg\n        STD $%04X\n        LDD clip_seg+2\n        STD $%04X\n",
			c.xmin, c.xmax, c.ymin, c.ymax, k, buf, buf+1, buf+3)
		rx0, ry0, rx1, ry1, vis := clipRef(c.xmin, c.xmax, c.ymin, c.ymax, c.x0, c.y0, c.x1, c.y1)
		v := 0
		if vis {
			v = 1
		}
		voulus = append(voulus, v, rx0&255, ry0&255, rx1&255, ry1&255)
		ordres = append(ordres, fmt.Sprintf("m:%X", buf), fmt.Sprintf("m:%X", buf+1), fmt.Sprintf("m:%X", buf+2), fmt.Sprintf("m:%X", buf+3), fmt.Sprintf("m:%X", buf+4))
	}
	prog.WriteString("spin    BRA spin\n")
	for k, c := range cas {
		fmt.Fprintf(&prog, "sg%d     FDB %d,%d,%d,%d\n", k, c.x0, c.y0, c.x1, c.y1)
	}
	prog.WriteString("        INCLUDE \"math.inc\"\n        INCLUDE \"clip.inc\"\n")

	p := avecSource(t, "asm", prog.String())
	lus := cartoucheT(t, p, ordres...)
	if len(lus) != len(voulus) {
		t.Fatalf("lu %d octets, voulu %d", len(lus), len(voulus))
	}
	for k, c := range cas {
		rx0, ry0, rx1, ry1, vis := clipRef(c.xmin, c.xmax, c.ymin, c.ymax, c.x0, c.y0, c.x1, c.y1)
		b := 5 * k
		if (lus[b] != 0) != vis {
			t.Errorf("cas %d %v : visible lu %d, voulu %v", k, c, lus[b], vis)
			continue
		}
		if vis && (lus[b+1] != rx0&255 || lus[b+2] != ry0&255 || lus[b+3] != rx1&255 || lus[b+4] != ry1&255) {
			t.Errorf("cas %d %v : segment lu (%d,%d)-(%d,%d), voulu (%d,%d)-(%d,%d)",
				k, c, lus[b+1], lus[b+2], lus[b+3], lus[b+4], rx0&255, ry0&255, rx1&255, ry1&255)
		}
	}
}
