// SPDX-License-Identifier: EUPL-1.2

// Package sprites convertit des dessins en listes de traits et de pavés de l'EF9365, pour « sprite » (biblio/asm/sprites.inc).
//
//	Source :  fond N                 couleur derrière les sprites, 0 à F (7, noir, si absent)
//	          sprite NOM L H         puis, au choix, des lignes « glisse DX DY » (y vers le haut), puis H lignes de L signes : « . » transparent, 0 à F couleur
//	          police NOM             puis, pour chaque signe, une ligne « lettre C » et 5 lignes de 3 signes : « # » ou « . » ; pour « petit » (petit.inc)
//
// Sortie : NOM le dessin, NOM_e son effacement, NOM_g0, NOM_g1... ses glissements : tracés à la nouvelle place, ils ne touchent que les points
// qui changent ; NOM_l et NOM_h, largeur et hauteur. Chaque liste : couleur, traits (x, y, longueur ou agrandissement, commande) finis par
// quatre zéros, autre couleur..., 0.
package sprites

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	cote    = 32 // plus grand sprite
	bord    = 16 // plus grand glissement
	g       = cote + 2*bord
	rien    = -1
	glisses = 16
	reprise = 86 // cycles : fin d'une couleur et reprise
)

type trait struct{ x, y, p, q, cmd, points int } // p, q : pavé, ou longueur dans p

// vers la droite, le haut, le long des diagonales
var sens = [4]struct{ dx, dy, cmd int }{{1, 0, 0x18}, {0, -1, 0x1A}, {1, -1, 0x19}, {1, 1, 0x1D}}

type atelier struct {
	o             strings.Builder
	neuf, vieux   [g * g]int  // couleurs, lignes de haut en bas
	reste, permis [g * g]bool // à peindre ; peut être traversé
	cycles        float64
}

// prix en cycles, en gros : la puce trace deux points par cycle, l'affichage l'arrête plus d'une fois sur deux
func prix(points int) float64 { return float64(max(12+points, 52)) }

// meilleur rend le trait ou le pavé qui peint le plus de points nouveaux par cycle.
func (a *atelier) meilleur() (trait, bool) {
	var m trait
	note := 0.0
	essaie := func(t trait, neufs int) {
		if neufs == 0 {
			return
		}
		c := prix(t.points)
		if t.q > 0 {
			c += reprise
		}
		if n := float64(neufs) / c; n > note || n == note && t.points < m.points {
			note, m = n, t
		}
	}
	for y := 0; y < g; y++ {
		for x := 0; x < g; x++ {
			if !a.permis[y*g+x] {
				continue
			}
			for _, s := range sens {
				neufs := 0
				for n, u, v := 0, x, y; u >= 0 && u < g && v >= 0 && v < g && a.permis[v*g+u]; n, u, v = n+1, u+s.dx, v+s.dy {
					if a.reste[v*g+u] {
						neufs++
						essaie(trait{x: x, y: y, p: n, cmd: s.cmd, points: n + 1}, neufs)
					}
				}
			}
			for k := 0; k < 2; k++ { // pavés de 4P x 4Q et 5P x 8Q, depuis leur coin en bas à gauche
				l, h, cmd, pts := 4, 4, 0x0B, 16
				if k == 1 {
					l, h, cmd, pts = 5, 8, 0x0A, 48
				}
				for p := 1; p <= 16 && x+p*l <= g; p++ {
					neufs, bon := 0, true
					for q := 1; q <= 16 && y-q*h+1 >= 0; q++ { // chaque rang s'ajoute aux précédents
						for v := y - (q-1)*h; bon && v > y-q*h; v-- {
							for u := x; u < x+p*l; u++ {
								if !a.permis[v*g+u] {
									bon = false
									break
								}
								if a.reste[v*g+u] {
									neufs++
								}
							}
						}
						if !bon {
							break
						}
						essaie(trait{x, y, p, q, cmd, pts * p * q}, neufs)
					}
				}
			}
		}
	}
	return m, note > 0
}

// couche trace tout ce qui reste, dans cette couleur.
func (a *atelier) couche(couleur int) int {
	n, pave := 0, false
	for {
		t, oui := a.meilleur()
		if !oui {
			break
		}
		if n == 0 || pave {
			fmt.Fprintf(&a.o, "        FCB $4%X\n", couleur)
		}
		if n == 0 {
			a.cycles += reprise
		}
		n++
		taille := t.p
		pave = t.q > 0
		if pave {
			l, h := 4*t.p, 4*t.q
			if t.cmd == 0x0A {
				l, h = 5*t.p, 8*t.q
			}
			for i := 0; i < l*h; i++ {
				a.reste[(t.y-i/l)*g+t.x+i%l] = false
			}
			taille = (t.p&15)<<4 | t.q&15
		} else {
			for _, s := range sens {
				for i := 0; s.cmd == t.cmd && i <= t.p; i++ {
					a.reste[(t.y+i*s.dy)*g+t.x+i*s.dx] = false
				}
			}
		}
		fmt.Fprintf(&a.o, "        FCB %d,%d,$%02X,$%02X\n", (t.x-bord)&255, (bord-t.y)&255, taille, t.cmd)
		a.cycles += prix(t.points)
		if pave { // au bord droit, X passe à 256 : la couleur reprend, et « sprite » remet XH à zéro
			a.o.WriteString("        FCB 0,0,0,0\n")
			a.cycles += reprise
		}
	}
	if n > 0 && !pave {
		a.o.WriteString("        FCB 0,0,0,0\n")
	}
	return n
}

func (a *atelier) fin(n int) {
	fmt.Fprintf(&a.o, "        FCB 0                   ; %d tracés, environ %.0f cycles\n", n, a.cycles+60)
	a.cycles = 0
}

// dessin trace les couleurs les plus présentes d'abord : leurs traits passent sous les suivantes.
func (a *atelier) dessin() int {
	var compte [16]int
	var faite [16]bool
	n := 0
	for _, v := range a.neuf {
		if v != rien {
			compte[v]++
		}
	}
	for {
		c := -1
		for i := range compte {
			if compte[i] > 0 && !faite[i] && (c < 0 || compte[i] > compte[c]) {
				c = i
			}
		}
		if c < 0 {
			break
		}
		for i, v := range a.neuf {
			a.reste[i], a.permis[i] = v == c, v != rien && !faite[v]
		}
		n += a.couche(c)
		faite[c] = true
	}
	a.fin(n)
	return n
}

func (a *atelier) efface(fond int) {
	for i, v := range a.neuf {
		a.reste[i], a.permis[i] = v != rien, v != rien
	}
	a.fin(a.couche(fond))
}

// glisse : le neuf d'abord, la traînée ensuite : jamais de trou.
func (a *atelier) glisse(fond, dx, dy int) {
	for i := range a.vieux {
		u, v := i%g+dx, i/g-dy
		a.vieux[i] = rien
		if u >= 0 && u < g && v >= 0 && v < g {
			a.vieux[i] = a.neuf[v*g+u]
		}
	}
	n := 0
	for c := 0; c < 16; c++ {
		for i, v := range a.neuf {
			a.permis[i] = v == c
			a.reste[i] = v == c && a.vieux[i] != c
		}
		n += a.couche(c)
	}
	for i, v := range a.neuf {
		a.permis[i] = v == rien && a.vieux[i] != rien
		a.reste[i] = a.permis[i]
	}
	a.fin(n + a.couche(fond))
}

// lettre de 3 x 5 : la suite de traits courts la plus rapide, cherchée parmi toutes. État : points déjà faits, place de la plume (15 : aucune).
func lettre(but int) []byte {
	dx, dy := [8]int{1, 1, 0, -1, 0, 1, -1, -1}, [8]int{0, 1, 1, 1, -1, -1, 0, -1}
	type pas struct {
		prix, avant int
		code        byte
	}
	vus := map[int]pas{15: {}}
	attente := [][]int{{15}} // états à voir, par prix
	for p := 0; ; p++ {
		slices.Sort(attente[p]) // à prix égal, toujours le même chemin
		for _, e := range slices.Compact(attente[p]) {
			if vus[e].prix != p {
				continue
			}
			fait, ici := e>>4, e&15
			if fait == but {
				var r []byte
				for ; e != 15; e = vus[e].avant {
					r = append(r, vus[e].code)
				}
				slices.Reverse(r)
				return r
			}
			ajoute := func(f, ou, code, cout int) {
				s := f<<4 | ou
				if v, oui := vus[s]; oui && v.prix <= p+cout {
					return
				}
				vus[s] = pas{p + cout, e, byte(code)}
				for len(attente) <= p+cout {
					attente = append(attente, nil)
				}
				attente[p+cout] = append(attente[p+cout], s)
			}
			for k := 0; k < 15; k++ {
				if but>>k&1 == 1 {
					ajoute(fait, k, 0x40|(k/3)<<2|k%3, 9)
				}
			}
			for k := 0; k < 32 && ici != 15; k++ {
				d, n := k&7, k>>3
				f, ou, bon := fait, ici, true
				for i := 0; bon && i <= n; i++ {
					u, v := ici%3+i*dx[d], ici/3+i*dy[d]
					bon = u >= 0 && u < 3 && v >= 0 && v < 5 && but>>(v*3+u)&1 == 1
					if bon {
						ou = v*3 + u
						f |= 1 << ou
					}
				}
				if !bon {
					continue
				}
				code := 0x80 | d
				if dx[d] != 0 {
					code |= n << 5
				}
				if dy[d] != 0 {
					code |= n << 3
				}
				ajoute(f, ou, code, 5)
			}
		}
	}
}

var (
	reFond   = regexp.MustCompile(`^fond\s*([0-9A-Fa-f]+)`)
	rePolice = regexp.MustCompile(`^police\s*(\S{1,24})`)
	reLettre = regexp.MustCompile(`^lettre\s*(\S)`)
	reMot    = regexp.MustCompile(`^\s*sprite(\s|$)`)
	reSprite = regexp.MustCompile(`^\s*sprite\s+(\S{1,31})\s+([+-]?\d+)\s+([+-]?\d+)`)
	reGlisse = regexp.MustCompile(`^glisse\s*([+-]?\d+)\s*([+-]?\d+)`)
)

// entier rend le nombre lu, très grand s'il ne tient pas.
func entier(s string, base int) int {
	if v, err := strconv.ParseInt(s, base, 32); err == nil {
		return int(v)
	}
	return 1 << 30
}

type lecteur struct {
	nom    string
	lignes []string
	n      int // lignes lues
}

func (l *lecteur) suivante() (string, bool) {
	l.n++
	if l.n > len(l.lignes) {
		return "", false
	}
	return l.lignes[l.n-1], true
}

// utile saute les lignes vides et les commentaires.
func (l *lecteur) utile() (string, bool) {
	for {
		s, oui := l.suivante()
		if !oui || s[:min(1, len(s))] != ";" && strings.TrimSpace(s) != "" {
			return s, oui
		}
	}
}

func (l *lecteur) non(f string, v ...any) error {
	return fmt.Errorf("%s:%d : %s", l.nom, l.n, fmt.Sprintf(f, v...))
}

// rang coupe une ligne de dessin au premier blanc.
func rang(s string) string {
	if k := strings.IndexAny(s, " \t\r"); k >= 0 {
		return s[:k]
	}
	return s
}

// Convertit un fichier de dessins ; « nom » sert aux messages.
func Convertit(nom, texte string) (string, error) {
	l := &lecteur{nom: nom, lignes: strings.Split(strings.TrimSuffix(texte, "\n"), "\n")}
	if texte == "" {
		l.lignes = nil
	}
	a := &atelier{}
	a.o.WriteString("; Produit par la forge, ne pas modifier\n")
	fond, faits := 7, 0
	for {
		s, oui := l.utile()
		if !oui {
			break
		}
		if m := reFond.FindStringSubmatch(s); m != nil {
			if fond = entier(m[1], 16); fond > 15 {
				return "", l.non("couleur de 0 à F")
			}
			continue
		}
		faits++
		var err error
		if m := rePolice.FindStringSubmatch(s); m != nil {
			err = a.police(l, m[1])
		} else if reMot.MatchString(s) {
			err = a.sprite(l, s, fond)
		} else {
			err = l.non("« fond » ou « sprite » attendu")
		}
		if err != nil {
			return "", err
		}
	}
	if faits == 0 {
		return "", l.non("aucun sprite")
	}
	return a.o.String(), nil
}

func (a *atelier) police(l *lecteur, nom string) error {
	var but [64]int
	for {
		s, oui := l.utile()
		if !oui {
			break
		}
		m, c := reLettre.FindStringSubmatch(s), 0
		if m != nil {
			c = int(m[1][0]) - 32
		}
		if c < 1 || c > 63 {
			return l.non("« lettre » et un signe, de ! à _, attendus")
		}
		if but[c] != 0 {
			return l.non("lettre %s : déjà dessinée", m[1])
		}
		for y := 4; y >= 0; y-- {
			s, oui := l.suivante()
			if !oui {
				return l.non("lettre %s : il manque des lignes", m[1])
			}
			if s = rang(s); len(s) != 3 || strings.Trim(s, "#.") != "" {
				return l.non("lettre %s : trois signes, # ou .", m[1])
			}
			for x := range s {
				if s[x] == '#' {
					but[c] |= 1 << (3*y + x)
				}
			}
		}
		if but[c] == 0 {
			return l.non("lettre %s : vide", m[1])
		}
	}
	fmt.Fprintf(&a.o, "%s\n", nom)
	for i, b := range but {
		if b != 0 {
			fmt.Fprintf(&a.o, "        FDB %s_%02X\n", nom, i+32)
		} else {
			fmt.Fprintf(&a.o, "        FDB %s_v\n", nom)
		}
	}
	for i, b := range but {
		if b == 0 {
			continue
		}
		fmt.Fprintf(&a.o, "%s_%02X         FCB ", nom, i+32)
		for _, v := range lettre(b) {
			fmt.Fprintf(&a.o, "$%02X,", v)
		}
		a.o.WriteString("0\n")
	}
	fmt.Fprintf(&a.o, "%s_v FCB 0\n", nom)
	return nil
}

func (a *atelier) sprite(l *lecteur, s string, fond int) error {
	m := reSprite.FindStringSubmatch(s)
	if m == nil {
		return l.non("écrire : sprite NOM LARGEUR HAUTEUR")
	}
	nom, larg, haut := m[1], entier(m[2], 10), entier(m[3], 10)
	if larg < 1 || larg > cote || haut < 1 || haut > cote {
		return l.non("de 1 à %d points de côté", cote)
	}
	if len(nom) > 24 {
		return l.non("nom trop long : 24 signes au plus")
	}
	var gl [][2]int
	for i := range a.neuf {
		a.neuf[i] = rien
	}
	for y := 0; y < haut; y++ {
		s, oui := l.suivante()
		if !oui {
			return l.non("%s : il manque des lignes", nom)
		}
		if strings.HasPrefix(s, "glisse") {
			m := reGlisse.FindStringSubmatch(s)
			if y > 0 || m == nil {
				return l.non("écrire, avant le dessin : glisse DX DY")
			}
			dx, dy := entier(m[1], 10), entier(m[2], 10)
			if dx == 0 && dy == 0 || max(dx, -dx, dy, -dy) > bord {
				return l.non("glissement de 1 à %d points", bord)
			}
			if len(gl) == glisses {
				return l.non("%d glissements au plus", glisses)
			}
			gl = append(gl, [2]int{dx, dy})
			y--
			continue
		}
		s = rang(s)
		if len(s) != larg {
			return l.non("%s : %d signes au lieu de %d", nom, len(s), larg)
		}
		for x := 0; x < larg; x++ {
			if s[x] == '.' {
				continue
			}
			v, err := strconv.ParseUint(s[x:x+1], 16, 8)
			if err != nil {
				return l.non("%s : « %c » n'est ni un point ni une couleur de 0 à F", nom, s[x])
			}
			a.neuf[(bord+y)*g+bord+x] = int(v)
		}
	}
	fmt.Fprintf(&a.o, "%s_l EQU %d\n%s_h EQU %d\n%s\n", nom, larg, nom, haut, nom)
	if a.dessin() == 0 {
		return l.non("%s : dessin vide", nom)
	}
	fmt.Fprintf(&a.o, "%s_e\n", nom)
	a.efface(fond)
	for i, v := range gl {
		fmt.Fprintf(&a.o, "%s_g%d                          ; %+d, %+d\n", nom, i, v[0], v[1])
		a.glisse(fond, v[0], v[1])
	}
	return nil
}
