// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/benedictemarty/sqforge/internal/asm"
)

// Le projet comme un tout : ce que l'aide en sait, essai pendant la frappe, réglages, archive.

// Toute fonction de squale.h, toute instruction connue de l'assembleur est dans l'aide.
func TestAideSuitLaBibliotheque(t *testing.T) {
	noms := func(l []Mot) map[string]Mot {
		r := map[string]Mot{}
		for _, m := range l {
			r[m.N] = m
		}
		return r
	}
	c, a := noms(motsDuLangage("c")), noms(motsDuLangage("asm"))
	fonctions := captures(regexp.MustCompile(`(?m)^\w+ \**(\w+)\(`), string(embarque("biblio/c/squale.h")))
	vrai(t, "des fonctions", len(fonctions) > 25)
	for _, f := range fonctions {
		vrai(t, f, c[f].S == "routine")
	}
	vrai(t, "arguments", slices.Equal(c["sprite"].A, []string{"x", "y", "liste"}) && c["trame"].A != nil && len(c["trame"].A) == 0)
	for _, i := range asm.Instructions() {
		vrai(t, i, a[i].D != "")
	}
	for _, n := range []string{"ecris", "sprite", "couleur", "JAUNE"} {
		vrai(t, n, a[n].N != "")
	}
	vrai(t, "raccourcis du BASIC", noms(motsDuLangage("basic"))["#SPRITE"].G == "#SPRITE nom,x,y")
}

// L'aide nomme les dessins comme la chaîne.
func TestNomsDesRessources(t *testing.T) {
	for _, e := range []string{"mine", "vitrine", "cueille", "etoiles", "objet3d"} {
		p, err := Ouvre(filepath.Join(racine, "exemples", e))
		verifieErr(t, err)
		d, err := prepare(p)
		verifieErr(t, err)
		vus := map[string]bool{}
		for _, r := range ressources(p.Dossier) {
			vus[r.N] = true
			for _, x := range r.X {
				vus[x] = true
			}
			vrai(t, e+" : "+r.N+" sert", r.U > 0)
		}
		for _, n := range d.noms {
			vrai(t, e+" : "+n, vus[n] || reTaille.MatchString(n))
		}
		for _, x := range d.tuiles {
			vrai(t, e+" : "+x.nom, vus[x.nom])
		}
	}
}

func TestEssai(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ exemple, fichier, avant, apres string }{{"cueille", "src/main.c", "int main(void)\n{", "int main(void)\n{\n    inconnu = 3;"}, {"vitrine", "src/main.asm", "debut ", "debut   LDA #rien\nautre "},
		{"etoiles", "src/main.bas", "\n", "\n5 PRINT )(\n"}, {"mine", "dessins/niveau.map", "#\n", "é\n"}} {
		t.Run(c.exemple, func(t *testing.T) {
			t.Parallel()
			p := copieExemple(t, c.exemple)
			met(t, filepath.Join(p.Dossier, "src/a.neuf"), "")
			vu, err := fichiers(p.Dossier)
			verifieErr(t, err)
			bon := lisFichier(t, filepath.Join(p.Dossier, c.fichier))
			taille, _, err := essaie(p.Dossier, c.fichier, bon)
			verifieErr(t, err)
			vrai(t, "se compile", taille > 1000)
			mauvais := strings.Replace(bon, c.avant, c.apres, 1)
			taille, fautes, err := essaie(p.Dossier, c.fichier, mauvais)
			verifieErr(t, err)
			k := 1
			for a, b := lignes(bon), lignes(mauvais); a[k-1] == b[k-1]; k++ {
			}
			vrai(t, "faute à sa ligne", taille == 0 && slices.ContainsFunc(fautes, func(s Signal) bool { return s.F == c.fichier && s.Grave && s.L == k }))
			apres, _ := fichiers(p.Dossier)
			vrai(t, "projet intact", slices.Equal(vu, apres) && lisFichier(t, filepath.Join(p.Dossier, c.fichier)) == bon)
		})
	}
}

func TestReglages(t *testing.T) {
	p := projetNeuf(t, "c")
	f := filepath.Join(p.Dossier, "sqforge.toml")
	met(t, f, "# à moi\n"+lisFichier(t, f))
	met(t, filepath.Join(p.Dossier, "src/b.c"), "void f(void) { }\n")
	verifieErr(t, p.regle(map[string]any{"nom": "JEU2", "supports": []any{"cassette"}, "sources": []any{"src/main.c", "src/b.c"}}))
	q, err := Ouvre(p.Dossier)
	verifieErr(t, err)
	avant := lisFichier(t, f)
	vrai(t, avant, q.Nom == "JEU2" && slices.Equal(q.Supports, []string{"cassette"}) && len(q.Sources) == 2 && strings.Count(avant, "# à moi") == 1)
	for _, x := range []map[string]any{{"nom": "trop long pour lui"}, {"supports": []any{}}, {"sources": []any{"../x.c"}}, {"langage": "asm"}, {"nom": 3.}, {"supports": []any{3.}}} {
		refuse(t, p.regle(x), ".")
		vrai(t, "réglages intacts", lisFichier(t, f) == avant)
	}
}

func contenu(t *testing.T, d string) map[string]string {
	r := map[string]string{}
	l, err := fichiers(d)
	verifieErr(t, err)
	for _, n := range l {
		r[n] = lisFichier(t, filepath.Join(d, n))
	}
	return r
}

func TestArchive(t *testing.T) {
	p := copieExemple(t, "mine")
	voulu := contenu(t, p.Dossier)
	verifieErr(t, os.Mkdir(filepath.Join(p.Dossier, "build"), 0o755))
	met(t, filepath.Join(p.Dossier, "build/x.rom"), "x")
	o, err := p.archive()
	verifieErr(t, err)
	d := filepath.Dir(p.Dossier)
	for _, nom := range []string{"mine2", "mine3"} {
		n, err := desarchive(o, d)
		verifieErr(t, err)
		vrai(t, n, n == nom && maps.Equal(contenu(t, filepath.Join(d, n)), voulu))
	}
	zip_ := func(l ...string) []byte {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		for i := 0; i < len(l); i += 2 {
			w, err := z.Create(l[i])
			verifieErr(t, err)
			_, err = w.Write([]byte(l[i+1]))
			verifieErr(t, err)
		}
		verifieErr(t, z.Close())
		return b.Bytes()
	}
	const a, toml, c = "A/sqforge.toml", "nom = \"A\"\nlangage = \"c\"\n", "A/src/main.c"
	avant, _ := os.ReadDir(d)
	for i, x := range [][]byte{nil, []byte("PK\x03\x04rien"), o[:200], zip_(), zip_("sqforge.toml", ""), zip_(a, toml, "B/src/main.c", ""), zip_(a, toml, "A/../../pirate.c", "x"), zip_(a, toml, "A/src/../../x.c", "x"),
		zip_(a, toml, "A/src/x.sh", "x"), zip_(a, toml), zip_("../sqforge.toml", toml, "../src/main.c", ""), zip_(a, toml, c, strings.Repeat(" ", 9<<20)), zip_(a, toml, c, "", "A/src\\x.c", "")} {
		if _, err := desarchive(x, d); err == nil {
			t.Error("archive acceptée :", i)
		} else {
			refuse(t, err, ".")
		}
	}
	apres, _ := os.ReadDir(d)
	vrai(t, "rien d'écrit", slices.EqualFunc(avant, apres, func(x, y fs.DirEntry) bool { return x.Name() == y.Name() }))
	n, err := desarchive(zip_(a, toml, c, ""), d)
	verifieErr(t, err)
	vrai(t, n, n == "A")
}

// L'éditeur est dans le dépôt avec sa licence, et la page ne charge rien d'ailleurs.
func TestPageSansReseau(t *testing.T) {
	vrai(t, "licence", bytes.Contains(embarque("web/codemirror.LICENCE.txt"), []byte("MIT")) && len(embarque("web/codemirror.js")) > 100000)
	vrai(t, "pas d'adresse", !regexp.MustCompile(`(src|href)="(https?:)?//`).Match(embarque("web/index.html")))
	if existe(filepath.Join(racine, ".git")) {
		c := exec.Command("git", "check-ignore", "web/codemirror.js")
		c.Dir = racine
		vrai(t, "suivi par git", c.Run() != nil)
	}
}
