// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

// q15 rend sin(2π·i/256) en Q15, arrondi au plus proche (demi s'éloignant de zéro, comme la table de trig.inc).
func q15(i int) uint16 {
	v := int(math.Round(32767 * math.Sin(2*math.Pi*float64(i)/256)))
	if v > 32767 {
		v = 32767
	}
	if v < -32768 {
		v = -32768
	}
	return uint16(int16(v))
}

// persp reproduit exactement le calcul en virgule fixe de persp1/vp_k (view.inc) :
// offset = (256 · v) / profondeur, via la réciproque 8 bits normalisée.
func persp(v int16, depth uint16) int16 {
	d := int(depth)
	s := 0
	for d >= 512 {
		d >>= 1
		s++
	}
	K := (65536 + d/2) / d // round(65536/d), = rcp8[d-256]
	if K > 255 {
		K = 255
	}
	return int16((int(v) * K) >> (8 + s)) // décalage arithmétique (vers -∞)
}

// div32s reproduit la sémantique de div32s (math.inc) : division signée, troncature vers zéro, saturation ±32767.
func div32sRef(n int32, d int16) int16 {
	if d == 0 {
		if n < 0 {
			return -32767
		}
		return 32767
	}
	q := int64(n) / int64(d) // Go tronque vers zéro, comme la routine
	if q > 32767 {
		q = 32767
	}
	if q < -32767 {
		q = -32767
	}
	return int16(q)
}

func TestCalculDiv(t *testing.T) {
	cas := []struct {
		n int32
		d int16
	}{
		{1000, 77}, {-1000, 77}, {1000, -77}, {-1000, -77},
		{7, 2}, {-7, 2}, {60000, 3}, {-60000, 3},
		{100000, 2}, {5, 0}, {-5, 0}, {32767, 1}, {-32768, 1}, {0, 5}, {123456, 789},
	}
	var prog strings.Builder
	prog.WriteString("        INCLUDE \"depart.inc\"\ndebut\n")
	var voulus []int
	ordres := []string{"300"}
	for k, c := range cas {
		buf := 0xC500 + 2*k
		u := uint32(c.n)
		fmt.Fprintf(&prog,
			"        LDD #$%04X\n        STD $C208\n        LDD #$%04X\n        STD $C20A\n        LDD #$%04X\n        STD $C20C\n        JSR div32s\n        LDD $C20E\n        STD $%04X\n",
			u>>16, u&0xFFFF, uint16(c.d), buf)
		at := uint16(div32sRef(c.n, c.d))
		voulus = append(voulus, int(byte(at>>8)), int(byte(at)))
		ordres = append(ordres, fmt.Sprintf("m:%X", buf), fmt.Sprintf("m:%X", buf+1))
	}
	prog.WriteString("spin    BRA spin\n        INCLUDE \"math.inc\"\n")

	p := avecSource(t, "asm", prog.String())
	lus := cartoucheT(t, p, ordres...)
	if len(lus) != len(voulus) {
		t.Fatalf("lu %d octets, voulu %d", len(lus), len(voulus))
	}
	for k, c := range cas {
		at := uint16(div32sRef(c.n, c.d))
		if lus[2*k] != voulus[2*k] || lus[2*k+1] != voulus[2*k+1] {
			t.Errorf("div32s(%d / %d) : lu %02X%02X, voulu %04X", c.n, c.d, lus[2*k], lus[2*k+1], at)
		}
	}
}

func TestView(t *testing.T) {
	cas := []struct {
		v int16
		d uint16
	}{{100, 256}, {100, 512}, {-100, 512}, {1000, 1000}, {50, 256}, {-200, 400}, {127, 32767}, {0, 300}, {-1, 256}, {300, 300}}
	var prog strings.Builder
	prog.WriteString("        INCLUDE \"depart.inc\"\ndebut\n")
	var voulus []int
	ordres := []string{"300"}
	for k, c := range cas {
		buf := 0xC400 + 2*k
		fmt.Fprintf(&prog, "        LDD #%d\n        JSR vp_k\n        LDD #$%04X\n        JSR persp1\n        STD $%04X\n",
			c.d, uint16(c.v), buf)
		at := uint16(persp(c.v, c.d))
		voulus = append(voulus, int(byte(at>>8)), int(byte(at)))
		ordres = append(ordres, fmt.Sprintf("m:%X", buf), fmt.Sprintf("m:%X", buf+1))
	}
	prog.WriteString("spin    BRA spin\n        INCLUDE \"math.inc\"\n        INCLUDE \"view.inc\"\n")

	p := avecSource(t, "asm", prog.String())
	lus := cartoucheT(t, p, ordres...)
	if len(lus) != len(voulus) {
		t.Fatalf("lu %d octets, voulu %d", len(lus), len(voulus))
	}
	for k, c := range cas {
		at := uint16(persp(c.v, c.d))
		if lus[2*k] != voulus[2*k] || lus[2*k+1] != voulus[2*k+1] {
			t.Errorf("persp1(v=%d, prof=%d) : lu %02X%02X, voulu %04X", c.v, c.d, lus[2*k], lus[2*k+1], at)
		}
	}
}

func TestTrig(t *testing.T) {
	angles := []int{0, 16, 32, 48, 64, 90, 128, 160, 192, 200, 255}
	var prog strings.Builder
	prog.WriteString("        INCLUDE \"depart.inc\"\ndebut\n")
	var voulus []int
	ordres := []string{"300"}
	k := 0
	ajoute := func(fn string, angle int, attendu uint16) {
		buf := 0xC300 + 2*k
		k++
		fmt.Fprintf(&prog, "        LDA #%d\n        JSR %s\n        STD $%04X\n", angle, fn, buf)
		voulus = append(voulus, int(byte(attendu>>8)), int(byte(attendu)))
		ordres = append(ordres, fmt.Sprintf("m:%X", buf), fmt.Sprintf("m:%X", buf+1))
	}
	for _, a := range angles {
		ajoute("sin8", a, q15(a))
		ajoute("cos8", a, q15((a+64)&255))
	}
	prog.WriteString("spin    BRA spin\n        INCLUDE \"trig.inc\"\n")

	p := avecSource(t, "asm", prog.String())
	lus := cartoucheT(t, p, ordres...)
	if len(lus) != len(voulus) {
		t.Fatalf("lu %d octets, voulu %d", len(lus), len(voulus))
	}
	j := 0
	for _, a := range angles {
		for _, c := range []struct {
			fn string
			at uint16
		}{{"sin8", q15(a)}, {"cos8", q15((a + 64) & 255)}} {
			if lus[2*j] != voulus[2*j] || lus[2*j+1] != voulus[2*j+1] {
				t.Errorf("%s(%d) : lu %02X%02X, voulu %04X", c.fn, a, lus[2*j], lus[2*j+1], c.at)
			}
			j++
		}
	}
}

// Vérifie les routines de biblio/asm/math.inc en les exécutant sur l'émulateur :
// un petit programme assemble math.inc, calcule chaque cas, range le résultat 32 bits
// en mémoire, et on compare à la référence calculée en Go.
func TestCalculMul(t *testing.T) {
	cas := []struct {
		routine string
		a, b    uint16
		signe   bool
	}{
		{"mul16u", 40000, 3, false},
		{"mul16u", 65535, 65535, false},
		{"mul16u", 0, 12345, false},
		{"mul16s", 0xFC18, 77, true},   // -1000 * 77
		{"mul16s", 0xFFFF, 0xFFFF, true}, // -1 * -1
		{"mul16s", 32767, 2, true},
		{"mul16s", 0x8000, 4, true},    // -32768 * 4
		{"mul16s", 1234, 5678, true},
	}

	var prog strings.Builder
	prog.WriteString("        INCLUDE \"depart.inc\"\ndebut\n")
	var voulus []int
	var ordres []string
	ordres = append(ordres, "300")
	for i, c := range cas {
		buf := 0xC300 + 4*i
		fmt.Fprintf(&prog, "        LDD #$%04X\n        STD m_a\n        LDD #$%04X\n        STD m_b\n        JSR %s\n",
			c.a, c.b, c.routine)
		fmt.Fprintf(&prog, "        LDD m_r\n        STD $%04X\n        LDD m_r+2\n        STD $%04X\n", buf, buf+2)
		var r uint32
		if c.signe {
			r = uint32(int32(int16(c.a)) * int32(int16(c.b)))
		} else {
			r = uint32(c.a) * uint32(c.b)
		}
		for k := 0; k < 4; k++ {
			voulus = append(voulus, int(byte(r>>(24-8*k))))
			ordres = append(ordres, fmt.Sprintf("m:%X", buf+k))
		}
	}
	prog.WriteString("spin    BRA spin\n        INCLUDE \"math.inc\"\n")

	p := avecSource(t, "asm", prog.String())
	lus := cartoucheT(t, p, ordres...)
	if len(lus) != len(voulus) {
		t.Fatalf("lu %d octets, voulu %d", len(lus), len(voulus))
	}
	for i, c := range cas {
		if a, b := lus[4*i:4*i+4], voulus[4*i:4*i+4]; !egalInts(a, b) {
			t.Errorf("%s(%d, %d) : lu %v, voulu %v", c.routine, int16(c.a), int16(c.b), a, b)
		}
	}
}

func egalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
