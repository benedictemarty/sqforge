// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/benedictemarty/sqforge"
)

var (
	Supports  = []string{"cartouche", "cassette", "disquette"}
	Langages  = []string{"asm", "c", "basic"}
	principal = map[string]string{"asm": "src/main.asm", "c": "src/main.c", "basic": "src/main.bas"}
	extension = map[string]string{"cartouche": ".rom", "cassette": ".wav", "disquette": ".imd"}

	reNom    = re(`^[A-Za-z][A-Za-z0-9]{0,7}$`)
	reBiblio = re(`^[A-Za-z][A-Za-z0-9_-]{0,31}$`)                                                                        // nom de bibliothèque partagée
	reSource = re(`^(sqforge\.toml|(src|dessins)/[A-Za-z0-9_-]{1,40}\.(asm|inc|c|h|bas|spr|img|til|map|mus|son|dat|txt))$`) // fichiers d'un projet
)

// Projet : un dossier avec sqforge.toml, src/ et dessins/.
type Projet struct {
	Dossier, Nom, Langage string
	Sources               []string // chemins complets
	Supports              []string
	Bibliotheques         []string // dossiers des bibliothèques partagées employées
	compilateur           string   // ce qu'a dit cmoc
}

// racineBibliotheques : où vivent les bibliothèques partagées. Par défaut, un dossier
// « bibliotheques » à côté des projets ; $SQUALE_BIBLIO le remplace.
func racineBibliotheques(projet string) string {
	if r := os.Getenv("SQUALE_BIBLIO"); r != "" {
		return r
	}
	return filepath.Join(filepath.Dir(projet), "bibliotheques")
}

// Ouvre lit les réglages d'un projet.
func Ouvre(dossier string) (*Projet, error) {
	d, err := filepath.Abs(dossier)
	if err != nil {
		return nil, err
	}
	if r, err := filepath.EvalSymlinks(d); err == nil {
		d = r
	}
	t, err := lisTexte(filepath.Join(d, "sqforge.toml"), "sqforge.toml")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, faute("%s : pas de sqforge.toml, ce n'est pas un projet", d)
	} else if err != nil {
		return nil, err
	}
	m, err := lisToml(t)
	if err != nil {
		return nil, err
	}
	p := &Projet{Dossier: d, Nom: filepath.Base(d), Supports: Supports}
	if v, oui := m["nom"]; oui {
		p.Nom, _ = v.(string)
	}
	p.Nom = strings.ToUpper(p.Nom)
	if !reNom.MatchString(p.Nom) {
		return nil, faute("sqforge.toml : nom « %s » : une lettre, puis lettres ou chiffres, huit au plus", p.Nom)
	}
	p.Langage, _ = m["langage"].(string)
	if principal[p.Langage] == "" {
		return nil, faute(`sqforge.toml : langage = "asm", "c" ou "basic"`)
	}
	sources := []string{principal[p.Langage]}
	if v, oui := m["sources"]; oui {
		if sources, _ = v.([]string); len(sources) == 0 {
			return nil, faute(`sqforge.toml : sources = ["src/..."]`)
		}
	}
	if len(sources) > 1 && p.Langage != "c" {
		return nil, faute("sqforge.toml : plusieurs sources en C seulement ; en assembleur, employer INCLUDE")
	}
	for _, s := range sources {
		f := filepath.Join(d, filepath.FromSlash(s))
		if filepath.IsAbs(s) || !dedans(d, f) {
			return nil, faute("%s : hors du projet", s)
		}
		if !estFichier(f) {
			return nil, faute("%s : absent du projet", s)
		}
		p.Sources = append(p.Sources, f)
	}
	if v, oui := m["supports"]; oui {
		p.Supports, _ = v.([]string)
	}
	if len(p.Supports) == 0 || slices.ContainsFunc(p.Supports, func(s string) bool { return !slices.Contains(Supports, s) }) {
		return nil, faute(`sqforge.toml : supports = ["cartouche", "cassette", "disquette"], au moins un`)
	}
	if v, oui := m["bibliotheques"]; oui {
		noms, _ := v.([]string)
		racine := racineBibliotheques(d)
		for _, nom := range noms {
			if !reBiblio.MatchString(nom) {
				return nil, faute("sqforge.toml : bibliothèque « %s » : une lettre, puis lettres, chiffres, « - » ou « _ »", nom)
			}
			b := filepath.Join(racine, nom)
			if r, err := filepath.EvalSymlinks(b); err == nil {
				b = r
			}
			if !dedans(racine, b) {
				return nil, faute("sqforge.toml : bibliothèque « %s » : hors du dossier des bibliothèques", nom)
			}
			if i, err := os.Stat(b); err != nil || !i.IsDir() {
				return nil, faute("sqforge.toml : bibliothèque « %s » introuvable dans %s", nom, racine)
			}
			p.Bibliotheques = append(p.Bibliotheques, b)
		}
	}
	return p, nil
}

// Relatif rend le nom d'un fichier du projet, avec « / ».
func (p *Projet) Relatif(f string) string {
	r, err := filepath.Rel(p.Dossier, f)
	if err != nil {
		return f
	}
	return filepath.ToSlash(r)
}

// dessins rend les fichiers de dessins/ de cette extension : ceux du projet d'abord,
// puis ceux de ses bibliothèques partagées. Un nom en double est signalé en aval.
func (p *Projet) dessins(ext string) []string {
	var r []string
	for _, base := range append([]string{p.Dossier}, p.Bibliotheques...) {
		l, _ := os.ReadDir(filepath.Join(base, "dessins"))
		for _, e := range l {
			if strings.HasSuffix(e.Name(), ext) {
				r = append(r, filepath.Join(base, "dessins", e.Name()))
			}
		}
	}
	return r
}

// dossiersSrc rend les dossiers src/ du projet puis de ses bibliothèques : recherche d'INCLUDE
// en assembleur, « -I » en C. Le projet passe en premier.
func (p *Projet) dossiersSrc() []string {
	r := []string{filepath.Join(p.Dossier, "src")}
	for _, b := range p.Bibliotheques {
		r = append(r, filepath.Join(b, "src"))
	}
	return r
}

// sourcesBiblioC rend les .c des bibliothèques, à compiler et lier avec le projet, triés.
func (p *Projet) sourcesBiblioC() []string {
	var r []string
	for _, b := range p.Bibliotheques {
		l, _ := os.ReadDir(filepath.Join(b, "src"))
		for _, e := range l {
			if strings.HasSuffix(e.Name(), ".c") {
				r = append(r, filepath.Join(b, "src", e.Name()))
			}
		}
	}
	slices.Sort(r)
	return r
}

func (p *Projet) build() string { return filepath.Join(p.Dossier, "build") }

// Sortie rend le chemin du fichier d'un support.
func (p *Projet) Sortie(support string) string {
	return filepath.Join(p.build(), strings.ToLower(p.Nom)+extension[support])
}

// Nouveau crée un projet depuis le modèle du langage.
func Nouveau(dossier, langage string) (*Projet, error) {
	nom := filepath.Base(dossier)
	if principal[langage] == "" {
		return nil, faute("langage : asm, c ou basic")
	}
	if !reNom.MatchString(nom) {
		return nil, faute("« %s » : une lettre, puis lettres ou chiffres, huit au plus", nom)
	}
	if existe(dossier) {
		return nil, faute("%s existe déjà", dossier)
	}
	m, err := fs.Sub(sqforge.Fichiers, "modeles/"+langage)
	if err != nil {
		return nil, err
	}
	if err := os.CopyFS(dossier, m); err != nil {
		return nil, err
	}
	f := filepath.Join(dossier, "sqforge.toml")
	t, err := os.ReadFile(f)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(f, bytes.ReplaceAll(t, []byte("@NOM@"), []byte(strings.ToUpper(nom))), 0o644); err != nil {
		return nil, err
	}
	return Ouvre(dossier)
}

// regle change nom, supports ou sources dans sqforge.toml ; le reste du fichier, commentaires compris, est gardé.
func (p *Projet) regle(reglages map[string]any) error {
	f := filepath.Join(p.Dossier, "sqforge.toml")
	avant, err := os.ReadFile(f)
	if err != nil {
		return err
	}
	t := string(avant)
	for _, cle := range slices.Sorted(maps.Keys(reglages)) {
		v := reglages[cle]
		_, bon := v.(string)
		if l, oui := v.([]any); oui {
			bon = !slices.ContainsFunc(l, func(x any) bool { _, oui := x.(string); return !oui })
		}
		if !bon || cle != "nom" && cle != "supports" && cle != "sources" && cle != "bibliotheques" {
			return faute("réglage « %s » incorrect", cle)
		}
		ligne := cle + " = " + enJSON(v)
		motif := regexp.MustCompile(`(?m)^` + cle + `[ \t]*=[ \t]*(?:"[^"\n]*"|'[^'\n]*'|\[[^\]]*\])`)
		if i := motif.FindStringIndex(t); i != nil {
			t = t[:i[0]] + ligne + t[i[1]:]
		} else {
			t = ligne + "\n" + t
		}
	}
	if err := os.WriteFile(f, []byte(t), 0o644); err != nil {
		return err
	}
	if _, err := Ouvre(p.Dossier); err != nil {
		return errors.Join(err, os.WriteFile(f, avant, 0o644))
	}
	return nil
}

// enJSON écrit une valeur sans échapper les accents ni < > &, avec une espace après les virgules des listes.
func enJSON(v any) string {
	if l, oui := v.([]any); oui {
		r := make([]string, len(l))
		for i, x := range l {
			r[i] = enJSON(x)
		}
		return "[" + strings.Join(r, ", ") + "]"
	}
	var b strings.Builder
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return "null"
	}
	return strings.TrimSpace(b.String())
}

// archive rend le projet entier, sans build/, en un fichier zip.
func (p *Projet) archive() ([]byte, error) {
	noms, err := fichiers(p.Dossier)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, n := range noms {
		if !reSource.MatchString(n) {
			continue
		}
		d, err := os.ReadFile(filepath.Join(p.Dossier, n))
		if err != nil {
			return nil, err
		}
		w, err := z.Create(filepath.Base(p.Dossier) + "/" + n)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(d); err != nil {
			return nil, err
		}
	}
	err = z.Close()
	return b.Bytes(), err
}

const archiveMax = 8 << 20

// desarchive crée un projet depuis un zip fait par « archive » ; rend son nom. Un projet existant n'est jamais touché.
func desarchive(octets []byte, racine string) (string, error) {
	illisible := faute("ce n'est pas une archive zip lisible")
	z, err := zip.NewReader(bytes.NewReader(octets), int64(len(octets)))
	if err != nil {
		return "", illisible
	}
	base, total, contenu := "", 0, map[string][]byte{}
	inconnu := faute("ce n'est pas un projet SqForge : un dossier avec sqforge.toml est attendu")
	if len(z.File) > 1000 {
		return "", faute("archive trop grosse")
	}
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "/") {
			continue
		}
		d, n, _ := strings.Cut(f.Name, "/")
		if base == "" {
			base = d
		}
		if d != base || !reNom.MatchString(d) {
			return "", inconnu
		}
		if !reSource.MatchString(n) {
			return "", faute("fichier inattendu dans l'archive : %s", n)
		}
		r, err := f.Open()
		if err != nil {
			return "", illisible
		}
		o, err := io.ReadAll(io.LimitReader(r, int64(archiveMax-total+1))) // la taille annoncée peut mentir
		r.Close()
		if total += len(o); total > archiveMax {
			return "", faute("archive trop grosse")
		}
		if err != nil {
			return "", illisible
		}
		contenu[n] = o
	}
	if contenu["sqforge.toml"] == nil {
		return "", inconnu
	}
	t, err := os.MkdirTemp(racine, ".import-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(t)
	d := filepath.Join(t, base)
	for n, o := range contenu {
		f := filepath.Join(d, filepath.FromSlash(n))
		if err := errors.Join(os.MkdirAll(filepath.Dir(f), 0o755), os.WriteFile(f, o, 0o644)); err != nil {
			return "", err
		}
	}
	if _, err := Ouvre(d); err != nil { // refusé s'il est incorrect
		return "", err
	}
	libre := base
	for k := 2; existe(filepath.Join(racine, libre)); k++ {
		n := strconv.Itoa(k)
		libre = base[:min(len(base), 8-len(n))] + n
	}
	return libre, os.Rename(d, filepath.Join(racine, libre))
}
