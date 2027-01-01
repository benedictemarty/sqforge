// SPDX-License-Identifier: EUPL-1.2

// Package cassette fabrique des bandes pour les commandes C (charger) et E (charger et lancer) du moniteur.
//
// Format : pour chaque morceau, début, fin, lancement, données, puis 1 si un autre suit, 0 sinon. À 1 200 bauds, 8 bits, 2 stops ; 1 300 Hz = 1, 2 100 Hz = 0.
package cassette

import (
	"encoding/binary"
	"errors"
	"math"
	"slices"

	"github.com/benedictemarty/sqforge/internal/asm"
)

const (
	frequence = 22050 // échantillons par seconde
	bauds     = 1200
	un, zero  = 1300, 2100
	avant     = 3 // secondes de porteuse au début
	volume    = 60
	pi2       = float64(2 * math.Pi)
)

type bande struct {
	sons  []int16
	phase float64
	acc   int
}

func (b *bande) bit(v int) {
	f := float64(zero)
	if v != 0 {
		f = un
	}
	pas := float64(pi2*f) / frequence
	for b.acc += frequence; b.acc >= bauds; b.acc -= bauds {
		b.phase = math.Mod(b.phase+pas, pi2)
		b.sons = append(b.sons, int16(int64(int16(math.Sin(b.phase)*20000))*volume*32767/2000000))
	}
}

func (b *bande) octet(v byte) {
	b.bit(0)
	for i := 0; i < 8; i++ {
		b.bit(int(v) >> i & 1)
	}
	b.bit(1)
	b.bit(1)
}

func (b *bande) mot(v int) {
	b.octet(byte(v >> 8))
	b.octet(byte(v))
}

func (b *bande) porteuse(bits int) {
	for ; bits > 0; bits-- {
		b.bit(1)
	}
}

// Cree rend le fichier WAV, relu avant d'être rendu.
func Cree(m []asm.Morceau, lancement int) ([]byte, error) {
	b := &bande{}
	b.porteuse(avant * bauds)
	for i, x := range m {
		b.mot(x.Adresse)
		b.mot(x.Adresse + len(x.Octets))
		b.mot(lancement)
		for _, v := range x.Octets {
			b.octet(v)
		}
		if i+1 < len(m) {
			b.octet(1)
		} else {
			b.octet(0)
		}
	}
	b.porteuse(bauds / 2)
	relu, l, err := lit(demodule(b.sons))
	if err != nil || l != lancement || !slices.EqualFunc(relu, m, func(x, y asm.Morceau) bool { return x.Adresse == y.Adresse && slices.Equal(x.Octets, y.Octets) }) {
		return nil, errors.New("cassette : la relecture ne rend pas le programme")
	}
	return wav(b.sons), nil
}

func wav(s []int16) []byte {
	e, n := binary.LittleEndian, uint32(2*len(s))
	o := append(e.AppendUint32([]byte("RIFF"), 36+n), "WAVEfmt "...)
	o = e.AppendUint32(o, 16)
	o = e.AppendUint16(o, 1)
	o = e.AppendUint16(o, 1)
	o = e.AppendUint32(o, frequence)
	o = e.AppendUint32(o, 2*frequence)
	o = e.AppendUint16(o, 2)
	o = e.AppendUint16(o, 16)
	o = e.AppendUint32(append(o, "data"...), n)
	for _, v := range s {
		o = e.AppendUint16(o, uint16(v))
	}
	return o
}

// demodule rend, pour chaque échantillon, si la fréquence du 1 l'emporte sur une fenêtre glissante d'un bit.
func demodule(s []int16) []bool {
	largeur := int(math.Round(float64(frequence) / bauds))
	k := [2]float64{pi2 * un / frequence, pi2 * zero / frequence}
	fenetre, somme, r := make([][4]float64, largeur), [4]float64{}, make([]bool, len(s))
	for i, v := range s {
		f := &fenetre[i%largeur]
		for j, w := range k {
			si, co := math.Sincos(w * float64(i))
			for z, t := range [2]float64{co * float64(v), si * float64(v)} {
				somme[2*j+z] += t - f[2*j+z]
				f[2*j+z] = t
			}
		}
		r[i] = somme[0]*somme[0]+somme[1]*somme[1] >= somme[2]*somme[2]+somme[3]*somme[3]
	}
	return r
}

var errBande = errors.New("bande illisible")

// lit relit une bande : un octet commence au passage de 1 à 0 et se lit au milieu de chaque bit.
func lit(e []bool) (m []asm.Morceau, lancement int, err error) {
	b := float64(frequence) / bauds // échantillons par bit
	i := frequence / 100            // le début de la porteuse, où la fenêtre n'est pas encore pleine
	suivant := func() (v int) {
		for i < len(e) && !e[i] {
			i++
		}
		for i < len(e) && e[i] {
			i++
		}
		a := func(k float64) bool { return e[i+int(k*b)] }
		if float64(i)+11*b >= float64(len(e)) || a(.5) || !a(9.5) {
			err = errBande
			return 0
		}
		for k := 0; k < 8; k++ {
			if a(1.5 + float64(k)) {
				v |= 1 << k
			}
		}
		i += int(9.5 * b)
		return v
	}
	mot := func() int { h := suivant(); return h<<8 | suivant() }
	for suite := 1; suite != 0 && err == nil; suite = suivant() {
		d, f := mot(), mot()
		lancement = mot()
		x := asm.Morceau{Adresse: d}
		for ; d < f && err == nil; d++ {
			x.Octets = append(x.Octets, byte(suivant()))
		}
		m = append(m, x)
	}
	return m, lancement, err
}
