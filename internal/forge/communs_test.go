// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"bytes"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const racine = "../.."

func TestMain(m *testing.M) {
	var err error
	if Racine, err = filepath.Abs(racine); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func verifieErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// refuse : err est une Erreur dont le texte suit le motif.
func refuse(t *testing.T, err error, motif string) {
	t.Helper()
	if e, oui := enErreur(err); !oui || !regexp.MustCompile(motif).MatchString(string(e)) {
		t.Errorf("« %s » attendu, obtenu : %v", motif, err)
	}
}

func hasard(graine int) *rand.Rand { return rand.New(rand.NewPCG(uint64(graine), 6809)) }

// entre a et b compris
func entre(h *rand.Rand, a, b int) int { return a + h.IntN(b-a+1) }

func choix[T any](h *rand.Rand, l ...T) T { return l[h.IntN(len(l))] }

func met(t *testing.T, f, texte string) {
	t.Helper()
	verifieErr(t, ecris(f, texte))
}

func lisFichier(t *testing.T, f string) string {
	t.Helper()
	d, err := os.ReadFile(f)
	verifieErr(t, err)
	return string(d)
}

func projetNeuf(t *testing.T, langage string) *Projet {
	t.Helper()
	p, err := Nouveau(filepath.Join(t.TempDir(), "P"), langage)
	verifieErr(t, err)
	return p
}

// avecSource : projet neuf dont le source est remplacé, et des dessins ajoutés (nom, texte...).
func avecSource(t *testing.T, langage, source string, dessins ...string) *Projet {
	t.Helper()
	p := projetNeuf(t, langage)
	met(t, p.Sources[0], source)
	for i := 0; i < len(dessins); i += 2 {
		met(t, filepath.Join(p.Dossier, "dessins", dessins[i]), dessins[i+1])
	}
	return p
}

// copieExemple copie un exemple, sans son dossier build.
func copieExemple(t *testing.T, nom string) *Projet {
	t.Helper()
	d := filepath.Join(t.TempDir(), nom)
	verifieErr(t, os.CopyFS(d, os.DirFS(filepath.Join(racine, "exemples", nom))))
	verifieErr(t, os.RemoveAll(filepath.Join(d, "build")))
	p, err := Ouvre(d)
	verifieErr(t, err)
	return p
}

func construitT(t *testing.T, p *Projet) map[string]string {
	t.Helper()
	r, err := Construit(p, func(string) {})
	verifieErr(t, err)
	return r
}

// moniteurOrigine rend le chemin du moniteur d'Apollo 7, qui peut manquer.
func moniteurOrigine() string {
	d := os.Getenv("PHOSQUALE")
	if d == "" {
		d = filepath.Join(filepath.Dir(Racine), "Phosquale")
	}
	return filepath.Join(d, "roms/sqmon_2r1.bin")
}

// joue lance un programme dans l'émulateur ; rend les octets demandés par m:ADR et a:N.
func joue(t *testing.T, moniteur, support, fichier string, ordres ...string) []int {
	t.Helper()
	pilote := filepath.Join(racine, "build/pilote")
	if !existe(pilote) {
		t.Skip("build/pilote absent : Phosquale manque")
	}
	o, err := exec.Command(pilote, append([]string{moniteur, map[string]string{"cartouche": "c", "cassette": "t", "disquette": "d"}[support], fichier}, ordres...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("%v : %s", err, o)
	}
	var r []int
	for _, x := range strings.Fields(string(o)) {
		v, err := strconv.Atoi(x)
		verifieErr(t, err)
		r = append(r, v)
	}
	return r
}

// cartoucheT construit le projet et joue sa cartouche.
func cartoucheT(t *testing.T, p *Projet, ordres ...string) []int {
	t.Helper()
	return joue(t, "libre", "cartouche", construitT(t, p)["cartouche"], ordres...)
}

// litPPM rend l'écran en lignes de signes de couleur, 7 pour le noir.
func litPPM(t *testing.T, f string) []string {
	t.Helper()
	d := []byte(lisFichier(t, f))
	d = d[len(d)-256*256*3:]
	r := make([]string, 256)
	for y := range r {
		l := make([]byte, 256)
		for x := range l {
			p := d[3*(256*y+x):]
			for i, c := range Couleurs {
				if int(p[0]) == c[0] && int(p[1]) == c[1] && int(p[2]) == c[2] {
					l[x] = signes[i]
				}
			}
		}
		r[y] = string(l)
	}
	return r
}

// ecranT construit, joue et rend l'écran ; 500 images si rien n'est dit.
func ecranT(t *testing.T, p *Projet, ordres ...string) []string {
	t.Helper()
	if ordres == nil {
		ordres = []string{"500"}
	}
	f := filepath.Join(t.TempDir(), "e.ppm")
	cartoucheT(t, p, append(ordres, "s:"+f)...)
	return litPPM(t, f)
}

func memes(t *testing.T, vu, voulu []string) {
	t.Helper()
	if len(vu) != len(voulu) {
		t.Fatalf("%d lignes, %d attendues", len(vu), len(voulu))
	}
	for y := range vu {
		if vu[y] != voulu[y] {
			t.Fatalf("ligne %d :\n%s\n%s attendu", y, vu[y], voulu[y])
		}
	}
}

// colonnes coupe chaque ligne.
func colonnes(e []string, a, b int) []string {
	r := make([]string, len(e))
	for i, x := range e {
		r[i] = x[a:b]
	}
	return r
}

func compte(e []string, signe string) int { return strings.Count(strings.Join(e, ""), signe) }

func vrai(t *testing.T, quoi string, oui bool) {
	t.Helper()
	if !oui {
		t.Error("faux :", quoi)
	}
}

// lignesHasard : un dessin de l x h signes pris dans « parmi », par suites.
func lignesHasard(h *rand.Rand, l, n int, parmi string, suites ...int) []string {
	r := make([]string, n)
	for i := range r {
		var b bytes.Buffer
		for b.Len() < l {
			b.WriteString(strings.Repeat(string(parmi[h.IntN(len(parmi))]), choix(h, suites...)))
		}
		r[i] = b.String()[:l]
	}
	return r
}
