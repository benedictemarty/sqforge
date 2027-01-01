// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Décors : cartes tirées au hasard, comparées point par point à un modèle.

const signesT = ".#ABCDEF"

// modele : une carte, sa vue, et l'écran qu'on doit voir.
type modele struct {
	cote, l, n, x, y int // côté d'une tuile, taille de la carte, coin à l'écran
	c, i, w, v       int // coin et taille de la vue, en tuiles
	tuiles           [][]string
	genres           []int
	carte            [][]int
}

func nouveauModele(h *rand.Rand, cote, l, n, x, y int) *modele {
	m := &modele{cote: cote, l: l, n: n, x: x, y: y, w: min(l, (256-x)/cote), v: min(n, (y+1)/cote)}
	for k := range signesT {
		p := slices.Repeat([]string{strings.Repeat("7", cote)}, cote)
		if k > 0 {
			p = lignesHasard(h, cote, cote, "35353535353535353535353535"+"."+signes, 1)
		}
		m.tuiles, m.genres = append(m.tuiles, p), append(m.genres, h.IntN(256))
	}
	for range n {
		r := make([]int, l)
		for k := range r {
			r[k] = h.IntN(len(signesT))
		}
		m.carte = append(m.carte, r)
	}
	return m
}

func (m *modele) fichiers() []string {
	t := fmt.Sprintf("tuiles jeu %d\n", m.cote)
	for k, s := range signesT {
		t += fmt.Sprintf("tuile %c n%d %d\n%s\n", s, k, m.genres[k], strings.Join(m.tuiles[k], "\n"))
	}
	c := fmt.Sprintf("carte terrain jeu %d %d\n", m.l, m.n)
	for _, r := range m.carte {
		for _, k := range r {
			c += signesT[k : k+1]
		}
		c += "\n"
	}
	return []string{"t.til", t, "c.map", c}
}

func (m *modele) vue(c, i int) { m.c, m.i = min(c, m.l-m.w), min(i, m.n-m.v) }

// sous rend le numéro et le genre de la tuile sous un point de l'écran.
func (m *modele) sous(x, y int) []int {
	if x >= m.x && y <= m.y {
		if k, r := (x-m.x)/m.cote, (m.y-y)/m.cote; k < m.w && r < m.v {
			t := m.carte[r+m.i][k+m.c]
			return []int{t, m.genres[t]}
		}
	}
	return []int{255, 255}
}

func (m *modele) ecran() []string {
	e := make([][]byte, 256)
	for y := range e {
		e[y] = []byte(strings.Repeat("7", 256))
	}
	for r := range m.v {
		for k := range m.w {
			for b, x := range m.tuiles[m.carte[r+m.i][k+m.c]] {
				copy(e[255-m.y+r*m.cote+b][m.x+k*m.cote:], strings.ReplaceAll(x, ".", "7"))
			}
		}
	}
	s := make([]string, 256)
	for y := range e {
		s[y] = string(e[y])
	}
	return s
}

func TestDecorHasard(t *testing.T) {
	t.Parallel()
	for cas, c := range [][5]int{{8, 70, 9, 3, 200}, {8, 32, 32, 0, 255}, {16, 20, 20, 0, 223}, {16, 5, 3, 250, 100}, {16, 40, 6, 17, 255}, {32, 11, 9, 0, 255}, {32, 3, 3, 100, 120}} {
		t.Run(fmt.Sprint(cas), func(t *testing.T) {
			t.Parallel()
			h := hasard(cas)
			m := nouveauModele(h, c[0], c[1], c[2], c[3], c[4])
			dessins := m.fichiers()
			// un tiers des actions : retracer sous des zones noircies, dans la vue, à ses bords et dehors
			var actes strings.Builder
			for k := range 36 {
				switch k % 3 {
				case 0:
					c, i := h.IntN(m.l+3), h.IntN(m.n+3)
					m.vue(c, i)
					fmt.Fprintf(&actes, "vue_carte(%d, %d);\n", c, i)
				case 1:
					c, i, u := choix(h, m.c, m.c+m.w-1, h.IntN(m.l+2))&255, choix(h, m.i, h.IntN(m.n+2)), h.IntN(len(signesT)+1)
					if c < m.l && i < m.n && u < len(signesT) {
						m.carte[i][c] = u
					}
					fmt.Fprintf(&actes, "pose_tuile(%d, %d, %d);\n", c, i, u)
				default:
					fmt.Fprintf(&actes, "noircit(%d, %d, %d, %d);\n", h.IntN(256), h.IntN(256), entre(h, 1, 39), entre(h, 1, 39))
				}
			}
			points := [][2]int{{m.x, m.y}, {255, 0}, {0, 255}, {min(255, m.x+m.w*m.cote), m.y}}
			for range 40 {
				points = append(points, [2]int{h.IntN(256), h.IntN(256)})
			}
			voulus := []int{77}
			ordres := []string{"2500", "m:C2FF"}
			for k, p := range points {
				voulus = append(voulus, m.sous(p[0], p[1])...)
				fmt.Fprintf(&actes, "*r++ = tuile_en(%d, %d); *r++ = genre_en(%d, %d);\n", p[0], p[1], p[0], p[1])
				ordres = append(ordres, fmt.Sprintf("m:%X", 0xC300+2*k), fmt.Sprintf("m:%X", 0xC301+2*k))
			}
			p := avecSource(t, "c", fmt.Sprintf(`#include "squale.h"
static void noircit(octet x, octet y, octet l, octet h)
{
    octet k = 255 - x, n = y;                                 /* la part du rectangle qui est dans l'écran */
    couleur(NOIR);
    rectangle(x, y, l - 1 > k ? k + 1 : l, h - 1 > n ? n + 1 : h);
    retrace(x, y, l, h);
}
int main(void)
{
    octet *r = (octet *)0xC300;
    prepare();
    montre_carte(%d, %d, terrain);
    %s
    *(octet *)0xC2FF = 77;
    for (;;) ;
}
`, m.x, m.y, actes.String()), dessins...)
			f := filepath.Join(t.TempDir(), "e.ppm")
			if lus := cartoucheT(t, p, append(ordres, "s:"+f)...); !slices.Equal(lus, voulus) {
				t.Errorf("lu     %v\nvoulu  %v", lus, voulus)
			}
			memes(t, litPPM(t, f), m.ecran())
		})
	}
}

func TestDecorAutresLangages(t *testing.T) {
	t.Parallel()
	for langage, source := range map[string]string{
		"asm": "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n        LDX #terrain\n        LDA #16\n        LDB #199\n        JSR montre_carte\n" +
			"        LDA #2\n        STA tuile\n        LDA #3\n        LDB #1\n        JSR pose_tuile\n        LDA #4\n        LDB #2\n        JSR vue_carte\nici     BRA ici\n" + inclus("dessins", "decor", "sprites", "outils"),
		"basic": "10 HGR:COLOR 7:CLRG\n20 #CARTE terrain,16,199\n30 #POSE jeu_n2,3,1\n40 #VUE 4,2\n50 #SPRITE balle,100,100\n60 #EFFACE balle,100,100\n70 #RETRACE 100,100,8,8\n" +
			"80 #TUILE N,40,150:#GENRE G,40,150:#GENRE H,2,2\n90 POKE 58800,N:POKE 58801,G:POKE 58802,H\n95 POKE 58803,77\n99 GOTO 99\n"} {
		t.Run(langage, func(t *testing.T) {
			t.Parallel()
			m := nouveauModele(hasard(9), 16, 30, 20, 16, 199)
			p := avecSource(t, langage, source, m.fichiers()...)
			m.carte[1][3] = 2
			m.vue(4, 2)
			f := filepath.Join(t.TempDir(), "e.ppm")
			ordres, voulus := []string{"900", "s:" + f}, []int(nil)
			if langage == "basic" { // 58800 = E5B0 : dans le bloc de la forge ; l'essai n'écrit qu'après le dernier appel
				ordres, voulus = append(ordres, "m:E5B0", "m:E5B1", "m:E5B2", "m:E5B3"), append(m.sous(40, 150), 255, 77)
			}
			if lus := cartoucheT(t, p, ordres...); !slices.Equal(lus, voulus) {
				t.Error(lus, voulus)
			}
			memes(t, litPPM(t, f), m.ecran())
		})
	}
}

// Chaque gemme et la porte s'atteignent depuis le départ, et le compte du programme est juste.
func TestMineCarte(t *testing.T) {
	d := filepath.Join(racine, "exemples/mine")
	j, err := litTuiles(filepath.Join(d, "dessins/mine.til"))
	verifieErr(t, err)
	c, err := litCarte(filepath.Join(d, "dessins/niveau.map"), []*jeu{j})
	verifieErr(t, err)
	compte := map[int]int{}
	genre := func(k int) int { return j.tuiles[c.cases[k]].genre }
	vus, pile := map[int]bool{c.largeur + 1: true}, []int{c.largeur + 1}
	for len(pile) > 0 {
		k := pile[len(pile)-1]
		pile = pile[:len(pile)-1]
		for _, v := range []int{k - 1, k + 1, k - c.largeur, k + c.largeur} {
			if genre(v) != 1 && !vus[v] {
				vus[v] = true
				pile = append(pile, v)
			}
		}
	}
	for k := range c.cases {
		if g := genre(k); g == 2 || g == 3 {
			compte[g]++
			vrai(t, fmt.Sprint("case ", k, " atteinte"), vus[k])
		}
	}
	vrai(t, "une porte", compte[3] == 1)
	vrai(t, "compte des gemmes", strings.Contains(lisFichier(t, filepath.Join(d, "src/main.c")), fmt.Sprintf("#define GEMMES %d\n", compte[2])))
}

// Un couloir sur deux écrans : gemme prise, changement d'écran, aller et retour, porte, victoire.
func TestMineJouee(t *testing.T) {
	t.Parallel()
	p := copieExemple(t, "mine")
	met(t, filepath.Join(p.Dossier, "dessins/niveau.map"), "carte niveau roches 32 14\n"+strings.Repeat("#", 32)+"\n#..g"+strings.Repeat(".", 26)+"S#\n"+strings.Repeat(strings.Repeat("#", 32)+"\n", 12))
	met(t, p.Sources[0], strings.Replace(lisFichier(t, p.Sources[0]), "#define GEMMES 12", "#define GEMMES 1", 1))
	f := filepath.Join(t.TempDir(), "e")
	cartoucheT(t, p, "150", "+e", "10", "-e", "90", "s:"+f+"0", "+d", "190", "-d", "5", "s:"+f+"1", "+g", "120", "-g", "5", "s:"+f+"2", "+d", "400", "-d", "5", "s:"+f+"3")
	a, b, c, e := litPPM(t, f+"0"), litPPM(t, f+"1"), litPPM(t, f+"2"), litPPM(t, f+"3")
	noir := strings.Repeat("7", 16)
	vrai(t, "la gemme", compte(colonnes(a[51:59], 48, 64), "7") < 8*16)
	vrai(t, "puis plus rien", compte(colonnes(c[49:63], 48, 64), "7") == 14*16)
	vrai(t, "la porte n'est que sur le second écran", b[48][224:240] == strings.Repeat("1", 16) && a[48][224:240] == noir && c[48][224:240] == noir)
	vrai(t, "GAGNE, mur disparu", compte(e[115:130], "5") > 40 && compte(e, "3") == 0)
}
