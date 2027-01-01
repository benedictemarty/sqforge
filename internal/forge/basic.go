// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/benedictemarty/sqforge/internal/sqlbasic"
)

// Source BASIC de la forge : raccourcis « # » pour les dessins, lignes sans numéro, vérification par le vrai interpréteur.

const (
	ligneMax = 238    // le tampon de saisie de SQLBasic fait 240 octets
	posx     = 0xE5F0 // puis y, largeur ou tuile, hauteur ; voir biblio/basic/pont.inc
)

type raccourci struct {
	nom, modele string
	dessin      func(*Dessins) []string // sorte de dessin du premier argument, ou nil
	usr         int                     // numéro de USR, à quoi s'ajoute celui du dessin
	aide        string
}

var raccourcis = []raccourci{
	{"SPRITE", "nom,x,y", func(d *Dessins) []string { return d.sprites }, 0, "trace un sprite"},
	{"EFFACE", "nom,x,y", func(d *Dessins) []string { return d.sprites }, 100, "efface un sprite"},
	{"IMAGE", "nom,x,y", func(d *Dessins) []string { return d.images }, 300, "affiche une image"},
	{"CARTE", "nom,x,y", func(d *Dessins) []string { return d.cartes }, 400, "trace une carte, sur un écran vide"},
	{"MUSIQUE", "nom", func(d *Dessins) []string { return d.musiques }, 500, "lance un air ; #TRAME le fait avancer"},
	{"BRUITAGE", "nom", func(d *Dessins) []string { return d.effets }, 600, "lance un bruitage, sur la troisième voie"},
	{"GENRE", "variable,x,y", nil, 202, "genre de la tuile sous un point, 255 hors de la vue"},
	{"TUILE", "variable,x,y", nil, 203, "numéro de la tuile sous un point, 255 hors de la vue"},
	{"RETRACE", "x,y,largeur,hauteur", nil, 204, "remet le décor sous un sprite effacé"},
	{"VUE", "colonne,ligne", nil, 205, "montre une autre partie de la carte"},
	{"POSE", "tuile,colonne,ligne", nil, 206, "change une case de la carte"},
	{"SILENCE", "", nil, 207, "arrête musique et bruitage"},
	{"CADENCE", "battements", nil, 208, "battements de musique par #TRAME"},
	{"LIT", "variable,fichier,tableau", nil, 209, "lit un fichier de la disquette dans un tableau ; variable : 0, ou l'erreur"},
	{"GARDE", "variable,fichier,tableau", nil, 210, "écrit un tableau dans un fichier de la disquette ; variable : 0, ou l'erreur"},
	{"TRAME", "", nil, 200, "attend l'image suivante et fait avancer la musique"},
	{"TOUCHES", "", nil, 201, "1 gauche, 2 droite, 4 tir, 8 haut, 16 bas, additionnés"},
}

// arguments découpe s jusqu'à « : » ou la fin, aux virgules hors parenthèses et guillemets. Rend aussi la longueur lue.
func arguments(s string) ([]string, int) {
	var args []string
	d, i, prof, texte := 0, 0, 0, false
	for ; i < len(s) && (texte || s[i] != ':'); i++ {
		switch c := s[i]; {
		case c == '"':
			texte = !texte
		case texte:
		case c == '(':
			prof++
		case c == ')':
			prof--
		case c == ',' && prof == 0:
			args = append(args, strings.TrimSpace(s[d:i]))
			d = i + 1
		}
	}
	if mot := strings.TrimSpace(s[d:i]); mot != "" || args != nil {
		args = append(args, mot)
	}
	return args, i
}

type ligneBasic struct {
	n int // ligne du source
	t string
}

var (
	reNumero    = re(`^(\d+)\s*`)
	reTableau   = re(`^[A-Z][A-Z0-9_]*%?$`)
	reRaccourci = re(`^#([A-Z]{3,})\b\s*`)
	reLabelDecl  = re(`^LABEL\s+([A-Za-z]\w*)\s*(?::(.*))?$`) // déclaration d'étiquette, seule ou suivie de « : reste »
	reLabelDebut = re(`^(\s*(?:\d+\s*)?LABEL\s+)([A-Za-z]\w*)`) // la déclaration en tête de ligne, numéro éventuel inclus
	reMotSaut    = re(`(?i)\b(GOTO|GOSUB|RESTORE|RESUME|THEN|ELSE)\b`)
	reIdentDeb   = re(`^[A-Za-z][A-Za-z0-9_]*`)
	reImport     = re(`^#import\s+([A-Za-z]\w*)\s*$`) // directive : insère le BASIC d'une bibliothèque
)

// traduit rend le texte BASIC, avec les raccourcis remplacés ; « nom » sert aux messages.
func traduit(texte, nom string, d *Dessins, biblios map[string]string) ([]ligneBasic, error) {
	texte, err := developpeImports(texte, nom, biblios)
	if err != nil {
		return nil, err
	}
	var r []ligneBasic
	numero := 0
	labels := map[string]int{} // nom d'étiquette (majuscules) -> numéro de ligne
	for n, s := range lignes(texte) {
		non := func(f string, v ...any) ([]ligneBasic, error) {
			return nil, faute("src/%s:%d : %s", nom, n+1, fmt.Sprintf(f, v...))
		}
		s = strings.TrimSpace(s)
		if s == "" || s[0] == '\'' || s[0] == ';' {
			continue
		}
		if strings.ContainsFunc(s, func(c rune) bool { return c < ' ' || c > '~' }) {
			return non("caractère inconnu du Squale (accents et tabulations interdits)")
		}
		k := numero + 10
		if m := reNumero.FindStringSubmatch(s); m != nil {
			k, s = nombre(m[1]), s[len(m[0]):]
			if r != nil && k == numero {
				return non("ligne %d déjà écrite", k)
			}
			if r != nil && k < numero {
				return non("numéro %d après %d", k, numero)
			}
		}
		if s == "" {
			return non("ligne vide")
		}
		numero = k
		if m := reLabelDecl.FindStringSubmatch(s); m != nil {
			nomLabel := strings.ToUpper(m[1])
			if _, deja := labels[nomLabel]; deja {
				return non("étiquette « %s » définie deux fois", m[1])
			}
			labels[nomLabel] = k
			if reste := strings.TrimSpace(m[2]); reste != "" {
				s = reste // « LABEL nom : reste » : l'étiquette vise cette ligne, le reste est traduit
			}
			// sinon « LABEL nom » reste émis tel quel (SQLBasic l'accepte), et vise cette ligne
		}
		var o strings.Builder
		guillemets := false
		for i := 0; i < len(s); {
			if s[i] == '"' {
				guillemets = !guillemets
			}
			m := reRaccourci.FindStringSubmatch(s[i:])
			if guillemets || m == nil {
				o.WriteByte(s[i])
				i++
				continue
			}
			i += len(m[0])
			mot := "#" + m[1]
			j := slices.IndexFunc(raccourcis, func(x raccourci) bool { return x.nom == m[1] })
			if j < 0 {
				var l []string
				for _, x := range raccourcis {
					l = append(l, "#"+x.nom)
				}
				return non("%s inconnu : %s", mot, strings.Join(l, ", "))
			}
			x := raccourcis[j]
			if x.nom == "TOUCHES" {
				o.WriteString("USR(201)")
				continue
			}
			if x.nom == "TRAME" {
				o.WriteString("ZZ=USR(200)")
				continue
			}
			a, lu := arguments(s[i:])
			i += lu
			voulus := 0
			if x.modele != "" {
				voulus = strings.Count(x.modele, ",") + 1
			}
			if len(a) != voulus || slices.Contains(a, "") {
				return non("%s attendu", strings.TrimSpace(mot+" "+x.modele))
			}
			usr, rend := x.usr, "ZZ"
			switch {
			case x.dessin != nil:
				connus := x.dessin(d)
				k := slices.Index(connus, a[0])
				if k < 0 {
					return non("%s : dessin « %s » inconnu ; connus : %s", mot, a[0], enListe(connus, "aucun"))
				}
				usr += k
				a = a[1:]
			case x.nom == "GENRE" || x.nom == "TUILE":
				rend, a = a[0], a[1:]
			case x.nom == "LIT" || x.nom == "GARDE":
				connus, t := nomsDe(d.fichiers), strings.TrimSuffix(a[2], "()")
				f := slices.Index(connus, a[1])
				if f < 0 {
					return non("%s : fichier « %s » inconnu ; connus : %s", mot, a[1], enListe(connus, "aucun"))
				}
				if !reTableau.MatchString(t) {
					return non("%s : « %s » n'est pas un tableau d'entiers (T%%) ou de réels (T)", mot, a[2])
				}
				k := slices.Index(d.tableaux, t)
				if k < 0 {
					k = len(d.tableaux)
					d.tableaux = append(d.tableaux, t)
				}
				if k > 127 {
					return non("%s : 128 tableaux au plus", mot)
				}
				rend, a = a[0], []string{strconv.Itoa(f), strconv.Itoa(k)}
			case x.nom == "POSE": // nom d'une tuile, ou calcul
				t := a[0]
				if v, oui := d.tuile(t); oui {
					t = strconv.Itoa(v)
				}
				a = []string{a[1], a[2], t}
			}
			for k, v := range a {
				fmt.Fprintf(&o, "POKE %d,%s:", posx+k, v)
			}
			fmt.Fprintf(&o, "%s=USR(%d)", rend, usr)
		}
		t := fmt.Sprintf("%d %s", k, o.String())
		if len(t) > ligneMax {
			return non("ligne trop longue : %d caractères une fois traduite, %d au plus", len(t), ligneMax)
		}
		r = append(r, ligneBasic{n + 1, t})
	}
	if r == nil {
		return nil, faute("src/%s : programme vide", nom)
	}
	for i := range r {
		t, inconnu := resoudLabels(r[i].t, labels)
		if inconnu != "" {
			return nil, faute("src/%s:%d : étiquette « %s » inconnue", nom, r[i].n, inconnu)
		}
		r[i].t = t
	}
	return r, nil
}

// parcoursSaut applique « remplace » aux identifiants cibles de saut de t (après GOTO, GOSUB,
// RESTORE, RESUME, THEN, ELSE, et les listes de ON … GOTO/GOSUB), hors guillemets. « remplace »
// rend le texte de substitution et true pour substituer. Rend le texte réécrit et le premier
// identifiant « dur » (après GOTO/GOSUB) laissé non substitué, utile pour signaler une étiquette inconnue.
func parcoursSaut(t string, remplace func(id string) (string, bool)) (string, string) {
	masque := reTexte.ReplaceAllStringFunc(t, func(m string) string { return strings.Repeat(" ", len(m)) })
	type rempl struct {
		d, f int
		v    string
	}
	var rempls []rempl
	reste := ""
	saute := func(p int) int {
		for p < len(masque) && (masque[p] == ' ' || masque[p] == '\t') {
			p++
		}
		return p
	}
	for _, loc := range reMotSaut.FindAllStringIndex(masque, -1) {
		kw := strings.ToUpper(masque[loc[0]:loc[1]])
		liste := kw == "GOTO" || kw == "GOSUB" // ON … GOTO/GOSUB peut viser une liste
		dur := liste                           // après GOTO/GOSUB, un identifiant est forcément une étiquette ; après THEN/ELSE/RESTORE/RESUME, il peut être autre chose (RESUME NEXT, une instruction…)
		p := loc[1]
		for {
			p = saute(p)
			id := reIdentDeb.FindString(masque[p:])
			if id == "" {
				break // numéro, fin, ou autre : rien ici
			}
			if v, oui := remplace(id); oui {
				rempls = append(rempls, rempl{p, p + len(id), v})
				p = saute(p + len(id))
				if liste && p < len(masque) && masque[p] == ',' {
					p++
					continue
				}
				break
			}
			if dur && reste == "" {
				reste = id
			}
			break // après THEN/ELSE, un identifiant non substitué est une instruction : on laisse
		}
	}
	if len(rempls) == 0 {
		return t, reste
	}
	var b strings.Builder
	prev := 0
	for _, x := range rempls {
		b.WriteString(t[prev:x.d])
		b.WriteString(x.v)
		prev = x.f
	}
	b.WriteString(t[prev:])
	return b.String(), reste
}

// resoudLabels remplace, dans les contextes de saut, les étiquettes par leur numéro de ligne.
// Rend le texte réécrit et la première étiquette référencée mais inconnue (vide si aucune).
func resoudLabels(t string, labels map[string]int) (string, string) {
	return parcoursSaut(t, func(id string) (string, bool) {
		if n, oui := labels[strings.ToUpper(id)]; oui {
			return strconv.Itoa(n), true
		}
		return "", false
	})
}

// developpeImports remplace chaque ligne « #import nom » par le BASIC de la bibliothèque « nom »,
// dont les étiquettes sont préfixées par « nom_ » pour ne pas heurter celles du projet.
func developpeImports(texte, nom string, biblios map[string]string) (string, error) {
	var b strings.Builder
	for n, s := range lignes(texte) {
		m := reImport.FindStringSubmatch(strings.TrimSpace(s))
		if m == nil {
			b.WriteString(s + "\n")
			continue
		}
		dir, oui := biblios[m[1]]
		if !oui {
			return "", faute("src/%s:%d : #import « %s » : bibliothèque non déclarée dans sqforge.toml", nom, n+1, m[1])
		}
		code, err := litBibliothequeBasic(dir, m[1])
		if err != nil {
			return "", err
		}
		b.WriteString(prefixeLabelsBasic(code, m[1]) + "\n")
	}
	return b.String(), nil
}

// litBibliothequeBasic rend le BASIC d'une bibliothèque : ses src/*.bas, triés et concaténés.
func litBibliothequeBasic(dir, nom string) (string, error) {
	fs, _ := filepath.Glob(filepath.Join(dir, "src", "*.bas"))
	slices.Sort(fs)
	if len(fs) == 0 {
		return "", faute("#import « %s » : la bibliothèque n'a pas de source BASIC (src/*.bas)", nom)
	}
	var b strings.Builder
	for _, f := range fs {
		t, err := lisTexte(f, nom+"/"+filepath.Base(f))
		if err != nil {
			return "", err
		}
		b.WriteString(t + "\n")
	}
	return b.String(), nil
}

// prefixeLabelsBasic préfixe par « prefixe_ » les étiquettes déclarées dans ce code et leurs renvois.
func prefixeLabelsBasic(code, prefixe string) string {
	labels := map[string]bool{}
	for _, s := range lignes(code) {
		t := strings.TrimSpace(s)
		if m := reNumero.FindStringSubmatch(t); m != nil {
			t = t[len(m[0]):]
		}
		if m := reLabelDecl.FindStringSubmatch(t); m != nil {
			labels[strings.ToUpper(m[1])] = true
		}
	}
	if len(labels) == 0 {
		return code
	}
	var b strings.Builder
	for _, s := range lignes(code) {
		// la déclaration « LABEL x » en tête de ligne
		if m := reLabelDebut.FindStringSubmatchIndex(s); m != nil && labels[strings.ToUpper(s[m[4]:m[5]])] {
			s = s[:m[4]] + prefixe + "_" + s[m[4]:]
		}
		// les renvois vers ces étiquettes
		s, _ = parcoursSaut(s, func(id string) (string, bool) {
			if labels[strings.ToUpper(id)] {
				return prefixe + "_" + id, true
			}
			return "", false
		})
		b.WriteString(s + "\n")
	}
	return b.String()
}

var instructionsBasic = strings.Fields(`LET PRINT IF GOTO GOSUB RETURN FOR NEXT CALL SUB LABEL LOCAL DIM INPUT READ DATA RESTORE REM ON RESUME END STOP CONT RUN NEW LIST CLEAR
	POKE DPOKE SWAP DELETE RENUMBER RENUM TRACE BREAK SYSTEM EXIT DIGITS CLS HGR COLOR CLRG PLOT GR TEXT MOVE DASH ARC SYMBOL FILL PLAY CSAVE
	CLOAD WINDOW DRAW EXECUTE ?`)

var (
	reDebut = func() *regexp.Regexp {
		var l []string
		for _, i := range instructionsBasic {
			l = append(l, regexp.QuoteMeta(i))
		}
		return re(`^(?:` + strings.Join(l, "|") + `|[A-Z][A-Z0-9_]*[%$]?\s*(\(.*\))?\s*=\s*\S)`)
	}()
	reTexte   = re(`"[^"]*"?`)
	reCoupe   = re(`:|THEN|ELSE`) // fin d'une instruction
	reEntier  = re(`^\d+$`)
	reRenvoi  = re(`(?:GOTO|GOSUB|RESTORE|RESUME)\s*([0-9][0-9, ]*)$`)
	reNombres = re(`\d+`)
	reErreur  = re(`^ERREUR (\d+)`)
)

// controle trouve ce que SQLBasic ne dirait qu'en marche : instruction inconnue, parenthèses, renvoi à une ligne absente.
func controle(l []ligneBasic) []ligneBasic {
	numeros := map[string]bool{}
	for _, x := range l {
		numeros[strings.SplitN(x.t, " ", 2)[0]] = true
	}
	var r []ligneBasic
	for _, lig := range l {
		_, t, _ := strings.Cut(lig.t, " ")
		// les textes sont remplacés par des « " » pour que leur contenu ne compte pas
		t = reTexte.ReplaceAllStringFunc(strings.ToUpper(t), func(m string) string { return strings.Repeat(`"`, len(m)) })
		for reste := true; reste; {
			t = strings.TrimLeft(t, " ")
			if strings.HasPrefix(t, "REM") {
				break
			}
			if strings.HasPrefix(t, "DATA") {
				_, t, reste = strings.Cut(t, ":")
				continue
			}
			x := t
			if m := reCoupe.FindStringIndex(t); m != nil {
				x, t = t[:m[0]], t[m[1]:]
			} else {
				reste = false
			}
			x = strings.TrimSpace(x)
			seul := reEntier.MatchString(x)
			if x != "" && !seul && !reDebut.MatchString(x) {
				r = append(r, ligneBasic{lig.n, "instruction inconnue : " + x})
			}
			p := 0
			for i := 0; i < len(x) && p >= 0; i++ {
				switch x[i] {
				case '(':
					p++
				case ')':
					p--
				}
			}
			if p != 0 {
				r = append(r, ligneBasic{lig.n, "parenthèses : " + x})
			}
			var cibles []string
			if seul {
				cibles = []string{x}
			} else if m := reRenvoi.FindStringSubmatch(x); m != nil {
				cibles = reNombres.FindAllString(m[1], -1)
			}
			for _, c := range cibles {
				if c = strconv.Itoa(nombre(c)); !numeros[c] && !(c == "0" && strings.Contains(x, "ERROR")) {
					r = append(r, ligneBasic{lig.n, "renvoi à la ligne " + c + ", absente"})
				}
			}
		}
	}
	return r
}

// traduitParSQLBasic contrôle le texte, puis le tape dans cette image de SQLBasic, sur un 6809 simulé : il dit lui-même les fautes qu'il voit à la saisie.
// L'état rendu contient le programme traduit.
func traduitParSQLBasic(image []byte, l []ligneBasic, nom string) (*sqlbasic.Etat, error) {
	var fautes []string
	for _, f := range controle(l) {
		fautes = append(fautes, fmt.Sprintf("src/%s:%d : %s", nom, f.n, f.t))
	}
	if fautes != nil {
		return nil, Erreur(strings.Join(fautes, "\n"))
	}
	var frappe strings.Builder
	parTexte := map[string]int{}
	for _, x := range l {
		frappe.WriteString(x.t + "\n")
		parTexte[x.t] = x.n
	}
	etat, err := sqlbasic.Tape(image, frappe.String())
	if err != nil {
		return nil, Erreur(err.Error())
	}
	// chaque ligne tapée revient en écho, suivie de l'erreur s'il y en a une
	courante := 0
	for _, s := range lignes(etat.Ecran) {
		s = strings.TrimSpace(s)
		if n, oui := parTexte[s]; oui {
			courante = n
		} else if m := reErreur.FindStringSubmatch(s); m != nil {
			if m[1] == "82" { // mémoire pleine : toutes les lignes suivantes échoueraient aussi
				return nil, faute("src/%s:%d : programme trop long, la mémoire est pleine à partir d'ici", nom, courante)
			}
			fautes = append(fautes, fmt.Sprintf("src/%s:%d : erreur %s de SQLBasic", nom, courante, m[1]))
		}
	}
	if fautes != nil {
		return nil, Erreur(strings.Join(fautes, "\n"))
	}
	return etat, nil
}
