// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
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
	enProc   bool                   // embarqué dans l'atelier : didOpen/didChange mémorisent seulement (pas de fautes par le flux LSP)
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

// Langage : le serveur de langage embarqué dans l'atelier, appelé en procédure au lieu d'un sous-processus
// « sqforge lsp ». Même logique que ServeurLangage (un seul paquet, pas de double implémentation, ADR 0006) :
// chaque requête passe un message JSON-RPC et récupère les messages sortants (réponse et notifications,
// chacun encadré de son en-tête Content-Length, comme sur stdio). didOpen/didChange mémorisent le texte
// sans déclencher de construction (les fautes de l'atelier passent encore par /verifier). Un seul appel à la fois.
type Langage struct {
	s   *serveurLangage
	mu  sync.Mutex
	buf bytes.Buffer
}

// NouveauLangage prépare un serveur de langage embarqué.
func NouveauLangage() *Langage {
	l := &Langage{}
	l.s = &serveurLangage{docs: map[string]string{}, minuteur: map[string]*time.Timer{}, enProc: true}
	l.s.ecrivain = &l.buf
	return l
}

// Traite passe un message LSP (corps JSON-RPC) au serveur et rend les octets écrits en réponse.
func (l *Langage) Traite(corps []byte) []byte {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf.Reset()
	var m messageRPC
	if json.Unmarshal(corps, &m) == nil {
		l.s.traite(m)
	}
	return append([]byte(nil), l.buf.Bytes()...)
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

func (s *serveurLangage) erreur(id json.RawMessage, code int, message string) {
	if len(id) == 0 {
		return
	}
	s.envoie(map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": message}})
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
	Context *struct {
		TriggerKind int `json:"triggerKind"`
	} `json:"context"`
}

func (s *serveurLangage) traite(m messageRPC) {
	switch m.Method {
	case "initialize":
		s.repond(m.ID, map[string]any{
			"capabilities": map[string]any{
				"textDocumentSync":   1, // Full
				"completionProvider": map[string]any{},
				"hoverProvider":      true,
				"definitionProvider": true,
				"referencesProvider": true,
				"renameProvider":     true,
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
			if !s.enProc { // embarqué : on mémorise seulement ; les fautes ne passent pas par le flux LSP (encore)
				go s.fautes(p.TextDocument.URI)
			}
		}
	case "textDocument/didChange":
		var p paramsTexte
		if json.Unmarshal(m.Params, &p) == nil && len(p.ContentChanges) > 0 {
			s.mu.Lock()
			s.docs[p.TextDocument.URI] = p.ContentChanges[len(p.ContentChanges)-1].Text
			s.mu.Unlock()
			if !s.enProc {
				s.planifie(p.TextDocument.URI)
			}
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
	case "textDocument/definition":
		s.allerDefinition(m.ID, m.Params)
	case "textDocument/references":
		s.listerUsages(m.ID, m.Params)
	case "textDocument/rename":
		s.renomme(m.ID, m.Params)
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
	langage := ""
	if pr, err := Ouvre(d); err == nil {
		langage = pr.Langage
	}
	explicite := p.Context == nil || p.Context.TriggerKind == 1 // 1 = déclenchement explicite (Ctrl-Espace)
	items := s.candidatsCompletion(d, langage, p.TextDocument.URI, p.Position.Line, p.Position.Character, explicite)
	s.repond(id, map[string]any{"isIncomplete": false, "items": items})
}

// candidatsCompletion calcule les propositions pour une position, selon le langage et le contexte
// (colonne de l'assembleur, directive BASIC, commentaire ou chaîne en cours). C'est le miroir Go de
// complete() de web/code.js : le serveur décide de l'ensemble des candidats (source unique, ADR 0006) ;
// chaque item porte aussi ses données brutes dans « data », dont l'atelier se sert pour son propre rendu.
func (s *serveurLangage) candidatsCompletion(d, langage, uri string, ligne, col int, explicite bool) []map[string]any {
	items := []map[string]any{}
	lignes := strings.Split(s.docs[uri], "\n")
	var r []rune
	if ligne >= 0 && ligne < len(lignes) {
		r = []rune(strings.TrimRight(lignes[ligne], "\r"))
	}
	if col > len(r) {
		col = len(r)
	}
	avant := string(r[:col])
	// commentaire ou chaîne en cours : rien à proposer
	if langage == "asm" && strings.Contains(avant, ";") {
		return items
	}
	if langage != "asm" && strings.Count(avant, "\"")%2 == 1 {
		return items
	}
	if langage == "c" && strings.Contains(avant, "//") {
		return items
	}

	mots, ress := motsDuProjet(d)
	connus := map[string]bool{}
	for _, m := range mots {
		connus[m.N] = true
	}
	for _, rr := range ress {
		connus[rr.N] = true
		for _, x := range rr.X {
			connus[x] = true
		}
	}
	locaux := func(labelsSeuls bool) { // symboles définis dans les sources (non déjà connus du projet)
		courant := cheminDeURI(uri)
		deja := map[string]bool{}
		for _, f := range fichiersSource(d) {
			fich := ""
			if !memeFichier(f, courant) {
				fich = filepath.Base(f)
			}
			for _, sym := range symbolesSource(texteSource(f, s.docs), langage) {
				if sym.S == "titre" || (labelsSeuls && sym.S != "étiquette") || connus[sym.N] || deja[sym.N] {
					continue
				}
				deja[sym.N] = true
				items = append(items, itemLocal(sym.N, sym.S, fich))
			}
		}
	}

	switch langage {
	case "basic":
		if m := reBasicDir.FindStringSubmatch(avant); m != nil { // #SPRITE nom, #POSE nom... : les ressources de la sorte
			sorte := deBasic[m[1]]
			for _, rr := range ress {
				if rr.S != sorte {
					continue
				}
				if sorte == "tuiles" {
					for _, x := range rr.X {
						items = append(items, itemNom(x, sorte))
					}
				} else {
					items = append(items, itemRes(rr))
				}
			}
			return items
		}
		if reBasicLitGarde.MatchString(avant) { // #LIT nom, ... / #GARDE nom, ... : les fichiers
			for _, rr := range ress {
				if rr.S == "fichier" {
					items = append(items, itemRes(rr))
				}
			}
			return items
		}
		for _, m := range mots { // sinon : les mots du langage (pas les ressources) et les étiquettes locales
			items = append(items, itemMot(m, langage))
		}
		locaux(true)
		return items
	case "asm":
		op := reAsmOp.MatchString(avant)                // deuxième colonne : une instruction ; ailleurs : un nom
		if reAsmCol1.MatchString(avant) && !explicite { // première colonne (une étiquette se définit, ne se complète pas)
			return items
		}
		for _, m := range mots {
			if (m.S == "instruction") == op {
				items = append(items, itemMot(m, langage))
			}
		}
		if !op {
			for _, rr := range ress {
				items = append(items, itemRes(rr))
			}
			locaux(false)
		}
		return items
	default: // c
		for _, m := range mots {
			items = append(items, itemMot(m, langage))
		}
		for _, rr := range ress {
			items = append(items, itemRes(rr))
		}
		locaux(false)
		for _, kw := range motsClesC {
			items = append(items, map[string]any{"label": kw, "kind": 14, "data": map[string]any{"n": kw, "k": "motcle"}})
		}
		return items
	}
}

func itemMot(m Mot, langage string) map[string]any {
	it := map[string]any{"label": m.N, "kind": sorteLSP(m.S), "detail": detailMot(m),
		"data": map[string]any{"n": m.N, "s": m.S, "a": m.A, "g": m.G, "d": m.D, "k": "mot"}}
	if m.D != "" {
		it["documentation"] = m.D
	}
	if len(m.A) > 0 { // une routine avec arguments : un canevas à trous pour les éditeurs externes
		it["insertText"] = snippetLSP(m.N, m.A, langage)
		it["insertTextFormat"] = 2 // Snippet
	}
	return it
}

func itemRes(r Ressource) map[string]any {
	it := map[string]any{"label": r.N, "kind": 12, "detail": r.S, // 12 = Value
		"data": map[string]any{"n": r.N, "s": r.S, "f": r.F, "l": r.L, "d": r.D, "k": "ressource"}}
	if r.D != "" {
		it["documentation"] = r.D
	}
	return it
}

func itemNom(nom, sorte string) map[string]any {
	return map[string]any{"label": nom, "kind": 12, "detail": sorte,
		"data": map[string]any{"n": nom, "s": sorte, "k": "ressource"}}
}

func itemLocal(nom, sorte, fichier string) map[string]any {
	detail := sorte
	if fichier != "" {
		detail = sorte + ", " + fichier
	}
	kind := 6 // Variable
	if strings.HasPrefix(sorte, "fonction") || strings.HasPrefix(sorte, "étiquette") {
		kind = 3 // Function
	}
	return map[string]any{"label": nom, "kind": kind, "detail": detail,
		"data": map[string]any{"n": nom, "s": sorte, "f": fichier, "k": "local"}}
}

func snippetLSP(nom string, args []string, langage string) string {
	trous := make([]string, len(args))
	for i, a := range args {
		trous[i] = fmt.Sprintf("${%d:%s}", i+1, a)
	}
	if langage == "c" {
		return nom + "(" + strings.Join(trous, ", ") + ")"
	}
	sep := ""
	if len(args) > 0 {
		sep = " "
	}
	return nom + sep + strings.Join(trous, ",")
}

func memeFichier(a, b string) bool {
	pa, e1 := filepath.Abs(a)
	pb, e2 := filepath.Abs(b)
	if e1 == nil && e2 == nil {
		return filepath.Clean(pa) == filepath.Clean(pb)
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// symbolesSource relève les symboles définis dans un source (étiquettes, routines, constantes, variables),
// comme Langues.symboles de web/langues.js. Sert aux propositions « locales » de la complétion.
func symbolesSource(texte, langage string) []Mot {
	var out []Mot
	for _, x := range strings.Split(texte, "\n") {
		x = strings.TrimRight(x, "\r")
		switch langage {
		case "asm":
			if m := reSymAsm.FindStringSubmatch(x); m != nil {
				s := "étiquette"
				if reSymAsmDonnee.MatchString(m[2]) {
					s = "donnée"
				}
				out = append(out, Mot{N: m[1], S: s})
			}
		case "c":
			switch {
			case reSymCDefine.MatchString(x):
				out = append(out, Mot{N: reSymCDefine.FindStringSubmatch(x)[1], S: "constante"})
			case !reSymCGardeFonc.MatchString(x) && reSymCFonc.MatchString(x):
				out = append(out, Mot{N: reSymCFonc.FindStringSubmatch(x)[1], S: "fonction"})
			case reSymCTypedef.MatchString(x):
				out = append(out, Mot{N: reSymCTypedef.FindStringSubmatch(x)[1], S: "type"})
			case reSymCDebut.MatchString(x) && !reSymCGardeVar.MatchString(x) && reSymCVar.MatchString(x):
				out = append(out, Mot{N: reSymCVar.FindStringSubmatch(x)[1], S: "variable"})
			}
		case "basic":
			if m := reSymBasicLabel.FindStringSubmatch(x); m != nil {
				out = append(out, Mot{N: m[2], S: "étiquette"})
			}
		}
	}
	return out
}

var (
	reSymAsm        = re(`^([A-Za-z_]\w*)[ \t:]*(\w*)`)
	reSymAsmDonnee  = re(`(?i)^(EQU|RMB|FCB|FDB|FCC)$`)
	reSymCDefine    = re(`^[ \t]*#[ \t]*define[ \t]+(\w+)`)
	reSymCGardeFonc = re(`^(return|else|typedef|#)`)
	reSymCFonc      = re(`^[A-Za-z_][\w \t]*?[ \t*]+(\w+)[ \t]*\([^;]*$`)
	reSymCTypedef   = re(`^typedef\b.*[ \t}](\w+)[ \t]*;`)
	reSymCDebut     = re(`^[A-Za-z_]`)
	reSymCGardeVar  = re(`^(return|typedef|else|enum|extern)\b`)
	reSymCVar       = re(`^(?:\w+[ \t*]+)+(\w+)[ \t]*[\[=;,]`)
	reSymBasicLabel = re(`(?i)^\s*(?:\d+\s+)?(SUB|LABEL)\s+([A-Z]\w*)`)

	reBasicDir      = re(`#(SPRITE|EFFACE|IMAGE|CARTE|MUSIQUE|BRUITAGE|POSE)\s+\w*$`)
	reBasicLitGarde = re(`#(LIT|GARDE)\s+\w+[%$]?\s*,\s*\w*$`)
	reAsmOp         = re(`^[^\s;]*\s+\w*$`)
	reAsmCol1       = re(`^\w*$`)

	deBasic   = map[string]string{"SPRITE": "sprite", "EFFACE": "sprite", "IMAGE": "image", "CARTE": "carte", "MUSIQUE": "musique", "BRUITAGE": "bruitage", "POSE": "tuiles"}
	motsClesC = strings.Fields("if else for while do switch case default break continue return void char int unsigned signed const static struct enum typedef sizeof")
)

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
	est := func(c rune) bool {
		return c == '_' || c == '$' || c == '#' || unicode.IsLetter(c) || unicode.IsDigit(c)
	}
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

// uriDeChemin : l'URI file:// d'un chemin local.
func uriDeChemin(f string) string {
	a, err := filepath.Abs(f)
	if err != nil {
		a = f
	}
	return "file://" + filepath.ToSlash(a)
}

// ---------- définition et usages (étape 4.2) ----------

// Un symbole est défini là où la forge reconnaît déjà une déclaration : étiquette ou EQU en assembleur,
// fonction ou #define en C, LABEL en BASIC, et nom de ressource dans dessins/.
var (
	reDefAsm    = re(`(?m)^([A-Za-z_]\w*)\b`)                                    // identifiant en colonne 0 (étiquette ou EQU)
	reDefFoncC  = re(`(?m)^(?:static\s+)?[A-Za-z_]\w*\s+\**([A-Za-z_]\w*)\s*\(`) // définition ou prototype de fonction
	reDefine    = re(`(?m)^#define\s+([A-Za-z_]\w*)`)
	reIdentSeul = re(`^[A-Za-z_]\w*$`)
)

func regexDef(ext string) []*regexp.Regexp {
	switch ext {
	case ".asm", ".inc":
		return []*regexp.Regexp{reDefAsm}
	case ".c", ".h":
		return []*regexp.Regexp{reDefFoncC, reDefine}
	case ".bas":
		return []*regexp.Regexp{reLabelDebut} // groupe 2 = le nom
	}
	return nil
}

type lieu struct {
	uri             string
	ligne, col, lon int // 0-based
}

func lieuLSP(l lieu) map[string]any {
	return map[string]any{"uri": l.uri, "range": map[string]any{
		"start": map[string]any{"line": l.ligne, "character": l.col},
		"end":   map[string]any{"line": l.ligne, "character": l.col + l.lon},
	}}
}

// ligneCol convertit un décalage en octets en (ligne, colonne), à partir de zéro.
func ligneCol(texte string, decalage int) (int, int) {
	ligne, debut := 0, 0
	for i := 0; i < decalage && i < len(texte); i++ {
		if texte[i] == '\n' {
			ligne++
			debut = i + 1
		}
	}
	return ligne, decalage - debut
}

// fichiersSource : les sources du projet et de ses bibliothèques.
func fichiersSource(d string) []string {
	var dirs []string
	if p, err := Ouvre(d); err == nil {
		dirs = p.dossiersSrc()
	} else {
		dirs = []string{filepath.Join(d, "src")}
	}
	var r []string
	for _, dir := range dirs {
		for _, ext := range []string{"*.asm", "*.inc", "*.c", "*.h", "*.bas"} {
			g, _ := filepath.Glob(filepath.Join(dir, ext))
			r = append(r, g...)
		}
	}
	return r
}

// texteSource rend le texte d'un fichier, en préférant la version ouverte dans l'éditeur.
func texteSource(f string, docs map[string]string) string {
	if t, ok := docs[uriDeChemin(f)]; ok {
		return t
	}
	return lisTout(f)
}

// definitions : où « mot » est défini, dans les sources et les ressources du projet.
func definitions(d string, docs map[string]string, mot string) []lieu {
	var r []lieu
	for _, f := range fichiersSource(d) {
		texte, uri := texteSource(f, docs), uriDeChemin(f)
		for _, re := range regexDef(filepath.Ext(f)) {
			nom := 1
			if re == reLabelDebut {
				nom = 2
			}
			for _, g := range re.FindAllStringSubmatchIndex(texte, -1) {
				if a, b := g[2*nom], g[2*nom+1]; a >= 0 && texte[a:b] == mot {
					l, c := ligneCol(texte, a)
					r = append(r, lieu{uri, l, c, len(mot)})
				}
			}
		}
	}
	for _, x := range ressources(d) { // ressources du projet (celles des bibliothèques n'ont pas de fichier ouvrable)
		if x.N == mot || slices.Contains(x.X, mot) {
			ligne := x.L - 1
			if ligne < 0 {
				ligne = 0
			}
			r = append(r, lieu{uriDeChemin(filepath.Join(d, filepath.FromSlash(x.F))), ligne, 0, len(mot)})
		}
	}
	return r
}

// usages : toutes les occurrences de « mot » comme jeton entier, dans les sources.
func usages(d string, docs map[string]string, mot string) []lieu {
	if !reIdentSeul.MatchString(mot) {
		return nil
	}
	motRe := re(`\b` + regexp.QuoteMeta(mot) + `\b`)
	var r []lieu
	for _, f := range fichiersSource(d) {
		texte, uri := texteSource(f, docs), uriDeChemin(f)
		for _, g := range motRe.FindAllStringIndex(texte, -1) {
			l, c := ligneCol(texte, g[0])
			r = append(r, lieu{uri, l, c, len(mot)})
		}
	}
	return r
}

func (s *serveurLangage) instantDocs() map[string]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := make(map[string]string, len(s.docs))
	for k, v := range s.docs {
		m[k] = v
	}
	return m
}

// motDemande rend l'identifiant sous le curseur et le projet, ou l'échec.
func (s *serveurLangage) motDemande(params json.RawMessage) (d, mot string, docs map[string]string, ok bool) {
	var p paramsPosition
	if json.Unmarshal(params, &p) != nil {
		return "", "", nil, false
	}
	docs = s.instantDocs()
	mot = motAuPoint(docs[p.TextDocument.URI], p.Position.Line, p.Position.Character)
	d, _, trouve := projetDeChemin(cheminDeURI(p.TextDocument.URI))
	if !trouve || !reIdentSeul.MatchString(mot) {
		return "", "", nil, false
	}
	return d, mot, docs, true
}

func (s *serveurLangage) allerDefinition(id, params json.RawMessage) {
	d, mot, docs, ok := s.motDemande(params)
	if !ok {
		s.repond(id, nil)
		return
	}
	lx := definitions(d, docs, mot)
	if len(lx) == 0 {
		s.repond(id, nil)
		return
	}
	out := []any{}
	for _, l := range lx {
		out = append(out, lieuLSP(l))
	}
	s.repond(id, out)
}

func (s *serveurLangage) listerUsages(id, params json.RawMessage) {
	d, mot, docs, ok := s.motDemande(params)
	if !ok {
		s.repond(id, nil)
		return
	}
	out := []any{}
	for _, l := range usages(d, docs, mot) {
		out = append(out, lieuLSP(l))
	}
	s.repond(id, out)
}

// ---------- renommage (étape 4.3) ----------

// sousProjet dit si l'URI désigne un fichier du projet « d » lui-même (et non d'une bibliothèque incluse).
func sousProjet(d, uri string) bool {
	rel, err := filepath.Rel(d, cheminDeURI(uri))
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// renomme réécrit « mot » sous le curseur partout où il apparaît comme jeton entier dans les
// sources DU PROJET, et rend un WorkspaceEdit. Un symbole défini dans une bibliothèque partagée
// n'est pas renommable ici (il faudrait le renommer dans la bibliothèque, pour tous ses projets) :
// la demande est refusée. Le renommage est lexical, comme l'index (ADR 0006) : une occurrence du
// jeton dans un commentaire est donc réécrite elle aussi.
func (s *serveurLangage) renomme(id, params json.RawMessage) {
	d, mot, docs, ok := s.motDemande(params)
	if !ok {
		s.repond(id, nil)
		return
	}
	var p struct {
		NewName string `json:"newName"`
	}
	_ = json.Unmarshal(params, &p)
	nouveau := strings.TrimSpace(p.NewName)
	if !reIdentSeul.MatchString(nouveau) {
		s.erreur(id, -32602, "nom invalide : une lettre ou « _ », puis lettres, chiffres ou « _ »")
		return
	}
	for _, l := range definitions(d, docs, mot) {
		if !sousProjet(d, l.uri) {
			s.erreur(id, -32602, "« "+mot+" » vient d'une bibliothèque partagée : à renommer dans la bibliothèque, pas ici")
			return
		}
	}
	changes := map[string][]any{}
	for _, l := range usages(d, docs, mot) {
		if !sousProjet(d, l.uri) { // ne jamais toucher une bibliothèque incluse
			continue
		}
		changes[l.uri] = append(changes[l.uri], map[string]any{"range": lieuLSP(l)["range"], "newText": nouveau})
	}
	s.repond(id, map[string]any{"changes": changes})
}
