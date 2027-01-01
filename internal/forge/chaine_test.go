// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/benedictemarty/sqforge/internal/disque"
)

// Chaque langage, par chaque support, dans l'émulateur : la balle est tracée au bon endroit et suit les touches.

var dessinBalle = []string{"77444477", "74004447", "40044444", "40444444", "44444444", "4444444C", "744444C7", "7744CC77"}

// balle rend la place de la balle, y vers le haut ; -1 si elle n'y est pas.
func balle(e []string) (int, int) {
	for y := 20; y < 249; y++ {
		for x := 0; x+8 <= 256; x++ {
			if slices.Equal(colonnes(e[y:y+8], x, x+8), dessinBalle) {
				return x, 255 - y
			}
		}
	}
	return -1, -1
}

func TestSupports(t *testing.T) {
	t.Parallel()
	origine := os.Getenv("PHOSQUALE")
	if origine == "" {
		origine = filepath.Join(filepath.Dir(Racine), "Phosquale")
	}
	origine = filepath.Join(origine, "roms/sqmon_2r1.bin")
	for _, langage := range Langages {
		t.Run(langage, func(t *testing.T) {
			t.Parallel()
			p := projetNeuf(t, langage)
			sorties := construitT(t, p)
			d, err := disque.Lit([]byte(lisFichier(t, sorties["disquette"])))
			verifieErr(t, err)
			vrai(t, "disquette saine", d.Controle() == nil && slices.Equal(d.Noms(), []string{"P.CMD"}))
			for _, s := range Supports {
				for _, moniteur := range []string{"libre", origine} {
					t.Run(s+"-"+filepath.Base(moniteur), func(t *testing.T) {
						t.Parallel()
						if moniteur != "libre" && !existe(moniteur) {
							t.Skip("moniteur d'origine absent")
						}
						f := filepath.Join(t.TempDir(), "e")
						ordres := map[string][]string{"cartouche": {"400"}, "cassette": {"50", "k:e", "6000"}, "disquette": {"500"}}[s]
						if s == "cassette" && langage == "basic" {
							ordres = []string{"50", "k:e", "18000"}
						}
						joue(t, moniteur, s, sorties[s], append(ordres, "s:"+f+"0", "+d", "60", "-d", "20", "s:"+f+"1", "+h", "60", "-h", "20", "s:"+f+"2")...)
						x0, y0 := balle(litPPM(t, f+"0"))
						x1, y1 := balle(litPPM(t, f+"1"))
						x2, y2 := balle(litPPM(t, f+"2"))
						if x0 != 124 || y0 != 130 || x1 <= x0+10 || y1 != y0 || x2 != x1 || y2 <= y1+10 {
							t.Error(x0, y0, x1, y1, x2, y2)
						}
					})
				}
			}
		})
	}
}

func TestFautes(t *testing.T) {
	t.Parallel()
	for nom, c := range map[string][3]string{
		"asm-etiquette": {"asm", "        INCLUDE \"depart.inc\"\ndebut   LDA #rien\nfin\n", `main\.asm:2`},
		"asm-depart":    {"asm", "debut   RTS\n", "depart.inc"},
		"asm-long":      {"asm", "        INCLUDE \"depart.inc\"\ndebut   RTS\n        ORG $BDFF\n        FDB 1\nfin\n", "trop long"},
		"c-inconnu":     {"c", "#include \"squale.h\"\nint main(void)\n{\n    rien();\n}\n", `main\.c:4`},
		"c-long":        {"c", "#include \"squale.h\"\nconst octet t[50000] = {1};\nint main(void) { return t[0]; }\n", "."},
		"basic":         {"basic", "10 PRINT 1\n20 PRINT )(\n", `main\.bas:2`},
	} {
		t.Run(nom, func(t *testing.T) {
			t.Parallel()
			p := projetNeuf(t, c[0])
			construitT(t, p)
			met(t, p.Sources[0], c[1])
			_, err := Construit(p, func(string) {})
			refuse(t, err, c[2])
			for _, s := range Supports { // pas de vieille sortie laissée pour neuve
				vrai(t, s+" ôtée", !existe(p.Sortie(s)))
			}
		})
	}
}

// Une machine sans compilateur C le dit clairement.
func TestSansCompilateur(t *testing.T) {
	avant := Racine
	defer func() { Racine = avant }()
	Racine = t.TempDir()
	t.Setenv("PATH", Racine)
	_, err := Construit(projetNeuf(t, "c"), func(string) {})
	refuse(t, err, "make cmoc")
	construitT(t, projetNeuf(t, "asm"))
	construitT(t, projetNeuf(t, "basic"))
}

// Les mêmes sources donnent les mêmes octets.
func TestReproductible(t *testing.T) {
	t.Parallel()
	p := copieExemple(t, "vitrine")
	a := lisFichier(t, construitT(t, p)["cartouche"])
	vrai(t, "deux constructions identiques", a == lisFichier(t, construitT(t, p)["cartouche"]) && strings.HasPrefix(a, "\x1a\x50"))
}
