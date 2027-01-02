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

// TestGfxListe vérifie la liste d'affichage à slots : le décor recopié survit, un objet qui bouge
// voit son ancienne position effacée (re-tracée en noir) et sa nouvelle position tracée.
func TestGfxListe(t *testing.T) {
	const src = `        INCLUDE "depart.inc"
debut   JSR gfx_lists
        JSR prepare
        ; --- trame 1 : décor (slot 0) + mobile en bas (slot 1) ---
        JSR dl_begin
        CLRA
        JSR dl_slot
        LDA #BLANC
        LDX #decor
        JSR dl_line
        LDA #1
        JSR dl_slot
        LDA #BLANC
        LDX #pos1
        JSR dl_line
        JSR dl_flush
        ; --- trame 2 : décor recopié + mobile déplacé plus haut ---
        JSR dl_begin
        CLRA
        JSR dl_slot
        JSR dl_recopie
        LDA #1
        JSR dl_slot
        LDA #BLANC
        LDX #pos2
        JSR dl_line
        JSR dl_flush
spin    BRA spin
decor   FCB 60,60,100,60
pos1    FCB 60,150,100,150
pos2    FCB 60,190,100,190
        INCLUDE "gfx.inc"
        INCLUDE "outils.inc"
`
	p := avecSource(t, "asm", src)
	e := ecranT(t, p, "400")
	if len(e) != 256 {
		t.Fatalf("écran de %d lignes", len(e))
	}
	pix := func(x, y int) byte { return e[255-y][x] }
	if c := pix(80, 60); c != '0' {
		t.Errorf("décor recopié (80,60) : signe %q, blanc '0' attendu (il doit survivre)", c)
	}
	if c := pix(80, 190); c != '0' {
		t.Errorf("mobile nouvelle position (80,190) : signe %q, blanc '0' attendu", c)
	}
	if c := pix(80, 150); c != '7' {
		t.Errorf("mobile ancienne position (80,150) : signe %q, noir '7' attendu (doit être effacé)", c)
	}
}
