// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"
)

// Le cube d'essai : huit coins à ±60, dans un ordre fixe partagé par le modèle et le calcul de référence.
var cubeCoins = [8][3]int{
	{60, 60, 60}, {60, 60, -60}, {60, -60, 60}, {60, -60, -60},
	{-60, 60, 60}, {-60, 60, -60}, {-60, -60, 60}, {-60, -60, -60},
}

const cubeFil = `objet cube
point a 60 60 60
point b 60 60 -60
point c 60 -60 60
point d 60 -60 -60
point e -60 60 60
point f -60 60 -60
point g -60 -60 60
point h -60 -60 -60
trait a b d c a e f h g c
trait b f
trait d h
trait e g
`

// projRef : projette exactement un point du modèle (px, py, pz) pour une pose, comme objet3d.inc le vise.
// Angles sur 256 par tour ; lacet a, tangage t, roulis r ; lignes de la matrice = axes du modèle.
func projRef(a, t, r int, dist, cote, haut float64, px, py, pz float64) (float64, float64) {
	rad := func(q int) float64 { return float64(q) * 2 * math.Pi / 256 }
	ca, sa := math.Cos(rad(a)), math.Sin(rad(a))
	ct, st := math.Cos(rad(t)), math.Sin(rad(t))
	cr, sr := math.Cos(rad(r)), math.Sin(rad(r))
	ligne := func(p, c, h float64) (float64, float64, float64) {
		p, h = p*ct-h*st, p*st+h*ct
		return p, c*cr - h*sr, c*sr + h*cr
	}
	dx, cx, hx := ligne(ca, sa, 0)
	dy, cy, hy := ligne(-sa, ca, 0)
	dz, cz, hz := ligne(0, 0, 1)
	d := px*dx + py*dy + pz*dz + dist
	c := px*cx + py*cy + pz*cz + cote
	h := px*hx + py*hy + pz*hz + haut
	return 128 + 256*c/d, 128 + 256*h/d
}

// TestObjet3dProjection : le chemin rapide (o3_matrice3, o3_produits, o3_points) projette chaque coin du cube
// là où le calcul exact le veut, à 4 points près, sur des poses au hasard gardées bien devant le plan proche.
func TestObjet3dProjection(t *testing.T) {
	t.Parallel()
	h := hasard(9)
	const n, base = 36, 0xC700
	type pose struct{ a, tg, r, dist, cote, haut int }
	var poses []pose
	for range n {
		poses = append(poses, pose{
			a: h.IntN(256), tg: h.IntN(256), r: h.IntN(256),
			dist: 400 + h.IntN(1600), cote: h.IntN(401) - 200, haut: h.IntN(401) - 200,
		})
	}
	var prog strings.Builder
	prog.WriteString("        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n        LDD #0\n        STD clip_ymin\n        LDX #cube_d\n        STX o3_modele\n        LDA #BLANC\n        STA o3_teinte\n")
	prog.WriteString("        LDX #poses\n        LDY #$" + fmt.Sprintf("%04X", base) + "\n        LDB #" + fmt.Sprint(n) + "\n")
	prog.WriteString(`boucle  LDA ,X
        STA obj
        LDA 1,X
        STA obj+1
        LDD 3,X
        STD obj+2
        LDD 5,X
        STD obj+4
        LDD 7,X
        STD obj+6
        STY o3_sortie
        PSHS X,Y,B
        LDU #obj
        LDA 2,X
        JSR o3_matrice3
        JSR o3_produits
        LDU #obj
        JSR o3_points
        PULS X,Y,B
        LEAX 9,X
        LEAY 32,Y
        DECB
        LBNE boucle
spin    BRA spin
poses
`)
	for _, p := range poses {
		fmt.Fprintf(&prog, "        FCB %d,%d,%d\n        FDB %d,%d,%d\n", p.a&255, p.r&255, p.tg&255, p.dist, p.cote&0xFFFF, p.haut&0xFFFF)
	}
	// l'objet : angle, roulis (octets), distance, côté, hauteur (mots), puis 10 octets libres/centre
	prog.WriteString("obj     FCB 0,0\n        FDB 0,0,0\n        RMB 10\n")
	prog.WriteString(inclus("dessins", "objet3d", "math", "trig", "view", "clip", "gfx", "outils"))

	p := avecSource(t, "asm", prog.String(), "cube.fil", cubeFil)
	var ordres []string
	ordres = append(ordres, "300")
	for i := range n {
		for j := range 8 {
			a := base + 32*i + 4*j
			ordres = append(ordres, fmt.Sprintf("m:%X", a), fmt.Sprintf("m:%X", a+1), fmt.Sprintf("m:%X", a+2), fmt.Sprintf("m:%X", a+3))
		}
	}
	lus := cartoucheT(t, p, ordres...)
	if len(lus) != n*8*4 {
		t.Fatalf("lu %d octets, %d attendus", len(lus), n*8*4)
	}
	mot := func(hi, lo int) int {
		v := hi<<8 | lo
		if v >= 1<<15 {
			v -= 1 << 16
		}
		return v
	}
	pire := 0.0
	for i, ps := range poses {
		for j, pt := range cubeCoins {
			b := 4 * (8*i + j)
			x, y := mot(lus[b], lus[b+1]), mot(lus[b+2], lus[b+3])
			rx, ry := projRef(ps.a, ps.tg, ps.r, float64(ps.dist), float64(ps.cote), float64(ps.haut), float64(pt[0]), float64(pt[1]), float64(pt[2]))
			ex, ey := math.Abs(float64(x)-rx), math.Abs(float64(y)-ry)
			pire = math.Max(pire, math.Max(ex, ey))
			if ex > 4 || ey > 4 {
				t.Errorf("pose %d %v, coin %d %v : projeté (%d,%d), exact (%.1f,%.1f), écart (%.1f,%.1f)", i, ps, j, pt, x, y, rx, ry, ex, ey)
			}
		}
	}
	t.Logf("écart au calcul exact : %.1f point au plus", pire)
}

// TestObjet3dEcran : bout en bout — o3_matrice3 puis o3_dessine tracent le cube ; chaque coin projeté
// allume un point à l'écran (le tracé direct de dl_line allume ses extrémités), et le vide reste noir.
func TestObjet3dEcran(t *testing.T) {
	t.Parallel()
	const a, tg, r, dist, cote, haut = 20, 8, 24, 700, 20, -10
	src := "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n        JSR clip_init\n" +
		"        LDX #cube_d\n        STX o3_modele\n        LDX #$C700\n        STX o3_sortie\n        LDA #BLANC\n        STA o3_teinte\n" +
		fmt.Sprintf("        LDU #obj\n        LDA #%d\n        JSR o3_matrice3\n        JSR o3_dessine\nspin    BRA spin\n", tg) +
		fmt.Sprintf("obj     FCB %d,%d\n        FDB %d,%d,%d\n        RMB 10\n", a, r, dist, cote&0xFFFF, haut&0xFFFF) +
		inclus("dessins", "objet3d", "math", "trig", "view", "clip", "gfx", "outils")
	p := avecSource(t, "asm", src, "cube.fil", cubeFil)
	e := ecranT(t, p)
	pix := func(x, y int) byte {
		if x < 0 || x > 255 || y < 0 || y > 255 {
			return '.'
		}
		return e[255-y][x]
	}
	// un point allumé à moins d'un pixel du coin projeté (arrondi)
	allumeAuCoin := func(x, y int) bool {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if pix(x+dx, y+dy) == '0' {
					return true
				}
			}
		}
		return false
	}
	for j, pt := range cubeCoins {
		rx, ry := projRef(a, tg, r, dist, cote, haut, float64(pt[0]), float64(pt[1]), float64(pt[2]))
		if !allumeAuCoin(int(math.Round(rx)), int(math.Round(ry))) {
			t.Errorf("coin %d %v projeté (%.0f,%.0f) : aucun point allumé à côté", j, pt, rx, ry)
		}
	}
	if pix(128, 250) == '0' {
		t.Error("le haut de l'écran, loin du cube, devrait rester noir")
	}
}

// TestObjet3dForme : o3_forme agrandit un trait plat donné autour de (0,0) et le place autour d'un centre.
func TestObjet3dForme(t *testing.T) {
	t.Parallel()
	const cx, cy, taille = 128, 128, 16 // taille 16 = échelle 1 : un carré de demi-côté 8
	forme := "forme   FCB 4\n        FCB -8,-8,8,-8\n        FCB 8,-8,8,8\n        FCB 8,8,-8,8\n        FCB -8,8,-8,-8\n"
	src := "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n        JSR clip_init\n" +
		fmt.Sprintf("        LDA #BLANC\n        STA o3_teinte\n        LDD #%d\n        STD o3_fx\n        LDD #%d\n        STD o3_fy\n", cx, cy) +
		fmt.Sprintf("        LDU #forme\n        LDA #%d\n        JSR o3_forme\nspin    BRA spin\n", taille) +
		forme +
		inclus("dessins", "objet3d", "math", "trig", "view", "clip", "gfx", "outils")
	p := avecSource(t, "asm", src, "cube.fil", cubeFil)
	e := ecranT(t, p)
	pix := func(x, y int) byte {
		if x < 0 || x > 255 || y < 0 || y > 255 {
			return '.'
		}
		return e[255-y][x]
	}
	allume := func(x, y int) bool {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if pix(x+dx, y+dy) == '0' {
					return true
				}
			}
		}
		return false
	}
	for _, c := range [][2]int{{cx - 8, cy - 8}, {cx + 8, cy - 8}, {cx + 8, cy + 8}, {cx - 8, cy + 8}} {
		if !allume(c[0], c[1]) {
			t.Errorf("coin (%d,%d) du carré agrandi : rien d'allumé à côté", c[0], c[1])
		}
	}
	if pix(cx, 250) == '0' {
		t.Error("loin de la forme, l'écran devrait rester noir")
	}
}

// TestObjet3dDemo : l'exemple objet3d se construit et trace bien un objet en fil de fer à l'écran.
func TestObjet3dDemo(t *testing.T) {
	t.Parallel()
	e := ecranT(t, copieExemple(t, "objet3d"), "70") // l'objet s'est approché : bien visible
	blancs := 0
	for _, l := range e {
		blancs += strings.Count(l, "0") + strings.Count(l, "1") // blanc ou jaune
	}
	// un fil de fer : assez de points pour un objet, loin de l'écran entier
	if blancs < 30 || blancs > 20000 {
		t.Errorf("%d points allumés : ni un objet en fil de fer, ni un écran plein attendu", blancs)
	}
}

// TestModeleFil : le compilateur de modèles fil de fer — tables justes et fautes refusées, sans émulateur.
func TestModeleFil(t *testing.T) {
	t.Parallel()
	_, rangs, total := produits(cubeCoins[:])
	if total != 7 {
		t.Errorf("total des produits = %d, 7 attendu (1 + 2 par valeur, une valeur par axe)", total)
	}
	if rangs[0] != [3]int{1, 3, 5} || rangs[7] != [3]int{2, 4, 6} {
		t.Errorf("rangs coins = %v (coin 0) et %v (coin 7)", rangs[0], rangs[7])
	}
	tr := listeTrace([][]int{{0, 1, 2}, {3, 4}})
	if want := []byte{0, 1, 4, 8, 13, 16, 255}; fmt.Sprint(tr) != fmt.Sprint(want) {
		t.Errorf("liste de tracé %v, %v attendu", tr, want)
	}
	if _, _, err := ecritModele("x", [][3]int{{300, 0, 0}}, nil); err == nil {
		t.Error("coordonnée de plus de 255 acceptée")
	}
	if _, _, err := ecritModele("x", nil, nil); err == nil {
		t.Error("objet sans point accepté")
	}
	if _, _, err := ecritModele("x", make([][3]int, 64), nil); err == nil {
		t.Error("objet de 64 points accepté")
	}
	for _, mauvais := range []string{
		"point a 1 2 3",                         // pas d'objet ouvert
		"objet x\npoint a 1 2",                  // coordonnée manquante
		"objet x\ntrait a b",                    // points inconnus
		"objet x\npoint a 1 2 3\npoint a 4 5 6", // nom de point répété
		"objet x\npoint a 1 2 3\ntrait a b",     // trait vers un point inconnu
	} {
		f := filepath.Join(t.TempDir(), "m.fil")
		met(t, f, mauvais)
		if _, err := litModeles(f); err == nil {
			t.Errorf("modèle fautif accepté : %q", mauvais)
		}
	}
}
