// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/benedictemarty/sqforge"
)

// Ce que l'éditeur sait d'un projet : ressources, routines de la bibliothèque et mots des langages, lus dans les fichiers eux-mêmes.

// Mot que l'éditeur propose et explique.
type Mot struct {
	N string   `json:"n"`
	S string   `json:"s"`           // sorte
	G string   `json:"g,omitempty"` // forme complète, ou fichier
	A []string `json:"a,omitzero"`  // arguments
	D string   `json:"d"`           // explication
}

var fonctionsBasic = strings.Fields(`ABS SGN INT SQR SIN COS TAN ATN EXP LOG RND LEN ASC VAL HEX PEEK DPEEK FRE POS CHR$ STR$ INCH$ LEFT$ RIGHT$ MID$ STRING$ INSTR POINT PI ERL ERR USR CVT
	THEN ELSE TO STEP ERROR OFF USING TAB SPC NOT AND OR MOD`)

var (
	aideBranche = [][2]string{{"RA", "toujours"}, {"RN", "jamais"}, {"HI", "si plus grand, sans signe"}, {"LS", "si plus petit ou égal, sans signe"}, {"CC", "si C = 0"}, {"HS", "si plus grand ou égal, sans signe"}, {"CS", "si C = 1"},
		{"LO", "si plus petit, sans signe"}, {"NE", "si différent (Z = 0)"}, {"EQ", "si égal (Z = 1)"}, {"VC", "si V = 0"}, {"VS", "si V = 1"}, {"PL", "si positif (N = 0)"}, {"MI", "si négatif (N = 1)"},
		{"GE", "si plus grand ou égal, avec signe"}, {"LT", "si plus petit, avec signe"}, {"GT", "si plus grand, avec signe"}, {"LE", "si plus petit ou égal, avec signe"}}
	aideMemoire = [][2]string{{"NEG", "oppose"}, {"COM", "inverse tous les bits"}, {"LSR", "décale à droite, 0 entre, le bit sorti va dans C"}, {"ROR", "tourne à droite à travers C"}, {"ASR", "décale à droite en gardant le signe"},
		{"ASL", "décale à gauche, 0 entre, le bit sorti va dans C"}, {"LSL", "comme ASL"}, {"ROL", "tourne à gauche à travers C"}, {"DEC", "retire 1, sans changer C"}, {"INC", "ajoute 1, sans changer C"},
		{"TST", "compare à zéro"}, {"CLR", "met à zéro"}}
	aideAccu = [][2]string{{"SUB", "soustrait de %s"}, {"CMP", "compare à %s, sans le changer"}, {"SBC", "soustrait de %s, avec la retenue C"}, {"AND", "ET avec %s"}, {"BIT", "ET avec %s, sans le changer"}, {"LD", "charge %s"},
		{"ST", "range %s"}, {"EOR", "OU exclusif avec %s"}, {"ADC", "ajoute à %s, avec la retenue C"}, {"OR", "OU avec %s"}, {"ADD", "ajoute à %s"}}
	aideAutres = [][2]string{{"NOP", "ne fait rien"}, {"SYNC", "attend une interruption"}, {"DAA", "corrige A après une addition décimale"}, {"SEX", "étend le signe de B dans A"}, {"RTS", "retour de sous-programme"},
		{"ABX", "ajoute B, sans signe, à X"}, {"RTI", "retour d'interruption"}, {"MUL", "D = A x B, sans signe"}, {"SWI", "interruption logicielle"}, {"SWI2", "interruption logicielle 2"}, {"SWI3", "interruption logicielle 3"},
		{"ORCC", "met à 1 des bits de CC"}, {"ANDCC", "met à 0 des bits de CC"}, {"CWAI", "ET avec CC, puis attend une interruption"}, {"EXG", "échange deux registres"}, {"TFR", "copie un registre dans un autre : TFR source,arrivée"},
		{"JMP", "saut"}, {"JSR", "appel de sous-programme"}, {"BSR", "appel de sous-programme, à moins de 128 octets"}, {"LBSR", "appel de sous-programme, n'importe où"},
		{"INCLUDE", "insère un fichier"}, {"EQU", "donne une valeur à une étiquette"}, {"ORG", "adresse de la suite"}, {"RMB", "réserve des octets"}, {"FCB", "octets"}, {"FDB", "mots de 16 bits"}, {"FCC", "texte"}, {"SETDP", "page directe supposée"},
		{"LEAX", "calcule une adresse dans X"}, {"LEAY", "calcule une adresse dans Y"}, {"LEAS", "calcule une adresse dans S"}, {"LEAU", "calcule une adresse dans U"},
		{"PSHS", "empile des registres sur S"}, {"PULS", "dépile des registres de S"}, {"PSHU", "empile des registres sur U"}, {"PULU", "dépile des registres de U"}}
)

// instructionsAsm explique chaque instruction du 6809 et chaque directive.
func instructionsAsm() []Mot {
	var r []Mot
	dit := func(n, d string) { r = append(r, Mot{N: n, S: "instruction", D: d}) }
	for _, x := range aideAutres {
		dit(x[0], x[1])
	}
	for _, x := range aideBranche {
		dit("B"+x[0], "branchement court : "+x[1])
		dit("LB"+x[0], "branchement long : "+x[1])
	}
	for _, x := range aideMemoire {
		dit(x[0], x[1]+" : un octet en mémoire")
		dit(x[0]+"A", x[1]+" : A")
		dit(x[0]+"B", x[1]+" : B")
	}
	for _, x := range aideAccu {
		regs := "AB"
		switch x[0] {
		case "CMP", "LD", "ST":
			regs = "ABDXYUS"
		case "ADD", "SUB":
			regs = "ABD"
		}
		for _, c := range regs {
			dit(x[0]+string(c), fmt.Sprintf(x[1], string(c)))
		}
	}
	return r
}

// Ressource : un nom déclaré par un fichier de dessins/.
type Ressource struct {
	N string   `json:"n"`
	S string   `json:"s"` // sorte
	F string   `json:"f"` // fichier
	L int      `json:"l"` // ligne
	D string   `json:"d"` // détail
	X []string `json:"x"` // noms dérivés
	U int      `json:"u"` // emplois dans les sources
}

var (
	sortes = map[string]string{".spr": "sprite", ".img": "image", ".til": "tuiles", ".map": "carte", ".mus": "musique", ".son": "bruitage", ".dat": "fichier", ".fil": "modele"}

	reResSprite = re(`^sprite (` + nomDessin + `) (\d+) (\d+)\s*$`)
	reResGlisse = re(`^glisse (-?\d+) (-?\d+)`)
	reResTuiles = re(`^tuiles (` + nomDessin + `) (\d+)`)
	reResTuile  = re(`^tuile (\S) (` + nomDessin + `)(?: (\d+))?\s*$`)
	reResObjet  = re(`^objet (` + nomDessin + `)\s*$`)
	reResAutre  = re(`^(image|carte|musique|effet|fichier) (` + nomDessin + `)\b(.*)`)
)

// lisTout lit un fichier sans se plaindre : l'aide montre ce qu'elle peut.
func lisTout(f string) string {
	d, _ := os.ReadFile(f)
	return strings.ToValidUTF8(string(d), "\uFFFD")
}

// ressources d'un projet. Un fichier fautif donne ce qu'on y lit.
func ressources(d string) []Ressource {
	r := []Ressource{}
	l, _ := os.ReadDir(filepath.Join(d, "dessins"))
	for _, e := range l {
		s := sortes[path.Ext(e.Name())]
		if s == "" {
			continue
		}
		f, premier := "dessins/"+e.Name(), len(r)
		ajoute := func(nom string, n int, detail string, x ...string) {
			r = append(r, Ressource{N: nom, S: s, F: f, L: n, D: detail, X: append([]string{}, x...)})
		}
		if s == "fichier" {
			if nom, o, err := litFichier(filepath.Join(d, f)); err == nil {
				ajoute(nom, 1, fmt.Sprintf("%d octets sur la disquette", len(o)))
				continue
			}
		}
		for n, x := range lignes(lisTout(filepath.Join(d, f))) {
			var dernier *Ressource
			if len(r) > premier {
				dernier = &r[len(r)-1]
			}
			switch s {
			case "sprite":
				if m := reResSprite.FindStringSubmatch(x); m != nil {
					ajoute(m[1], n+1, m[2]+" x "+m[3]+" points", m[1]+"_e")
				} else if dernier != nil && reResGlisse.MatchString(x) {
					dernier.X = append(dernier.X, fmt.Sprintf("%s_g%d", dernier.N, len(dernier.X)-1))
				}
			case "tuiles":
				if m := reResTuiles.FindStringSubmatch(x); m != nil {
					ajoute(m[1], n+1, "tuiles de "+m[2]+" points")
				} else if m := reResTuile.FindStringSubmatch(x); m != nil && dernier != nil {
					dernier.X = append(dernier.X, dernier.N+"_"+m[2])
				}
			case "modele":
				if m := reResObjet.FindStringSubmatch(x); m != nil {
					ajoute(m[1]+"_d", n+1, "objet 3D en fil de fer", m[1]+"_v", m[1]+"_r", m[1]+"_l")
				}
			default:
				m := reResAutre.FindStringSubmatch(x)
				if m == nil {
					continue
				}
				detail := strings.TrimSpace(m[3])
				switch m[1] {
				case "image":
					detail = strings.Join(strings.Fields(detail), " x ") + " points"
				case "musique":
					detail += " battements par pas"
				case "effet":
					detail = ""
				}
				ajoute(m[2], n+1, detail)
			}
		}
	}
	textes := ""
	l, _ = os.ReadDir(filepath.Join(d, "src"))
	for _, e := range l {
		textes += lisTout(filepath.Join(d, "src", e.Name())) + "\n"
	}
	for i := range r {
		x := &r[i]
		x.U = len(regexp.MustCompile(`\b(?:`+strings.Join(append([]string{x.N}, x.X...), "|")+`)\b`).FindAllString(textes, -1))
		for _, y := range r {
			if x.S == "tuiles" && y.S == "carte" && strings.HasPrefix(y.D, x.N+" ") { // un jeu sert par ses cartes
				x.U++
			}
		}
	}
	return r
}

// ressourcesBiblio liste les ressources d'une bibliothèque telles qu'elles se voient d'un
// projet : sans fichier ouvrable (F vide), le détail nomme la bibliothèque, et les emplois
// sont comptés dans les sources du projet, pas dans celles de la bibliothèque.
func ressourcesBiblio(projet, biblio string) []Ressource {
	r := ressources(biblio)
	nom := filepath.Base(biblio)
	textes := ""
	l, _ := os.ReadDir(filepath.Join(projet, "src"))
	for _, e := range l {
		textes += lisTout(filepath.Join(projet, "src", e.Name())) + "\n"
	}
	for i := range r {
		x := &r[i]
		x.F = ""
		if x.D != "" {
			x.D = "bibliothèque " + nom + " · " + x.D
		} else {
			x.D = "bibliothèque " + nom
		}
		x.U = len(regexp.MustCompile(`\b(?:`+strings.Join(append([]string{x.N}, x.X...), "|")+`)\b`).FindAllString(textes, -1))
	}
	return r
}

var (
	reFonctionC = re(`(?m)^([a-z]\w*) \**(\w+)\((.*?)\);[ \t]*(?:/\* (.*?) \*/)?$`)
	reEnumC     = re(`enum \{(.*?)\}`)
)

func routinesC() []Mot {
	t := string(embarque("biblio/c/squale.h"))
	var r []Mot
	for _, m := range reFonctionC.FindAllStringSubmatch(t, -1) {
		a := []string{}
		for _, x := range strings.Split(m[3], ",") {
			if f := strings.Fields(x); m[3] != "void" {
				a = append(a, strings.Trim(f[len(f)-1], "*"))
			}
		}
		forme, _, _ := strings.Cut(m[0], ";")
		r = append(r, Mot{N: m[2], S: "routine", G: forme, A: a, D: m[4]})
	}
	for _, m := range reEnumC.FindAllStringSubmatch(t, -1) {
		for _, x := range strings.Split(m[1], ",") {
			n, _, _ := strings.Cut(x, "=")
			r = append(r, Mot{N: strings.TrimSpace(n), S: "constante"})
		}
	}
	return append(r, Mot{N: "octet", S: "type", D: "0 à 255"}, Mot{N: "mot", S: "type", D: "0 à 65535"}, Mot{N: "rect_t", S: "type", D: "x, y du haut, l, h"},
		Mot{N: "SOMBRE", S: "constante", D: "ajouté à une couleur, la rend sombre"}, Mot{N: "TAILLE_FICHIER", S: "constante", D: "octets d'un fichier de la disquette"}, Mot{N: "TAILLE_CARTE", S: "constante", D: "octets d'une carte, pour en garder une copie"})
}

var (
	reRoutineAsm  = re(`(?m)((?:^;.*\n)+)^([a-z]\w*) `)
	reInterne     = re(`^(car|mus|pol|spr|fic)_`)
	reCite        = re(`« (\w+) »`)
	reVariableAsm = re(`(?m)^(\w+)\s+(?:RMB|FCB|FDB)`)
	reConstante   = re(`(?m)^([A-Z]\w*)\s+EQU\s+(\S+)[ \t]*(?:; *(.*))?$`)
)

// routinesAsm : étiquettes de la bibliothèque précédées d'un commentaire, et variables que ces commentaires citent entre « ».
func routinesAsm() []Mot {
	var r []Mot
	l, _ := fs.Glob(sqforge.Fichiers, biblioAsm+"/*.inc")
	for _, f := range l {
		t, nom := string(embarque(f)), path.Base(f)
		var cites []string
		connus := map[string]bool{}
		for _, m := range reRoutineAsm.FindAllStringSubmatch(t, -1) {
			if reInterne.MatchString(m[2]) {
				continue
			}
			var d []string
			for _, x := range lignes(m[1]) {
				d = append(d, strings.Trim(x, "; "))
			}
			texte := strings.Join(d, " ")
			r = append(r, Mot{N: m[2], S: "routine", G: nom, D: texte})
			connus[m[2]] = true
			cites = append(cites, captures(reCite, texte)...)
		}
		variables := captures(reVariableAsm, t)
		slices.Sort(cites)
		for _, n := range slices.Compact(cites) {
			if slices.Contains(variables, n) && !connus[n] {
				r = append(r, Mot{N: n, S: "variable", G: nom, D: "variable de la bibliothèque"})
			}
		}
		if nom == "adresses.inc" {
			for _, m := range reConstante.FindAllStringSubmatch(t, -1) {
				d := m[2]
				if m[3] != "" {
					d += " ; " + strings.TrimSpace(m[3])
				}
				r = append(r, Mot{N: m[1], S: "constante", G: nom, D: d})
			}
		}
	}
	return r
}

// motsBiblioAsm : routines et constantes des .inc d'une bibliothèque, pour l'autocomplétion.
func motsBiblioAsm(lib string) []Mot {
	var r []Mot
	l, _ := filepath.Glob(filepath.Join(lib, "src", "*.inc"))
	for _, f := range l {
		t, nom := lisTout(f), path.Base(f)
		for _, m := range reRoutineAsm.FindAllStringSubmatch(t, -1) {
			if reInterne.MatchString(m[2]) {
				continue
			}
			var d []string
			for _, x := range lignes(m[1]) {
				d = append(d, strings.Trim(x, "; "))
			}
			r = append(r, Mot{N: m[2], S: "routine", G: nom, D: strings.Join(d, " ")})
		}
		for _, m := range reConstante.FindAllStringSubmatch(t, -1) {
			d := m[2]
			if m[3] != "" {
				d += " ; " + strings.TrimSpace(m[3])
			}
			r = append(r, Mot{N: m[1], S: "constante", G: nom, D: d})
		}
	}
	return r
}

// motsBiblioC : fonctions et énumérations des .h d'une bibliothèque, pour l'autocomplétion.
func motsBiblioC(lib string) []Mot {
	var r []Mot
	l, _ := filepath.Glob(filepath.Join(lib, "src", "*.h"))
	for _, f := range l {
		t := lisTout(f)
		for _, m := range reFonctionC.FindAllStringSubmatch(t, -1) {
			a := []string{}
			for _, x := range strings.Split(m[3], ",") {
				if g := strings.Fields(x); m[3] != "void" && len(g) > 0 {
					a = append(a, strings.Trim(g[len(g)-1], "*"))
				}
			}
			forme, _, _ := strings.Cut(m[0], ";")
			r = append(r, Mot{N: m[2], S: "routine", G: forme, A: a, D: m[4]})
		}
		for _, m := range reEnumC.FindAllStringSubmatch(t, -1) {
			for _, x := range strings.Split(m[1], ",") {
				n, _, _ := strings.Cut(x, "=")
				r = append(r, Mot{N: strings.TrimSpace(n), S: "constante"})
			}
		}
	}
	return r
}

// motsBiblio : mots des bibliothèques du projet que l'éditeur propose, selon le langage.
func motsBiblio(langage, lib string) []Mot {
	switch langage {
	case "asm":
		return motsBiblioAsm(lib)
	case "c":
		return motsBiblioC(lib)
	}
	return nil
}

// motsDuLangage rend ceux que l'éditeur propose.
func motsDuLangage(langage string) []Mot {
	switch langage {
	case "c":
		return routinesC()
	case "asm":
		return append(routinesAsm(), instructionsAsm()...)
	}
	var r []Mot
	for _, x := range raccourcis {
		m := Mot{N: "#" + x.nom, S: "routine", A: []string{}, G: strings.TrimSpace("#" + x.nom + " " + x.modele), D: x.aide}
		if x.modele != "" {
			m.A = strings.Split(x.modele, ",")
		}
		r = append(r, m)
	}
	for _, x := range instructionsBasic {
		if x != "?" {
			r = append(r, Mot{N: x, S: "instruction"})
		}
	}
	for _, x := range fonctionsBasic {
		r = append(r, Mot{N: x, S: "fonction"})
	}
	return r
}
