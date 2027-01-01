// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/benedictemarty/sqforge/internal/asm"
	"github.com/benedictemarty/sqforge/internal/sqlbasic"
)

// Repères : ce que le débogueur doit savoir pour passer des adresses aux lignes et aux variables.

const fichierReperes = "reperes.json"

// Variable, ou étiquette de données. Adresse : en mémoire, ou par rapport à U pour une variable locale de C.
type Variable struct {
	Nom     string `json:"n"`
	Adresse int    `json:"a"`
	Genre   string `json:"t"` // type en C ; octets en assembleur ; entier, réel, chaîne, tableau de… en BASIC
	Taille  int    `json:"o"`
}

type Fonction struct {
	Nom     string     `json:"n"`
	Debut   int        `json:"a"`
	Fin     int        `json:"f"`
	Locales []Variable `json:"l"`
}

type Reperes struct {
	Langage   string         `json:"langage"`
	Entree    int            `json:"entree"`
	Fichiers  []string       `json:"fichiers"`
	Lignes    [][3]int       `json:"lignes"` // adresse, rang du fichier, ligne ; dans l'ordre des adresses
	Fonctions []Fonction     `json:"fonctions"`
	Variables []Variable     `json:"variables"`
	Donnees   int            `json:"donnees"`         // fichiers de la disquette
	Basic     map[string]int `json:"basic,omitempty"` // adresses dans SQLBasic
}

func avecReperes(r *Reperes, d *Dessins, lancement int, m ...asm.Morceau) (*Programme, error) {
	p, err := nouveauProgramme(lancement, m...)
	if err != nil {
		return nil, err
	}
	r.Entree, r.Donnees = lancement, len(d.fichiers)
	slices.SortStableFunc(r.Lignes, func(a, b [3]int) int { return a[0] - b[0] })
	p.Reperes, p.dessins = r, d
	return p, nil
}

func nouveauxReperes(langage string) *Reperes {
	return &Reperes{Langage: langage, Fichiers: []string{}, Lignes: [][3]int{}, Fonctions: []Fonction{}, Variables: []Variable{}}
}

func (r *Reperes) ecris(tmp string) error {
	o, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(tmp, fichierReperes), o, 0o644)
}

// duProjet rend le nom d'un source du projet, comme src/main.c ; vide si le fichier est d'ailleurs.
func duProjet(p *Projet, chemin string) string {
	n, err := filepath.Rel(filepath.Join(p.Dossier, "src"), filepath.FromSlash(chemin))
	if err != nil || !filepath.IsLocal(n) {
		return ""
	}
	return "src/" + filepath.ToSlash(n)
}

func (r *Reperes) ligne(adresse int, fichier string, ligne int) {
	k := slices.Index(r.Fichiers, fichier)
	if k < 0 {
		k = len(r.Fichiers)
		r.Fichiers = append(r.Fichiers, fichier)
	}
	r.Lignes = append(r.Lignes, [3]int{adresse, k, ligne})
}

func reperesAsm(p *Projet, r *asm.Resultat) *Reperes {
	d := nouveauxReperes("asm")
	for _, l := range r.Lignes {
		f := duProjet(p, l.Chemin)
		switch {
		case f == "":
		case l.Instruction:
			d.ligne(l.Adresse, f, l.Numero)
		case l.Nom != "":
			d.Variables = append(d.Variables, Variable{l.Nom, l.Adresse, "octets", l.Place})
		}
	}
	d.Fonctions = routines(r)
	return d
}

// routines rend les étiquettes de code, bibliothèque comprise ; chacune va jusqu'à la suivante.
func routines(r *asm.Resultat) []Fonction {
	f := []Fonction{}
	for _, l := range r.Lignes {
		if !l.Instruction {
			continue
		}
		if l.Nom != "" && l.Nom[0] != '.' {
			f = append(f, Fonction{l.Nom, l.Adresse, l.Adresse, []Variable{}})
		}
		if len(f) > 0 {
			f[len(f)-1].Fin = l.Adresse + l.Place
		}
	}
	return f
}

var (
	reSection  = re(`^Section: (\S+) \((.*)\) load at ([0-9A-F]+), length ([0-9A-F]+)`)
	reListe    = re(`^([0-9A-F]{4}|     [0-9A-F]{4}|) *\S* *\(.*?\):\d{5} {9}(.*)$`)
	reLigneC   = re(`^\* Line (.+):(\d+): `)
	reFonction = re(`^\* FUNCTION (\w+)\(\)`)
	reLocale   = re(`^\*\s+(-?\d+),U:\s+(\d+) bytes?\s*: (\w+): (.+): line \d+$`)
	reGlobale  = re(`^(?:\S+\s+EQU\s+\*|\s+RMB\s+(\d+))\s+(\w+): (.+)$`)
	reAnonyme  = re(`AnonStruct_\S+:\d+`)
	reTypeC    = re(`^(.+?)(?:: .*)?$`)
)

// reperesC lit les listes de CMOC : il y note chaque ligne de C, et le nom et le type des variables.
func reperesC(p *Projet, tmp string, biblio *asm.Resultat) (*Reperes, error) {
	d := nouveauxReperes("c")
	o, err := os.ReadFile(filepath.Join(tmp, "programme.map"))
	if err != nil {
		return nil, err
	}
	type zone struct{ debut, taille int }
	zones := map[string]zone{} // « module section »
	hexa := func(s string) int { v, _ := strconv.ParseInt(strings.TrimSpace(s), 16, 32); return int(v) }
	for _, l := range lignes(string(o)) {
		if m := reSection.FindStringSubmatch(l); m != nil {
			zones[strings.TrimSuffix(filepath.Base(m[2]), ".o")+" "+m[1]] = zone{hexa(m[3]), hexa(m[4])}
		}
	}
	for _, source := range append(slices.Clone(p.Sources), "squale.c") {
		module := strings.TrimSuffix(filepath.Base(source), ".c")
		o, err := os.ReadFile(filepath.Join(tmp, module+".lst"))
		if err != nil {
			return nil, err
		}
		var z zone
		var f *Fonction
		fichier, ligne, avantF, avantL := "", 0, "", 0
		premiere := len(d.Variables)
		bornes := []int{} // adresses où commence une donnée, pour la taille des tableaux
		for _, l := range lignes(string(o)) {
			m := reListe.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			t, place := m[2], z.debut+hexa(m[1])
			if s, oui := strings.CutPrefix(strings.TrimSpace(t), "SECTION "); oui {
				z = zones[module+" "+strings.TrimSpace(s)]
				continue
			}
			if x := reFonction.FindStringSubmatch(t); x != nil {
				d.Fonctions = append(d.Fonctions, Fonction{Nom: x[1], Debut: -1, Locales: []Variable{}})
				f, avantF, fichier = &d.Fonctions[len(d.Fonctions)-1], "", ""
				continue
			}
			if f != nil {
				switch x := reLocale.FindStringSubmatch(t); {
				case x != nil:
					f.Locales = append(f.Locales, Variable{x[3], nombre(x[1]), typeC(x[4]), nombre(x[2])})
				case strings.HasPrefix(t, "funcend_"):
					f.Fin = place
					f = nil
				case len(l) > 0 && l[0] != ' ' && f.Debut < 0:
					f.Debut = place
				}
			}
			if x := reLigneC.FindStringSubmatch(t); x != nil {
				fichier, ligne = duProjet(p, x[1]), nombre(x[2])
				continue
			}
			if l[0] != ' ' && f != nil && fichier != "" { // du code : la dernière ligne annoncée commence ici
				if fichier != avantF || ligne != avantL {
					d.ligne(place, fichier, ligne)
				}
				avantF, avantL, fichier = fichier, ligne, ""
			}
			if x := reGlobale.FindStringSubmatch(t); x != nil && source != "squale.c" {
				if n := typeC(x[3]); n != "" {
					d.Variables = append(d.Variables, Variable{x[2], place, n, nombre(x[1])})
				}
				bornes = append(bornes, place, z.debut+z.taille)
			}
		}
		slices.Sort(bornes)
		for i := premiere; i < len(d.Variables); i++ {
			if v := &d.Variables[i]; v.Taille == 0 {
				if k := slices.IndexFunc(bornes, func(b int) bool { return b > v.Adresse }); k >= 0 {
					v.Taille = bornes[k] - v.Adresse
				}
			}
		}
	}
	d.Fonctions = append(d.Fonctions, routines(biblio)...)
	slices.SortFunc(d.Variables, func(a, b Variable) int { return strings.Compare(a.Nom, b.Nom) })
	return d, nil
}

// typeC ôte d'un type ce que CMOC ajoute : l'endroit de la déclaration.
func typeC(s string) string {
	m := reTypeC.FindStringSubmatch(reAnonyme.ReplaceAllString(s, ""))
	if m == nil {
		return ""
	}
	return strings.Join(strings.Fields(m[1]), " ")
}

var reEnTete = re(`^\d+`)

// reperesBasic suit les lignes traduites, puis la table des symboles : lien, type, valeur (5 octets), longueur, nom.
func reperesBasic(p *Projet, l []ligneBasic, e *sqlbasic.Etat, sq map[string]int) *Reperes {
	d := nouveauxReperes("basic")
	source := map[int]int{}
	for _, x := range l {
		source[nombre(reEnTete.FindString(x.t))] = x.n
	}
	fichier := p.Relatif(p.Sources[0])
	for a := sq["prog"]; e.Mot(a)>>8 != 0; a += e.Mot(a) >> 8 {
		if n, oui := source[e.Mot(a+1)]; oui {
			d.ligne(a, fichier, n)
		}
	}
	genres := []struct {
		nom, suffixe string
		taille       int
	}{1: {"entier", "%", 2}, {"réel", "", 5}, {"chaîne", "$", 4}, {"tableau d'entiers", "%", 2}, {"tableau de réels", "", 2}, {"tableau de chaînes", "$", 2}}
	for a := e.Mot(sq["symh"]); a != 0; a = e.Mot(a) {
		t, n := e.Mot(a+1)&0xFF, e.Mot(a+7)&0xFF
		nom := string(e.Extrait(a+9, a+9+n))
		if t == 0 || t >= len(genres) || nom == "ZZ" {
			continue
		}
		g := genres[t]
		d.Variables = append(d.Variables, Variable{strings.TrimSuffix(nom, g.suffixe) + g.suffixe, a + 3, g.nom, g.taille})
	}
	slices.SortFunc(d.Variables, func(a, b Variable) int { return strings.Compare(a.Nom, b.Nom) })
	d.Basic = map[string]int{"goline": sq["goline"], "curl": sq["curl"], "csp": sq["csp"]}
	return d
}
