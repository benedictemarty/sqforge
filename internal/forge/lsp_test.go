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

	// Propositions contextuelles : en tapant la directive (#SP), une macro du langage, pas encore la ressource.
	lspCadreEnvoie(t, p.entree, lspReq(2, "textDocument/completion", lspPos(uri, 0, 3)))
	etq := lspEtiquettes(p.attends(t, lspParId(2)))
	if !slices.Contains(etq, "#SPRITE") {
		t.Errorf("#SPRITE n'est pas proposé : %v", etq)
	}
	if slices.Contains(etq, "balle") {
		t.Errorf("la ressource « balle » proposée hors contexte (en tapant la directive) : %v", etq)
	}
	// À la place de l'argument (#SPRITE ba), la ressource sprite « balle » apparaît.
	lspCadreEnvoie(t, p.entree, lspReq(4, "textDocument/completion", lspPos(uri, 0, 10)))
	if etq = lspEtiquettes(p.attends(t, lspParId(4))); !slices.Contains(etq, "balle") {
		t.Errorf("la ressource « balle » pas proposée à sa place d'argument : %v", etq)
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

func lspLigneCol(texte string, off int) (int, int) {
	l, d := 0, 0
	for i := 0; i < off && i < len(texte); i++ {
		if texte[i] == '\n' {
			l++
			d = i + 1
		}
	}
	return l, off - d
}

func TestServeurLangageNavigation(t *testing.T) {
	main, err := os.ReadFile("../../exemples/mine/src/main.c")
	if err != nil {
		t.Fatal(err)
	}
	texte := string(main)
	defOff := strings.Index(texte, "libre")
	if defOff < 0 {
		t.Fatal("« libre » absent de l'exemple")
	}
	defLigne, _ := lspLigneCol(texte, defOff)
	rel := strings.Index(texte[defOff+5:], "libre")
	if rel < 0 {
		t.Fatal("aucun appel à « libre »")
	}
	callOff := defOff + 5 + rel
	cl, cc := lspLigneCol(texte, callOff)

	uri := lspURI(t, "../../exemples/mine/src/main.c")
	p := lspDemarre(t)
	lspCadreEnvoie(t, p.entree, lspReq(1, "initialize", map[string]any{}))
	p.attends(t, lspParId(1))
	lspCadreEnvoie(t, p.entree, lspNotif("textDocument/didOpen", lspDoc(uri, texte)))

	// Aller à la définition depuis un appel : on tombe sur la ligne de définition.
	lspCadreEnvoie(t, p.entree, lspReq(2, "textDocument/definition", lspPos(uri, cl, cc)))
	rep := p.attends(t, lspParId(2))
	locs, _ := rep["result"].([]any)
	if len(locs) != 1 {
		t.Fatalf("une définition attendue, %d reçues : %v", len(locs), rep["result"])
	}
	loc0, _ := locs[0].(map[string]any)
	if u, _ := loc0["uri"].(string); !strings.HasSuffix(u, "main.c") {
		t.Errorf("définition hors de main.c : %s", u)
	}
	rng, _ := loc0["range"].(map[string]any)
	start, _ := rng["start"].(map[string]any)
	if l, _ := start["line"].(float64); int(l) != defLigne {
		t.Errorf("définition à la ligne %v, attendu %d", l, defLigne)
	}

	// Lister les usages : définition plus appels.
	lspCadreEnvoie(t, p.entree, lspReq(3, "textDocument/references", lspPos(uri, cl, cc)))
	r3 := p.attends(t, lspParId(3))
	us, _ := r3["result"].([]any)
	if len(us) < 2 {
		t.Errorf("au moins deux usages attendus (définition + appel), %d reçus", len(us))
	}
}

func lspRenamePos(uri string, ligne, col int, nom string) map[string]any {
	m := lspPos(uri, ligne, col)
	m["newName"] = nom
	return m
}

func TestServeurLangageRenommage(t *testing.T) {
	main, err := os.ReadFile("../../exemples/mine/src/main.c")
	if err != nil {
		t.Fatal(err)
	}
	texte := string(main)
	off := strings.Index(texte, "libre")
	if off < 0 {
		t.Fatal("« libre » absent de l'exemple")
	}
	l, c := lspLigneCol(texte, off)

	uri := lspURI(t, "../../exemples/mine/src/main.c")
	p := lspDemarre(t)
	lspCadreEnvoie(t, p.entree, lspReq(1, "initialize", map[string]any{}))
	rep := p.attends(t, lspParId(1))
	res, _ := rep["result"].(map[string]any)
	caps, _ := res["capabilities"].(map[string]any)
	if caps["renameProvider"] != true {
		t.Errorf("renameProvider absent des capacités : %v", caps)
	}
	lspCadreEnvoie(t, p.entree, lspNotif("textDocument/didOpen", lspDoc(uri, texte)))

	// Renommage valide : un WorkspaceEdit qui ne touche que le projet, au moins la définition et un appel.
	lspCadreEnvoie(t, p.entree, lspReq(2, "textDocument/rename", lspRenamePos(uri, l, c, "libre2")))
	r2 := p.attends(t, lspParId(2))
	res2, _ := r2["result"].(map[string]any)
	changes, _ := res2["changes"].(map[string]any)
	if len(changes) == 0 {
		t.Fatalf("aucun changement : %v", r2["result"])
	}
	total := 0
	for u, v := range changes {
		if !strings.HasSuffix(u, "main.c") {
			t.Errorf("édition hors du projet : %s", u)
		}
		arr, _ := v.([]any)
		total += len(arr)
		for _, e := range arr {
			em, _ := e.(map[string]any)
			if em["newText"] != "libre2" {
				t.Errorf("newText inattendu : %v", em["newText"])
			}
		}
	}
	if total < 2 {
		t.Errorf("au moins deux éditions attendues (définition + appel), %d reçues", total)
	}

	// Nom invalide : une erreur JSON-RPC, aucune édition.
	lspCadreEnvoie(t, p.entree, lspReq(3, "textDocument/rename", lspRenamePos(uri, l, c, "2libre")))
	r3 := p.attends(t, lspParId(3))
	if _, ok := r3["error"].(map[string]any); !ok {
		t.Errorf("nom invalide : erreur attendue, reçu %v", r3)
	}
}

// lspOctets sérialise un message LSP pour le serveur embarqué.
func lspOctets(t *testing.T, v any) []byte {
	t.Helper()
	o, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// lspDeframe découpe les octets rendus par Langage.Traite (messages encadrés Content-Length) en objets.
func lspDeframe(t *testing.T, o []byte) []map[string]any {
	t.Helper()
	s := string(o)
	var out []map[string]any
	for {
		i := strings.Index(s, "\r\n\r\n")
		if i < 0 {
			break
		}
		n := 0
		for _, l := range strings.Split(s[:i], "\r\n") {
			if a, b, ok := strings.Cut(l, ":"); ok && strings.EqualFold(strings.TrimSpace(a), "Content-Length") {
				n, _ = strconv.Atoi(strings.TrimSpace(b))
			}
		}
		reste := s[i+4:]
		if n <= 0 || len(reste) < n {
			break
		}
		var v map[string]any
		if err := json.Unmarshal([]byte(reste[:n]), &v); err != nil {
			t.Fatal(err)
		}
		out = append(out, v)
		s = reste[n:]
	}
	return out
}

func lspParmi(msgs []map[string]any, id int) map[string]any {
	for _, m := range msgs {
		if v, ok := m["id"].(float64); ok && int(v) == id {
			return m
		}
	}
	return nil
}

// TestLangageEmbarque vérifie le serveur de langage appelé en procédure (ce que l'atelier embarque) :
// même protocole que sur stdio, réponses encadrées, propositions d'un projet.
func TestLangageEmbarque(t *testing.T) {
	uri := lspURI(t, "../../exemples/casse/src/main.bas")
	l := NouveauLangage()

	ini := lspParmi(lspDeframe(t, l.Traite(lspOctets(t, lspReq(1, "initialize", map[string]any{})))), 1)
	if ini == nil {
		t.Fatal("pas de réponse à initialize")
	}
	res, _ := ini["result"].(map[string]any)
	caps, _ := res["capabilities"].(map[string]any)
	if caps["renameProvider"] != true {
		t.Errorf("capacités incomplètes du serveur embarqué : %v", caps)
	}

	l.Traite(lspOctets(t, lspNotif("textDocument/didOpen", lspDoc(uri, "#SPRITE balle,1,2\n"))))
	// En tapant la directive (#SP), une macro du langage ; pas encore les ressources.
	comp := lspParmi(lspDeframe(t, l.Traite(lspOctets(t, lspReq(2, "textDocument/completion", lspPos(uri, 0, 3))))), 2)
	if comp == nil {
		t.Fatal("pas de réponse à completion")
	}
	etq := lspEtiquettes(comp)
	if !slices.Contains(etq, "#SPRITE") {
		t.Errorf("#SPRITE pas proposé par le serveur embarqué : %v", etq)
	}
	if slices.Contains(etq, "balle") {
		t.Errorf("la ressource « balle » proposée hors contexte (en tapant la directive) : %v", etq)
	}
	// À la place de l'argument (#SPRITE ba), la ressource sprite « balle ».
	comp = lspParmi(lspDeframe(t, l.Traite(lspOctets(t, lspReq(3, "textDocument/completion", lspPos(uri, 0, 10))))), 3)
	if etq = lspEtiquettes(comp); !slices.Contains(etq, "balle") {
		t.Errorf("la ressource « balle » pas proposée à sa place d'argument : %v", etq)
	}
}

// TestCompletionContexte : les propositions dépendent du langage et de l'endroit (colonne de
// l'assembleur, commentaire, position d'un symbole local), comme complete() de web/code.js.
func TestCompletionContexte(t *testing.T) {
	prop := func(l *Langage, id int, uri string, ligne, col int) []string {
		r := lspReq(id, "textDocument/completion", lspPos(uri, ligne, col))
		return lspEtiquettes(lspParmi(lspDeframe(t, l.Traite(lspOctets(t, r))), id))
	}

	// Assembleur : instruction en deuxième colonne, nom (pas d'instruction) en première, rien en commentaire.
	la := NouveauLangage()
	ua := lspURI(t, "../../exemples/vitrine/src/main.asm")
	la.Traite(lspOctets(t, lspNotif("textDocument/didOpen", lspDoc(ua, "ici     ld\nnom\n; ld\n"))))
	if e := prop(la, 1, ua, 0, 10); !slices.Contains(e, "LDA") {
		t.Errorf("asm 2e colonne : LDA pas proposée : %v", e)
	}
	if e := prop(la, 2, ua, 1, 3); slices.Contains(e, "LDA") {
		t.Errorf("asm 1re colonne : une instruction proposée à tort : %v", e)
	}
	if e := prop(la, 3, ua, 2, 4); len(e) != 0 {
		t.Errorf("asm en commentaire : propositions à tort : %v", e)
	}

	// C : un mot-clé et un symbole local (fonction définie dans le tampon) ; rien en commentaire.
	lc := NouveauLangage()
	uc := lspURI(t, "../../exemples/cueille/src/main.c")
	lc.Traite(lspOctets(t, lspNotif("textDocument/didOpen", lspDoc(uc, "static void essai(void) { }\nre\n// re\n"))))
	if e := prop(lc, 1, uc, 1, 2); !slices.Contains(e, "return") || !slices.Contains(e, "essai") {
		t.Errorf("C : mot-clé « return » ou local « essai » manquant : %v", e)
	}
	if e := prop(lc, 2, uc, 2, 5); len(e) != 0 {
		t.Errorf("C en commentaire // : propositions à tort : %v", e)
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
