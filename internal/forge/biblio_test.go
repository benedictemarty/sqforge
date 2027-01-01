// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Bibliothèques : ce qui est tracé, point par point.

func TestImage(t *testing.T) {
	t.Parallel()
	im := lignesHasard(hasard(3), 60, 40, "."+signes, 1, 2, 20)
	for langage, source := range map[string]string{
		"asm": "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n        LDX #im\n        LDA #30\n        LDB #200\n        JSR image\nici     BRA ici\n" + inclus("dessins", "image", "outils"),
		"c":   "#include \"squale.h\"\nint main(void) { prepare(); image(30, 200, im); for (;;) ; }\n", "basic": "10 HGR:COLOR 7:CLRG\n20 #IMAGE im,30,200\n30 GOTO 30\n"} {
		t.Run(langage, func(t *testing.T) {
			t.Parallel()
			voulu := slices.Repeat([]string{strings.Repeat("7", 256)}, 256)
			for i, x := range im {
				voulu[55+i] = voulu[55+i][:30] + strings.ReplaceAll(x, ".", "7") + voulu[55+i][90:]
			}
			memes(t, ecranT(t, avecSource(t, langage, source, "im.img", "image im 60 40\n"+strings.Join(im, "\n")+"\n")), voulu)
		})
	}
}

func TestImagePleinEcran(t *testing.T) {
	t.Parallel()
	var im []string
	for y := range 256 {
		if y%2 == 1 {
			im = append(im, strings.Repeat(fmt.Sprint(y%7), 256))
		} else {
			im = append(im, strings.Repeat("0", 128)+strings.Repeat("3", 128))
		}
	}
	memes(t, ecranT(t, avecSource(t, "c", "#include \"squale.h\"\nint main(void) { prepare(); image(0, 255, im); for (;;) ; }\n", "im.img", "image im 256 256\n"+strings.Join(im, "\n"))), im)
}

func TestFormesC(t *testing.T) {
	t.Parallel()
	e := ecranT(t, avecSource(t, "c", `#include "squale.h"
int zero;
static octet faux[3];
int main(void)
{
    rect_t a = {10, 100, 8, 8}, b = {17, 93, 8, 8}, c = {18, 100, 8, 8};
    prepare();
    couleur(ROUGE); rectangle(20, 200, 10, 5);
    couleur(VERT); ligne(200, 10, 190, 30); ligne(0, 0, 255, 0);
    couleur(BLEU | SOMBRE); point(255, 255);
    couleur(JAUNE); if (collision(&a, &b)) point(1, 100);
    couleur(CYAN); if (collision(&a, &c)) point(2, 100);
    if (zero || faux[1]) point(3, 100);
    couleur(BLANC); nombre(100, 100, 65535);
    for (;;) ;
}
`))
	plein, vide := "7"+strings.Repeat("3", 10)+"7", strings.Repeat("7", 12)
	memes(t, colonnes(e[54:61], 19, 31), []string{vide, plein, plein, plein, plein, plein, vide})
	vrai(t, "lignes", e[245][200] == '5' && e[225][190] == '5' && e[255] == strings.Repeat("5", 256))
	vrai(t, "point sombre", e[0][255] == 'E')
	vrai(t, "collisions et zéros", e[155][1:4] == "177")
	vrai(t, "nombre", compte(colonnes(e[148:156], 100, 130), "0") > 40)
}

// Après un sprite, les tracés et le texte du BASIC gardent leur couleur et leur taille.
func TestBasicMele(t *testing.T) {
	t.Parallel()
	corps := "10 HGR:COLOR 7:CLRG\n15 COLOR 1\n%s20 PLOT 10,10 TO 50,10\n30 SYMBOL 10,50,\"A\",2,2\n40 SYMBOL 60,50,\"B\"\n50 GOTO 50\n"
	avec := ecranT(t, avecSource(t, "basic", fmt.Sprintf(corps, "16 #SPRITE balle,200,200\n17 #TRAME\n18 T=#TOUCHES\n")))
	sans := ecranT(t, avecSource(t, "basic", fmt.Sprintf(corps, "")))
	memes(t, colonnes(avec, 0, 190), colonnes(sans, 0, 190))
	vrai(t, "trait et sprite", sans[245][10:51] == strings.Repeat("1", 41) && avec[55][202:206] == "4444")
}

func TestBasicEfface(t *testing.T) {
	t.Parallel()
	memes(t, ecranT(t, avecSource(t, "basic", "10 HGR:COLOR 7:CLRG\n20 #SPRITE balle,200,200\n30 #EFFACE balle,200,200\n40 GOTO 40\n")), slices.Repeat([]string{strings.Repeat("7", 256)}, 256))
}

// Une partie jouée : le panier bouge, la barre du temps s'use, puis la partie finit.
func TestExempleCueille(t *testing.T) {
	t.Parallel()
	f := filepath.Join(t.TempDir(), "e")
	cartoucheT(t, copieExemple(t, "cueille"), "200", "+e", "20", "-e", "30", "s:"+f+"a", "+g", "40", "-g", "5", "s:"+f+"b", "1800", "s:"+f+"c")
	a, b, c := litPPM(t, f+"a"), litPPM(t, f+"b"), litPPM(t, f+"c")
	gauche := func(e []string) int {
		m := 256
		for _, x := range e[20:] {
			if k := strings.IndexByte(x, '9'); k >= 0 {
				m = min(m, k)
			}
		}
		return m
	}
	temps := func(e []string) int { return strings.Count(e[9], "5") }
	vrai(t, "la cerise", compte(a, "3") >= 25)
	vrai(t, "le panier va à gauche", gauche(b) < gauche(a)-20)
	vrai(t, "le temps passe", 0 < temps(b) && temps(b) < temps(a) && temps(a) <= 150)
	vrai(t, "la partie finit", temps(c) == 0 && compte(c[115:130], "2") > 0)
}

func TestExemples(t *testing.T) {
	t.Parallel()
	t.Run("vitrine", func(t *testing.T) {
		t.Parallel()
		e := ecranT(t, copieExemple(t, "vitrine"), "700")
		_, mer, err := litImage(filepath.Join(racine, "exemples/vitrine/dessins/mer.img"))
		verifieErr(t, err)
		for i := range mer {
			mer[i] = strings.ReplaceAll(mer[i], ".", "7")
		}
		memes(t, colonnes(e[25:97], 64, 192), mer)
	})
	t.Run("etoiles", func(t *testing.T) {
		t.Parallel()
		e := ecranT(t, copieExemple(t, "etoiles"), "700")
		ciel := colonnes(e[60:200], 0, 190)
		vrai(t, "les étoiles", 140*190-compte(ciel, "7") > 25)
		vrai(t, "l'aile du vaisseau", strings.Contains(e[229], strings.Repeat("0", 16)))
	})
}
