# SPDX-License-Identifier: EUPL-1.2
"""Bibliothèques : ce qui est tracé, point par point."""
import pytest

from conftest import RACINE, copie_projet, joue, lit_ppm
from forge import chaine, dessin, projet


def ecran(p, tmp, *ordres):
    f = tmp / 'e.ppm'
    s = chaine.construit(p, lambda t: None)
    joue('cartouche', s['cartouche'], *(ordres or [500]), f's:{f}')
    return lit_ppm(f)


def neuf(tmp, langage, source, image=None):
    p = projet.nouveau(tmp / 'P', langage)
    p.sources[0].write_text(source)
    if image:
        (p.dossier / 'dessins/im.img').write_text(f'image im {len(image[0])} {len(image)}\n' + '\n'.join(image) + '\n')
    return p


@pytest.fixture(scope='module')
def dessin_image():
    import random
    h = random.Random(3)
    return [''.join(h.choice('.0123456789ABCDE') * h.choice([1, 2, 20]) for _ in range(60))[:60] for _ in range(40)]


ATTENDU = {'asm': '        INCLUDE "depart.inc"\ndebut   JSR prepare\n        LDX #im\n        LDA #30\n        LDB #200\n        JSR image\nici     BRA ici\n'
                  '        INCLUDE "dessins.inc"\n        INCLUDE "image.inc"\n        INCLUDE "outils.inc"\n',
           'c': '#include "squale.h"\nint main(void) { prepare(); image(30, 200, im); for (;;) ; }\n',
           'basic': '10 HGR:COLOR 7:CLRG\n20 #IMAGE im,30,200\n30 GOTO 30\n'}


@pytest.mark.parametrize('langage', ATTENDU)
def test_image(tmp_path, langage, dessin_image):
    e = ecran(neuf(tmp_path, langage, ATTENDU[langage], dessin_image), tmp_path)
    assert [x[30:90] for x in e[55:95]] == [x.replace('.', '7') for x in dessin_image]
    assert sum(x.count('7') for x in e) == 65536 - sum(60 - x.count('.') - x.count('7') for x in dessin_image)


def test_image_plein_ecran(tmp_path):
    im = [f'{y % 7:X}' * 256 if y % 2 else '0' * 128 + '3' * 128 for y in range(256)]
    e = ecran(neuf(tmp_path, 'c', '#include "squale.h"\nint main(void) { prepare(); image(0, 255, im); for (;;) ; }\n', im), tmp_path)
    assert e == im


def test_c_formes(tmp_path):
    e = ecran(neuf(tmp_path, 'c', '''#include "squale.h"
int zero;
static octet faux[3];
int main(void)
{
    rect_t a = {10, 100, 8, 8}, b = {17, 93, 8, 8}, c = {18, 100, 8, 8};
    prepare();
    couleur(ROUGE); rectangle(20, 200, 10, 5);
    couleur(VERT); ligne(200, 10, 190, 30); ligne(0, 0, 255, 0);
    couleur(BLEU | SOMBRE); point(255, 255);
    couleur(JAUNE); if (collision(&a, &b)) point(1, 100);
    couleur(CYAN); if (collision(&a, &c)) point(2, 100);
    if (zero || faux[1]) point(3, 100);
    couleur(BLANC); nombre(100, 100, 65535);
    for (;;) ;
}
'''), tmp_path)
    assert [x[19:31] for x in e[54:61]] == ['7' * 12] + ['7' + '3' * 10 + '7'] * 5 + ['7' * 12]
    assert e[245][200] == e[225][190] == '5' and e[255] == '5' * 256
    assert e[0][255] == 'E'
    assert e[155][1] == '1' and e[155][2] == '7' and e[155][3] == '7'
    assert sum(x[100:130].count('0') for x in e[148:156]) > 40


def test_basic_mele(tmp_path):
    """Après un sprite, les tracés et le texte du BASIC gardent leur couleur et leur taille."""
    corps = '10 HGR:COLOR 7:CLRG\n15 COLOR 1\n{}20 PLOT 10,10 TO 50,10\n30 SYMBOL 10,50,"A",2,2\n40 SYMBOL 60,50,"B"\n50 GOTO 50\n'
    avec = ecran(neuf(tmp_path, 'basic', corps.format('16 #SPRITE balle,200,200\n17 #TRAME\n18 T=#TOUCHES\n')), tmp_path)
    (tmp_path / 'b').mkdir()
    sans = ecran(neuf(tmp_path / 'b', 'basic', corps.format('')), tmp_path)
    assert [x[:190] for x in avec] == [x[:190] for x in sans]
    assert sans[245][10:51] == '1' * 41 and avec[55][202:206] == '4444'


def test_basic_efface(tmp_path):
    e = ecran(neuf(tmp_path, 'basic', '10 HGR:COLOR 7:CLRG\n20 #SPRITE balle,200,200\n30 #EFFACE balle,200,200\n40 GOTO 40\n'), tmp_path)
    assert e == ['7' * 256] * 256


def test_exemple_cueille(tmp_path):
    """Une partie jouée : le panier bouge, la barre du temps s'use, puis la partie finit."""
    p = projet.Projet(copie_projet(RACINE / 'exemples/cueille', tmp_path / 'p'))
    s = chaine.construit(p, lambda t: None)
    a, b, c = (tmp_path / f'{i}.ppm' for i in 'abc')
    joue('cartouche', s['cartouche'], 200, '+e', 20, '-e', 30, f's:{a}', '+g', 40, '-g', 5, f's:{b}', 1800, f's:{c}')
    a, b, c = map(lit_ppm, (a, b, c))
    assert sum(x.count('3') for x in a) >= 25                              # la cerise
    gauche = [min(x.find('9') for x in e[20:] if '9' in x) for e in (a, b)]
    assert gauche[1] < gauche[0] - 20
    assert 0 < b[9].count('5') < a[9].count('5') <= 150
    assert c[9].count('5') == 0 and any('2' in x for x in c[115:130])


@pytest.mark.parametrize('nom', ['vitrine', 'etoiles'])
def test_exemples(tmp_path, nom):
    e = ecran(projet.Projet(copie_projet(RACINE / 'exemples' / nom, tmp_path / 'p')), tmp_path, 700)
    if nom == 'vitrine':
        mer = dessin.lit_image(RACINE / 'exemples/vitrine/dessins/mer.img')[1]
        assert [x[64:192] for x in e[25:97]] == [x.replace('.', '7') for x in mer]
    else:
        assert sum(c != '7' for x in e[60:200] for c in x[:190]) > 25       # les étoiles
        assert '0000000000000000' in e[229]                                 # l'aile du vaisseau
