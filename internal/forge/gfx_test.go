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

// TestGfxListe vérifie la liste d'affichage à slots : le décor recopié survit (slot inchangé, pas
// effacé), et deux objets qui bougent (slots modifiés, effacés puis re-tracés d'affilée) voient
// leur ancienne position effacée et la neuve tracée.
func TestGfxListe(t *testing.T) {
	const src = `        INCLUDE "depart.inc"
debut   JSR gfx_lists
        JSR prepare
        ; --- trame 1 : décor (slot 0) + deux mobiles (slots 1 et 2) ---
        JSR dl_begin
        CLRA
        JSR dl_slot
        LDA #BLANC
        LDX #decor
        JSR dl_line
        LDA #1
        JSR dl_slot
        LDA #BLANC
        LDX #a1
        JSR dl_line
        LDA #2
        JSR dl_slot
        LDA #BLANC
        LDX #b1
        JSR dl_line
        JSR dl_flush
        ; --- trame 2 : décor recopié + les deux mobiles déplacés ---
        JSR dl_begin
        CLRA
        JSR dl_slot
        JSR dl_recopie
        LDA #1
        JSR dl_slot
        LDA #BLANC
        LDX #a2
        JSR dl_line
        LDA #2
        JSR dl_slot
        LDA #BLANC
        LDX #b2
        JSR dl_line
        JSR dl_flush
spin    BRA spin
decor   FCB 60,60,100,60
a1      FCB 60,150,100,150
a2      FCB 60,190,100,190
b1      FCB 150,150,190,150
b2      FCB 150,110,190,110
        INCLUDE "gfx.inc"
        INCLUDE "outils.inc"
`
	p := avecSource(t, "asm", src)
	e := ecranT(t, p, "400")
	if len(e) != 256 {
		t.Fatalf("écran de %d lignes", len(e))
	}
	pix := func(x, y int) byte { return e[255-y][x] }
	att := func(nom string, x, y int, c byte) {
		if g := pix(x, y); g != c {
			t.Errorf("%s (%d,%d) : signe %q, %q attendu", nom, x, y, g, c)
		}
	}
	att("décor recopié", 80, 60, '0')      // slot 0 inchangé : survit
	att("mobile A neuf", 80, 190, '0')     // slot 1 déplacé : tracé
	att("mobile A ancien", 80, 150, '7')   // ... ancienne position effacée
	att("mobile B neuf", 170, 110, '0')    // slot 2 déplacé : tracé
	att("mobile B ancien", 170, 150, '7')  // ... ancienne position effacée
}

// TestGfxScinde vérifie l'API scindée dl_compare / trame / dl_trace : la comparaison se fait avant le
// retour du faisceau, l'effacement et le re-tracé après. Même résultat que dl_flush : décor recopié
// conservé, mobile déplacé effacé puis re-tracé.
func TestGfxScinde(t *testing.T) {
	const src = `        INCLUDE "depart.inc"
debut   JSR gfx_lists
        JSR prepare
        ; --- trame 1 : décor (slot 0) + un mobile (slot 1) ---
        JSR dl_begin
        CLRA
        JSR dl_slot
        LDA #BLANC
        LDX #decor
        JSR dl_line
        LDA #1
        JSR dl_slot
        LDA #BLANC
        LDX #a1
        JSR dl_line
        JSR dl_compare
        JSR trame
        JSR dl_trace
        ; --- trame 2 : décor recopié + mobile déplacé ---
        JSR dl_begin
        CLRA
        JSR dl_slot
        JSR dl_recopie
        LDA #1
        JSR dl_slot
        LDA #BLANC
        LDX #a2
        JSR dl_line
        JSR dl_compare
        JSR trame
        JSR dl_trace
spin    BRA spin
decor   FCB 60,60,100,60
a1      FCB 60,150,100,150
a2      FCB 60,190,100,190
        INCLUDE "gfx.inc"
        INCLUDE "outils.inc"
`
	p := avecSource(t, "asm", src)
	e := ecranT(t, p, "400")
	if len(e) != 256 {
		t.Fatalf("écran de %d lignes", len(e))
	}
	pix := func(x, y int) byte { return e[255-y][x] }
	att := func(nom string, x, y int, c byte) {
		if g := pix(x, y); g != c {
			t.Errorf("%s (%d,%d) : signe %q, %q attendu", nom, x, y, g, c)
		}
	}
	att("décor recopié", 80, 60, '0')     // slot 0 inchangé d'office (recopie) : survit
	att("mobile neuf", 80, 190, '0')      // slot 1 déplacé : tracé
	att("mobile ancien", 80, 150, '7')    // ... ancienne position effacée
}

// TestGfxOver vérifie l'indicateur de dépassement gf_over : 0 sur une trame normale, 1 quand on range
// plus de segments que la liste n'en tient. Lu via deux octets mémoire.
func TestGfxOver(t *testing.T) {
	const src = `        INCLUDE "depart.inc"
debut   JSR gfx_lists
        JSR prepare
        ; trame qui déborde : GFX_SEGMAX+40 segments dans le slot 0
        JSR dl_begin
        CLRA
        JSR dl_slot
        LDX #GFX_SEGMAX+40
trop    LDA #BLANC
        PSHS X
        LDX #seg
        JSR dl_line
        PULS X
        LEAX -1,X
        CMPX #0
        BNE trop
        LDA gf_over
        STA $C700
        JSR dl_flush
        ; trame normale : trois segments
        JSR dl_begin
        CLRA
        JSR dl_slot
        LDA #BLANC
        LDX #seg
        JSR dl_line
        JSR dl_line
        JSR dl_line
        LDA gf_over
        STA $C701
        JSR dl_flush
spin    BRA spin
seg     FCB 60,60,100,80
        INCLUDE "gfx.inc"
        INCLUDE "outils.inc"
`
	p := avecSource(t, "asm", src)
	lus := cartoucheT(t, p, "400", "m:C700", "m:C701")
	if lus[0] != 1 {
		t.Errorf("gf_over après débordement : %d, attendu 1", lus[0])
	}
	if lus[1] != 0 {
		t.Errorf("gf_over après trame normale : %d, attendu 0", lus[1])
	}
}

// TestGfxDecale vérifie dl_decale : un objet de deux segments tracé en trame 1, puis déplacé de
// (+30, -40) en trame 2 sans recalcul. La nouvelle position est tracée, l'ancienne effacée.
func TestGfxDecale(t *testing.T) {
	const src = `        INCLUDE "depart.inc"
debut   JSR gfx_lists
        JSR prepare
        ; --- trame 1 : objet (slot 0) à sa place d'origine ---
        JSR dl_begin
        CLRA
        JSR dl_slot
        LDA #BLANC
        LDX #s1
        JSR dl_line
        LDA #BLANC
        LDX #s2
        JSR dl_line
        JSR dl_flush
        ; --- trame 2 : même slot déplacé de (+30, -40) ---
        JSR dl_begin
        CLRA
        JSR dl_slot
        LDA #30
        LDB #-40
        JSR dl_decale
        JSR dl_flush
spin    BRA spin
s1      FCB 60,150,100,150
s2      FCB 100,150,100,170
        INCLUDE "gfx.inc"
        INCLUDE "outils.inc"
`
	p := avecSource(t, "asm", src)
	e := ecranT(t, p, "400")
	if len(e) != 256 {
		t.Fatalf("écran de %d lignes", len(e))
	}
	pix := func(x, y int) byte { return e[255-y][x] }
	att := func(nom string, x, y int, c byte) {
		if g := pix(x, y); g != c {
			t.Errorf("%s (%d,%d) : signe %q, %q attendu", nom, x, y, g, c)
		}
	}
	// trame 1 : segment horizontal y=150 de x=60 à 100 ; segment vertical x=100 de y=150 à 170.
	// trame 2 décalée (+30,-40) : horizontal y=110 de x=90 à 130 ; vertical x=130 de y=110 à 130.
	att("décalé horizontal", 110, 110, '0') // milieu du segment déplacé : tracé
	att("décalé vertical", 130, 120, '0')   // milieu du vertical déplacé : tracé
	att("ancien horizontal", 80, 150, '7')  // ancienne position effacée
	att("ancien vertical", 100, 160, '7')   // ancienne position effacée
}

// TestGfxSegmax vérifie qu'un projet règle la capacité d'une liste en définissant GFX_SEGMAX avant
// l'INCLUDE (assemblage conditionnel IFNDEF dans gfx.inc) : à 30, le débordement survient bien avant 320.
func TestGfxSegmax(t *testing.T) {
	const src = `        INCLUDE "depart.inc"
GFX_SEGMAX EQU 30
debut   JSR gfx_lists
        JSR prepare
        JSR dl_begin
        CLRA
        JSR dl_slot
        LDX #50                 ; 50 segments demandés, capacité réglée à 30
trop    LDA #BLANC
        PSHS X
        LDX #seg
        JSR dl_line
        PULS X
        LEAX -1,X
        CMPX #0
        BNE trop
        LDA gf_over
        STA $C700
        JSR dl_flush
spin    BRA spin
seg     FCB 60,60,100,80
        INCLUDE "gfx.inc"
        INCLUDE "outils.inc"
`
	p := avecSource(t, "asm", src)
	lus := cartoucheT(t, p, "400", "m:C700")
	if lus[0] != 1 {
		t.Errorf("gf_over avec GFX_SEGMAX=30 et 50 segments : %d, attendu 1", lus[0])
	}
}
