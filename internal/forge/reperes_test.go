// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Repères du débogueur : chaque ligne annoncée existe et porte du code ; les variables ont leur nom, leur type et leur taille.

func reperesT(t *testing.T, p *Projet) *Reperes {
	t.Helper()
	tmp := t.TempDir()
	prog, err := compile(p, tmp)
	verifieErr(t, err)
	return prog.Reperes
}

func (r *Reperes) lignesDe(f string) (l []int) {
	for _, x := range r.Lignes {
		if r.Fichiers[x[1]] == f {
			l = append(l, x[2])
		}
	}
	slices.Sort(l)
	return slices.Compact(l)
}

func decrit(l []Variable) string {
	s := []string{}
	for _, v := range l {
		s = append(s, fmt.Sprintf("%s:%s:%d", v.Nom, v.Genre, v.Taille))
	}
	return strings.Join(s, " ")
}

func TestReperesAssembleur(t *testing.T) {
	t.Parallel()
	p := avecSource(t, "asm", "        INCLUDE \"depart.inc\"\ndebut   JSR double\n; rien\n.x      BRA .x\n        INCLUDE \"autre.inc\"\nt       FCB 1,2,3\nm       RMB 2\n")
	met(t, filepath.Join(p.Dossier, "src/autre.inc"), "double  ASLA\n        RTS\n")
	r := reperesT(t, p)
	if l := r.lignesDe("src/main.asm"); !slices.Equal(l, []int{2, 4}) {
		t.Errorf("lignes %v", l)
	}
	if l := r.lignesDe("src/autre.inc"); !slices.Equal(l, []int{1, 2}) {
		t.Errorf("lignes incluses %v", l)
	}
	if d := decrit(r.Variables); d != "t:octets:3 m:octets:2" {
		t.Error(d)
	}
	k := slices.IndexFunc(r.Fonctions, func(f Fonction) bool { return f.Nom == "double" })
	vrai(t, "routine double", k >= 0 && r.Fonctions[k].Fin == r.Fonctions[k].Debut+2)
}

func TestReperesC(t *testing.T) {
	t.Parallel()
	p := avecSource(t, "c", `#include "squale.h"
struct paire { int a; octet b; };
static struct paire deux[3];
int score = 7;
const char *texte = "x";
int aide(int n);
int main(void)
{
    long g = 1;
    static octet vus;
    ++vus;
    score = aide((int) g);
    return 0;
}
`)
	met(t, filepath.Join(p.Dossier, "src/aide.c"), "static int score_;\nint aide(int n)\n{\n    score_ += n;\n    return score_;\n}\n")
	p, err := Ouvre(p.Dossier)
	verifieErr(t, err)
	p.Sources = []string{filepath.Join(p.Dossier, "src/main.c"), filepath.Join(p.Dossier, "src/aide.c")}
	r := reperesT(t, p)
	if l := r.lignesDe("src/main.c"); !slices.Equal(l, []int{9, 11, 12, 13}) {
		t.Errorf("lignes %v", l)
	}
	if l := r.lignesDe("src/aide.c"); !slices.Equal(l, []int{4, 5}) {
		t.Errorf("lignes de l'autre source %v", l)
	}
	d := decrit(r.Variables)
	for _, v := range []string{"deux:struct paire[]:9", "texte:const char *:2", "score:int:2", "score_:int:2", "vus:unsigned char:1"} {
		vrai(t, v+" dans "+d, slices.Contains(strings.Split(strings.ReplaceAll(d, ": ", ":"), " "), v) || strings.Contains(d, v))
	}
	for _, f := range r.Fonctions {
		vrai(t, "bornes de "+f.Nom, 0 < f.Debut && f.Debut <= f.Fin)
		if f.Nom == "main" && decrit(f.Locales) != "g:long:4" {
			t.Error(decrit(f.Locales))
		}
	}
}

func TestReperesBasic(t *testing.T) {
	t.Parallel()
	p := avecSource(t, "basic", "' titre\n\nA%=1:B$=\"X\"\n\n100 DIM C(4)\nEND\n")
	r := reperesT(t, p)
	l := r.lignesDe("src/main.bas")
	vrai(t, fmt.Sprint("lignes ", l), slices.Contains(l, 3) && slices.Contains(l, 5) && slices.Contains(l, 6) && !slices.Contains(l, 2))
	if d := decrit(r.Variables); d != "A%:entier:2 B$:chaîne:4 C:tableau de réels:2" {
		t.Error(d)
	}
	vrai(t, "adresses de SQLBasic", r.Basic["goline"] > 0 && r.Basic["curl"] > 0 && r.Basic["csp"] > 0)
}

// Tous les exemples : des lignes dans l'ordre des adresses, qui existent dans leur source.
func TestReperesExemples(t *testing.T) {
	t.Parallel()
	l, err := os.ReadDir(filepath.Join(Racine, "exemples"))
	verifieErr(t, err)
	for _, e := range l {
		t.Run(e.Name(), func(t *testing.T) {
			t.Parallel()
			p := copieExemple(t, e.Name())
			r := reperesT(t, p)
			vrai(t, "des lignes", len(r.Lignes) > 5)
			vrai(t, "dans l'ordre", slices.IsSortedFunc(r.Lignes, func(a, b [3]int) int { return a[0] - b[0] }))
			for _, x := range r.Lignes {
				if s := lignes(lisFichier(t, filepath.Join(p.Dossier, r.Fichiers[x[1]]))); x[2] < 1 || x[2] > len(s) || strings.TrimSpace(s[x[2]-1]) == "" {
					t.Fatalf("%s:%d", r.Fichiers[x[1]], x[2])
				}
			}
		})
	}
}
