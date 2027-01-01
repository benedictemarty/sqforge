// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/benedictemarty/sqforge/internal/asm"
)

// decodeImage : inverse de codeImage.
func decodeImage(o []byte) []string {
	h, l, i := int(o[0]), int(o[1])+1, 2
	if h == 0 {
		h = 256
	}
	r := make([]string, h)
	for y := range r {
		for len(r[y]) < l {
			c, n := o[i]>>4, int(o[i]&15)
			i++
			if n == 15 {
				n = int(o[i])
				i++
			}
			r[y] += strings.Repeat((signes + ".")[c:c+1], n+1)
		}
	}
	return r
}

func TestImageAllerRetour(t *testing.T) {
	h := hasard(1)
	for range 200 {
		x := lignesHasard(h, choix(h, 1, 15, 16, 17, 255, 256, entre(h, 1, 256)), choix(h, 1, 2, 30, 256), "."+signes, 1, 1, 3, 15, 16, 17, 256)
		if !slices.Equal(decodeImage(codeImage(x)), x) {
			t.Fatal(x)
		}
	}
}

func TestImageRefusee(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.img")
	for _, x := range []string{"", "image a 2 1\n..\n..", "image a 2 1\n.F", "image a 2 1\n...", "image 1a 1 1\n.", "image a 257 1\n" + strings.Repeat(".", 257), "image a 0 0", "image a 99999999999999999999 1\n."} {
		met(t, f, x)
		_, _, err := litImage(f)
		refuse(t, err, "a.img")
	}
}

func TestImporter(t *testing.T) {
	d := t.TempDir()
	png_ := func(nom string, im image.Image) string {
		var b bytes.Buffer
		verifieErr(t, png.Encode(&b, im))
		f := filepath.Join(d, nom)
		met(t, f, b.String())
		return f
	}
	im := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	for i := range 8 {
		im.Set(i%4, i/4, color.NRGBA{250, 10, 5, 255})
	}
	im.Set(0, 0, color.NRGBA{0, 0, 0, 255})
	im.Set(1, 0, color.NRGBA{})
	s, logo := png_("x.png", im), filepath.Join(d, "logo.img")
	for fond, voulu := range map[bool]string{true: "..33", false: "7.33"} {
		_, _, _, err := Importe(s, logo, 0, 0, fond)
		verifieErr(t, err)
		nom, l, err := litImage(logo)
		verifieErr(t, err)
		if nom != "logo" || !slices.Equal(l, []string{voulu, "3333"}) {
			t.Error(nom, l)
		}
	}
	grand := png_("g.png", image.NewRGBA(image.Rect(0, 0, 1000, 500)))
	for _, c := range [][4]int{{0, 0, 256, 128}, {100, 0, 100, 50}, {0, 100, 200, 100}, {30, 40, 30, 40}} {
		l, h, _, err := Importe(grand, logo, c[0], c[1], true)
		verifieErr(t, err)
		if l != c[2] || h != c[3] {
			t.Error(c, l, h)
		}
	}
	_, _, _, err := Importe(logo, logo, 0, 0, true)
	refuse(t, err, "PNG")
	_, _, _, err = Importe(s, filepath.Join(d, "1a.img"), 0, 0, true)
	refuse(t, err, "nom incorrect")
}

// Réduire garde les bords francs et les aplats : chaque moitié garde sa couleur.
func TestReduction(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 300, 200))
	for i := range 300 * 200 {
		c := color.NRGBA{255, 0, 0, 255}
		if i%300 >= 150 {
			c = color.NRGBA{0, 0, 255, 255}
		}
		im.Set(i%300, i/300, c)
	}
	p := taille(im, 30, 50)
	for i := range 30 * 50 {
		voulu := byte('3')
		if i%30 >= 15 {
			voulu = '6'
		}
		if s := proche(p.NRGBAAt(i%30, i/30), true); s != voulu {
			t.Fatalf("%d,%d : %c", i%30, i/30, s)
		}
	}
}

func suiteOctets(v byte, n int) []byte { return bytes.Repeat([]byte{v}, n) }

func TestFlex(t *testing.T) {
	p, err := nouveauProgramme(0x1234, asm.Morceau{Adresse: 0x4000, Octets: suiteOctets('b', 300)}, asm.Morceau{Adresse: 0x1000, Octets: suiteOctets('a', 2)})
	verifieErr(t, err)
	voulu := slices.Concat([]byte{2, 0x10, 0, 2, 'a', 'a', 2, 0x40, 0, 252}, suiteOctets('b', 252), []byte{2, 0x40, 252, 48}, suiteOctets('b', 48), []byte{0x16, 0x12, 0x34})
	if o := p.flex(); !bytes.Equal(o, voulu) {
		t.Errorf("% X", o)
	}
}

func TestProgrammeControle(t *testing.T) {
	m := func(a, n int) asm.Morceau { return asm.Morceau{Adresse: a, Octets: make([]byte, n)} }
	_, err := nouveauProgramme(0, m(0x1001, 1), m(0x1000, 2))
	refuse(t, err, "recouvrent")
	_, err = nouveauProgramme(0, m(0xE5FF, 2))
	refuse(t, err, "moniteur")
	p, _ := nouveauProgramme(0, m(0xC000, 0x101))
	refuse(t, p.evite(0xC100, 0xC1FF, "cartouche"), "cartouche")
	p, _ = nouveauProgramme(0, m(0xC000, 0x100))
	verifieErr(t, p.evite(0xC100, 0xC1FF, "cartouche"))
}

func traduitT(t *testing.T, texte string, d *Dessins) []string {
	t.Helper()
	l, err := traduit(texte, "main.bas", d, nil)
	verifieErr(t, err)
	var r []string
	for _, x := range l {
		r = append(r, fmt.Sprint(x.n, "|", x.t))
	}
	return r
}

func TestBasicTraduit(t *testing.T) {
	d := &Dessins{sprites: []string{"a", "b"}, images: []string{"i"}, cartes: []string{"c"}, musiques: []string{"air"}, effets: []string{"e", "f"}, tuiles: []definition{{"t_mur", 1}}}
	r := traduitT(t, "' note\n10 PRINT \"#SPRITE a,1,2\"\n#SPRITE b,X+F(1,2),Y:GOTO 10\n30 IF #TOUCHES=0 THEN #TRAME\n40 #EFFACE a,1,2\n50 #IMAGE i,(3),4\n60 PRINT #0,\"X\"", d)
	memes(t, r, []string{`2|10 PRINT "#SPRITE a,1,2"`, "3|20 POKE 58864,X+F(1,2):POKE 58865,Y:ZZ=USR(1):GOTO 10", "4|30 IF USR(201)=0 THEN ZZ=USR(200)",
		"5|40 POKE 58864,1:POKE 58865,2:ZZ=USR(100)", "6|50 POKE 58864,(3):POKE 58865,4:ZZ=USR(300)", `7|60 PRINT #0,"X"`})
	r = traduitT(t, "#CARTE c,0,255\n#GENRE G,X+1,Y\n#TUILE N%,X,Y\n#RETRACE X,Y,8,8\n#VUE 16,0\n#POSE t_mur,C,L\n#POSE N%,1,2\n#MUSIQUE air:#BRUITAGE f:#SILENCE:#CADENCE 3", d)
	memes(t, r, []string{"1|10 POKE 58864,0:POKE 58865,255:ZZ=USR(400)", "2|20 POKE 58864,X+1:POKE 58865,Y:G=USR(202)", "3|30 POKE 58864,X:POKE 58865,Y:N%=USR(203)",
		"4|40 POKE 58864,X:POKE 58865,Y:POKE 58866,8:POKE 58867,8:ZZ=USR(204)", "5|50 POKE 58864,16:POKE 58865,0:ZZ=USR(205)", "6|60 POKE 58864,C:POKE 58865,L:POKE 58866,1:ZZ=USR(206)",
		"7|70 POKE 58864,1:POKE 58865,2:POKE 58866,N%:ZZ=USR(206)", "8|80 ZZ=USR(500):ZZ=USR(601):ZZ=USR(207):POKE 58864,3:ZZ=USR(208)"})
}

func TestBasicRefuse(t *testing.T) {
	d := &Dessins{sprites: []string{"a"}}
	for texte, motif := range map[string]string{"10 #SPRITE z,1,2": "inconnu", "10 #SPRITE a,1": "attendu", "10 #BIDULE": "inconnu", "10 A\n10 B": "déjà", "20 A\n10 B": "après",
		"10 PRINT \"é\"": "caractère", "10 " + strings.Repeat("A", 240): "longue", "": "vide", "10": "ligne vide", "#VUE 1": "attendu", "#SILENCE 1": "attendu"} {
		_, err := traduit(texte, "main.bas", d, nil)
		refuse(t, err, motif)
	}
}

func TestBasicVerifie(t *testing.T) {
	image := embarque(biblioBasic + "/sqlbasic.bin")
	_, err := traduitParSQLBasic(image, []ligneBasic{{1, "10 PRINT 1:A=USR(3)"}, {2, "20 GOTO 10"}}, "main.bas")
	verifieErr(t, err)
	_, err = traduitParSQLBasic(image, []ligneBasic{{1, "10 PRINT 1"}, {7, `20 PRINT "A`}}, "main.bas")
	refuse(t, err, `main.bas:7 : erreur \d+`)
}

func TestBasicControle(t *testing.T) {
	for _, bon := range []string{`PRINT "A:B)";(1+2)*3:A$="(":B(1,2)=3`, "IF A>0 THEN 10 ELSE PRINT 1", "IF A THEN A=1 ELSE 10", "ON N% GOTO 10,20", "ON ERROR GOTO 0", "REM )( GOTO 99",
		"DATA A),(:PRINT 1", "GOTO FIN:LABEL FIN", "FORI=1TO10:NEXTI", "RESTORE 20:RESUME NEXT", "?1", "FOR I=1 TO 2 STEP .5", "if a then print 1", `EXECUTE "GOTO 99"`, `PRINT USING "##(";1`} {
		if f := controle([]ligneBasic{{1, "10 " + bon}, {2, "20 END"}}); f != nil {
			t.Error(bon, f)
		}
	}
	for faux, motif := range map[string]string{"PRNIT 1": "inconnue", "PRINT )(": "paren", "A=(1+2": "paren", "GOTO 99": "99", "IF A THEN 99": "99", "IF A THEN 10 ELSE 99": "99",
		"ON N GOSUB 10,99": "99", "PRINT 1:X": "inconnue", "ZZ@3": "inconnue", "A=": "inconnue"} {
		if f := controle([]ligneBasic{{1, "10 END"}, {5, "20 " + faux}}); len(f) != 1 || f[0].n != 5 || !strings.Contains(f[0].t, motif) {
			t.Error(faux, f)
		}
	}
}

func TestToml(t *testing.T) {
	m, err := lisToml("# note\r\nnom = \"A\\\"é\" # fin\n\nn=3\nv = true\nl = [ 'x', # un\n  \"y\",\n]\nvide=[]")
	verifieErr(t, err)
	if voulu := map[string]any{"nom": `A"é`, "n": 3, "v": true, "l": []string{"x", "y"}, "vide": []string{}}; !reflect.DeepEqual(m, voulu) {
		t.Errorf("%#v", m)
	}
	for _, x := range []string{"=", "a", "a=", "a=\"x", "a=\"x\\", "a=[", "a=[\"x\"", "a=[\"x\" \"y\"]", "a=[1]", "a=\"x\" b", "a=1\na=2", "[t]", "a=zut", "a=\"x\ny\""} {
		_, err := lisToml("\n" + x)
		refuse(t, err, `^sqforge.toml:[23] : `)
	}
}

func TestProjet(t *testing.T) {
	d := t.TempDir()
	for _, l := range Langages {
		p, err := Nouveau(filepath.Join(d, "P"+l), l)
		verifieErr(t, err)
		vrai(t, p.Nom, p.Nom == strings.ToUpper("P"+l))
	}
	for _, nom := range []string{"trop_long", "1A", "ABCDEFGHI"} {
		_, err := Nouveau(filepath.Join(d, nom), "asm")
		refuse(t, err, "une lettre")
	}
	_, err := Nouveau(filepath.Join(d, "Pasm"), "asm")
	refuse(t, err, "existe")
	_, err = Nouveau(filepath.Join(d, "X"), "perl")
	refuse(t, err, "langage")
	_, err = Ouvre(d)
	refuse(t, err, "pas un projet")
	for x, motif := range map[string]string{"nom=\"A\"\nlangage=\"x\"": "langage", "nom=\"A\"\nlangage=\"asm\"\nsupports=[\"clé\"]": "supports", "nom=\"A\"\nlangage=\"asm\"\nsupports=3": "supports", "nom=\"A\"\nlangage=\"asm\"\nsources=[\"../x\"]": "hors",
		"nom=\"A\"\nlangage=\"asm\"\nsources=\"src/main.asm\"": "sources", "nom=\"A B\"\nlangage=\"asm\"": "nom", "nom=3\nlangage=\"asm\"": "nom", "=": "sqforge", "nom=\"A\"\nlangage=\"asm\"\nsources=[\"src/non.asm\"]": "absent"} {
		met(t, filepath.Join(d, "Pasm/sqforge.toml"), x)
		_, err := Ouvre(filepath.Join(d, "Pasm"))
		refuse(t, err, motif)
	}
}

func TestTuilesEtCarte(t *testing.T) {
	til := "tuiles t 8\ntuile . vide 0\n" + strings.Repeat("........\n", 8) + "tuile # mur 1\n" + strings.Repeat("33333333\n", 8)
	f := filepath.Join(t.TempDir(), "a")
	met(t, f, til)
	j, err := litTuiles(f)
	verifieErr(t, err)
	vrai(t, "jeu lu", j.nom == "t" && j.cote == 8 && len(j.tuiles) == 2 && j.tuiles[1].signe == "#" && j.tuiles[1].nom == "mur" && j.tuiles[1].genre == 1)
	met(t, f, "carte c t 3 2\n.#.\n##.\n")
	c, err := litCarte(f, []*jeu{j})
	verifieErr(t, err)
	vrai(t, "carte lue", c.nom == "c" && c.largeur == 3 && c.hauteur == 2 && bytes.Equal(c.cases, []byte{0, 1, 0, 1, 1, 0}))
	for _, x := range []string{"carte c u 1 1\n.", "carte c t 2 1\n.", "carte c t 1 2\n.", "carte c t 1 1\nZ", "carte c t 1 1\né", "carte c t 0 1\n", ""} {
		met(t, f, x)
		_, err := litCarte(f, []*jeu{j})
		refuse(t, err, ".")
	}
	for _, x := range []string{"", "tuiles t 9", "tuiles t 8", til + til[11:], strings.Replace(til, "mur 1", "mur 256", 1), strings.Replace(til, "33333333", "3333333", 1), strings.Replace(til, "tuile #", "tuile ;", 1)} {
		met(t, f, x)
		_, err := litTuiles(f)
		refuse(t, err, ".")
	}
}

func TestNomsDeDessins(t *testing.T) {
	p := projetNeuf(t, "asm")
	for nom, motif := range map[string]string{"balle": "deux fois", "retrace": "réservé"} {
		met(t, filepath.Join(p.Dossier, "dessins/x.img"), "image "+nom+" 1 1\n3\n")
		_, err := prepare(p)
		refuse(t, err, motif)
	}
	verifieErr(t, os.WriteFile(filepath.Join(p.Dossier, "dessins/x.img"), []byte{0xFF}, 0o644))
	_, err := prepare(p)
	refuse(t, err, "UTF-8")
}
