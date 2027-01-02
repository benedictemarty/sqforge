// SPDX-License-Identifier: EUPL-1.2

package forge

import "testing"

// TestGfx trace huit segments depuis le centre (un par octant) et vérifie leurs extrémités
// sur l'écran rendu. Pentes 0, ∞ et ±1 : le tracé est exact, sans dépendre de l'arrondi de Bresenham.
func TestGfx(t *testing.T) {
	const src = `        INCLUDE "depart.inc"
debut   JSR prepare
        LDB #8
        LDX #segs
gfxl    LDA #BLANC
        JSR dl_line
        LEAX 4,X
        DECB
        BNE gfxl
spin    BRA spin
segs    FCB 128,128,148,128
        FCB 128,128,108,128
        FCB 128,128,128,148
        FCB 128,128,128,108
        FCB 128,128,148,148
        FCB 128,128,108,108
        FCB 128,128,108,148
        FCB 128,128,148,108
        INCLUDE "gfx.inc"
        INCLUDE "outils.inc"
`
	p := avecSource(t, "asm", src)
	e := ecranT(t, p, "400")
	if len(e) != 256 {
		t.Fatalf("écran de %d lignes", len(e))
	}
	// pix rend le signe de couleur du point (x, y) écran (y = 0 en bas). '0' = blanc, '7' = noir.
	pix := func(x, y int) byte { return e[255-y][x] }
	allume := func(nom string, x, y int) {
		if c := pix(x, y); c != '0' {
			t.Errorf("%s (%d,%d) : signe %q, blanc '0' attendu", nom, x, y, c)
		}
	}
	allume("centre", 128, 128)
	allume("droite", 148, 128)
	allume("gauche", 108, 128)
	allume("haut", 128, 148)
	allume("bas", 128, 108)
	allume("haut-droite", 148, 148)
	allume("bas-gauche", 108, 108)
	allume("haut-gauche", 108, 148)
	allume("bas-droite", 148, 108)
	// milieux de diagonales (pente ±1, exacte)
	allume("milieu haut-droite", 138, 138)
	allume("milieu bas-gauche", 118, 118)
	allume("milieu haut-gauche", 118, 138)
	allume("milieu bas-droite", 138, 118)
	// un point hors de toute ligne reste au fond
	if c := pix(128, 200); c != '7' {
		t.Errorf("fond (128,200) : signe %q, noir '7' attendu", c)
	}
}
