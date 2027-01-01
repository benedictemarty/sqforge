// SPDX-License-Identifier: EUPL-1.2

// Package disque fabrique et contrôle des disquettes FLEX du Squale, en fichiers .imd : 40 pistes, deux faces, simple densité.
package disque

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	pistes   = 40
	faces    = 2
	parFace  = 10
	parPiste = faces * parFace
	utiles   = 252 // octets de données par secteur, après le lien et le numéro
	tete     = "IMD 1.18: 01/01/1985 00:00:00\r\nDisquette FLEX du Squale\r\n\x1A"
)

var ordre = [parFace]byte{1, 8, 5, 2, 9, 6, 3, 10, 7, 4}

type adr struct{ p, s int } // piste, secteur à partir de 1

// Disquette : secteurs de 256 octets ; le troisième de la piste 0 est celui d'information (SIR).
type Disquette struct {
	sect [pistes][parPiste + 1][256]byte
}

func (d *Disquette) sir() []byte { return d.sect[0][3][:] }

// secteur rend nil si l'adresse est impossible.
func (d *Disquette) secteur(a adr) []byte {
	if a.p >= pistes || a.s < 1 || a.s > parPiste {
		return nil
	}
	return d.sect[a.p][a.s][:]
}

func mot(d []byte) int           { return int(d[0])<<8 | int(d[1]) }
func met(d []byte, v int)        { d[0], d[1] = byte(v>>8), byte(v) }
func lien(d []byte) adr          { return adr{int(d[0]), int(d[1])} }
func relie(d []byte, a adr)      { d[0], d[1] = byte(a.p), byte(a.s) }
func (a adr) nulle() bool        { return a == adr{} }
func (d *Disquette) libres() int { return mot(d.sir()[33:]) }

// Cree rend une disquette vide.
func Cree(volume string, jour time.Time) *Disquette {
	d := &Disquette{}
	for s := 5; s < parPiste; s++ { // répertoire
		relie(d.sect[0][s][:], adr{0, s + 1})
	}
	i := d.sir()
	copy(i[16:27], volume)
	met(i[27:], 1)
	met(i[33:], (pistes-1)*parPiste)
	i[35], i[36], i[37] = byte(jour.Month()), byte(jour.Day()), byte(jour.Year()%100)
	i[38], i[39] = pistes-1, parPiste
	avant := i[29:] // place libre : tous les secteurs, à la suite
	for p := 1; p < pistes; p++ {
		for s := 1; s <= parPiste; s++ {
			relie(avant, adr{p, s})
			avant = d.sect[p][s][:]
		}
	}
	relie(i[31:], adr{pistes - 1, parPiste})
	return d
}

// Numerote donne un numéro au volume.
func (d *Disquette) Numerote(n int) { met(d.sir()[27:], n) }

// Debut rend la piste et le secteur où commence un fichier, et s'il existe.
func (d *Disquette) Debut(nom string) (piste, secteur int, existe bool) {
	n := nomFlex(nom)
	e := d.entree(n[:])
	if e == nil {
		return 0, 0, false
	}
	return int(e[13]), int(e[14]), true
}

// nomFlex met NOM.EXT, déjà vérifié par le projet, sous la forme du répertoire.
func nomFlex(s string) (n [11]byte) {
	nom, ext, _ := strings.Cut(strings.ToUpper(s), ".")
	copy(n[:8], nom)
	copy(n[8:], ext)
	return n
}

// entree parcourt le répertoire : rend celle du nom, ou la première libre si nom est nil ; nil s'il n'y en a pas.
func (d *Disquette) entree(nom []byte) []byte {
	for s := 5; s <= parPiste; s++ {
		for i := 16; i < 256; i += 24 {
			e := d.sect[0][s][i : i+24]
			if nom == nil && (e[0] == 0 || e[0]&0x80 != 0) || nom != nil && bytes.Equal(e[:11], nom) {
				return e
			}
		}
	}
	return nil
}

// Ajoute range un fichier tel quel.
func (d *Disquette) Ajoute(nom string, o []byte) error {
	n := nomFlex(nom)
	total := (len(o) + utiles - 1) / utiles
	e := d.entree(nil)
	switch {
	case d.entree(n[:]) != nil:
		return fmt.Errorf("existe déjà sur la disquette : %s", nom)
	case total > d.libres() || e == nil:
		return fmt.Errorf("disquette pleine : %s", nom)
	case total == 0:
		return fmt.Errorf("fichier vide : %s", nom)
	}
	clear(e)
	copy(e, n[:])
	i := d.sir()
	premier, dernier := lien(i[29:]), adr{}
	suivant := premier
	for k := 0; k < total; k++ { // en tête de la place libre, dont les secteurs sont déjà reliés
		dernier = suivant
		s := d.secteur(dernier)
		suivant = lien(s)
		met(s[2:], k+1)
		clear(s[4:])
		copy(s[4:], o[k*utiles:])
	}
	relie(d.secteur(dernier), adr{})
	relie(i[29:], suivant)
	met(i[33:], d.libres()-total)
	if d.libres() == 0 {
		clear(i[29:33])
	}
	relie(e[13:], premier)
	relie(e[15:], dernier)
	met(e[17:], total)
	copy(e[21:24], i[35:38])
	return nil
}

// Amorce écrit les deux premiers secteurs et y met l'adresse du fichier à charger.
func (d *Disquette) Amorce(o []byte, nom string) error {
	n := nomFlex(nom)
	e := d.entree(n[:])
	if e == nil || len(o) < 7 || len(o) > 512 {
		return fmt.Errorf("amorce impossible : %s", nom)
	}
	var b [512]byte
	copy(b[:], o)
	copy(b[5:7], e[13:15])
	copy(d.sect[0][1][:], b[:256])
	copy(d.sect[0][2][:], b[256:])
	return nil
}

// Octets rend le fichier .imd.
func (d *Disquette) Octets() []byte {
	o := []byte(tete)
	for p := range d.sect {
		for h := 0; h < faces; h++ {
			o = append(o, 2, byte(p), byte(h), parFace, 1)
			for _, n := range ordre {
				o = append(o, byte(h*parFace)+n)
			}
			for _, n := range ordre {
				o = append(append(o, 1), d.sect[p][h*parFace+int(n)][:]...)
			}
		}
	}
	return o
}

// Lit un fichier .imd écrit par Octets.
func Lit(o []byte) (*Disquette, error) {
	const face = 5 + parFace + parFace*257
	if len(o) != len(tete)+pistes*faces*face || string(o[:len(tete)]) != tete {
		return nil, errors.New("disquette illisible")
	}
	d := &Disquette{}
	for i := len(tete); i < len(o); i += face {
		p := int(o[i+1])
		for k := 0; k < parFace; k++ {
			s := o[i+5+parFace+k*257:]
			n := int(o[i+5+k])
			if p >= pistes || n < 1 || n > parPiste || s[0] != 1 {
				return nil, errors.New("disquette illisible")
			}
			copy(d.sect[p][n][:], s[1:257])
		}
	}
	return d, nil
}

// Noms rend le catalogue.
func (d *Disquette) Noms() []string {
	var r []string
	for s := 5; s <= parPiste; s++ {
		for i := 16; i < 256; i += 24 {
			if e := d.sect[0][s][i : i+24]; e[0] != 0 && e[0]&0x80 == 0 {
				r = append(r, nomClair(e))
			}
		}
	}
	return r
}

func nomClair(e []byte) string {
	return strings.TrimSuffix(strings.TrimRight(string(e[:8]), "\x00")+"."+strings.TrimRight(string(e[8:11]), "\x00"), ".")
}

// Controle suit toutes les chaînes ; rend les défauts trouvés.
func (d *Disquette) Controle() []string {
	var r []string
	faute := func(f string, v ...any) { r = append(r, fmt.Sprintf(f, v...)) }
	var vu [pistes][parPiste + 1]bool
	suit := func(quoi string, a, fin adr, numeros bool) int {
		n, avant := 0, adr{}
		for ; !a.nulle(); n++ {
			s := d.secteur(a)
			if s == nil {
				faute("%s : adresse impossible %d,%d", quoi, a.p, a.s)
				return -1
			}
			if vu[a.p][a.s] {
				faute("%s : %d,%d déjà utilisé, ou chaîne qui boucle", quoi, a.p, a.s)
				return -1
			}
			vu[a.p][a.s] = true
			if numeros && mot(s[2:]) != n+1 {
				faute("%s : %d,%d porte le numéro %d au lieu de %d", quoi, a.p, a.s, mot(s[2:]), n+1)
			}
			avant, a = a, lien(s)
		}
		if avant != fin {
			faute("%s : finit en %d,%d et non en %d,%d", quoi, avant.p, avant.s, fin.p, fin.s)
		}
		return n
	}
	i := d.sir()
	if n := suit("Place libre", lien(i[29:]), lien(i[31:]), false); n != d.libres() {
		faute("Place libre : %d secteurs, %d dans le SIR", n, d.libres())
	}
	for s := 5; s <= parPiste; s++ {
		for k := 16; k < 256; k += 24 {
			e := d.sect[0][s][k : k+24]
			if e[0] == 0 || e[0]&0x80 != 0 {
				continue
			}
			if n := suit(nomClair(e), lien(e[13:]), lien(e[15:]), true); n != mot(e[17:]) {
				faute("%s : %d secteurs, %d au répertoire", nomClair(e), n, mot(e[17:]))
			}
		}
	}
	for p := 1; p < pistes; p++ {
		for s := 1; s <= parPiste; s++ {
			if !vu[p][s] {
				faute("%d,%d : ni libre, ni dans un fichier", p, s)
			}
		}
	}
	return r
}
