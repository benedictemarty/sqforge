// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/benedictemarty/sqforge/internal/disque"
)

func TestFormatDonnees(t *testing.T) {
	t.Parallel()
	f := filepath.Join(t.TempDir(), "x.dat")
	met(t, f, "; note\nfichier SCORES\noctets 1, $FF,-1\nmots 5000,-2,$1234\ntexte \"A;B\"\nplace 3\n")
	nom, o, err := litFichier(f)
	verifieErr(t, err)
	vrai(t, fmt.Sprint(nom, o), nom == "SCORES" && bytes.Equal(o, []byte{1, 255, 255, 0x13, 0x88, 0xFF, 0xFE, 0x12, 0x34, 'A', ';', 'B', 0, 0, 0}))
	for texte, motif := range map[string]string{
		"":                                    "première ligne",
		"fichier BEAUCOUPTROP\nplace 1":       "première ligne",
		"fichier A":                           "fichier vide",
		"fichier A\noctets 256":               "x.dat:2 : « 256 »",
		"fichier A\noctets -129":              "« -129 »",
		"fichier A\nmots 65536":               "« 65536 »",
		"fichier A\noctets 1,,2":              "«  »",
		"fichier A\noctets $-1":               "« [$]-1 »",
		"fichier A\ntexte AAA":                "guillemets",
		"fichier A\nplace 0":                  "place",
		"fichier A\nplace 99999999999999":     "place",
		"fichier A\nplace 40000\nplace 40000": "trop gros",
		"fichier A\nrien 1":                   "attendu",
	} {
		met(t, f, texte+"\n")
		_, _, err := litFichier(f)
		refuse(t, err, motif)
	}
}

// Deux fichiers ; le second a trois secteurs, le dernier à moitié plein.
const scoresDat, niveauDat = "fichier scores\nmots 300,200\ntexte \"AB\"\n", "fichier niveau\noctets 7\nplace 598\noctets 9\n"

func avecFichiers(t *testing.T, langage, source string) *Projet {
	p := avecSource(t, langage, source)
	met(t, filepath.Join(p.Dossier, "dessins/a.dat"), scoresDat)
	met(t, filepath.Join(p.Dossier, "dessins/b.dat"), niveauDat)
	return p
}

// Le programme lit les deux fichiers, rend des valeurs en $DE00, puis change le second et compte ses démarrages dans le premier.
var sourcesFichiers = map[string]string{
	"asm": `        INCLUDE "depart.inc"
debut   JSR prepare
        LDX #scores
        LDY #petit_
        LDD #6
        JSR lis_fichier
        STA $DE00
        LDX #niveau
        LDY #grand
        LDD #600
        JSR lis_fichier
        STA $DE01
        LDD petit_
        STD $DE02
        LDA grand
        STA $DE04
        LDA grand+599
        STA $DE05
        LDX petit_
        LEAX 1,X
        STX petit_
        LDX #scores
        LDY #petit_
        LDD #6
        JSR garde_fichier
        STA $DE06
        INC grand+599
        LDX #niveau
        LDY #grand
        LDD #600
        JSR garde_fichier
        STA $DE07
        LDD #601
        JSR lis_fichier
        STA $DE08
        LDA #$55
        STA $DE09
tourne  BRA tourne
petit_  RMB 6
grand   RMB 600
        INCLUDE "dessins.inc"
        INCLUDE "fichiers.inc"
        INCLUDE "outils.inc"
`,
	"c": `#include "squale.h"
static mot petits[3];
static octet grand[600];
#define V ((octet *) 0xDE00)
int main(void)
{
    octet *v = V;
    prepare();
    v[0] = lis_fichier(scores, petits, TAILLE_FICHIER(scores));
    v[1] = lis_fichier(niveau, grand, sizeof(grand));
    v[2] = petits[0] >> 8; v[3] = petits[0] & 255; v[4] = grand[0]; v[5] = grand[599];
    ++petits[0];
    v[6] = garde_fichier(scores, petits, 6);
    ++grand[599];
    v[7] = garde_fichier(niveau, grand, 600);
    v[8] = lis_fichier(niveau, grand, 601);
    v[9] = 0x55;
    for (;;) trame();
}
`,
	"basic": `DIM P%(2),G%(99,2),R(1)
#LIT A,scores,P%:#LIT B,niveau,G%()
POKE 56832,A:POKE 56833,B:DPOKE 56834,P%(0):DPOKE 56836,G%(0,0):POKE 56840,G%(99,2)
P%(0)=P%(0)+1
G%(99,2)=G%(99,2)+1
#GARDE A,scores,P%:#GARDE B,niveau,G%
POKE 56838,A:POKE 56839,B
#LIT A,scores,Z%
POKE 56841,85
500 GOTO 500
IF Z%(1)=2 THEN END
`,
}

var adressesFichiers = []string{"m:DE00", "m:DE01", "m:DE02", "m:DE03", "m:DE04", "m:DE05", "m:DE06", "m:DE07", "m:DE08", "m:DE09"}

func TestFichiers(t *testing.T) {
	t.Parallel()
	origine := moniteurOrigine()
	for langage, source := range sourcesFichiers {
		t.Run(langage, func(t *testing.T) {
			t.Parallel()
			p := avecFichiers(t, langage, source)
			sorties := construitT(t, p)
			d, err := disque.Lit([]byte(lisFichier(t, sorties["disquette"])))
			verifieErr(t, err)
			vrai(t, fmt.Sprint("disquette ", d.Noms(), d.Controle()), d.Controle() == nil && slices.Equal(d.Noms(), []string{"SCORES.DAT", "NIVEAU.DAT", "P.CMD"}))
			for _, moniteur := range []string{"libre", origine} {
				t.Run(filepath.Base(moniteur), func(t *testing.T) {
					t.Parallel()
					if moniteur != "libre" && !existe(moniteur) {
						t.Skip("moniteur d'origine absent")
					}
					// erreurs de lecture, mot, premier et dernier octet, erreurs d'écriture, trop long ou tableau absent, fini
					voulu := func(n, dernier, lu, ecrit int) []int {
						if langage == "basic" {
							return []int{lu, lu, n >> 8, n & 255, 7, 0, ecrit, ecrit, dernier, 85}
						}
						return []int{lu, lu, n >> 8, n & 255, 7, dernier, ecrit, ecrit, 4, 85}
					}
					compare := func(quoi string, vu, voulu []int) {
						t.Helper()
						if !slices.Equal(vu, voulu) {
							t.Errorf("%s : %v, attendu %v", quoi, vu, voulu)
						}
					}
					garde := filepath.Join(t.TempDir(), "g.imd")
					vu := joue(t, moniteur, "disquette", sorties["disquette"], slices.Concat([]string{"900"}, adressesFichiers, []string{"o:" + garde, "r", "900"}, adressesFichiers)...)
					compare("premier démarrage", vu[:10], voulu(300, 9, 0, 0))
					compare("après redémarrage", vu[10:], voulu(301, 10, 0, 0))
					compare("relu d'un fichier", joue(t, moniteur, "disquette", garde, slices.Concat([]string{"900"}, adressesFichiers)...), voulu(301, 10, 0, 0))
					compare("protégée", joue(t, moniteur, "disquette", sorties["disquette"], slices.Concat([]string{"p", "900"}, adressesFichiers)...), voulu(300, 9, 0, 3))
					compare("par cartouche, la disquette dans le lecteur", joue(t, moniteur, "cartouche", sorties["cartouche"], slices.Concat([]string{"d:" + sorties["disquette"], "900"}, adressesFichiers)...), voulu(300, 9, 0, 0))
				})
			}
		})
	}
}

// Sans sa disquette, ou avec celle d'un autre, le programme continue et rien n'est écrit.
func TestFichiersSansDisquette(t *testing.T) {
	t.Parallel()
	p := avecFichiers(t, "asm", sourcesFichiers["asm"])
	rom := construitT(t, p)["cartouche"]
	autre := construitT(t, projetNeuf(t, "asm"))["disquette"]
	avant := joue(t, "libre", "cartouche", rom, slices.Concat([]string{"2500"}, adressesFichiers)...)
	vrai(t, fmt.Sprint("lecteur vide : ", avant), avant[0] == 1 && avant[1] == 1 && avant[6] == 1 && avant[7] == 1 && avant[9] == 85)
	a, b := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")
	vu := joue(t, "libre", "cartouche", rom, slices.Concat([]string{"d:" + autre, "o:" + a, "1500", "o:" + b}, adressesFichiers)...)
	vrai(t, fmt.Sprint("autre disquette : ", vu), vu[0] == 1 && vu[6] == 1 && vu[9] == 85)
	vrai(t, "autre disquette intacte", lisFichier(t, a) == lisFichier(t, b))
}

func TestFichiersRefuses(t *testing.T) {
	t.Parallel()
	for motif, source := range map[string]string{"fichier « rien » inconnu ; connus : scores, niveau": "#LIT A,rien,T%", "n'est pas un tableau": "#GARDE A,scores,T$", "#LIT variable,fichier,tableau attendu": "#LIT scores,T%"} {
		_, err := Construit(avecFichiers(t, "basic", source+"\n"), func(string) {})
		refuse(t, err, motif)
	}
	p := avecFichiers(t, "asm", sourcesFichiers["asm"])
	met(t, filepath.Join(p.Dossier, "dessins/c.dat"), "fichier SCORES\nplace 1\n")
	_, err := Construit(p, func(string) {})
	refuse(t, err, "SCORES.DAT")
}
