// SPDX-License-Identifier: EUPL-1.2

// Package asm assemble du 6809 en deux passes, pour la mémoire vive.
//
// Directives : NOM EQU expr | ORG expr | SETDP expr | FCB/FDB listes | FCC "texte",expr... | RMB n (avance, sans écrire) | INCLUDE "fichier".
// Assemblage conditionnel : IFDEF sym | IFNDEF sym ... [ELSE] ... ENDC (ou ENDIF). « défini » = défini (EQU ou étiquette) plus tôt dans le source, dans la passe en cours ; imbrication permise. Sert à régler un paramètre de bibliothèque avant l'INCLUDE.
// Expressions : $hex, %bin, décimal, 'c, *, + - * / & | ^ << >> ~ ( ). « ; » ou « * » en première colonne : commentaire.
// Étiquette locale : commence par un point, attachée à la dernière étiquette ordinaire. < et > forcent 8 et 16 bits.
// Une référence en avant prend toujours la forme longue ; hors de la page SETDP aussi.
package asm

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	nomMax   = 63
	porteMax = 30 // part du nom gardée devant une étiquette locale
	symMax   = 8192
	profMax  = 8 // INCLUDE dans un INCLUDE
)

// Options d'un assemblage.
type Options struct {
	Lit      func(chemin string) ([]byte, error)
	Dossiers []string // où chercher un INCLUDE absent du dossier du source
	Haut     int      // dernière adresse permise, réservations comprises
}

type Symbole struct {
	Nom    string
	Valeur int
}

// Morceau : des octets qui se suivent en mémoire.
type Morceau struct {
	Adresse int
	Octets  []byte
}

// Ligne du source qui donne du code ou réserve de la place.
type Ligne struct {
	Chemin         string
	Numero         int
	Adresse, Place int
	Nom            string // étiquette
	Instruction    bool   // sinon des données
}

// Resultat d'un assemblage sans faute.
type Resultat struct {
	image    [0x10000]byte
	pris     [0x10000]bool
	Symboles []Symbole // dans l'ordre où le source les nomme
	Liste    string
	Lignes   []Ligne
}

// Valeur rend celle d'un symbole, et s'il existe.
func (r *Resultat) Valeur(nom string) (int, bool) {
	for _, s := range r.Symboles {
		if s.Nom == nom {
			return s.Valeur, true
		}
	}
	return 0, false
}

// Extrait rend les octets de debut à fin comprise, zéros dans les trous, ou une erreur si le code en sort.
func (r *Resultat) Extrait(debut, fin int) ([]byte, error) {
	for a, p := range r.pris {
		if p && (a < debut || a > fin) {
			return nil, fmt.Errorf("$%X hors de la sortie", a)
		}
	}
	return append([]byte(nil), r.image[debut:fin+1]...), nil
}

// Morceaux rend le code ; un trou de moins de « trou » octets, fait par un RMB, est mis à zéro.
func (r *Resultat) Morceaux(trou int) []Morceau {
	var m []Morceau
	for a, fin := 0, 0; a < len(r.pris); a++ {
		if !r.pris[a] {
			continue
		}
		if len(m) == 0 || a-fin >= trou {
			m = append(m, Morceau{Adresse: a})
			fin = a
		}
		d := &m[len(m)-1]
		d.Octets = append(d.Octets, r.image[fin:a+1]...) // l'image vaut zéro dans les trous
		fin = a + 1
	}
	return m
}

type symbole struct {
	val, avant, passe int
}

// condition : un niveau d'assemblage conditionnel (IFDEF/IFNDEF ... [ELSE] ... ENDC).
type condition struct {
	emet   bool // cette branche émet (contexte englobant actif ET condition vraie)
	prise  bool // une branche vraie a déjà été rencontrée à ce niveau
	parent bool // le contexte englobant émettait
}

type assembleur struct {
	o      Options
	r      *Resultat
	syms   map[string]*symbole
	noms   []string
	passe  int
	pc, dp int
	debut  int // adresse de la ligne
	code   []byte
	nom    string // étiquette de la ligne
	instr  bool   // la ligne est une instruction
	fwd    bool   // l'expression contient une référence en avant
	porte  string
	chemin string
	ligne  int
	s      string // ligne en cours
	i      int    // position dans s
	liste  strings.Builder
	dit    strings.Builder
	fautes int
	cond   []condition // pile d'assemblage conditionnel
}

// Assemble traite le source « chemin ». L'erreur porte toutes les fautes, une par ligne, avec fichier et numéro de ligne.
func Assemble(chemin string, o Options) (*Resultat, error) {
	a := &assembleur{o: o, r: &Resultat{}, syms: map[string]*symbole{}}
	for a.passe = 1; a.passe <= 2 && a.fautes == 0; a.passe++ {
		a.pc, a.dp, a.porte, a.cond = 0, 0, "", a.cond[:0]
		for _, s := range a.syms {
			s.avant = s.val
		}
		connus := len(a.noms)
		a.lire(chemin, 0)
		if len(a.cond) != 0 {
			fmt.Fprintf(&a.dit, "IFDEF/IFNDEF sans ENDC à la fin du source\n")
			a.fautes++
		}
		for i, n := range a.noms {
			if s := a.syms[n]; a.passe == 2 && (i >= connus || s.passe != 2 || s.val != s.avant) {
				fmt.Fprintf(&a.dit, "%s : non défini, ou change entre les passes\n", n)
				a.fautes++
			}
		}
	}
	if a.fautes > 0 {
		fmt.Fprintf(&a.dit, "%d erreur(s)", a.fautes)
		return nil, errors.New(a.dit.String())
	}
	for _, n := range a.noms {
		a.r.Symboles = append(a.r.Symboles, Symbole{n, a.syms[n].val & 0xFFFF})
	}
	a.r.Liste = a.liste.String()
	return a.r, nil
}

// erreur : signalée à la première passe seulement si elle est « sure », car une référence en avant s'arrangera peut-être.
func (a *assembleur) erreur(sure bool, f string, v ...any) {
	if a.passe == 1 && !sure {
		return
	}
	fmt.Fprintf(&a.dit, "%s:%d : ", a.chemin, a.ligne)
	fmt.Fprintf(&a.dit, f+"\n", v...)
	a.fautes++
}

func (a *assembleur) err(f string, v ...any) { a.erreur(false, f, v...) }

// ---------- fichiers ----------

func (a *assembleur) lire(chemin string, prof int) {
	var d []byte
	err := errors.New("trop profond")
	if prof < profMax {
		d, err = a.o.Lit(chemin)
	}
	if err != nil {
		fmt.Fprintf(&a.dit, "%s : illisible\n", chemin)
		a.fautes++
		return
	}
	avantC, avantL := a.chemin, a.ligne
	a.chemin = chemin
	for n, s := range strings.Split(strings.TrimSuffix(string(d), "\n"), "\n") {
		a.ligne = n + 1
		if k := strings.IndexByte(s, '\r'); k >= 0 {
			s = s[:k]
		}
		if f, oui := a.inclusion(s); oui {
			if a.actif() { // un INCLUDE dans un bloc sauté est ignoré
				a.lire(f, prof+1)
			}
			continue
		}
		a.une(s)
		if a.passe == 2 && a.actif() {
			if a.pc-1 > a.o.Haut {
				a.err("dépasse $%X", a.o.Haut)
				break
			}
			a.range_(s)
		}
	}
	a.chemin, a.ligne = avantC, avantL
}

// inclusion reconnaît une ligne INCLUDE et trouve son fichier : d'abord à côté du source, puis dans les dossiers.
func (a *assembleur) inclusion(s string) (string, bool) {
	if s == "" || s[0] == '*' || s[0] == ';' {
		return "", false
	}
	i := 0
	for i < len(s) && !blanc(s[i]) {
		i++
	}
	s = strings.TrimLeft(s[i:], blancs)
	i = 0
	for i < len(s) && lettre(s[i]) {
		i++
	}
	if !strings.EqualFold(s[:i], "INCLUDE") {
		return "", false
	}
	nom := strings.TrimPrefix(strings.TrimLeft(s[i:], blancs), `"`)
	if k := strings.IndexByte(nom, '"'); k >= 0 {
		nom = nom[:k]
	}
	dossier, _ := filepath.Split(a.chemin)
	if _, err := a.o.Lit(dossier + nom); err == nil {
		return dossier + nom, true
	}
	for _, d := range a.o.Dossiers {
		if _, err := a.o.Lit(d + "/" + nom); err == nil {
			return d + "/" + nom, true
		}
	}
	return dossier + nom, true
}

func (a *assembleur) range_(s string) {
	if a.debut < 0 || a.debut+len(a.code) > 0x10000 {
		a.err("hors de la mémoire")
		return
	}
	for i, v := range a.code {
		if a.r.pris[a.debut+i] {
			a.err("$%X déjà occupé", a.debut+i)
			return
		}
		a.r.pris[a.debut+i] = true
		a.r.image[a.debut+i] = v
	}
	if n := a.pc - a.debut; n > 0 {
		a.r.Lignes = append(a.r.Lignes, Ligne{a.chemin, a.ligne, a.debut, n, a.nom, a.instr})
	}
	fmt.Fprintf(&a.liste, "%04X %-10s %s\n", a.debut&0xFFFF, fmt.Sprintf("%X", a.code[:min(5, len(a.code))]), s)
}

// ---------- lecture de la ligne ----------

const blancs = " \t\v\f\r"

func blanc(c byte) bool   { return strings.IndexByte(blancs, c) >= 0 }
func chiffre(c byte) bool { return c >= '0' && c <= '9' }
func lettre(c byte) bool  { return c|32 >= 'a' && c|32 <= 'z' }
func maj(c byte) byte {
	if c >= 'a' && c <= 'z' {
		return c - 32
	}
	return c
}

// c rend le signe à k places de la position, 0 au-delà de la fin.
func (a *assembleur) c(k int) byte {
	if a.i+k < len(a.s) {
		return a.s[a.i+k]
	}
	return 0
}

// prend avance sur le signe x s'il est là.
func (a *assembleur) prend(x byte) bool {
	if a.c(0) == x {
		a.i++
		return true
	}
	return false
}

func (a *assembleur) saute() {
	for a.c(0) == ' ' || a.c(0) == '\t' {
		a.i++
	}
}

// mot lit un nom, complété s'il est local.
func (a *assembleur) mot() string {
	n := ""
	if a.c(0) == '.' {
		n = a.porte[:min(porteMax, len(a.porte))]
	}
	d := a.i
	for c := a.c(0); lettre(c) || chiffre(c) || c == '_' || c == '.' || c == '$'; c = a.c(0) {
		a.i++
	}
	n += a.s[d:a.i]
	return n[:min(nomMax, len(n))]
}

func (a *assembleur) trouve(n string) *symbole {
	s := a.syms[n]
	if s == nil {
		if len(a.noms) == symMax {
			a.erreur(true, "trop de symboles")
		}
		s = &symbole{}
		a.syms[n] = s
		a.noms = append(a.noms, n)
	}
	return s
}

func (a *assembleur) definit(n string, v int) {
	s := a.trouve(n)
	if s.passe == a.passe {
		a.erreur(true, "%s : déjà défini", n)
	}
	s.val, s.passe = v, a.passe
}

// ---------- assemblage conditionnel ----------

// actif : émet-on le code de la ligne en cours (aucun IF ouvert, ou tous pris) ?
func (a *assembleur) actif() bool {
	return len(a.cond) == 0 || a.cond[len(a.cond)-1].emet
}

// defini : le symbole a-t-il déjà été DÉFINI (EQU ou étiquette) à ce point, dans la passe en cours ?
// Ainsi IFDEF suit l'ordre du source et donne le même résultat aux deux passes.
func (a *assembleur) defini(n string) bool {
	s := a.syms[n]
	return s != nil && s.passe == a.passe
}

// condSi ouvre un niveau : IFDEF si siDef, IFNDEF sinon. L'opérande est un nom de symbole.
func (a *assembleur) condSi(siDef bool) {
	a.saute()
	n := a.mot()
	if n == "" {
		a.erreur(true, "IFDEF/IFNDEF : symbole attendu")
	}
	parent := a.actif()
	vrai := parent && a.defini(n) == siDef
	a.cond = append(a.cond, condition{emet: vrai, prise: vrai, parent: parent})
}

// condSinon bascule vers la branche ELSE du niveau courant.
func (a *assembleur) condSinon() {
	if len(a.cond) == 0 {
		a.erreur(true, "ELSE sans IFDEF/IFNDEF")
		return
	}
	c := &a.cond[len(a.cond)-1]
	c.emet = c.parent && !c.prise
	c.prise = true
}

// condFin ferme le niveau courant.
func (a *assembleur) condFin() {
	if len(a.cond) == 0 {
		a.erreur(true, "ENDC sans IFDEF/IFNDEF")
		return
	}
	a.cond = a.cond[:len(a.cond)-1]
}

// ---------- expressions ----------

func (a *assembleur) nombre(base int) int {
	v, d := 0, a.i
	for {
		c, k := maj(a.c(0)), 99
		if chiffre(c) {
			k = int(c - '0')
		} else if lettre(c) {
			k = int(c-'A') + 10
		}
		if k >= base {
			break
		}
		v = (v*base + k) & 0x7FFFFFFF
		a.i++
	}
	if a.i == d {
		a.err("nombre attendu")
	}
	return v
}

func (a *assembleur) atome() int {
	a.saute()
	switch c := a.c(0); {
	case c == '(':
		a.i++
		v := a.expr(0)
		a.saute()
		if !a.prend(')') {
			a.err("parenthèse attendue")
		}
		return v
	case c == '-':
		a.i++
		return -a.atome()
	case c == '~':
		a.i++
		return ^a.atome()
	case c == '*':
		a.i++
		return a.debut
	case c == '\'' && a.c(1) != 0:
		v := int(a.c(1))
		a.i += 2
		a.prend('\'')
		return v
	case c == '$':
		a.i++
		return a.nombre(16)
	case c == '%':
		a.i++
		return a.nombre(2)
	case chiffre(c):
		return a.nombre(10)
	case lettre(c) || c == '_' || c == '.':
		n := a.mot()
		s := a.trouve(n)
		if s.passe == 0 {
			a.fwd = true
			a.err("%s : non défini", n)
			return 0
		}
		if s.passe < a.passe { // pas encore vu dans cette passe : forme longue, comme à la première
			a.fwd = true
		}
		return s.val
	}
	a.err("expression attendue devant « %s »", a.s[a.i:])
	return 0
}

// expr : | ^ & puis << >> puis + - puis * /
func (a *assembleur) expr(niveau int) int {
	if niveau == 6 {
		return a.atome()
	}
	v := a.expr(niveau + 1)
	for {
		a.saute()
		switch c := a.c(0); {
		case niveau == 0 && c == '|':
			a.i++
			v |= a.expr(1)
		case niveau == 1 && c == '^':
			a.i++
			v ^= a.expr(2)
		case niveau == 2 && c == '&':
			a.i++
			v &= a.expr(3)
		case niveau == 3 && (c == '<' || c == '>') && a.c(1) == c:
			a.i += 2
			if n := a.expr(4) & 15; c == '<' {
				v <<= n
			} else {
				v >>= n
			}
		case niveau == 4 && c == '+':
			a.i++
			v += a.expr(5)
		case niveau == 4 && c == '-':
			a.i++
			v -= a.expr(5)
		case niveau == 5 && c == '*':
			a.i++
			v *= a.expr(6)
		case niveau == 5 && c == '/':
			a.i++
			if n := a.expr(6); n != 0 {
				v /= n
			} else {
				a.err("division par zéro")
			}
		default:
			return v
		}
	}
}

func (a *assembleur) valeur() int {
	a.fwd = false
	return a.expr(0)
}

func (a *assembleur) octet() int {
	v := a.valeur()
	if v < -128 || v > 255 {
		a.err("$%X ne tient pas sur 8 bits", v&0xFFFF)
	}
	return v & 0xFF
}

// ---------- codage ----------

func (a *assembleur) b(v int) { a.code = append(a.code, byte(v)) }
func (a *assembleur) w(v int) { a.code = append(a.code, byte(v>>8), byte(v)) }
func (a *assembleur) op(o int) {
	if o > 0xFF {
		a.b(o >> 8)
	}
	a.b(o)
}

var registres = []string{"D", "X", "Y", "U", "S", "PC", "", "", "A", "B", "CC", "DP"}

// reg rend le numéro d'un registre pour TFR, ou -1.
func (a *assembleur) reg() int {
	a.saute()
	k := 0
	for k < 4 && lettre(a.c(k)) {
		k++
	}
	if k == 0 {
		return -1
	}
	n := strings.ToUpper(a.s[a.i : a.i+k])
	for i, r := range registres {
		if r == n {
			a.i += k
			return i
		}
	}
	return -1
}

func (a *assembleur) regIndex() int {
	r := a.reg()
	if r < 1 || r > 4 {
		a.err("registre d'index attendu")
		return 0
	}
	return (r - 1) << 5
}

func (a *assembleur) force() int {
	if a.prend('<') {
		return 8
	}
	if a.prend('>') {
		return 16
	}
	return 0
}

// indexe code un opérande indexé, après l'éventuel crochet.
func (a *assembleur) indexe(indirect bool) {
	i := 0
	if indirect {
		i = 0x10
	}
	a.saute()
	q, r := a.i, -2
	if a.c(0) != ',' {
		r = a.reg()
	}
	a.saute()
	if r != -2 && a.c(0) != ',' {
		a.i, r = q, -1
	}
	switch r {
	case 0, 8, 9: // D,X  A,X  B,X
		a.i++
		a.b(0x80 | i | a.regIndex() | map[int]int{0: 11, 8: 6, 9: 5}[r])
		return
	case -2:
		a.i++
		a.saute()
		moins, plus := 0, 0
		for a.prend('-') {
			moins++
		}
		x := a.regIndex()
		for moins == 0 && a.prend('+') {
			plus++
		}
		switch {
		case moins == 2:
			x |= 3
		case moins > 0:
			if indirect && moins == 1 {
				a.err(",-R interdit en indirect")
			}
			x |= 2
		case plus == 2:
			x |= 1
		case plus > 0:
			if indirect && plus == 1 {
				a.err(",R+ interdit en indirect")
			}
		default:
			x |= 4
		}
		a.b(0x80 | i | x)
		return
	}
	a.i = q
	force := a.force()
	v := a.valeur()
	f := a.fwd
	a.saute()
	if a.c(0) != ',' {
		if indirect {
			a.b(0x9F)
			a.w(v)
		} else {
			a.err("index attendu")
		}
		return
	}
	a.i++
	a.saute()
	if maj(a.c(0)) == 'P' && maj(a.c(1)) == 'C' { // n,PCR
		a.i += 2
		if maj(a.c(0)) == 'R' {
			a.i++
		}
		d := v - (a.debut + len(a.code) + 2)
		court := d >= -128 && d <= 127
		if force == 8 || force == 0 && !f && court {
			if !court {
				a.err("hors de portée")
			}
			a.b(0x8C | i)
			a.b(d)
		} else {
			a.b(0x8D | i)
			a.w(v - (a.debut + len(a.code) + 2))
		}
		return
	}
	x := a.regIndex()
	if v > 0x7FFF {
		v -= 0x10000
	}
	libre, court := force == 0 && !f, v >= -128 && v <= 127
	switch {
	case libre && v == 0:
		a.b(0x84 | i | x)
	case libre && !indirect && v >= -16 && v <= 15:
		a.b(x | v&0x1F)
	case force == 8 || libre && court:
		if !court {
			a.err("ne tient pas sur 8 bits")
		}
		a.b(0x88 | i | x)
		a.b(v)
	default:
		a.b(0x89 | i | x)
		a.w(v)
	}
}

// aIndex cherche une virgule hors parenthèses ; 'c compte pour une valeur.
func (a *assembleur) aIndex() bool {
	prof := 0
	for q := a.i; q < len(a.s) && a.s[q] != ';'; q++ {
		switch c := a.s[q]; {
		case c == '\'' && q+1 < len(a.s):
			q++
			if q+1 < len(a.s) && a.s[q+1] == '\'' {
				q++
			}
		case c == '(':
			prof++
		case c == ')':
			prof--
		case c == ',' && prof == 0:
			return true
		}
	}
	return false
}

func (a *assembleur) crochet() {
	a.indexe(true)
	a.saute()
	if !a.prend(']') {
		a.err("] attendu")
	}
}

func (a *assembleur) memoire(direct, index, etendu int) {
	a.saute()
	if a.prend('[') {
		a.op(index)
		a.crochet()
		return
	}
	if a.aIndex() {
		a.op(index)
		a.indexe(false)
		return
	}
	force := a.force()
	v := a.valeur()
	page := v >> 8 & 0xFF
	if force == 8 || force == 0 && !a.fwd && page == a.dp {
		if page != a.dp && page != 0 {
			a.err("$%X hors de la page directe", v&0xFFFF)
		}
		a.op(direct)
		a.b(v)
		return
	}
	a.op(etendu)
	a.w(v)
}

func (a *assembleur) instruction(n string) {
	if len(n) == 4 && (n[3] == 'A' || n[3] == 'B') { // NEGA...
		if o, oui := ops[n[:3]]; oui && o.mode == 'M' && o.op != 0x0E {
			a.b(map[byte]int{'A': 0x40, 'B': 0x50}[n[3]] | o.op)
			return
		}
	}
	o, oui := ops[n]
	if !oui && n[0] == 'L' {
		if c, oui := ops[n[1:]]; oui && c.mode == 'R' {
			a.op(0x1000 | c.op)
			a.w(a.valeur() - (a.debut + 4))
			return
		}
	}
	if !oui {
		a.erreur(true, "%s : instruction inconnue", n)
		return
	}
	a.saute()
	switch o.mode {
	case 'I':
		a.op(o.op)
	case 'C':
		a.op(o.op)
		if !a.prend('#') {
			a.err("# attendu")
		}
		a.b(a.octet())
	case 'T':
		a.op(o.op)
		r := a.reg()
		a.saute()
		a.prend(',')
		s := a.reg()
		if r < 0 || s < 0 || (r^s)&8 != 0 {
			a.err("registres incompatibles")
		}
		a.b((r&15)<<4 | s&15)
	case 'P':
		a.op(o.op)
		if a.prend('#') {
			a.b(a.octet())
			return
		}
		m, soi := 0, 3
		if o.op < 0x36 {
			soi = 4
		}
		for {
			a.prend(',')
			r := a.reg()
			if r < 0 {
				a.err("registre attendu")
				break
			}
			if r == soi {
				a.err("pile sur elle-même")
			}
			m |= []int{6, 0x10, 0x20, 0x40, 0x40, 0x80, 0, 0, 2, 4, 1, 8}[r]
			a.saute()
			if a.c(0) != ',' {
				break
			}
		}
		a.b(m)
	case 'X':
		a.op(o.op)
		if a.prend('[') {
			a.crochet()
		} else {
			a.indexe(false)
		}
	case 'R':
		d := a.valeur() - (a.debut + 2)
		if d < -128 || d > 127 {
			a.err("branchement hors de portée (%d)", d)
		}
		a.op(o.op)
		a.b(d)
	case 'L':
		a.op(o.op)
		a.w(a.valeur() - (a.debut + 3))
	case 'M':
		a.memoire(o.op, 0x60|o.op, 0x70|o.op)
	default:
		if !a.prend('#') {
			a.memoire(o.op+0x10, o.op+0x20, o.op+0x30)
			return
		}
		if o.mode == 'S' {
			a.err("immédiat interdit")
		}
		a.op(o.op)
		if o.mode == '6' {
			a.w(a.valeur())
		} else {
			a.b(a.octet())
		}
	}
}

// une traite une ligne : range son code dans a.code et avance a.pc.
func (a *assembleur) une(s string) {
	a.code, a.debut, a.s, a.i, a.nom, a.instr = a.code[:0], a.pc, s, 0, "", false
	if s == "" || s[0] == '*' || s[0] == ';' {
		return
	}
	nom := ""
	if !blanc(s[0]) {
		nom = a.mot()
		a.prend(':')
		if nom == "" {
			a.erreur(true, "étiquette attendue")
			return
		}
	}
	a.saute()
	d := a.i
	for c := a.c(0); lettre(c) || chiffre(c); c = a.c(0) {
		a.i++
	}
	n := strings.ToUpper(s[d:a.i])
	// Assemblage conditionnel : traité quel que soit l'état (pour suivre l'imbrication).
	switch n {
	case "IFDEF":
		a.condSi(true)
		return
	case "IFNDEF":
		a.condSi(false)
		return
	case "ELSE":
		a.condSinon()
		return
	case "ENDC", "ENDIF":
		a.condFin()
		return
	}
	if !a.actif() { // dans un bloc sauté : la ligne ne produit ni code ni symbole
		return
	}
	if nom != "" {
		a.nom = nom
		if s[0] != '.' {
			a.porte = nom
		}
		if n != "EQU" && n != "ORG" {
			a.definit(nom, a.pc)
		}
	}
	switch n {
	case "":
	case "EQU":
		a.definit(nom, a.valeur())
	case "ORG":
		a.pc = a.valeur()
		a.debut = a.pc
		if nom != "" {
			a.definit(nom, a.pc)
		}
	case "SETDP":
		a.dp = a.valeur() & 0xFF
	case "RMB":
		a.pc += a.valeur()
	case "FCB", "FCC", "FDB":
		for {
			a.prend(',')
			a.saute()
			if a.prend('"') {
				for ; a.c(0) != 0 && a.c(0) != '"'; a.i++ {
					a.b(int(a.c(0)))
				}
				a.prend('"')
			} else if n == "FDB" {
				a.w(a.valeur())
			} else {
				a.b(a.octet())
			}
			a.saute()
			if a.c(0) != ',' {
				break
			}
		}
	default:
		a.instr = true
		a.instruction(n)
	}
	a.saute()
	a.prend('"')
	if a.c(0) != 0 && a.c(0) != ';' {
		a.err("« %s » en trop", a.s[a.i:])
	}
	a.pc += len(a.code)
}
