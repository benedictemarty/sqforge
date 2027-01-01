// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// Musiques (.mus) et bruitages (.son), vers les octets lus par biblio/asm/musique.inc.

var (
	notes = []string{"C-", "C#", "D-", "D#", "E-", "F-", "F#", "G-", "G#", "A-", "A#", "B-"}

	reMusique    = re(`^musique (` + nomDessin + `) (\d+)$`)
	reCase       = re(`^([A-G][-#])([1-8])([A-Za-z0-9])$`)
	reInstrument = re(`^instrument ([A-Za-z0-9]) ([A-Za-z]\w{0,23}) ([0-9A-F]{1,64})(?: bruit (\d+)( seul)?)?(?: arpege((?: \d+){1,16}))?$`)
	reEffet      = re(`^effet (` + nomDessin + `)$`)
	reBattement  = re(`^(\d+) (\d+)(?: (\d+))?$`)
)

type instrument struct {
	signe  string
	octets []byte
	haut   int // plus haut demi-ton de l'arpège
}

// litInstrument : « instrument SIGNE NOM VOLUMES [bruit N [seul]] [arpege A B ...] » ; nil s'il est incorrect.
func litInstrument(x string) *instrument {
	m := reInstrument.FindStringSubmatch(x)
	if m == nil {
		return nil
	}
	bruit, arpege := nombre(m[4]), []byte{0}
	if m[6] != "" {
		arpege = nil
		for _, k := range strings.Fields(m[6]) {
			arpege = append(arpege, byte(min(nombre(k), 255)))
		}
	}
	i := &instrument{signe: m[1], haut: int(slices.Max(arpege))}
	if bruit > 31 || bruit == 0 && m[4] != "" || i.haut > 24 {
		return nil
	}
	if m[5] != "" {
		bruit |= 128
	}
	i.octets = append([]byte{byte(bruit), byte(len(arpege))}, arpege...)
	i.octets = append(i.octets, byte(len(m[3])))
	for _, c := range m[3] {
		i.octets = append(i.octets, byte(strings.IndexRune("0123456789ABCDEF", c)))
	}
	return i
}

// litMusique rend le nom et le source assembleur.
func litMusique(f string) (string, string, error) {
	montre := filepath.Base(f)
	t, err := utiles(f, true)
	if err != nil {
		return "", "", err
	}
	var m []string
	if t != nil {
		m = reMusique.FindStringSubmatch(t[0].t)
	}
	if m == nil || nombre(m[2]) < 1 || nombre(m[2]) > 255 {
		return "", "", faute("%s : première ligne « musique NOM BATTEMENTS » attendue, avec 1 à 255 battements par pas", montre)
	}
	nom, battements := m[1], m[2]
	var instruments []*instrument
	var pas [][]byte
	trouve := func(signe string) int {
		return slices.IndexFunc(instruments, func(i *instrument) bool { return i.signe == signe })
	}
	reprise := -1
	for _, x := range t[1:] {
		non := func(f string, v ...any) (string, string, error) {
			return "", "", faute("%s:%d : %s", montre, x.n, fmt.Sprintf(f, v...))
		}
		if strings.HasPrefix(x.t, "instrument") {
			i := litInstrument(x.t)
			switch {
			case i == nil:
				return non("« instrument SIGNE NOM VOLUMES [bruit 1 à 31 [seul]] [arpege 0 à 24 ...] » attendu")
			case trouve(i.signe) >= 0:
				return non("signe déjà pris")
			case len(instruments) == 60:
				return non("soixante instruments au plus")
			}
			instruments = append(instruments, i)
			continue
		}
		if x.t == "reprise" {
			if reprise >= 0 {
				return non("une seule reprise")
			}
			reprise = len(pas)
			continue
		}
		c := strings.Fields(x.t)
		if len(c) != 3 {
			return non("trois cases attendues, par exemple « C-4P .... ==== »")
		}
		var o []byte
		for _, k := range c {
			if k == "...." || k == "====" {
				o = append(o, k[0]&1) // rien : 0 ; coupure : 1
				continue
			}
			m, note := reCase.FindStringSubmatch(k), -1
			if m != nil {
				note = slices.Index(notes, m[1])
			}
			if note < 0 {
				return non("« %s » : note de C-1 à B-8, puis un instrument", k)
			}
			i := trouve(m[3])
			if i < 0 {
				return non("instrument « %s » inconnu", m[3])
			}
			if note += 12 * (nombre(m[2]) - 1); note+instruments[i].haut > 95 {
				return non("« %s » : trop aigu avec son arpège", k)
			}
			o = append(o, byte(2+note), byte(i))
		}
		pas = append(pas, o)
	}
	if pas == nil {
		return "", "", faute("%s : aucun pas", montre)
	}
	if reprise == len(pas) {
		return "", "", faute("%s : rien après la reprise", montre)
	}
	// les noms internes ne se voient pas du C : le point les attache au nom de la musique
	r, retour := len(pas), "0"
	if reprise >= 0 {
		r, retour = reprise, ".reprise"
	}
	var s strings.Builder
	fmt.Fprintf(&s, "%s\n        FCB %s\n        FDB .table,%s\n%s.reprise\n%s        FCB $FF\n.table\n", nom, battements, retour, fcb(suite(pas[:r])), fcb(suite(pas[r:])))
	for i := range instruments {
		fmt.Fprintf(&s, "        FDB .i%d\n", i)
	}
	for i, x := range instruments {
		fmt.Fprintf(&s, ".i%d\n%s", i, fcb(x.octets))
	}
	return nom, s.String(), nil
}

// suite met les pas bout à bout ; jusqu'à 127 pas vides de suite deviennent un octet, $7F + leur nombre.
func suite(pas [][]byte) []byte {
	var o []byte
	vides := 0
	for _, x := range pas {
		if string(x) != "\x00\x00\x00" {
			o = append(o, x...)
			vides = 0
			continue
		}
		if vides == 0 || vides == 127 {
			o = append(o, 0x7F)
			vides = 0
		}
		o[len(o)-1]++
		vides++
	}
	return o
}

type bruitage struct {
	nom, source string
}

// litBruitages : « effet NOM », puis une ligne par battement : période, volume, bruit facultatif.
func litBruitages(f string) ([]bruitage, error) {
	montre := filepath.Base(f)
	t, err := utiles(f, true)
	if err != nil {
		return nil, err
	}
	var noms []string
	var octets [][]byte
	for _, x := range t {
		if m := reEffet.FindStringSubmatch(x.t); m != nil {
			noms, octets = append(noms, m[1]), append(octets, nil)
			continue
		}
		m := reBattement.FindStringSubmatch(x.t)
		if m == nil || noms == nil || nombre(m[1]) > 4095 || nombre(m[2]) > 15 || nombre(m[3]) > 31 {
			return nil, faute("%s:%d : « effet NOM », ou « période (0 à 4095) volume (0 à 15) bruit (0 à 31) » attendu", montre, x.n)
		}
		p, k := nombre(m[1]), len(octets)-1
		octets[k] = append(octets[k], byte(nombre(m[2])<<4|p>>8), byte(p), byte(nombre(m[3])))
	}
	if noms == nil {
		return nil, faute("%s : aucun effet", montre)
	}
	var r []bruitage
	for i, nom := range noms {
		n := len(octets[i]) / 3
		if n < 1 || n > 255 {
			return nil, faute("%s : %s : de 1 à 255 battements", montre, nom)
		}
		r = append(r, bruitage{nom, nom + "\n" + fcb(append([]byte{byte(n)}, octets[i]...))})
	}
	return r, nil
}
