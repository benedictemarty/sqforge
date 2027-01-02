// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"strings"
	"testing"
)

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
