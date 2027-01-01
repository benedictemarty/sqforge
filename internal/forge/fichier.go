// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/benedictemarty/sqforge/internal/disque"
)

// Fichiers de données de la disquette : dessins/*.dat. Ils sont en tête, avant le programme : leur place est connue avant de le compiler.

type donnee struct {
	nom    string
	octets []byte
	// place sur la disquette
	piste, secteur int
}

func (d donnee) surDisque() string { return strings.ToUpper(d.nom) + ".DAT" }

func nomsDe(l []donnee) []string {
	var r []string
	for _, x := range l {
		r = append(r, x.nom)
	}
	return r
}

var (
	reFichier = re(`^fichier ([A-Za-z][A-Za-z0-9]{0,7})$`)
	reDonnee  = re(`^(octets|mots|texte|place)\s+(.*)$`)
)

const fichierMax = 48000 // ce qu'un programme peut espérer tenir en mémoire

// litFichier : « fichier NOM », puis des lignes « octets 1,2,$FF », « mots 5000,-1 », « texte "AAA" » et « place 100 ».
func litFichier(f string) (string, []byte, error) {
	montre := filepath.Base(f)
	t, err := utiles(f, false)
	if err != nil {
		return "", nil, err
	}
	var m []string
	if t != nil {
		m = reFichier.FindStringSubmatch(t[0].t)
	}
	if m == nil {
		return "", nil, faute("%s : première ligne « fichier NOM » attendue, huit lettres ou chiffres au plus", montre)
	}
	nom := m[1]
	var o []byte
	for _, x := range t[1:] {
		non := func(s string, v ...any) (string, []byte, error) {
			return "", nil, faute("%s:%d : %s", montre, x.n, fmt.Sprintf(s, v...))
		}
		m := reDonnee.FindStringSubmatch(x.t)
		if m == nil {
			return non("« octets », « mots », « texte » ou « place » attendu")
		}
		switch m[1] {
		case "texte":
			s := m[2]
			if len(s) < 2 || s[0] != '"' || s[len(s)-1] != '"' || strings.ContainsFunc(s, func(c rune) bool { return c < ' ' || c > '~' }) {
				return non("texte entre guillemets attendu, sans accents")
			}
			o = append(o, s[1:len(s)-1]...)
		case "place":
			n := nombre(m[2])
			if !reEntier.MatchString(m[2]) || n < 1 || n > fichierMax {
				return non("place : un nombre d'octets, de 1 à %d", fichierMax)
			}
			o = append(o, make([]byte, n)...)
		default:
			haut := 255
			if m[1] == "mots" {
				haut = 65535
			}
			for _, s := range strings.Split(m[2], ",") {
				s = strings.TrimSpace(s)
				h, hexa := strings.CutPrefix(s, "$")
				v, err := strconv.ParseInt(h, map[bool]int{false: 10, true: 16}[hexa], 32)
				if err != nil || hexa && v < 0 || int(v) > haut || int(v) < -(haut+1)/2 {
					return non("« %s » : de %d à %d, ou en hexadécimal comme $FF", s, -(haut+1)/2, haut)
				}
				if haut == 255 {
					o = append(o, byte(v))
				} else {
					o = binary.BigEndian.AppendUint16(o, uint16(v))
				}
			}
		}
		if len(o) > fichierMax {
			return non("fichier trop gros : %d octets au plus", fichierMax)
		}
	}
	if o == nil {
		return "", nil, faute("%s : fichier vide ; « place 100 » réserve cent octets", montre)
	}
	return nom, o, nil
}

// litFichiers lit ceux du projet, et donne au programme leur place et de quoi reconnaître sa disquette.
func (d *Dessins) litFichiers(p *Projet) error {
	disquette := disque.Cree("", time.Time{})
	sur := map[string]bool{}
	signe := crc32.NewIEEE()
	for _, f := range p.dessins(".dat") {
		nom, o, err := litFichier(f)
		if err != nil {
			return err
		}
		x := donnee{nom: nom, octets: o}
		if sur[x.surDisque()] {
			return faute("dessins : deux fichiers s'appelleraient %s sur la disquette", x.surDisque())
		}
		sur[x.surDisque()] = true
		if err := disquette.Ajoute(x.surDisque(), o); err != nil {
			return Erreur(err.Error())
		}
		x.piste, x.secteur, _ = disquette.Debut(x.surDisque())
		d.fichiers = append(d.fichiers, x)
		fmt.Fprintf(&d.source, "%s\n        FCB %d,%d\n        FDB %d\n", nom, x.piste, x.secteur, len(o))
		fmt.Fprintf(signe, "%s %d\n", x.surDisque(), len(o))
	}
	if d.fichiers == nil {
		return nil
	}
	d.volume = int(signe.Sum32()&0x7FFF) + 2
	id := make([]byte, 11)
	copy(id, p.Nom)
	fmt.Fprintf(&d.source, "fic_id\n%s        FDB %d\n", fcb(id), d.volume)
	return nil
}

// acces rend les routines de la disquette, s'il en faut.
func (d *Dessins) acces() string {
	if d.fichiers == nil {
		return ""
	}
	return inclus("fichiers")
}

// range_ met les fichiers sur la disquette, à la place annoncée au programme.
func (d *Dessins) range_(x *disque.Disquette) error {
	if d.fichiers != nil {
		x.Numerote(d.volume)
	}
	for _, f := range d.fichiers {
		if err := x.Ajoute(f.surDisque(), f.octets); err != nil {
			return Erreur(err.Error())
		}
		if p, s, _ := x.Debut(f.surDisque()); p != f.piste || s != f.secteur {
			return fmt.Errorf("%s : place %d,%d au lieu de %d,%d", f.nom, p, s, f.piste, f.secteur)
		}
	}
	return nil
}
