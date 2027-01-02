// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"math/rand/v2"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Le joueur 6809 et celui de l'atelier écrivent les mêmes registres, battement par battement.

// air au hasard : silences longs, coupures, arpèges, bruits.
func air(h *rand.Rand) string {
	t := fmt.Sprintf("musique air %d\n", entre(h, 1, 4))
	for _, s := range "PBTX" {
		v := lignesHasard(h, choix(h, 1, 2, 9, 30), 1, "0123456789ABCDEF", 1)[0]
		t += fmt.Sprintf("instrument %c i%c %s", s, s, v) + choix(h, "", fmt.Sprintf(" bruit %d", entre(h, 1, 31)), fmt.Sprintf(" bruit %d seul", entre(h, 1, 31)))
		if h.IntN(2) == 1 {
			t += " arpege"
			for range entre(h, 1, 6) {
				t += fmt.Sprint(" ", h.IntN(13))
			}
		}
		t += "\n"
	}
	case_ := func() string {
		switch x := h.Float64(); {
		case x < .5:
			return "...."
		case x < .6:
			return "===="
		}
		return choix(h, notes...) + fmt.Sprint(entre(h, 1, 7)) + choix(h, "P", "B", "T", "X")
	}
	var l []string
	for len(l) < 40 {
		if h.Float64() < .08 {
			l = append(l, slices.Repeat([]string{".... .... ...."}, choix(h, 1, 2, 130))...)
		} else {
			l = append(l, case_()+" "+case_()+" "+case_())
		}
	}
	if h.Float64() < .7 {
		l = slices.Insert(l, h.IntN(len(l)), "reprise")
	}
	return t + strings.Join(l, "\n") + "\n"
}

func effetsT(h *rand.Rand) string {
	t := ""
	for k := range 3 {
		t += fmt.Sprintf("effet e%d\n", k)
		for range entre(h, 1, 20) {
			t += fmt.Sprintln(choix(h, 0, entre(h, 1, 4095)), h.IntN(16), choix(h, 0, entre(h, 1, 31)))
		}
	}
	return t
}

// registres attendus, onze par battement, d'après web/son.js.
func registres(t *testing.T, d *Projet, n int, mus bool, quand ...string) [][]int {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node absent")
	}
	a := "-"
	if mus {
		a = filepath.Join(d.Dossier, "dessins/a.mus")
	}
	o, err := exec.Command("node", append([]string{filepath.Join(racine, "tests/registres.js"), a, filepath.Join(d.Dossier, "dessins/b.son"), strconv.Itoa(n)}, quand...)...).Output()
	verifieErr(t, err)
	var r [][]int
	for _, x := range lignes(string(o)) {
		var l []int
		for _, v := range strings.Fields(x) {
			k, err := strconv.Atoi(v)
			verifieErr(t, err)
			l = append(l, k)
		}
		r = append(r, l)
	}
	return r
}

func parOnze(v []int) [][]int { return slices.Collect(slices.Chunk(v, 11)) }

// compare les deux suites, départ calé sur le premier battement ; l'une peut finir avant l'autre.
func compare(t *testing.T, vu []int, voulu [][]int) {
	t.Helper()
	reel, ecart := parOnze(vu), ""
	for d := range min(200, len(reel)) {
		bon := true
		for k := 0; bon && k < len(voulu); k++ {
			if d+k >= len(reel) || !slices.Equal(reel[d+k], voulu[k]) {
				bon = false
				if k > 3 {
					ecart = fmt.Sprintf("battement %d : %v, %v attendu", k, reel[min(d+k, len(reel)-1)], voulu[k])
				}
			}
		}
		if bon {
			return
		}
	}
	t.Error("les deux joueurs diffèrent ;", ecart)
}

func TestRegistres(t *testing.T) {
	t.Parallel()
	for graine := range 6 {
		t.Run(fmt.Sprint(graine), func(t *testing.T) {
			t.Parallel()
			h := hasard(graine)
			var quand []string
			bruits := ""
			for range 6 {
				k, e := entre(h, 5, 379), h.IntN(3)
				quand = append(quand, fmt.Sprintf("%d:%d", k, e))
				bruits += fmt.Sprintf("if (k == %d) bruitage(e%d); ", k, e)
			}
			lance := "musique(air);"
			if graine == 5 {
				lance = ""
			}
			p := avecSource(t, "c", fmt.Sprintf(`#include "squale.h"
int main(void)
{
    mot k;
    octet r;
    prepare();
    for (r = 0; r < 7; ++r) son(r, 0);
    for (k = 0; k < 150; ++k) trame();
    %s
    for (k = 0; ; ++k) {
        %s
        trame();
    }
}
`, lance, bruits), "a.mus", air(h), "b.son", effetsT(h))
			compare(t, cartoucheT(t, p, "1", "a:700"), registres(t, p, 400, graine != 5, quand...))
		})
	}
}

func TestMusiqueAsmEtBasic(t *testing.T) {
	t.Parallel()
	h := hasard(77)
	a, e := air(h), effetsT(h)
	t.Run("asm", func(t *testing.T) {
		t.Parallel()
		p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n        LDB #0\nzero    TFR B,A\n        PSHS B\n        CLRB\n        JSR son\n        PULS B\n        INCB\n        CMPB #7\n"+
			"        BNE zero\n        LDX #air\n        JSR musique\nboucle  JSR trame\n        JSR joue\n        BRA boucle\n"+inclus("dessins", "sprites", "musique", "outils"), "a.mus", a, "b.son", e)
		compare(t, cartoucheT(t, p, "1", "a:900"), registres(t, p, 250, true))
	})
	t.Run("basic", func(t *testing.T) { // le BASIC peut mettre plus d'une image par tour : même suite d'états, durées à part
		t.Parallel()
		p := avecSource(t, "basic", "10 #CADENCE 1:#MUSIQUE air\n20 #TRAME\n30 GOTO 20\n", "a.mus", a, "b.son", e)
		etats := func(l [][]int) []string {
			var r []string
			for _, x := range l {
				if s := fmt.Sprint(x[7:]); r == nil || r[len(r)-1] != s {
					r = append(r, s)
				}
			}
			return r
		}
		reel, voulu := etats(parOnze(cartoucheT(t, p, "1", "a:900"))), etats(registres(t, p, 250, true))
		voulu = voulu[3:min(40, len(voulu))]
		vrai(t, "même suite de volumes et de mélanges", strings.Contains(strings.Join(reel, ","), strings.Join(voulu, ",")))
	})
}

// Cadence 2 : deux fois plus vite. silence() arrête tout, puis note() marche comme avant.
func TestCadenceEtSilence(t *testing.T) {
	t.Parallel()
	const a = "musique air 50\ninstrument P p F\nC-4P .... ....\n==== .... ....\n"
	for c, voulu := range map[int]int{1: 50, 2: 25} {
		n := 0
		for _, r := range parOnze(cartoucheT(t, avecSource(t, "c", fmt.Sprintf("#include \"squale.h\"\nint main(void) { prepare(); cadence(%d); musique(air); for (;;) trame(); }\n", c), "a.mus", a), "1", "a:300")) {
			if r[8] == 15 {
				n++
			}
		}
		if n != voulu {
			t.Errorf("cadence %d : %d images, %d attendues", c, n, voulu)
		}
	}
	r := cartoucheT(t, avecSource(t, "c", "#include \"squale.h\"\nint main(void) { octet k; prepare(); musique(air); for (k = 0; k < 9; ++k) trame(); silence(); note(500, 7); for (;;) trame(); }\n", "a.mus", a), "200", "a:1")
	vrai(t, fmt.Sprint(r), slices.Equal(r[:2], []int{500 & 255, 500 >> 8}) && slices.Equal(r[7:], []int{0x38, 7, 0, 0}))
}

func TestMusiqueRefusee(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.mus")
	const d = "musique a 5\ninstrument P p F"
	for _, x := range []string{"", "musique a 0\n", "musique a 5\n", d + "\n", "musique a 5\nC-4P .... ....", d + "\nC-9P .... ....", "musique a 5\ninstrument P p G\n.... .... ....", d + "\n.... ....", d + " arpege 24\nB-8P .... ....",
		d + " bruit 32\n.... .... ....", d + "\nE#4P .... ....", d + "\n.... .... ....\nreprise", d + "\ninstrument P q F\n.... .... ....", d + "\nreprise\nreprise\n.... .... ...."} {
		met(t, f, x)
		_, _, err := litMusique(f)
		refuse(t, err, "a.mus")
	}
	for _, x := range []string{"", "1 2", "effet a", "effet a\n4096 1", "effet a\n1 16", "effet a\n1 1 32", "effet a\n" + strings.Repeat("1 1\n", 256)} {
		met(t, f, x)
		_, err := litBruitages(f)
		refuse(t, err, "a.mus")
	}
}

func TestSuite(t *testing.T) {
	vide, pas := []byte{0, 0, 0}, []byte{1, 0, 1}
	for n, voulu := range map[int]string{0: "010001010001", 1: "01000180010001", 127: "010001FE010001", 128: "010001FE80010001", 254: "010001FEFE010001"} {
		if o := fmt.Sprintf("%X", suite(slices.Concat([][]byte{pas}, slices.Repeat([][]byte{vide}, n), [][]byte{pas}))); o != voulu {
			t.Error(n, o)
		}
	}
}

// son_lance joue un bruitage sur n'importe quelle voie : ici A (registres 0,1,8) et B (2,3,9) en même temps.
func TestSonMultiVoies(t *testing.T) {
	t.Parallel()
	son := "effet vA\n0 5 0\n100 9 0\n0 3 7\neffet vB\n200 12 0\n0 4 0\n"
	p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n"+
		"        LDX #vA\n        LDA #0\n        LDB #0\n        JSR son_lance\n"+ // voie A (0), priorité 0
		"        LDX #vB\n        LDA #0\n        LDB #1\n        JSR son_lance\n"+ // voie B (1), priorité 0
		"boucle  JSR trame\n        JSR joue\n        BRA boucle\n"+inclus("dessins", "sprites", "musique", "outils"), "x.son", son)
	r := parOnze(cartoucheT(t, p, "1", "a:60"))
	i := -1
	for k := 0; k+2 < len(r); k++ {
		if r[k][8] == 5 && r[k+1][8] == 9 && r[k+2][8] == 3 { // volume de la voie A : 5 puis 9 puis 3
			i = k
			break
		}
	}
	if i < 0 {
		t.Fatalf("séquence de la voie A absente : %v", r)
	}
	vrai(t, fmt.Sprint("période de la voie A au 2e battement ", r[i+1]), r[i+1][0] == 100 && r[i+1][1] == 0)
	vrai(t, fmt.Sprint("bruit de la voie A au 3e battement ", r[i+2]), r[i+2][6] == 7 && r[i+2][7] == 0x31)
	vrai(t, fmt.Sprint("voie B en même temps ", r[i], r[i+1]), r[i][9] == 12 && r[i][2] == 200 && r[i][3] == 0 && r[i+1][9] == 4)
}

// La priorité : un bruitage n'est pas coupé par un moins prioritaire, mais l'est par un de priorité égale ou supérieure.
func TestSonPriorite(t *testing.T) {
	t.Parallel()
	son := "effet brzz\n" + strings.Repeat("400 15 0\n", 8) + "effet brxx\n0 2 0\n0 2 0\neffet bryy\n300 7 0\n300 7 0\n300 7 0\n"
	prog := func(deux string) string {
		return "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n" +
			"        LDX #brzz\n        LDA #5\n        LDB #2\n        JSR son_lance\n" + deux +
			"boucle  JSR trame\n        JSR joue\n        BRA boucle\n" + inclus("dessins", "sprites", "musique", "outils")
	}
	// priorité 1 < 5 : refusé, « brzz » continue (volume 15, période 400)
	refus := parOnze(cartoucheT(t, avecSource(t, "asm", prog("        LDX #brxx\n        LDA #1\n        LDB #2\n        JSR son_lance\n"), "x.son", son), "1", "a:40"))
	vu := false
	for _, b := range refus {
		if b[10] == 15 && b[4] == 144 && b[5] == 1 { // voie C : volume 15, période 400 = $190
			vu = true
		}
		vrai(t, fmt.Sprint("le bruitage prioritaire n'est pas coupé par un moins prioritaire ", b), b[10] != 2)
	}
	vrai(t, "« brzz » a bien joué", vu)
	// priorité 5 = 5 : remplace, « bryy » joue (volume 7, période 300 = $12C)
	repl := parOnze(cartoucheT(t, avecSource(t, "asm", prog("        LDX #bryy\n        LDA #5\n        LDB #2\n        JSR son_lance\n"), "x.son", son), "1", "a:40"))
	vu = false
	for _, b := range repl {
		if b[10] == 7 && b[4] == 44 && b[5] == 1 {
			vu = true
		}
	}
	vrai(t, fmt.Sprint("un bruitage de priorité égale remplace ", repl), vu)
}

// son_fond : un bruitage de fond en boucle, au volume réglable, qui reprend à la fin d'un bruitage lancé par-dessus.
func TestSonFond(t *testing.T) {
	t.Parallel()
	t.Run("boucle", func(t *testing.T) {
		t.Parallel()
		p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n"+
			"        LDX #souf\n        LDA #8\n        LDB #0\n        JSR son_fond\n"+ // fond voie A, volume 8
			"boucle  JSR trame\n        JSR joue\n        BRA boucle\n"+inclus("dessins", "sprites", "musique", "outils"), "x.son", "effet souf\n50 15 0\n80 15 0\n")
		r := parOnze(cartoucheT(t, p, "1", "a:40"))
		i := -1
		for k := 0; k+2 < len(r); k++ { // volume mis à l'échelle 15*(8+1)/16 = 8 ; périodes 50 puis 80, en boucle
			if r[k][8] == 8 && r[k][0] == 50 && r[k+1][8] == 8 && r[k+1][0] == 80 && r[k+2][0] == 50 {
				i = k
				break
			}
		}
		if i < 0 {
			t.Fatalf("fond en boucle absent : %v", r)
		}
	})
	t.Run("reprise", func(t *testing.T) {
		t.Parallel()
		son := "effet souc\n60 15 0\n60 15 0\n60 15 0\neffet boum\n0 2 9\n0 2 9\n"
		p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n"+
			"        LDX #souc\n        LDA #15\n        LDB #2\n        JSR son_fond\n"+ // fond voie C, plein volume
			"        LDX #boum\n        LDA #5\n        LDB #2\n        JSR son_lance\n"+ // bruitage par-dessus
			"boucle  JSR trame\n        JSR joue\n        BRA boucle\n"+inclus("dessins", "sprites", "musique", "outils"), "x.son", son)
		r := parOnze(cartoucheT(t, p, "1", "a:40"))
		boum, fond := -1, -1
		for k, b := range r { // d'abord le bruitage (volume 2), puis le fond reprend (volume 15, période 60)
			if b[10] == 2 {
				boum = k
			}
			if boum >= 0 && b[10] == 15 && b[4] == 60 && b[5] == 0 {
				fond = k
				break
			}
		}
		vrai(t, fmt.Sprint("le bruitage joue puis le fond reprend ", r), boum >= 0 && fond > boum)
	})
}

// arrete coupe aussi les fonds en boucle (pas seulement la musique et les bruitages ponctuels).
func TestSonArrete(t *testing.T) {
	t.Parallel()
	p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n"+
		"        LDX #souf\n        LDA #15\n        LDB #2\n        JSR son_fond\n"+
		"        LDB #5\nb1      JSR trame\n        JSR joue\n        DECB\n        BNE b1\n"+ // cinq battements de fond
		"        JSR arrete\n"+
		"boucle  JSR trame\n        JSR joue\n        BRA boucle\n"+inclus("dessins", "sprites", "musique", "outils"), "x.son", "effet souf\n0 15 31\n")
	r := parOnze(cartoucheT(t, p, "1", "a:40"))
	vu := false
	for _, b := range r {
		if b[10] == 15 {
			vu = true
		}
	}
	vrai(t, "le fond a bien joué d'abord", vu)
	fin, muet := r[len(r)-5:], true
	for _, b := range fin {
		if b[10] != 0 {
			muet = false
		}
	}
	vrai(t, fmt.Sprint("arrete coupe le fond ", fin), muet)
}

// son_trame : l'interruption de trame avance le son toute seule, sans que le programme appelle « joue ».
func TestSonTrame(t *testing.T) {
	t.Parallel()
	p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n"+
		"        LDX #tr\n        LDA #15\n        LDB #0\n        JSR son_fond\n"+ // fond voie A, plein volume
		"        JSR son_trame\n"+
		"ici     BRA ici\n"+inclus("dessins", "sprites", "musique", "outils"), "x.son", "effet tr\n0 5 0\n0 9 0\n0 13 0\n")
	r := parOnze(cartoucheT(t, p, "1", "a:40"))
	i := -1
	for k := 0; k+2 < len(r); k++ { // le fond avance 5, 9, 13 sur la voie A alors que la boucle ne fait que « BRA ici »
		if r[k][8] == 5 && r[k+1][8] == 9 && r[k+2][8] == 13 {
			i = k
			break
		}
	}
	vrai(t, fmt.Sprint("l'interruption de trame avance le son sans appel à joue ", r), i >= 0)
}

// Le raccourci « fond calme » (8.12d) ne doit jamais sauter une mise à jour attendue : ni une coupure, ni la musique.
func TestSonCalme(t *testing.T) {
	t.Parallel()
	t.Run("stop", func(t *testing.T) { // un fond d'un battement se stabilise (drapeau levé), puis son_stop doit bien couper la voie
		t.Parallel()
		p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n"+
			"        LDX #fondx\n        LDA #15\n        LDB #0\n        JSR son_fond\n"+
			"        LDB #10\nc1      JSR trame\n        JSR joue\n        DECB\n        BNE c1\n"+ // dix battements : le fond se stabilise
			"        LDB #0\n        JSR son_stop\n"+
			"boucle  JSR trame\n        JSR joue\n        BRA boucle\n"+inclus("dessins", "sprites", "musique", "outils"), "x.son", "effet fondx\n0 15 31\n")
		r := parOnze(cartoucheT(t, p, "1", "a:40"))
		vu := false
		for _, b := range r {
			if b[8] == 15 {
				vu = true
			}
		}
		vrai(t, "le fond a bien joué", vu)
		fin, muet := r[len(r)-5:], true
		for _, b := range fin {
			if b[8] != 0 {
				muet = false
			}
		}
		vrai(t, fmt.Sprint("son_stop coupe le fond malgré le drapeau calme ", fin), muet)
	})
	t.Run("musique", func(t *testing.T) { // la musique tourne par-dessus un fond d'un battement : le drapeau ne doit pas la figer
		t.Parallel()
		a := air(hasard(31))
		p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n"+
			"        LDX #fondx\n        LDA #15\n        LDB #2\n        JSR son_fond\n"+ // fond sur la voie C
			"        LDX #air\n        JSR musique\n"+
			"boucle  JSR trame\n        JSR joue\n        BRA boucle\n"+inclus("dessins", "sprites", "musique", "outils"), "air.mus", a, "x.son", "effet fondx\n0 15 31\n")
		r := parOnze(cartoucheT(t, p, "1", "a:300"))
		vus := map[string]bool{}
		for _, b := range r {
			vus[fmt.Sprint(b[:4], b[8], b[9])] = true // voies A et B, pilotées par la musique
		}
		vrai(t, fmt.Sprint("la musique continue d'avancer par-dessus le fond (", len(vus), " états distincts)"), len(vus) >= 3)
	})
}

// Le joueur laisse l'essentiel de l'image au jeu : trois voies, arpège et bruit.
func TestCoutDuJoueur(t *testing.T) {
	t.Parallel()
	p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n        LDX #air\n        JSR musique\n        LDX #0\nencore  JSR joue\n        LEAX 1,X\n        STX $C300\n        BRA encore\n"+inclus("dessins", "sprites", "musique", "outils"),
		"a.mus", "musique air 1\ninstrument P p FEDCBA98765432 bruit 9 arpege 0 4 7\nreprise\nC-4P E-7P G-7P\nD-7P F-7P A-7P\n")
	r := cartoucheT(t, p, "50", "m:C300", "m:C301", "200", "m:C300", "m:C301")
	cycles := 200 * 17472 / ((r[2]-r[0])*256 + r[3] - r[1])
	t.Log("joue :", cycles, "cycles")
	vrai(t, "moins d'un sixième de l'image", cycles < 17472/6)
}
