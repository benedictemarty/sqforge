// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Pilote un serveur de langage par des tubes, comme le ferait un éditeur.

type lspPilote struct {
	entree io.WriteCloser
	frames chan map[string]any
}

func lspDemarre(t *testing.T) *lspPilote {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	go func() { _ = ServeurLangage(inR, outW); _ = outW.Close() }()
	frames := make(chan map[string]any, 64)
	go func() {
		br := bufio.NewReader(outR)
		for {
			m, err := lspCadreLit(br)
			if err != nil {
				close(frames)
				return
			}
			frames <- m
		}
	}()
	t.Cleanup(func() { _ = inW.Close() })
	return &lspPilote{entree: inW, frames: frames}
}

func lspCadreEnvoie(t *testing.T, w io.Writer, v any) {
	t.Helper()
	o, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n", len(o)); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(o); err != nil {
		t.Fatal(err)
	}
}

func lspCadreLit(r *bufio.Reader) (map[string]any, error) {
	taille := -1
	for {
		l, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		l = strings.TrimRight(l, "\r\n")
		if l == "" {
			break
		}
		if n, v, ok := strings.Cut(l, ":"); ok && strings.EqualFold(strings.TrimSpace(n), "Content-Length") {
			taille, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	if taille < 0 {
		return nil, fmt.Errorf("sans Content-Length")
	}
	o := make([]byte, taille)
	if _, err := io.ReadFull(r, o); err != nil {
		return nil, err
	}
	var m map[string]any
	return m, json.Unmarshal(o, &m)
}

func (p *lspPilote) attends(t *testing.T, ok func(map[string]any) bool) map[string]any {
	t.Helper()
	for {
		select {
		case m, ouvert := <-p.frames:
			if !ouvert {
				t.Fatal("serveur fermé avant la réponse attendue")
			}
			if ok(m) {
				return m
			}
		case <-time.After(40 * time.Second):
			t.Fatal("délai dépassé")
		}
	}
}

func lspReq(id int, methode string, params any) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "id": id, "method": methode, "params": params}
}
func lspNotif(methode string, params any) map[string]any {
	return map[string]any{"jsonrpc": "2.0", "method": methode, "params": params}
}
func lspDoc(uri, texte string) map[string]any {
	return map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "sqforge", "version": 1, "text": texte}}
}
func lspPos(uri string, ligne, col int) map[string]any {
	return map[string]any{"textDocument": map[string]any{"uri": uri}, "position": map[string]any{"line": ligne, "character": col}}
}
func lspParId(n int) func(map[string]any) bool {
	return func(m map[string]any) bool { v, ok := m["id"].(float64); return ok && int(v) == n }
}
func lspURI(t *testing.T, rel string) string {
	t.Helper()
	a, err := filepath.Abs(rel)
	if err != nil {
		t.Fatal(err)
	}
	return "file://" + filepath.ToSlash(a)
}

func lspEtiquettes(rep map[string]any) []string {
	res, _ := rep["result"].(map[string]any)
	its, _ := res["items"].([]any)
	var out []string
	for _, x := range its {
		if mm, ok := x.(map[string]any); ok {
			if l, ok := mm["label"].(string); ok {
				out = append(out, l)
			}
		}
	}
	return out
}

func TestServeurLangage(t *testing.T) {
	uri := lspURI(t, "../../exemples/casse/src/main.bas")
	p := lspDemarre(t)

	lspCadreEnvoie(t, p.entree, lspReq(1, "initialize", map[string]any{}))
	rep := p.attends(t, lspParId(1))
	res, _ := rep["result"].(map[string]any)
	if _, ok := res["capabilities"].(map[string]any); !ok {
		t.Fatalf("initialize sans capabilities : %v", rep)
	}

	lspCadreEnvoie(t, p.entree, lspNotif("textDocument/didOpen", lspDoc(uri, "#SPRITE balle,1,2\n")))

	// Propositions : une macro du langage et une ressource du projet.
	lspCadreEnvoie(t, p.entree, lspReq(2, "textDocument/completion", lspPos(uri, 0, 3)))
	etq := lspEtiquettes(p.attends(t, lspParId(2)))
	if !slices.Contains(etq, "#SPRITE") {
		t.Errorf("#SPRITE n'est pas proposé : %v", etq)
	}
	if !slices.Contains(etq, "balle") {
		t.Errorf("la ressource « balle » n'est pas proposée : %v", etq)
	}

	// Survol d'une macro : son explication.
	lspCadreEnvoie(t, p.entree, lspReq(3, "textDocument/hover", lspPos(uri, 0, 2)))
	h := p.attends(t, lspParId(3))
	hr, _ := h["result"].(map[string]any)
	c, _ := hr["contents"].(map[string]any)
	val, _ := c["value"].(string)
	if !strings.Contains(val, "#SPRITE") {
		t.Errorf("survol sans « #SPRITE » : %q", val)
	}
}

func TestServeurLangageFautes(t *testing.T) {
	d, err := filepath.Abs("../../exemples/casse")
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join(d, "src/main.bas"))
	if err != nil {
		t.Fatal(err)
	}
	// Sans la chaîne de construction (lwasm, SQLBasic…), on ne peut pas vérifier les fautes.
	if taille, _, err := essaie(d, "src/main.bas", string(src)); err != nil || taille == 0 {
		t.Skip("chaîne de construction indisponible")
	}

	uri := lspURI(t, "../../exemples/casse/src/main.bas")
	p := lspDemarre(t)
	lspCadreEnvoie(t, p.entree, lspReq(1, "initialize", map[string]any{}))
	p.attends(t, lspParId(1))

	mauvais := string(src) + "\nINSTRUCTIONQUINEXISTEPAS\n"
	lspCadreEnvoie(t, p.entree, lspNotif("textDocument/didOpen", lspDoc(uri, mauvais)))

	m := p.attends(t, func(m map[string]any) bool {
		if m["method"] != "textDocument/publishDiagnostics" {
			return false
		}
		pp, _ := m["params"].(map[string]any)
		dd, _ := pp["diagnostics"].([]any)
		return len(dd) > 0
	})
	pp, _ := m["params"].(map[string]any)
	dd, _ := pp["diagnostics"].([]any)
	d0, _ := dd[0].(map[string]any)
	if sev, _ := d0["severity"].(float64); sev != 1 {
		t.Errorf("faute attendue grave (severity 1), reçu %v", d0["severity"])
	}
}
