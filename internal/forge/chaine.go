// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/benedictemarty/sqforge/internal/asm"
	"github.com/benedictemarty/sqforge/internal/sprites"
)

// Chaîne de fabrication : source -> Programme -> supports.

const (
	hautMax    = 0xBE00 // le programme finit en dessous : au-dessus, l'amorce de disquette
	base       = 0x1000
	deplace    = 0x3C00 // BASIC : programme qui monte les dessins en haut, dans les tampons de SQLBasic
	trou       = 256    // un RMB plus petit est mis à zéro
	provisoire = 0x2000 // origine du premier assemblage de « enHaut »
)

// assemble traite un source ; la liste et les symboles restent à côté, dans tmp.
func assemble(source, tmp, nom string, dossiers ...string) (*asm.Resultat, error) {
	r, err := asm.Assemble(source, asm.Options{Lit: lit, Haut: moniteur - 1, Dossiers: append(dossiers, tmp, biblioAsm)})
	if err != nil {
		return nil, Erreur(err.Error())
	}
	var s strings.Builder
	for _, x := range r.Symboles {
		fmt.Fprintf(&s, "%s %04X\n", x.Nom, x.Valeur)
	}
	if err := ecris(filepath.Join(tmp, nom+".sym"), s.String()); err != nil {
		return nil, err
	}
	return r, ecris(filepath.Join(tmp, nom+".lst"), r.Liste)
}

// lettres de « petit », les mêmes pour tous les projets
var lettres = sync.OnceValues(func() (string, error) {
	return sprites.Convertit("lettres.txt", string(embarque(biblioAsm+"/lettres.txt")))
})

func metLettres(tmp string) error {
	l, err := lettres()
	if err != nil {
		return err
	}
	return ecris(filepath.Join(tmp, "lettres.inc"), l)
}

func faitAsm(p *Projet, tmp string) (*Programme, error) {
	d, err := prepare(p)
	if err != nil {
		return nil, err
	}
	if err := ecris(filepath.Join(tmp, "dessins.inc"), d.source.String()); err != nil {
		return nil, err
	}
	if err := metLettres(tmp); err != nil {
		return nil, err
	}
	r, err := assemble(p.Sources[0], tmp, "programme", p.dossiersSrc()...)
	if err != nil {
		return nil, err
	}
	depart, oui := r.Valeur("depart")
	if !oui {
		return nil, faute(`le source doit commencer par INCLUDE "depart.inc"`)
	}
	m := r.Morceaux(trou)
	fin, _ := r.Valeur("fin")
	for i := range m {
		x := &m[i]
		if n := fin - x.Adresse - len(x.Octets); n > 0 && n < trou { // réservations de la fin : à zéro, comme les autres
			x.Octets = append(x.Octets, make([]byte, n)...)
		}
		if f := x.Adresse + len(x.Octets); x.Adresse < hautMax && f > hautMax {
			return nil, faute("programme trop long : il va jusqu'à $%04X, $%04X au plus", f-1, hautMax-1)
		}
	}
	return avecReperes(reperesAsm(p, r), d, depart, m...)
}

// enHaut assemble « texte », où @BASE@ est l'origine, pour qu'il finisse juste sous « haut » ; il doit finir par l'étiquette « fin ».
func enHaut(texte, tmp, nom string, haut int, dossiers ...string) (asm.Morceau, *asm.Resultat, error) {
	f := filepath.Join(tmp, nom+".asm")
	fait := func(origine int) (*asm.Resultat, error) {
		if err := ecris(f, strings.ReplaceAll(texte, "@BASE@", fmt.Sprintf("$%04X", origine))); err != nil {
			return nil, err
		}
		return assemble(f, tmp, nom, dossiers...)
	}
	r, err := fait(provisoire)
	if err != nil {
		return asm.Morceau{}, nil, err
	}
	fin, _ := r.Valeur("fin")
	a := haut - (fin - provisoire)
	if a < base {
		return asm.Morceau{}, nil, faute("dessins et bibliothèque trop gros : %d octets", fin-provisoire)
	}
	if r, err = fait(a); err != nil {
		return asm.Morceau{}, nil, err
	}
	o, err := r.Extrait(a, haut-1)
	return asm.Morceau{Adresse: a, Octets: o}, r, err
}

var (
	reTaille = re(`_[lh]$`)
	reNomC   = re(`^[a-z]\w*$`)
)

func inclus(noms ...string) string {
	s := ""
	for _, n := range noms {
		s += `        INCLUDE "` + n + ".inc\"\n"
	}
	return s
}

func faitC(p *Projet, tmp string) (*Programme, error) {
	c, err := cmoc()
	if err != nil {
		return nil, err
	}
	d, err := prepare(p)
	if err != nil {
		return nil, err
	}
	if err := metLettres(tmp); err != nil {
		return nil, err
	}
	biblio, r, err := enHaut("        INCLUDE \"adresses.inc\"\n        ORG @BASE@\n"+d.source.String()+inclus("petit", "image", "decor", "musique", "sprites")+d.acces()+inclus("outils"), tmp, "biblio", hautMax)
	if err != nil {
		return nil, err
	}
	var dessins, adresses strings.Builder
	dits := map[string]bool{}
	for _, n := range d.noms {
		dits[n] = true
		if v, oui := r.Valeur(n); oui && reTaille.MatchString(n) {
			fmt.Fprintf(&dessins, "#define %s %d\n", n, v)
		} else if oui {
			fmt.Fprintf(&dessins, "#define %s ((octet *)0x%04X)\n", n, v)
		}
	}
	for _, t := range d.tuiles {
		dits[t.nom] = true
		fmt.Fprintf(&dessins, "#define %s %d\n", t.nom, t.valeur)
	}
	for _, s := range r.Symboles {
		if reNomC.MatchString(s.Nom) && !dits[s.Nom] {
			fmt.Fprintf(&adresses, "#define A_%s 0x%04X\n", s.Nom, s.Valeur)
		}
	}
	for n, t := range map[string]string{"dessins.h": dessins.String(), "adresses.h": adresses.String(),
		"squale.h": string(embarque("biblio/c/squale.h")), "squale.c": string(embarque("biblio/c/squale.c"))} {
		if err := ecris(filepath.Join(tmp, n), t); err != nil {
			return nil, err
		}
	}
	sortie := filepath.Join(tmp, "programme.bin")
	mots := []string{"--void-target", "--raw", fmt.Sprintf("--org=%X", base), fmt.Sprintf("--limit=%X", biblio.Adresse), "--initial-s=DF00", "-i", "--intdir=" + tmp, "-I" + tmp}
	for _, dir := range p.dossiersSrc() {
		mots = append(mots, "-I"+dir)
	}
	mots = append(mots, "-o", sortie)
	if p.compilateur, err = lance(p.Dossier, c, slices.Concat(mots, p.Sources, p.sourcesBiblioC(), []string{filepath.Join(tmp, "squale.c")})...); err != nil {
		return nil, err
	}
	o, err := os.ReadFile(sortie)
	if err != nil {
		return nil, err
	}
	rep, err := reperesC(p, tmp, r)
	if err != nil {
		return nil, err
	}
	return avecReperes(rep, d, base, asm.Morceau{Adresse: base, Octets: o}, biblio)
}

var reEqu = re(`(?m)^(\w+) EQU \$(\w+)`)

func faitBasic(p *Projet, tmp string) (*Programme, error) {
	d, err := prepare(p)
	if err != nil {
		return nil, err
	}
	if max(len(d.sprites), len(d.images), len(d.cartes), len(d.musiques), len(d.effets), len(d.fichiers)) > 100 {
		return nil, faute("BASIC : cent sprites, images, cartes, musiques, bruitages et fichiers au plus, de chaque")
	}
	nom := filepath.Base(p.Sources[0])
	texte, err := lisTexte(p.Sources[0], "src/"+nom)
	if err != nil {
		return nil, err
	}
	biblios := map[string]string{}
	for _, b := range p.Bibliotheques {
		biblios[filepath.Base(b)] = b
	}
	l, err := traduit(texte, nom, d, biblios)
	if err != nil {
		return nil, err
	}
	tape := ""
	for _, x := range l {
		tape += x.t + "\n"
	}
	if err := ecris(filepath.Join(tmp, "programme.bas"), tape); err != nil {
		return nil, err
	}
	sq := map[string]int{}
	for _, m := range reEqu.FindAllStringSubmatch(string(embarque(biblioBasic+"/sqlbasic.sym")), -1) {
		v, err := strconv.ParseInt(m[2], 16, 32)
		if err != nil {
			return nil, err
		}
		sq[m[1]] = int(v)
	}
	const origine = 0x100
	b := slices.Clone(embarque(biblioBasic + "/sqlbasic.bin"))
	k, e, h := b[sq["hkey"]-origine:], b[sq["hputc"]-origine:], b[sq["hinit"]-origine:]

	var s strings.Builder
	s.WriteString("        INCLUDE \"adresses.inc\"\n")
	for _, n := range []string{"hkey", "hputc", "usrv", "prog", "prge", "syml", "symh", "dirty"} {
		fmt.Fprintf(&s, "%-7s EQU $%04X\n", strings.ToUpper(n), sq[n])
	}
	tables := []struct {
		nombre, table, suffixe string
		noms                   []string
	}{{"NSPR", "T_SPR", "", d.sprites}, {"", "T_EFF", "_e", d.sprites}, {"NIMG", "T_IMG", "", d.images}, {"NCAR", "T_CAR", "", d.cartes}, {"NMUS", "T_MUS", "", d.musiques}, {"NBRU", "T_BRU", "", d.effets}, {"", "T_FIC", "", nomsDe(d.fichiers)}}
	for _, t := range tables {
		if t.nombre != "" {
			fmt.Fprintf(&s, "%s    EQU %d\n", t.nombre, len(t.noms))
		}
	}
	s.WriteString("        ORG @BASE@\n" + inclus("pont") + "avant_k\n" + fcb(k[:3]) + "avant_p\n" + fcb(e[:3]))
	for _, t := range tables {
		s.WriteString(t.table + "\n")
		for _, n := range t.noms {
			fmt.Fprintf(&s, "        FDB %s%s\n", n, t.suffixe)
		}
	}
	s.WriteString("T_TAB\n")
	for i := range d.tableaux {
		fmt.Fprintf(&s, "        FDB tab_%d\n", i)
	}
	for i, t := range d.tableaux {
		genre, n := 5, t // réels
		if e, oui := strings.CutSuffix(t, "%"); oui {
			genre, n = 4, e
		}
		fmt.Fprintf(&s, "tab_%d\n        FCB %d,%d\n        FCC \"%s\"\n", i, genre, len(n), n)
	}
	s.WriteString(d.source.String() + inclus("image", "decor", "musique", "sprites"))
	if d.fichiers == nil {
		s.WriteString("pon_x   RTS\n")
	} else {
		s.WriteString(inclus("fichiers_pont") + d.acces())
	}
	s.WriteString(inclus("outils"))
	haut, r, err := enHaut(s.String(), tmp, "pont", posx, biblioBasic)
	if err != nil {
		return nil, err
	}
	crochet, _ := r.Valeur("crochet")
	if h[0] != 0x8E {
		return nil, fmt.Errorf("SQLBasic : « hinit » inattendu")
	}
	binary.BigEndian.PutUint16(h[1:], uint16(haut.Adresse)) // haut de la mémoire de SQLBasic
	etat, err := traduitParSQLBasic(b, l, nom)
	if err != nil {
		return nil, err
	}
	k[0] = 0x7E // JMP crochet
	binary.BigEndian.PutUint16(k[1:], uint16(crochet))
	e[0] = 0x39 // RTS : rien ne s'affiche avant RUN

	// le programme traduit est déjà à sa place ; la table des symboles, sous les dessins, monte avec eux
	prog, prge, syml, symh := sq["prog"], etat.Mot(sq["prge"]), etat.Mot(sq["syml"]), etat.Mot(sq["symh"])
	traduit := etat.Extrait(prog, prge)
	v, _ := r.Valeur("etat")
	o := haut.Octets[v-haut.Adresse:]
	for i, x := range []int{prge, syml, symh} {
		binary.BigEndian.PutUint16(o[2*i:], uint16(x))
	}
	o[6] = traduit[0]
	monte := slices.Concat(etat.Extrait(syml, haut.Adresse), haut.Octets)
	if n := len(traduit) + len(monte); prog+n > hautMax {
		return nil, faute("programme et dessins trop gros : %d octets, %d au plus", n, hautMax-prog)
	}
	f := filepath.Join(tmp, "deplace.asm")
	if err := ecris(f, fmt.Sprintf(`        ORG $%04X
        ORCC #$50
        LDS #$3FF0
        LDX #$%04X
        LDU #$%04X
suivant LDA ,-X
        STA ,-U
        CMPX #$%04X
        BNE suivant
        JMP $0100
`, deplace, prge+len(monte), syml+len(monte), prge)); err != nil {
		return nil, err
	}
	m, err := assemble(f, tmp, "deplace")
	if err != nil {
		return nil, err
	}
	return avecReperes(reperesBasic(p, l, etat, sq), d, deplace, append(m.Morceaux(trou), asm.Morceau{Adresse: origine, Octets: b}, asm.Morceau{Adresse: prog, Octets: slices.Concat(traduit, monte)})...)
}

func compile(p *Projet, tmp string) (*Programme, error) {
	switch p.Langage {
	case "asm":
		return faitAsm(p, tmp)
	case "c":
		return faitC(p, tmp)
	}
	return faitBasic(p, tmp)
}

// Construit fabrique tout ce que demande le projet ; rend le fichier de chaque support.
func Construit(p *Projet, dit func(string)) (map[string]string, error) {
	tmp := filepath.Join(p.build(), "tmp")
	if err := os.RemoveAll(tmp); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return nil, err
	}
	for _, s := range Supports { // une vieille sortie ne doit pas passer pour neuve
		if err := os.RemoveAll(p.Sortie(s)); err != nil {
			return nil, err
		}
	}
	prog, err := compile(p, tmp)
	if err != nil {
		return nil, err
	}
	dit(fmt.Sprintf("%s : %d octets, lancement en $%04X", p.Nom, prog.Taille(), prog.Lancement))
	for _, x := range prog.Morceaux {
		dit(fmt.Sprintf("  $%04X-$%04X  %d octets", x.Adresse, x.Adresse+len(x.Octets)-1, len(x.Octets)))
	}
	if err := prog.Reperes.ecris(tmp); err != nil {
		return nil, err
	}
	r := map[string]string{}
	for _, s := range p.Supports {
		o, err := prog.support(s, p.Nom)
		if err != nil {
			return nil, err
		}
		f := p.Sortie(s)
		if err := os.WriteFile(f, o, 0o644); err != nil {
			return nil, err
		}
		r[s] = f
		dit(fmt.Sprintf("  %s : %s, %d octets", s, p.Relatif(f), len(o)))
	}
	return r, nil
}

// Signal : une faute trouvée par essaie ; fichier vide si elle n'a pas de place.
type Signal struct {
	F     string `json:"f"`
	L     int    `json:"l"`
	Grave bool   `json:"grave"`
	M     string `json:"m"`
}

var (
	reFaute = re(`^(.*?)([\w-]+\.(?:asm|inc|c|h|bas|spr|img|til|map|mus|son)):(\d+)\s*:\s*(?:(warning|error):\s*)?(.*)$`)
	reTotal = re(`^\d+ erreur`)
)

// essaie compile une copie du projet d, où « fichier » vaut « texte » ; rend la taille, 0 s'il ne se compile pas, et les fautes. Le projet n'est pas touché.
func essaie(d, fichier, texte string) (int, []Signal, error) {
	t, err := os.MkdirTemp("", "sqforge-")
	if err != nil {
		return 0, nil, err
	}
	defer os.RemoveAll(t)
	if t, err = filepath.EvalSymlinks(t); err != nil {
		return 0, nil, err
	}
	c := filepath.Join(t, filepath.Base(d))
	err = filepath.WalkDir(d, func(f string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		n, _ := filepath.Rel(d, f)
		switch {
		case e.Name() == "build" && e.IsDir():
			return fs.SkipDir
		case e.IsDir():
			return os.MkdirAll(filepath.Join(c, n), 0o755)
		case strings.HasSuffix(n, neuf):
			return nil
		}
		o, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(c, n), o, 0o644)
	})
	if err != nil {
		return 0, nil, err
	}
	if err := ecris(filepath.Join(c, filepath.FromSlash(fichier)), texte); err != nil {
		return 0, nil, err
	}
	taille, sortie := 0, ""
	p, err := Ouvre(c)
	if err == nil {
		tmp := filepath.Join(p.build(), "tmp")
		if err := os.MkdirAll(tmp, 0o755); err != nil {
			return 0, nil, err
		}
		var prog *Programme
		if prog, err = compile(p, tmp); err == nil {
			taille, sortie = prog.Taille(), p.compilateur
		}
	}
	if err != nil {
		if e, oui := enErreur(err); oui {
			sortie = string(e)
		} else {
			return 0, nil, err
		}
	}
	r := []Signal{}
	for _, x := range lignes(sortie) {
		if m := reFaute.FindStringSubmatch(x); m != nil {
			if k := slices.IndexFunc([]string{"src/", "dessins/"}, func(n string) bool { return estFichier(filepath.Join(c, n, m[2])) }); k >= 0 {
				r = append(r, Signal{[]string{"src/", "dessins/"}[k] + m[2], nombre(m[3]), m[4] != "warning", m[5]})
				continue
			}
		}
		if taille == 0 && !reTotal.MatchString(x) && strings.TrimSpace(x) != "" {
			r = append(r, Signal{M: strings.ReplaceAll(x, c+string(filepath.Separator), ""), Grave: true})
		}
	}
	return taille, r, nil
}
