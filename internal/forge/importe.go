// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reDouteux  = regexp.MustCompile(`[^A-Za-z0-9_]`)
	reNomExact = regexp.MustCompile(`^` + nomDessin + `$`)
)

// Importe convertit un PNG, un JPEG ou un GIF en .img ; le noir devient transparent si fond est vrai. Largeur et hauteur peuvent être nulles.
// Rend la taille de l'image, et celle qu'elle prendra dans le programme.
func Importe(source, sortie string, largeur, hauteur int, fond bool) (int, int, int, error) {
	non := func(f string, v ...any) (int, int, int, error) { return 0, 0, 0, faute(f, v...) }
	nom := reDouteux.ReplaceAllString(strings.TrimSuffix(filepath.Base(sortie), filepath.Ext(sortie)), "_")
	if !reNomExact.MatchString(nom) {
		return non("« %s » : nom incorrect, une lettre d'abord, 24 signes au plus", nom)
	}
	f, err := os.Open(source)
	if err != nil {
		return 0, 0, 0, err
	}
	defer f.Close()
	im, _, err := image.Decode(f)
	if err != nil {
		return non("%s : image PNG, JPEG ou GIF attendue (%v)", source, err)
	}
	l, h := im.Bounds().Dx(), im.Bounds().Dy()
	if l == 0 || h == 0 {
		return non("%s : image vide", source)
	}
	regle := func(a, b, c int) int { return max(1, int(math.RoundToEven(float64(a)*float64(b)/float64(c)))) }
	switch grand := max(l, h); {
	case largeur == 0 && hauteur == 0 && grand <= 256:
		largeur, hauteur = l, h
	case largeur == 0 && hauteur == 0:
		k := 256 / float64(grand)
		largeur, hauteur = max(1, int(math.RoundToEven(float64(l)*k))), max(1, int(math.RoundToEven(float64(h)*k)))
	case hauteur == 0:
		hauteur = regle(h, largeur, l)
	case largeur == 0:
		largeur = regle(l, hauteur, h)
	}
	if largeur < 1 || largeur > 256 || hauteur < 1 || hauteur > 256 {
		return non("256 points de côté au plus")
	}
	p := taille(im, largeur, hauteur)
	var t []string
	for y := 0; y < hauteur; y++ {
		x_ := make([]byte, largeur)
		for x := range x_ {
			x_[x] = proche(p.NRGBAAt(x, y), fond)
		}
		t = append(t, string(x_))
	}
	err = ecris(sortie, fmt.Sprintf("image %s %d %d\n%s\n", nom, largeur, hauteur, strings.Join(t, "\n")))
	return largeur, hauteur, len(codeImage(t)), err
}

// proche rend le signe de la couleur du Squale la plus proche.
func proche(c color.NRGBA, fond bool) byte {
	if c.A < 128 {
		return '.'
	}
	m, note := 0, math.MaxInt
	for i, x := range Couleurs {
		r, v, b := x[0]-int(c.R), x[1]-int(c.G), x[2]-int(c.B)
		if d := r*r + v*v + b*b; d < note {
			m, note = i, d
		}
	}
	if m == 7 && fond {
		return '.'
	}
	return signes[m]
}

// taille change les dimensions par convolution bicubique, en largeur puis en hauteur ; les couleurs pèsent selon leur opacité.
func taille(im image.Image, l, h int) *image.NRGBA {
	b := im.Bounds()
	s := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	if n, oui := im.(*image.NRGBA); oui {
		for y := 0; y < b.Dy(); y++ {
			copy(s.Pix[y*s.Stride:(y+1)*s.Stride], n.Pix[y*n.Stride:])
		}
	} else if _, oui := im.(*image.Paletted); oui { // draw perdrait la couleur des points peu opaques
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				s.Set(x, y, im.At(b.Min.X+x, b.Min.Y+y))
			}
		}
	} else {
		draw.Draw(s, s.Rect, im, b.Min, draw.Src)
	}
	if b.Dx() == l && b.Dy() == h {
		return s
	}
	for i := 0; i < len(s.Pix); i += 4 {
		for k := 0; k < 3; k++ {
			v := int(s.Pix[i+k])*int(s.Pix[i+3]) + 128
			s.Pix[i+k] = byte((v>>8 + v) >> 8)
		}
	}
	d := passe(passe(s.Pix, b.Dx(), b.Dy(), l, 4, 4*b.Dx()), b.Dy(), l, h, 4*l, 4)
	for i := 0; i < len(d); i += 4 {
		if a := int(d[i+3]); a > 0 && a < 255 {
			for k := 0; k < 3; k++ {
				d[i+k] = byte(min(255, 255*int(d[i+k])/a))
			}
		}
	}
	return &image.NRGBA{Pix: d, Stride: 4 * l, Rect: image.Rect(0, 0, l, h)}
}

// passe ramène « avant » points à « apres » sur un axe. pas : octets entre deux points de cet axe ; rang : entre deux des « autres » points.
func passe(s []byte, avant, autres, apres, pas, rang int) []byte {
	if avant == apres {
		return s
	}
	pasD, rangD := 4, 4*apres
	if pas != 4 {
		pasD, rangD = pas, 4
	}
	const precision = 22
	d := make([]byte, 4*apres*autres)
	echelle := float64(avant) / float64(apres)
	filtre := max(echelle, 1)
	for i := 0; i < apres; i++ {
		centre := (float64(i) + .5) * echelle
		debut, fin := max(int(centre-2*filtre+.5), 0), min(int(centre+2*filtre+.5), avant)
		poids, somme := make([]float64, fin-debut), 0.0
		for k := range poids {
			poids[k] = cubique((float64(k+debut) - centre + .5) / filtre)
			somme += poids[k]
		}
		entiers := make([]int, len(poids))
		for k, p := range poids {
			entiers[k] = int(math.Round(p / somme * (1 << precision)))
		}
		for j := 0; j < autres; j++ {
			for c := 0; c < 4; c++ {
				v := 1 << (precision - 1)
				for k, p := range entiers {
					v += p * int(s[(debut+k)*pas+j*rang+c])
				}
				d[i*pasD+j*rangD+c] = byte(min(max(v>>precision, 0), 255))
			}
		}
	}
	return d
}

func cubique(x float64) float64 {
	x = math.Abs(x)
	switch {
	case x < 1:
		return (1.5*x-2.5)*x*x + 1
	case x < 2:
		return ((-.5*x+2.5)*x-4)*x + 2
	}
	return 0
}
