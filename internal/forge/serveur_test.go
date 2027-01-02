// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type client struct {
	t       *testing.T
	port    int
	dossier string
}

func serveurT(t *testing.T) *client {
	t.Helper()
	d := t.TempDir()
	s := httptest.NewUnstartedServer(nil)
	port := s.Listener.Addr().(*net.TCPAddr).Port
	a, err := NouvelAtelier(d, port)
	verifieErr(t, err)
	s.Config.Handler = a
	s.Start()
	t.Cleanup(s.Close)
	return &client{t, port, d}
}

// demande rend le code et la réponse ; entete : nom, valeur...
func (c *client) demande(methode, chemin, corps string, entete ...string) (int, string) {
	c.t.Helper()
	r, err := http.NewRequest(methode, fmt.Sprintf("http://127.0.0.1:%d/", c.port), strings.NewReader(corps))
	verifieErr(c.t, err)
	r.URL.Opaque = chemin // tel quel, sans nettoyage
	for i := 0; i < len(entete); i += 2 {
		if entete[i] == "Host" {
			r.Host = entete[i+1]
		}
		r.Header.Set(entete[i], entete[i+1])
	}
	x, err := http.DefaultTransport.RoundTrip(r)
	verifieErr(c.t, err)
	defer x.Body.Close()
	o, err := io.ReadAll(x.Body)
	verifieErr(c.t, err)
	return x.StatusCode, string(o)
}

func (c *client) attend(code int, methode, chemin, corps string, entete ...string) string {
	c.t.Helper()
	n, o := c.demande(methode, chemin, corps, entete...)
	if n != code {
		c.t.Errorf("%s %s : %d, %d attendu : %.200s", methode, chemin, n, code, o)
	}
	return o
}

func TestParcours(t *testing.T) {
	t.Parallel()
	s := serveurT(t)
	vrai(t, "aucun projet", s.attend(200, "GET", "/api/projets", "") == "[]\n")
	s.attend(201, "POST", "/api/projets", `{"nom":"Essai","langage":"asm"}`)
	s.attend(400, "POST", "/api/projets", `{"nom":"Essai","langage":"asm"}`)
	vrai(t, "source listé", strings.Contains(s.attend(200, "GET", "/api/projets/Essai", ""), `"src/main.asm"`))
	s.attend(200, "PUT", "/api/projets/Essai/fichiers/src/plus.inc", "; é")
	vrai(t, "relu", s.attend(200, "GET", "/api/projets/Essai/fichiers/src/plus.inc", "") == "; é")
	s.attend(400, "PUT", "/api/projets/Essai/fichiers/src/plus.inc", "\xff")
	var r struct {
		Ok      bool
		Message string
		Sorties map[string]string
	}
	verifieErr(t, json.Unmarshal([]byte(s.attend(200, "POST", "/api/projets/Essai/construire", "")), &r))
	vrai(t, "trois supports", r.Ok && len(r.Sorties) == 3)
	for _, u := range r.Sorties {
		s.attend(200, "GET", u, "")
	}
	s.attend(200, "DELETE", "/api/projets/Essai/fichiers/src/plus.inc", "")
	s.attend(404, "DELETE", "/api/projets/Essai/fichiers/src/plus.inc", "")
	s.attend(404, "DELETE", "/api/projets/Essai/fichiers/sqforge.toml", "")
	vrai(t, "dans la corbeille", lisFichier(t, filepath.Join(s.dossier, "Essai/build/corbeille/plus.inc")) == "; é")
	s.attend(200, "PUT", "/api/projets/Essai/fichiers/src/main.asm", "debut   RIEN\n")
	verifieErr(t, json.Unmarshal([]byte(s.attend(200, "POST", "/api/projets/Essai/construire", "")), &r))
	vrai(t, r.Message, !r.Ok && strings.Contains(r.Message, "main.asm:1"))
	s.attend(404, "GET", "/sortie/Essai/essai.rom", "")
	s.attend(200, "PUT", "/api/projets/Essai/fichiers/sqforge.toml", "langage = 3")
	vrai(t, "fiche d'un projet fautif", strings.Contains(s.attend(200, "GET", "/api/projets/Essai/fiche", ""), `"n":"balle"`))
}

func TestCheminsRefuses(t *testing.T) {
	s := serveurT(t)
	s.attend(201, "POST", "/api/projets", `{"nom":"E","langage":"c"}`)
	for _, c := range []string{"src/../../x.asm", "src/%2e%2e/x.asm", "src/..%2f..%2fx.asm", "/etc/passwd", "src/a.sh", "build/x.inc", "src/a%20b.asm", "src/x.asm%00", "src%5c..%5cx.asm"} {
		for _, m := range []string{"GET", "PUT", "DELETE"} {
			if n, _ := s.demande(m, "/api/projets/E/fichiers/"+c, "x"); n != 400 && n != 404 {
				t.Error(m, c, n)
			}
		}
	}
	l, _ := os.ReadDir(s.dossier)
	vrai(t, "rien d'écrit", len(l) == 1)
}

func TestLiensSymboliques(t *testing.T) {
	s := serveurT(t)
	s.attend(201, "POST", "/api/projets", `{"nom":"E","langage":"c"}`)
	dehors := t.TempDir()
	met(t, filepath.Join(dehors, "x.h"), "secret")
	src := filepath.Join(s.dossier, "E/src")
	verifieErr(t, os.Symlink(filepath.Join(dehors, "x.h"), filepath.Join(src, "x.h")))
	verifieErr(t, os.Symlink(filepath.Join(dehors, "neuf.h"), filepath.Join(src, "y.h"))) // vers rien : écrire le créerait
	for _, c := range []string{"x.h", "y.h"} {
		s.attend(400, "GET", "/api/projets/E/fichiers/src/"+c, "")
		s.attend(400, "PUT", "/api/projets/E/fichiers/src/"+c, "x")
	}
	verifieErr(t, os.RemoveAll(filepath.Join(s.dossier, "E/dessins")))
	verifieErr(t, os.Symlink(dehors, filepath.Join(s.dossier, "E/dessins")))
	s.attend(400, "PUT", "/api/projets/E/fichiers/dessins/z.spr", "x")
	l, _ := os.ReadDir(dehors)
	vrai(t, "dehors intact", len(l) == 1 && lisFichier(t, filepath.Join(dehors, "x.h")) == "secret")
}

func TestStatique(t *testing.T) {
	s := serveurT(t)
	vrai(t, "page", strings.Contains(s.attend(200, "GET", "/", ""), "<html"))
	s.attend(200, "GET", "/codemirror.js", "")
	s.attend(405, "POST", "/", "")
	for _, c := range []string{"/../VERSION", "/%2e%2e/VERSION", "/..%2fVERSION", "/emu/..%2f..%2fMakefile", "/sortie/E/..%2fx.rom", "/rien.js", "/api/rien"} {
		if n, _ := s.demande("GET", c, ""); n != 400 && n != 404 {
			t.Error(c, n)
		}
	}
}

func TestAutresSites(t *testing.T) {
	s := serveurT(t)
	s.attend(403, "GET", "/api/projets", "", "Host", "mechant.example")
	for _, o := range []string{"http://mechant.example", "null", ""} {
		s.attend(403, "POST", "/api/projets", `{"nom":"E","langage":"c"}`, "Origin", o)
	}
	s.attend(200, "GET", "/api/projets", "", "Origin", fmt.Sprintf("http://127.0.0.1:%d", s.port))
}

func TestDemandesTordues(t *testing.T) {
	s := serveurT(t)
	for _, c := range []string{"", "[]", "{}", `{"nom": 3, "langage": "c"}`, `{"nom": "../x", "langage": "c"}`, `{"nom": "A", "langage": "perl"}`, strings.Repeat(" ", corpsMax+1)} {
		s.attend(400, "POST", "/api/projets", c)
	}
	l, _ := os.ReadDir(s.dossier)
	vrai(t, "rien d'écrit", len(l) == 0)
	s.attend(201, "POST", "/api/projets", `{"nom":"E","langage":"asm"}`)
	s.attend(400, "POST", "/api/projets/E/verifier", `{"fichier":"src/main.asm"}`)
	s.attend(400, "POST", "/api/projets/E/verifier", `{"fichier":"../x.asm","texte":""}`)
}

func TestLangageRoute(t *testing.T) {
	s := serveurT(t)
	// un message LSP brut en corps ; la réponse revient encadrée (Content-Length), avec les capacités.
	o := s.attend(200, "POST", "/api/langage", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)
	vrai(t, "réponse encadrée", strings.Contains(o, "Content-Length:"))
	vrai(t, "capacités", strings.Contains(o, "renameProvider") && strings.Contains(o, "completionProvider"))
}

func TestEssaiSprites(t *testing.T) {
	s := serveurT(t)
	vrai(t, "durées", strings.Contains(s.attend(200, "POST", "/api/sprites", "sprite a 2 1\n11\n"), "a : 1 tracés"))
	vrai(t, "ligne", strings.Contains(s.attend(400, "POST", "/api/sprites", "sprite a 2 1\n1Z\n"), "dessin.spr:2"))
}
