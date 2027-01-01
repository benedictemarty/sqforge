// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"encoding/binary"
	"slices"
	"strings"
	"time"

	"github.com/benedictemarty/sqforge/internal/asm"
	"github.com/benedictemarty/sqforge/internal/cassette"
	"github.com/benedictemarty/sqforge/internal/disque"
)

// Programme : des morceaux de mémoire, triés et disjoints, et une adresse de lancement.
type Programme struct {
	Morceaux  []asm.Morceau
	Lancement int
	Reperes   *Reperes // pour le débogueur
	dessins   *Dessins
}

const moniteur = 0xE600 // sa mémoire commence là

func nouveauProgramme(lancement int, m ...asm.Morceau) (*Programme, error) {
	m = slices.DeleteFunc(slices.Clone(m), func(x asm.Morceau) bool { return len(x.Octets) == 0 })
	slices.SortFunc(m, func(a, b asm.Morceau) int { return a.Adresse - b.Adresse })
	fin := 0
	for _, x := range m {
		if x.Adresse < fin {
			return nil, faute("deux morceaux du programme se recouvrent en $%04X", x.Adresse)
		}
		fin = x.Adresse + len(x.Octets)
	}
	if fin > moniteur {
		return nil, faute("le programme va jusqu'à $%04X ; la mémoire du moniteur commence en $%X", fin-1, moniteur)
	}
	return &Programme{Morceaux: m, Lancement: lancement}, nil
}

func (p *Programme) Taille() int {
	n := 0
	for _, x := range p.Morceaux {
		n += len(x.Octets)
	}
	return n
}

// evite refuse un programme qui occupe la mémoire où se fait le chargement.
func (p *Programme) evite(debut, fin int, quoi string) error {
	for _, x := range p.Morceaux {
		if x.Adresse <= fin && x.Adresse+len(x.Octets) > debut {
			return faute("%s : la mémoire de $%04X à $%04X doit rester libre, elle sert au chargement ; un morceau va de $%04X à $%04X",
				quoi, debut, fin, x.Adresse, x.Adresse+len(x.Octets)-1)
		}
	}
	return nil
}

// amorce assemble un des chargeurs, de $C100 à $C1FF.
func amorce(nom string) ([]byte, error) {
	r, err := asm.Assemble(biblioAsm+"/"+nom, asm.Options{Lit: lit, Haut: 0xFFFF})
	if err != nil {
		return nil, err
	}
	return r.Extrait(0xC100, 0xC1FF)
}

// flex rend un fichier binaire FLEX : $02 adresse nombre octets, puis $16 lancement.
func (p *Programme) flex() []byte {
	var o []byte
	for _, x := range p.Morceaux {
		a := x.Adresse
		for b := range slices.Chunk(x.Octets, 252) {
			o = append(append(o, 2, byte(a>>8), byte(a), byte(len(b))), b...)
			a += len(b)
		}
	}
	return append(o, 0x16, byte(p.Lancement>>8), byte(p.Lancement))
}

func (p *Programme) cartouche() ([]byte, error) {
	if err := p.evite(0xC100, 0xC1FF, "cartouche"); err != nil {
		return nil, err
	}
	o, err := amorce("cartouche.asm")
	if err != nil {
		return nil, err
	}
	mot := func(v int) { o = binary.BigEndian.AppendUint16(o, uint16(v)) }
	for _, x := range p.Morceaux {
		mot(x.Adresse)
		mot(len(x.Octets))
		o = append(o, x.Octets...)
	}
	mot(p.Lancement)
	mot(0)
	if len(o) > 65536 {
		return nil, faute("cartouche : %d octets, 65536 au plus", len(o))
	}
	return o, nil
}

func (p *Programme) disquette(nom string) ([]byte, error) {
	if err := p.evite(0xBE00, 0xC1FF, "disquette"); err != nil {
		return nil, err
	}
	a, err := amorce("amorce.asm")
	if err != nil {
		return nil, err
	}
	d, fichier := disque.Cree(nom, time.Now()), nom+".CMD"
	if p.dessins != nil {
		if err := p.dessins.range_(d); err != nil {
			return nil, err
		}
	}
	if err := d.Ajoute(fichier, p.flex()); err != nil {
		return nil, Erreur(err.Error())
	}
	if err := d.Amorce(a, fichier); err != nil {
		return nil, err
	}
	o := d.Octets()
	relue, err := disque.Lit(o)
	if err != nil {
		return nil, err
	}
	if f := relue.Controle(); f != nil {
		return nil, faute("disquette abîmée :\n%s", strings.Join(f, "\n"))
	}
	return o, nil
}

// support rend le fichier demandé.
func (p *Programme) support(s, nom string) ([]byte, error) {
	switch s {
	case "cartouche":
		return p.cartouche()
	case "cassette":
		return cassette.Cree(p.Morceaux, p.Lancement)
	}
	return p.disquette(nom)
}
