// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/benedictemarty/sqforge"
)

// Serveur de langage (LSP) : expose les propositions, le survol et les fautes de la forge
// à n'importe quel éditeur, par JSON-RPC sur l'entrée/sortie standard. Étape 4.1 (ADR 0006).
// Il réutilise ce que la Fiche de l'atelier sait déjà produire (motsDuLangage, ressources,
// motsBiblio) et les fautes de la construction (essaie).

type messageRPC struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
}

type serveurLangage struct {
	lecteur  *bufio.Reader
	ecrivain io.Writer
	plume    sync.Mutex             // une écriture à la fois sur la sortie
	mu       sync.Mutex             // protège docs et minuteurs
	docs     map[string]string      // uri -> texte courant
	minuteur map[string]*time.Timer // fautes différées par uri
	fini     bool
}

// ServeurLangage lit des messages LSP sur « in » et répond sur « out », jusqu'à « exit » ou la fin de l'entrée.
func ServeurLangage(in io.Reader, out io.Writer) error {
	s := &serveurLangage{lecteur: bufio.NewReader(in), ecrivain: out, docs: map[string]string{}, minuteur: map[string]*time.Timer{}}
	for !s.fini {
		corps, err := s.lit()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		var m messageRPC
		if json.Unmarshal(corps, &m) == nil {
			s.traite(m)
		}
	}
	return nil
}

// lit un message encadré par son en-tête Content-Length.
func (s *serveurLangage) lit() ([]byte, error) {
	taille := -1
	for {
		ligne, err := s.lecteur.ReadString('\n')
		if err != nil {
			return nil, err
		}
		ligne = strings.TrimRight(ligne, "\r\n")
		if ligne == "" {
			break
		}
		if n, v, ok := strings.Cut(ligne, ":"); ok && strings.EqualFold(strings.TrimSpace(n), "Content-Length") {
			taille, _ = strconv.Atoi(strings.TrimSpace(v))
		}
	}
	if taille < 0 {
		return nil, fmt.Errorf("en-tête Content-Length manquant")
	}
	o := make([]byte, taille)
	_, err := io.ReadFull(s.lecteur, o)
	return o, err
}

func (s *serveurLangage) envoie(v any) {
	o, err := json.Marshal(v)
	if err != nil {
		return
	}
	s.plume.Lock()
	defer s.plume.Unlock()
	fmt.Fprintf(s.ecrivain, "Content-Length: %d\r\n\r\n", len(o))
	_, _ = s.ecrivain.Write(o)
}

func (s *serveurLangage) repond(id json.RawMessage, resultat any) {
	if len(id) == 0 {
		return
	}
	s.envoie(map[string]any{"jsonrpc": "2.0", "id": id, "result": resultat})
}

func (s *serveurLangage) notifie(methode string, params any) {
	s.envoie(map[string]any{"jsonrpc": "2.0", "method": methode, "params": params})
}

type paramsTexte struct {
	TextDocument struct {
		URI  string `json:"uri"`
		Text string `json:"text"`
	} `json:"textDocument"`
	ContentChanges []struct {
		Text string `json:"text"`
	} `json:"contentChanges"`
}

type paramsPosition struct {
	TextDocument struct {
		URI string `json:"uri"`
	} `json:"textDocument"`
	Position struct {
		Line      int `json:"line"`
		Character int `json:"character"`
	} `json:"position"`
}

func (s *serveurLangage) traite(m messageRPC) {
	switch m.Method {
	case "initialize":
		s.repond(m.ID, map[string]any{
			"capabilities": map[string]any{
				"textDocumentSync":   1, // Full
				"completionProvider": map[string]any{},
				"hoverProvider":      true,
			},
			"serverInfo": map[string]any{"name": "sqforge", "version": sqforge.Version},
		})
	case "shutdown":
		s.repond(m.ID, nil)
	case "exit":
		s.fini = true
	case "textDocument/didOpen":
		var p paramsTexte
		if json.Unmarshal(m.Params, &p) == nil {
			s.mu.Lock()
			s.docs[p.TextDocument.URI] = p.TextDocument.Text
			s.mu.Unlock()
			go s.fautes(p.TextDocument.URI)
		}
	case "textDocument/didChange":
		var p paramsTexte
		if json.Unmarshal(m.Params, &p) == nil && len(p.ContentChanges) > 0 {
			s.mu.Lock()
			s.docs[p.TextDocument.URI] = p.ContentChanges[len(p.ContentChanges)-1].Text
			s.mu.Unlock()
			s.planifie(p.TextDocument.URI)
		}
	case "textDocument/didClose":
		var p paramsTexte
		if json.Unmarshal(m.Params, &p) == nil {
			s.mu.Lock()
			delete(s.docs, p.TextDocument.URI)
			if t := s.minuteur[p.TextDocument.URI]; t != nil {
				t.Stop()
				delete(s.minuteur, p.TextDocument.URI)
			}
			s.mu.Unlock()
			s.publie(p.TextDocument.URI, []any{})
		}
	case "textDocument/completion":
		s.completion(m.ID, m.Params)
	case "textDocument/hover":
		s.hover(m.ID, m.Params)
	}
}

// ---------- propositions et survol ----------

// TYPES LSP (CompletionItemKind) pour nos sortes de mots.
func sorteLSP(s string) int {
	switch s {
	case "routine", "fonction":
		return 3 // Function
	case "instruction":
		return 14 // Keyword
	case "constante":
		return 21 // Constant
	case "variable":
		return 6 // Variable
	case "type":
		return 7 // Class
	}
	return 1 // Text
}

func detailMot(m Mot) string {
	if m.G != "" {
		return m.G
	}
	return m.S
}

func texteSurvol(m Mot) string {
	t := "**" + m.N + "**"
	if d := detailMot(m); d != "" && d != m.N {
		t += " — " + d
	}
	if m.D != "" {
		t += "\n\n" + m.D
	}
	return t
}

// motsDuProjet rassemble ce que la Fiche propose : mots du langage, des bibliothèques, et ressources.
func motsDuProjet(d string) ([]Mot, []Ressource) {
	res := ressources(d)
	var mots []Mot
	if p, err := Ouvre(d); err == nil {
		mots = motsDuLangage(p.Langage)
		for _, b := range p.Bibliotheques {
			mots = append(mots, motsBiblio(p.Langage, b)...)
			res = append(res, ressourcesBiblio(d, b)...)
		}
	}
	return mots, res
}

func (s *serveurLangage) completion(id, params json.RawMessage) {
	var p paramsPosition
	_ = json.Unmarshal(params, &p)
	vide := map[string]any{"isIncomplete": false, "items": []any{}}
	d, _, ok := projetDeChemin(cheminDeURI(p.TextDocument.URI))
	if !ok {
		s.repond(id, vide)
		return
	}
	mots, res := motsDuProjet(d)
	items := []map[string]any{}
	for _, m := range mots {
		items = append(items, map[string]any{"label": m.N, "kind": sorteLSP(m.S), "detail": detailMot(m), "documentation": m.D})
	}
	for _, r := range res {
		items = append(items, map[string]any{"label": r.N, "kind": 12, "detail": r.S, "documentation": r.D}) // 12 = Value
		for _, x := range r.X {
			items = append(items, map[string]any{"label": x, "kind": 12, "detail": r.S})
		}
	}
	s.repond(id, map[string]any{"isIncomplete": false, "items": items})
}

func (s *serveurLangage) hover(id, params json.RawMessage) {
	var p paramsPosition
	_ = json.Unmarshal(params, &p)
	s.mu.Lock()
	texte := s.docs[p.TextDocument.URI]
	s.mu.Unlock()
	mot := motAuPoint(texte, p.Position.Line, p.Position.Character)
	d, _, ok := projetDeChemin(cheminDeURI(p.TextDocument.URI))
	if mot == "" || !ok {
		s.repond(id, nil)
		return
	}
	mots, res := motsDuProjet(d)
	for _, m := range mots {
		if m.N == mot {
			s.repond(id, map[string]any{"contents": map[string]any{"kind": "markdown", "value": texteSurvol(m)}})
			return
		}
	}
	for _, r := range res {
		if r.N == mot {
			v := fmt.Sprintf("**%s** — %s", r.N, r.S)
			if r.D != "" {
				v += "\n\n" + r.D
			}
			s.repond(id, map[string]any{"contents": map[string]any{"kind": "markdown", "value": v}})
			return
		}
	}
	s.repond(id, nil)
}

// motAuPoint rend l'identifiant sous le curseur (lettres, chiffres, _, $, # en tête).
func motAuPoint(texte string, ligne, col int) string {
	ls := strings.Split(texte, "\n")
	if ligne < 0 || ligne >= len(ls) {
		return ""
	}
	r := []rune(strings.TrimRight(ls[ligne], "\r"))
	if col > len(r) {
		col = len(r)
	}
	est := func(c rune) bool { return c == '_' || c == '$' || c == '#' || unicode.IsLetter(c) || unicode.IsDigit(c) }
	i := col
	for i > 0 && est(r[i-1]) {
		i--
	}
	j := col
	for j < len(r) && est(r[j]) {
		j++
	}
	return string(r[i:j])
}

// ---------- fautes ----------

func (s *serveurLangage) planifie(uri string) {
	s.mu.Lock()
	if t := s.minuteur[uri]; t != nil {
		t.Stop()
	}
	s.minuteur[uri] = time.AfterFunc(300*time.Millisecond, func() { s.fautes(uri) })
	s.mu.Unlock()
}

func (s *serveurLangage) fautes(uri string) {
	f := cheminDeURI(uri)
	d, rel, ok := projetDeChemin(f)
	if !ok || !strings.HasPrefix(rel, "src/") {
		s.publie(uri, []any{})
		return
	}
	s.mu.Lock()
	texte := s.docs[uri]
	s.mu.Unlock()
	_, signaux, err := essaie(d, rel, texte)
	if err != nil {
		return // souci d'environnement : on garde les fautes précédentes
	}
	diags := []any{}
	for _, x := range signaux {
		if x.F != "" && x.F != rel {
			continue // faute d'un autre fichier : pas ici (étape 4.1)
		}
		ligne := x.L - 1
		if ligne < 0 {
			ligne = 0
		}
		gravite := 2 // Warning
		if x.Grave {
			gravite = 1 // Error
		}
		diags = append(diags, map[string]any{
			"range":    plageLigne(ligne),
			"severity": gravite,
			"source":   "sqforge",
			"message":  x.M,
		})
	}
	s.publie(uri, diags)
}

func (s *serveurLangage) publie(uri string, diags []any) {
	s.notifie("textDocument/publishDiagnostics", map[string]any{"uri": uri, "diagnostics": diags})
}

func plageLigne(ligne int) map[string]any {
	return map[string]any{
		"start": map[string]any{"line": ligne, "character": 0},
		"end":   map[string]any{"line": ligne, "character": 1000},
	}
}

// ---------- chemins ----------

// cheminDeURI convertit une URI file:// en chemin local.
func cheminDeURI(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	p := u.Path
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' { // /C:/… sous Windows
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

// projetDeChemin remonte jusqu'au dossier qui contient sqforge.toml, et rend le chemin relatif du fichier.
func projetDeChemin(f string) (dossier, relatif string, ok bool) {
	if f == "" {
		return "", "", false
	}
	d := filepath.Dir(f)
	for {
		if estFichier(filepath.Join(d, "sqforge.toml")) {
			r, err := filepath.Rel(d, f)
			if err != nil {
				return "", "", false
			}
			return d, filepath.ToSlash(r), true
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", "", false
		}
		d = parent
	}
}
