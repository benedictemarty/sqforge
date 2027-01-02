// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/benedictemarty/sqforge"
)

// Atelier : serveur local. Il n'écoute que 127.0.0.1, et refuse les demandes venues d'une autre page du navigateur.
type Atelier struct {
	dossier            string
	hotes              map[string]bool
	construit, essayer sync.Mutex // une construction et un essai à la fois
	langage            *Langage   // serveur de langage embarqué (propositions, survol, fautes, définition, usages, renommage)
}

const (
	corpsMax = 1 << 20
	neuf     = ".neuf" // fichier en cours d'écriture
	csp      = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
		"img-src 'self' data: blob:; media-src 'self' blob:; worker-src 'self' blob:; frame-ancestors 'self'"
)

var types = map[string]string{".js": "text/javascript", ".wasm": "application/wasm", ".css": "text/css", ".html": "text/html; charset=utf-8",
	".svg": "image/svg+xml", ".json": "application/json", ".wav": "audio/wav", ".txt": "text/plain; charset=utf-8"}

// probleme : réponse d'erreur avec son code.
type probleme struct {
	code int
	m    string
}

func (p probleme) Error() string { return p.m }

var (
	inconnue    = probleme{http.StatusNotFound, "demande inconnue"}
	introuvable = probleme{http.StatusNotFound, "introuvable"}
	reSortie    = re(`^[a-z0-9]+\.(rom|wav|imd)$`)
)

// NouvelAtelier prépare le serveur des projets de « dossier », pour l'adresse d'écoute donnée.
func NouvelAtelier(dossier string, port int) (*Atelier, error) {
	d, err := filepath.Abs(dossier)
	if err == nil {
		err = os.MkdirAll(d, 0o755)
	}
	if err == nil {
		d, err = filepath.EvalSymlinks(d)
	}
	if err != nil {
		return nil, faute("dossier des projets : %v ; en choisir un autre avec -d", err)
	}
	return &Atelier{dossier: d, hotes: map[string]bool{fmt.Sprintf("127.0.0.1:%d", port): true, fmt.Sprintf("localhost:%d", port): true}, langage: NouveauLangage()}, nil
}

func (s *Atelier) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	t := w.Header()
	t.Set("Cache-Control", "no-store")
	t.Set("X-Content-Type-Options", "nosniff")
	t.Set("Content-Security-Policy", csp)
	err := s.traite(w, r)
	if err == nil {
		return
	}
	code, m := http.StatusInternalServerError, "fichier : "+err.Error()
	var p probleme
	if errors.As(err, &p) {
		code, m = p.code, p.m
	} else if e, oui := enErreur(err); oui {
		code, m = http.StatusBadRequest, string(e)
	} else if errors.Is(err, fs.ErrNotExist) {
		code, m = http.StatusNotFound, "fichier absent"
	}
	repond(w, code, map[string]string{"erreur": m})
}

func repond(w http.ResponseWriter, code int, v any) error {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(b.Bytes()) // le navigateur est parti : rien à faire
	return nil
}

func envoie(w http.ResponseWriter, o []byte, type_ string) error {
	w.Header().Set("Content-Type", type_)
	_, _ = w.Write(o)
	return nil
}

// statique envoie un fichier de « racine ».
func statique(w http.ResponseWriter, racine fs.FS, nom string) error {
	if nom == "" {
		nom = "index.html"
	}
	if !fs.ValidPath(nom) {
		return introuvable
	}
	if i, err := fs.Stat(racine, nom); err != nil || !i.Mode().IsRegular() {
		return introuvable
	}
	o, err := fs.ReadFile(racine, nom)
	if err != nil {
		return err
	}
	t := types[path.Ext(nom)]
	if t == "" {
		t = mime.TypeByExtension(path.Ext(nom))
	}
	if t == "" {
		t = "application/octet-stream"
	}
	return envoie(w, o, t)
}

func (s *Atelier) permis(r *http.Request) bool {
	if !s.hotes[r.Host] {
		return false
	}
	o, oui := r.Header["Origin"]
	if !oui {
		return true
	}
	u, err := url.Parse(o[0])
	return err == nil && s.hotes[u.Host]
}

func (s *Atelier) traite(w http.ResponseWriter, r *http.Request) error {
	if !s.permis(r) {
		w.Header().Set("Connection", "close")
		return probleme{http.StatusForbidden, "demande refusée"}
	}
	corps, err := io.ReadAll(http.MaxBytesReader(w, r.Body, corpsMax))
	if err != nil {
		return faute("trop gros : 1 Mo au plus")
	}
	mots := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if mots[0] == "api" {
		return s.api(w, r.Method, mots[1:], corps)
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return probleme{http.StatusMethodNotAllowed, "méthode refusée"}
	}
	switch {
	case mots[0] == "emu":
		if !emulateurWeb() {
			return probleme{http.StatusNotFound, "émulateur web absent : « make web » dans Phosquale"}
		}
		return statique(w, os.DirFS(filepath.Join(Phosquale(), "build/web")), strings.Join(mots[1:], "/"))
	case mots[0] == "sortie" && len(mots) == 3 && reSortie.MatchString(mots[2]):
		d, err := s.projet(mots[1])
		if err != nil {
			return err
		}
		return statique(w, os.DirFS(filepath.Join(d, "build")), mots[2])
	}
	web, err := fs.Sub(sqforge.Fichiers, "web")
	if err != nil {
		return err
	}
	return statique(w, web, strings.Join(mots, "/"))
}

func emulateurWeb() bool {
	d := Phosquale()
	return d != "" && estFichier(filepath.Join(d, "build/web/index.html"))
}

// projet rend le dossier d'un projet.
func (s *Atelier) projet(nom string) (string, error) {
	if !reNom.MatchString(nom) {
		return "", faute("nom de projet incorrect")
	}
	d := filepath.Join(s.dossier, nom)
	if !estFichier(filepath.Join(d, "sqforge.toml")) {
		return "", faute("projet « %s » absent", nom)
	}
	return d, nil
}

// chemin d'un fichier du projet d, s'il est permis.
func chemin(d, nom string) (string, error) {
	if !reSource.MatchString(nom) {
		return "", faute("« %s » : src/ ou dessins/, lettres, chiffres, _ et -, en .asm .inc .c .h .bas .spr .img .til .map .mus .son .dat .txt", nom)
	}
	f := filepath.Join(d, filepath.FromSlash(nom))
	if !dedans(d, f) {
		return "", faute("fichier hors du projet")
	}
	return f, nil
}

// lisJSON refuse tout ce qui n'est pas un objet de la forme attendue.
func lisJSON(corps []byte, v any) error {
	if err := json.Unmarshal(corps, v); err != nil {
		return faute("demande incorrecte : %v", err)
	}
	return nil
}

type fiche struct {
	Nom        string      `json:"nom"`
	Langage    string      `json:"langage"`
	Supports   []string    `json:"supports"`
	Sources    []string    `json:"sources"`
	Mots       []Mot       `json:"mots"`
	Faute      string      `json:"faute,omitempty"`
	Ressources []Ressource `json:"ressources"`
}

func (s *Atelier) api(w http.ResponseWriter, methode string, mots []string, corps []byte) error {
	quoi := methode + " " + strings.Join(mots[:min(1, len(mots))], "")
	if len(mots) == 1 {
		switch quoi {
		case "GET etat":
			return repond(w, 200, map[string]any{"version": sqforge.Version, "dossier": s.dossier, "couleurs": Couleurs, "emulateur": emulateurWeb()})
		case "GET projets":
			noms := []string{}
			l, err := os.ReadDir(s.dossier)
			if err != nil {
				return err
			}
			for _, e := range l {
				if _, err := s.projet(e.Name()); err == nil {
					noms = append(noms, e.Name())
				}
			}
			return repond(w, 200, noms)
		case "POST projets":
			var j struct{ Nom, Langage string }
			if err := lisJSON(corps, &j); err != nil {
				return err
			}
			if !reNom.MatchString(j.Nom) {
				return faute("nom : une lettre, puis lettres ou chiffres, huit au plus")
			}
			if _, err := Nouveau(filepath.Join(s.dossier, j.Nom), j.Langage); err != nil {
				return err
			}
			return repond(w, 201, map[string]string{"nom": j.Nom})
		case "POST archives":
			nom, err := desarchive(corps, s.dossier)
			if err != nil {
				return err
			}
			return repond(w, 201, map[string]string{"nom": nom})
		case "POST langage": // le serveur de langage embarqué : un message LSP (JSON-RPC) -> les messages sortants
			return envoie(w, s.langage.Traite(corps), "application/json-rpc; charset=utf-8")
		case "POST sprites": // essai d'un dessin : durées annoncées
			m, err := essaieSprites(string(corps))
			if err != nil {
				return err
			}
			return repond(w, 200, map[string]string{"message": m})
		}
		return inconnue
	}
	if len(mots) < 2 || mots[0] != "projets" {
		return inconnue
	}
	d, err := s.projet(mots[1])
	if err != nil {
		return err
	}
	if len(mots) > 3 && mots[2] == "fichiers" {
		return s.fichier(w, methode, d, strings.Join(mots[3:], "/"), corps)
	}
	switch methode + " " + strings.Join(mots[2:], "/") {
	case "GET ":
		l, err := fichiers(d)
		if err != nil {
			return err
		}
		noms := []string{}
		for _, n := range l {
			if reSource.MatchString(n) {
				noms = append(noms, n)
			}
		}
		return repond(w, 200, noms)
	case "GET fiche":
		f := fiche{Nom: mots[1], Supports: []string{}, Sources: []string{}, Mots: []Mot{}, Ressources: ressources(d)}
		if p, err := Ouvre(d); err == nil {
			f.Nom, f.Langage, f.Supports, f.Mots = p.Nom, p.Langage, p.Supports, motsDuLangage(p.Langage)
			for _, x := range p.Sources {
				f.Sources = append(f.Sources, p.Relatif(x))
			}
			for _, b := range p.Bibliotheques {
				f.Ressources = append(f.Ressources, ressourcesBiblio(d, b)...)
				f.Mots = append(f.Mots, motsBiblio(p.Langage, b)...)
			}
		} else if e, oui := enErreur(err); oui { // réglages fautifs : les ressources se montrent quand même
			f.Faute = string(e)
		} else {
			return err
		}
		return repond(w, 200, f)
	case "GET reperes": // du dernier programme construit
		o, err := os.ReadFile(filepath.Join(d, "build/tmp", fichierReperes))
		if errors.Is(err, fs.ErrNotExist) {
			return probleme{http.StatusNotFound, "construire d'abord le projet"}
		} else if err != nil {
			return err
		}
		return envoie(w, o, "application/json")
	case "PUT reglages":
		j := map[string]any{}
		if err := lisJSON(corps, &j); err != nil {
			return err
		}
		p, err := Ouvre(d)
		if err == nil {
			err = p.regle(j)
		}
		if err != nil {
			return err
		}
		return repond(w, 200, struct{}{})
	case "GET archive":
		p, err := Ouvre(d)
		if err != nil {
			return err
		}
		o, err := p.archive()
		if err != nil {
			return err
		}
		return envoie(w, o, "application/zip")
	case "POST verifier":
		var j struct{ Fichier, Texte *string }
		if err := lisJSON(corps, &j); err != nil {
			return err
		}
		if j.Fichier == nil || j.Texte == nil {
			return faute("demande incorrecte : fichier et texte attendus")
		}
		if _, err := chemin(d, *j.Fichier); err != nil {
			return err
		}
		s.essayer.Lock()
		defer s.essayer.Unlock()
		taille, fautes, err := essaie(d, *j.Fichier, *j.Texte)
		if err != nil {
			return err
		}
		r := map[string]any{"taille": nil, "fautes": fautes}
		if taille > 0 {
			r["taille"] = taille
		}
		return repond(w, 200, r)
	case "POST construire":
		return s.construire(w, d, mots[1])
	}
	return inconnue
}

func (s *Atelier) construire(w http.ResponseWriter, d, nom string) error {
	s.construit.Lock()
	defer s.construit.Unlock()
	var texte []string
	p, err := Ouvre(d)
	var r map[string]string
	if err == nil {
		r, err = Construit(p, func(t string) { texte = append(texte, t) })
	}
	if e, oui := enErreur(err); oui {
		return repond(w, 200, map[string]any{"ok": false, "message": strings.Join(append(texte, string(e)), "\n")})
	} else if err != nil {
		return err
	}
	sorties := map[string]string{}
	for k, f := range r {
		sorties[k] = "/sortie/" + nom + "/" + filepath.Base(f)
	}
	return repond(w, 200, map[string]any{"ok": true, "message": strings.Join(texte, "\n"), "sorties": sorties})
}

func (s *Atelier) fichier(w http.ResponseWriter, methode, d, nom string, corps []byte) error {
	f, err := chemin(d, nom)
	if err != nil {
		return err
	}
	switch {
	case methode == http.MethodGet:
		o, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		return envoie(w, o, "text/plain; charset=utf-8")
	case methode == http.MethodPut:
		if !utf8.Valid(corps) {
			return faute("%s : texte en UTF-8 attendu", nom)
		}
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(f+neuf, corps, 0o644); err != nil {
			return err
		}
		if err := os.Rename(f+neuf, f); err != nil {
			return err
		}
	case methode == http.MethodDelete && nom != "sqforge.toml":
		corbeille := filepath.Join(d, "build", "corbeille") // rien n'est perdu d'un clic
		if err := os.MkdirAll(corbeille, 0o755); err != nil {
			return err
		}
		if err := os.Rename(f, filepath.Join(corbeille, filepath.Base(f))); err != nil {
			return err
		}
	default:
		return inconnue
	}
	return repond(w, 200, struct{}{})
}

var (
	reTitre = re(`^([A-Za-z]\w*)\s*$`)
	reDuree = re(`; (\d+ tracés, environ \d+ cycles)`)
)

func essaieSprites(texte string) (string, error) {
	s, err := convertit("dessin.spr", texte)
	if err != nil {
		return "", err
	}
	var r []string
	nom := ""
	for _, x := range lignes(s) {
		if m := reTitre.FindStringSubmatch(x); m != nil {
			nom = m[1]
		} else if m := reDuree.FindStringSubmatch(x); m != nil {
			r = append(r, nom+" : "+m[1])
		}
	}
	return strings.Join(r, "\n"), nil
}

// Sert ouvre l'atelier et ne rend la main qu'en cas d'erreur.
func Sert(dossier string, port int, navigateur bool) error {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return faute("port %d : %v ; en choisir un autre avec --port", port, err)
	}
	port = l.Addr().(*net.TCPAddr).Port
	s, err := NouvelAtelier(dossier, port)
	if err != nil {
		return err
	}
	u := fmt.Sprintf("http://127.0.0.1:%d/", port)
	fmt.Printf("Atelier sur %s ; projets dans %s ; Ctrl+C pour arrêter\n", u, s.dossier)
	if navigateur {
		ouvre(u)
	}
	h := http.Server{Handler: s, ReadHeaderTimeout: 10 * time.Second}
	return h.Serve(l)
}

// ouvre une adresse dans le navigateur ; sans navigateur, l'adresse affichée suffit.
func ouvre(u string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		c = exec.Command("open", u)
	default:
		c = exec.Command("xdg-open", u)
	}
	if c.Start() == nil {
		go func() { _ = c.Wait() }()
	}
}
