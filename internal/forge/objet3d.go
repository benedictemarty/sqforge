// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Un modèle fil de fer : dessins/*.fil, compilé vers les tables de objet3d.inc (voir le manuel et l'ADR 0007).
//   objet NOM          ouvre un objet : étiquettes NOM_d (à poser dans o3_modele), NOM_v, NOM_r, NOM_l
//   point NOM X Y Z    X vers l'avant, Y de côté, Z vers le haut ; entiers de -255 à 255
//   trait POINT POINT… ligne brisée reliant des points déjà nommés
// La forge réserve une fois o3_prod (assez grand pour le plus gros objet) et définit O3_POINTS.

var reNomModele = re(`^` + nomDessin + `$`)

type modeleFil struct {
	nom    string // NOM ; l'étiquette publique est NOM_d
	source string // les tables assembleur
	points int    // nombre de points (pour O3_POINTS)
	prod   int    // rangs de la table des produits (pour o3_prod)
}

// produits rend, par axe, les valeurs absolues distinctes (hors 0) triées ; le rang de chaque coordonnée dans
// la table des produits (rang 0 = zéro, puis +v et -v pour chaque valeur, axes x, y, z à la suite) ; et le total.
func produits(points [][3]int) (axes [3][]int, rangs [][3]int, total int) {
	var dicts [3]map[int]int
	total = 1
	for a := range 3 {
		vus := map[int]bool{}
		for _, p := range points {
			if v := p[a]; v != 0 {
				vus[abs(v)] = true
			}
		}
		axes[a] = slices.Sorted(clefs(vus))
		d := map[int]int{0: 0}
		for _, v := range axes[a] {
			d[v], d[-v] = total, total+1
			total += 2
		}
		dicts[a] = d
	}
	rangs = make([][3]int, len(points))
	for i, p := range points {
		rangs[i] = [3]int{dicts[0][p[0]], dicts[1][p[1]], dicts[2][p[2]]}
	}
	return
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// clefs rend les clés d'un ensemble, pour slices.Sorted.
func clefs(m map[int]bool) func(func(int) bool) {
	return func(yield func(int) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// listeTrace : octets de tracé, point × 4 ; bit 0 = déplacement sans tracer (début d'une ligne brisée).
// 0 en tête (sauté par o3_liste et o3_proche), 255 à la fin.
func listeTrace(lignes [][]int) []byte {
	r := []byte{0}
	for _, l := range lignes {
		for k, i := range l {
			b := i * 4
			if k == 0 {
				b++
			}
			r = append(r, byte(b))
		}
	}
	return append(r, 255)
}

// ecritModele rend le descripteur, les valeurs, les adresses de produits des points et la liste de tracé.
func ecritModele(nom string, points [][3]int, trace []byte) (string, int, error) {
	axes, rangs, total := produits(points)
	grand := 0
	for _, v := range axes {
		for _, c := range v {
			grand = max(grand, c)
		}
	}
	if grand > 255 {
		return "", 0, faute("%s : coordonnée de plus de 255", nom)
	}
	if len(points) < 1 || len(points) > 63 {
		return "", 0, faute("%s : %d points, de 1 à 63 permis", nom, len(points))
	}
	carre := 0
	for _, p := range points {
		carre = max(carre, p[0]*p[0]+p[1]*p[1]+p[2]*p[2])
	}
	// marge latérale : rayon de la sphère englobante / cos(demi-angle de vue), tan = 1/2
	marge := int(math.Sqrt(float64(carre))*math.Sqrt(1.25)) + 2
	var b strings.Builder
	fmt.Fprintf(&b, "\n%s_d FDB %s_v,%s_r,%s_l\n        FCB %d\n        FDB %d\n%s_v\n", nom, nom, nom, nom, len(points), marge, nom)
	for _, v := range axes {
		b.WriteString("        FCB " + virgules(append([]int{len(v)}, v...)) + "\n")
	}
	fmt.Fprintf(&b, "%s_r\n", nom)
	for _, q := range rangs {
		fmt.Fprintf(&b, "        FDB o3_prod+%d,o3_prod+%d,o3_prod+%d\n", 6*q[0], 6*q[1], 6*q[2])
	}
	fmt.Fprintf(&b, "%s_l\n%s", nom, fcb(trace))
	return b.String(), total, nil
}

// virgules : des entiers joints par des virgules.
func virgules(v []int) string {
	s := make([]string, len(v))
	for i, x := range v {
		s[i] = strconv.Itoa(x)
	}
	return strings.Join(s, ",")
}

// litModeles lit un dessins/*.fil et rend un modèle par « objet ».
func litModeles(f string) ([]modeleFil, error) {
	montre := filepath.Base(f)
	lg, err := utiles(f, true)
	if err != nil {
		return nil, err
	}
	type objet struct {
		nom    string
		rang   map[string]int
		points [][3]int
		lignes [][]int
	}
	var objets []*objet
	var cur *objet
	entier := func(s string) (int, bool) {
		v, err := strconv.Atoi(s)
		return v, err == nil
	}
	for _, x := range lg {
		c := strings.Fields(x.t)
		switch {
		case c[0] == "objet" && len(c) == 2 && reNomModele.MatchString(c[1]):
			cur = &objet{nom: c[1], rang: map[string]int{}}
			objets = append(objets, cur)
		case c[0] == "point" && len(c) == 5 && cur != nil:
			vx, ox := entier(c[2])
			vy, oy := entier(c[3])
			vz, oz := entier(c[4])
			if _, vu := cur.rang[c[1]]; vu || !ox || !oy || !oz {
				return nil, faute("%s:%d : « point NOM X Y Z » (nom nouveau, entiers) attendu", montre, x.n)
			}
			cur.rang[c[1]] = len(cur.points)
			cur.points = append(cur.points, [3]int{vx, vy, vz})
		case c[0] == "trait" && len(c) >= 3 && cur != nil:
			var l []int
			for _, nom := range c[1:] {
				i, vu := cur.rang[nom]
				if !vu {
					return nil, faute("%s:%d : point « %s » inconnu", montre, x.n, nom)
				}
				l = append(l, i)
			}
			cur.lignes = append(cur.lignes, l)
		default:
			return nil, faute("%s:%d : « %s » non compris", montre, x.n, x.t)
		}
	}
	if len(objets) == 0 {
		return nil, faute("%s : aucun objet", montre)
	}
	var r []modeleFil
	for _, o := range objets {
		src, total, err := ecritModele(o.nom, o.points, listeTrace(o.lignes))
		if err != nil {
			return nil, err
		}
		r = append(r, modeleFil{o.nom, src, len(o.points), total})
	}
	return r, nil
}
