// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"io/fs"
	"maps"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/benedictemarty/sqforge"
	"github.com/benedictemarty/sqforge/internal/sprites"
)

// signes des couleurs, dans l'ordre de Couleurs ; « . » est transparent
const signes = "0123456789ABCDE"

var Couleurs = [15][3]int{{255, 255, 255}, {255, 255, 0}, {255, 0, 255}, {255, 0, 0}, {0, 255, 255}, {0, 255, 0}, {0, 0, 255}, {0, 0, 0},
	{150, 150, 150}, {150, 150, 0}, {150, 0, 150}, {150, 0, 0}, {0, 150, 150}, {0, 150, 0}, {0, 0, 150}}

const nomDessin = `[A-Za-z][A-Za-z0-9_]{0,23}`

var (
	reImage  = re(`^image (` + nomDessin + `) (\d+) (\d+)$`)
	reTuiles = re(`^tuiles (` + nomDessin + `) (8|16|32)$`)
	reTuile  = re(`^tuile ([!-:<-~]) ([A-Za-z0-9_]{1,24})(?: (\d{1,3}))?$`)
	reCarte  = re(`^carte (` + nomDessin + `) (` + nomDessin + `) (\d+) (\d+)$`)
	reSprite = re(`(?m)^sprite (` + nomDessin + `) \d+ \d+[ \t\r]*$`)
	reLabel  = re(`(?m)^([A-Za-z]\w*)\s`)
	reProto  = re(`(?m)^[a-z]\w* \**(\w+)\(`)
)

// nombre lu par une expression qui n'admet que des chiffres ; très grand s'il ne tient pas.
func nombre(s string) int {
	if s == "" {
		return 0
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return 1 << 40
	}
	return v
}

// dessinBon : « l » signes, tous « . » ou 0 à E.
func dessinBon(s string, l int) bool { return len(s) == l && strings.Trim(s, "."+signes) == "" }

// litImage : « image NOM L H », puis H lignes de L signes.
func litImage(f string) (string, []string, error) {
	montre := filepath.Base(f)
	texte, err := lisTexte(f, montre)
	if err != nil {
		return "", nil, err
	}
	var t []string
	for _, x := range lignes(texte) {
		if strings.TrimSpace(x) != "" && x[0] != ';' {
			t = append(t, strings.TrimRight(x, " \t"))
		}
	}
	var m []string
	if t != nil {
		m = reImage.FindStringSubmatch(t[0])
	}
	if m == nil {
		return "", nil, faute("%s : première ligne « image NOM LARGEUR HAUTEUR » attendue", montre)
	}
	l, h := nombre(m[2]), nombre(m[3])
	if l < 1 || l > 256 || h < 1 || h > 256 {
		return "", nil, faute("%s : 256 points de côté au plus", montre)
	}
	t = t[1:]
	if len(t) != h {
		return "", nil, faute("%s : %d lignes de dessin, %d annoncées", montre, len(t), h)
	}
	for i, x := range t {
		if !dessinBon(x, l) {
			return "", nil, faute("%s : ligne de dessin %d incorrecte (%d signes, « . » ou 0 à E)", montre, i+1, l)
		}
	}
	return m[1], t, nil
}

// codeImage rend les octets lus par « image » (biblio/asm/image.inc) : hauteur, largeur - 1, puis des suites « couleur, longueur ».
func codeImage(t []string) []byte {
	o := []byte{byte(len(t)), byte(len(t[0]) - 1)}
	for _, x := range t {
		for i := 0; i < len(x); {
			n := 0
			for i+n+1 < len(x) && x[i+n+1] == x[i] {
				n++
			}
			c := strings.IndexByte(signes, x[i])
			if c < 0 {
				c = 15
			}
			if n < 15 {
				o = append(o, byte(c<<4|n))
			} else {
				o = append(o, byte(c<<4|15), byte(n))
			}
			i += n + 1
		}
	}
	return o
}

// fcb écrit des octets en assembleur.
func fcb(o []byte) string {
	var b strings.Builder
	for i, v := range o {
		switch {
		case i%24 > 0:
			b.WriteByte(',')
		case i > 0:
			b.WriteString("\n        FCB ")
		default:
			b.WriteString("        FCB ")
		}
		fmt.Fprintf(&b, "$%02X", v)
	}
	if len(o) > 0 {
		b.WriteByte('\n')
	}
	return b.String()
}

type ligne struct {
	n int // numéro dans le fichier
	t string
}

// utiles rend les lignes sans blancs autour, vides et commentaires ôtés. finale : un commentaire peut suivre le texte.
func utiles(f string, finale bool) ([]ligne, error) {
	t, err := lisTexte(f, filepath.Base(f))
	if err != nil {
		return nil, err
	}
	var r []ligne
	for i, x := range lignes(t) {
		x = strings.TrimSpace(x)
		if k := strings.IndexByte(x, ';'); k == 0 || k > 0 && finale {
			x = strings.TrimSpace(x[:k])
		}
		if x != "" {
			r = append(r, ligne{i + 1, x})
		}
	}
	return r, nil
}

type tuile struct {
	signe, nom string
	genre      int
	points     []string
}

type jeu struct {
	nom    string
	cote   int
	tuiles []tuile
}

// litTuiles : « tuiles JEU COTE », puis pour chaque tuile « tuile SIGNE NOM [GENRE] » et COTE lignes.
func litTuiles(f string) (*jeu, error) {
	montre := filepath.Base(f)
	t, err := utiles(f, false)
	if err != nil {
		return nil, err
	}
	var m []string
	if t != nil {
		m = reTuiles.FindStringSubmatch(t[0].t)
	}
	if m == nil {
		return nil, faute("%s : première ligne « tuiles NOM COTE » attendue, avec un côté de 8, 16 ou 32", montre)
	}
	j := &jeu{nom: m[1], cote: nombre(m[2])}
	for i := 1; i < len(t); i += 1 + j.cote {
		n := t[i].n
		m := reTuile.FindStringSubmatch(t[i].t)
		if m == nil || nombre(m[3]) > 255 {
			return nil, faute("%s:%d : « tuile SIGNE NOM GENRE » attendu, avec un genre de 0 à 255", montre, n)
		}
		x := tuile{signe: m[1], nom: m[2], genre: nombre(m[3])}
		for _, y := range t[i+1 : min(i+1+j.cote, len(t))] {
			if dessinBon(y.t, j.cote) {
				x.points = append(x.points, y.t)
			}
		}
		if len(x.points) != j.cote {
			return nil, faute("%s:%d : tuile %s : %d lignes de %d signes attendues, « . » ou 0 à E", montre, n, x.nom, j.cote, j.cote)
		}
		if slices.ContainsFunc(j.tuiles, func(y tuile) bool { return y.signe == x.signe || y.nom == x.nom }) {
			return nil, faute("%s:%d : signe ou nom employé deux fois", montre, n)
		}
		j.tuiles = append(j.tuiles, x)
	}
	if j.tuiles == nil {
		return nil, faute("%s : aucune tuile", montre)
	}
	return j, nil
}

type carte struct {
	nom, jeu         string
	largeur, hauteur int
	cases            []byte
}

// litCarte : « carte NOM JEU LARGEUR HAUTEUR », puis les lignes, un signe par tuile.
func litCarte(f string, jeux []*jeu) (*carte, error) {
	montre := filepath.Base(f)
	t, err := utiles(f, false)
	if err != nil {
		return nil, err
	}
	var m []string
	if t != nil {
		m = reCarte.FindStringSubmatch(t[0].t)
	}
	if m == nil {
		return nil, faute("%s : première ligne « carte NOM TUILES LARGEUR HAUTEUR » attendue", montre)
	}
	c := &carte{nom: m[1], jeu: m[2], largeur: nombre(m[3]), hauteur: nombre(m[4])}
	k := slices.IndexFunc(jeux, func(j *jeu) bool { return j.nom == c.jeu })
	if k < 0 {
		var noms []string
		for _, j := range jeux {
			noms = append(noms, j.nom)
		}
		return nil, faute("%s : tuiles « %s » inconnues ; connues : %s", montre, c.jeu, enListe(noms, "aucunes"))
	}
	if c.largeur < 1 || c.largeur > 255 || c.hauteur < 1 || c.hauteur > 255 {
		return nil, faute("%s : 255 tuiles de côté au plus", montre)
	}
	if len(t)-1 != c.hauteur {
		return nil, faute("%s : %d lignes, %d annoncées", montre, len(t)-1, c.hauteur)
	}
	for _, x := range t[1:] {
		if s := []rune(x.t); len(s) != c.largeur {
			return nil, faute("%s:%d : %d signes, %d annoncés", montre, x.n, len(s), c.largeur)
		}
		for _, s := range x.t {
			i := slices.IndexFunc(jeux[k].tuiles, func(y tuile) bool { return y.signe == string(s) })
			if i < 0 {
				return nil, faute("%s:%d : « %c » n'est pas une tuile de %s", montre, x.n, s, c.jeu)
			}
			c.cases = append(c.cases, byte(i))
		}
	}
	return c, nil
}

func enListe(l []string, vide string) string {
	if len(l) == 0 {
		return vide
	}
	return strings.Join(l, ", ")
}

// definition d'un nom pour les programmes : son numéro.
type definition struct {
	nom    string
	valeur int
}

// Dessins d'un projet, convertis.
type Dessins struct {
	source                                             strings.Builder // assembleur
	sprites, images, cartes, musiques, effets, modeles []string
	tuiles                                             []definition // JEU_TUILE
	noms                                               []string     // adresses utiles au C
	fichiers                                           []donnee
	tableaux                                           []string // BASIC : ceux que #LIT et #GARDE nomment
	volume                                             int      // numéro qui distingue la disquette du programme
}

func (d *Dessins) tuile(nom string) (int, bool) {
	i := slices.IndexFunc(d.tuiles, func(x definition) bool { return x.nom == nom })
	if i < 0 {
		return 0, false
	}
	return d.tuiles[i].valeur, true
}

func convertit(chemin, texte string) (string, error) {
	s, err := sprites.Convertit(chemin, texte)
	if err != nil {
		return "", Erreur(err.Error())
	}
	return s + "\n", nil
}

func (d *Dessins) ajouteTuiles(f string, n int, j *jeu) error {
	// le noir est le fond : l'effacement s'en charge, et le tracé est plus court
	trace, sp := make([]bool, len(j.tuiles)), "fond 7\n"
	for i, x := range j.tuiles {
		p := strings.ReplaceAll(strings.Join(x.points, "\n"), "7", ".")
		if trace[i] = strings.Trim(p, ".\n") != ""; trace[i] {
			sp += fmt.Sprintf("sprite til%d_%d %d %d\n%s\n", n, i, j.cote, j.cote, p)
		}
	}
	if slices.Contains(trace, true) {
		s, err := convertit("dessins/"+filepath.Base(f), sp)
		if err != nil {
			return err
		}
		d.source.WriteString(s)
	}
	o := &d.source
	fmt.Fprintf(o, "%s\n        FCB %d,%d\n        FDB til%d_genres\n", j.nom, bits.Len(uint(j.cote))-1, len(j.tuiles), n)
	var genres []byte
	for i, x := range j.tuiles {
		if trace[i] {
			fmt.Fprintf(o, "        FDB til%d_%d,til%d_%d_e\n", n, i, n, i)
		} else {
			fmt.Fprintf(o, "        FDB til%d_vide,til%d_vide\n", n, n)
		}
		genres = append(genres, byte(x.genre))
	}
	fmt.Fprintf(o, "til%d_vide\n        FCB 0\ntil%d_genres\n%s", n, n, fcb(genres))
	for i, x := range j.tuiles {
		nom := j.nom + "_" + x.nom
		fmt.Fprintf(o, "%s EQU %d\n", nom, i)
		d.tuiles = append(d.tuiles, definition{nom, i})
	}
	return nil
}

// reserves rend les noms déjà pris par la bibliothèque.
func reserves() map[string]bool {
	r := map[string]bool{"debut": true, "fin": true, "depart": true, "main": true}
	l, _ := fs.Glob(sqforge.Fichiers, biblioAsm+"/*.inc")
	for _, f := range l {
		for _, m := range reEtiquette.FindAllStringSubmatch(string(embarque(f)), -1) {
			r[m[1]] = true
		}
	}
	for _, m := range reProto.FindAllStringSubmatch(string(embarque("biblio/c/squale.h")), -1) {
		r[m[1]] = true
	}
	return r
}

var reEtiquette = re(`(?m)^([A-Za-z]\w*)`)

// prepare convertit tous les dessins du projet.
func prepare(p *Projet) (*Dessins, error) {
	d := &Dessins{}
	for _, f := range p.dessins(".spr") {
		nom := "dessins/" + filepath.Base(f)
		t, err := lisTexte(f, nom)
		if err != nil {
			return nil, err
		}
		s, err := convertit(nom, strings.Join(lignes(t), "\n"))
		if err != nil {
			return nil, err
		}
		d.source.WriteString(s)
		d.sprites = append(d.sprites, captures(reSprite, t)...)
		d.noms = append(d.noms, captures(reLabel, s)...)
	}
	for _, f := range p.dessins(".img") {
		nom, t, err := litImage(f)
		if err != nil {
			return nil, err
		}
		d.source.WriteString(nom + "\n" + fcb(codeImage(t)))
		d.images = append(d.images, nom)
	}
	var jeux []*jeu
	for n, f := range p.dessins(".til") {
		j, err := litTuiles(f)
		if err != nil {
			return nil, err
		}
		if slices.ContainsFunc(jeux, func(x *jeu) bool { return x.nom == j.nom }) {
			return nil, faute("dessins : tuiles « %s » définies deux fois", j.nom)
		}
		if err := d.ajouteTuiles(f, n, j); err != nil {
			return nil, err
		}
		jeux = append(jeux, j)
	}
	for _, f := range p.dessins(".map") {
		c, err := litCarte(f, jeux)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&d.source, "%s\n        FCB %d,%d\n        FDB %s\n%s", c.nom, c.largeur, c.hauteur, c.jeu, fcb(c.cases))
		d.cartes = append(d.cartes, c.nom)
	}
	for _, f := range p.dessins(".mus") {
		nom, s, err := litMusique(f)
		if err != nil {
			return nil, err
		}
		d.source.WriteString(s)
		d.musiques = append(d.musiques, nom)
	}
	for _, f := range p.dessins(".son") {
		l, err := litBruitages(f)
		if err != nil {
			return nil, err
		}
		for _, e := range l {
			d.source.WriteString(e.source)
			d.effets = append(d.effets, e.nom)
		}
	}
	var mods []modeleFil
	for _, f := range p.dessins(".fil") {
		l, err := litModeles(f)
		if err != nil {
			return nil, err
		}
		mods = append(mods, l...)
	}
	if len(mods) > 0 {
		points, prod := 0, 0
		for _, m := range mods {
			d.source.WriteString(m.source)
			d.modeles = append(d.modeles, m.nom+"_d")
			points, prod = max(points, m.points), max(prod, m.prod)
		}
		// une seule réservation, au plus gros objet ; o3_prod et O3_POINTS servent à objet3d.inc et au jeu
		fmt.Fprintf(&d.source, "\nO3_POINTS EQU %d\no3_prod RMB %d\n", points, 6*prod)
	}
	if err := d.litFichiers(p); err != nil {
		return nil, err
	}
	adresses := slices.Concat(d.images, d.cartes, d.musiques, d.effets, d.modeles, nomsDe(d.fichiers))
	d.noms = append(d.noms, adresses...)
	tous := slices.Concat(d.sprites, adresses)
	for _, j := range jeux {
		tous = append(tous, j.nom)
	}
	for _, t := range d.tuiles {
		tous = append(tous, t.nom)
	}
	vus, doubles, pris, r := map[string]bool{}, map[string]bool{}, map[string]bool{}, reserves()
	for _, n := range tous {
		if vus[n] {
			doubles[n] = true
		}
		if r[n] {
			pris[n] = true
		}
		vus[n] = true
	}
	if len(doubles) > 0 {
		return nil, faute("dessins : nom employé deux fois : %s", strings.Join(slices.Sorted(maps.Keys(doubles)), ", "))
	}
	if len(pris) > 0 {
		return nil, faute("dessins : nom réservé à la bibliothèque, en choisir un autre : %s", strings.Join(slices.Sorted(maps.Keys(pris)), ", "))
	}
	return d, nil
}

// captures rend le premier groupe de chaque occurrence.
func captures(r interface {
	FindAllStringSubmatch(string, int) [][]string
}, t string) []string {
	var l []string
	for _, m := range r.FindAllStringSubmatch(t, -1) {
		l = append(l, m[1])
	}
	return l
}

func ecris(f, t string) error { return os.WriteFile(f, []byte(t), 0o644) }
