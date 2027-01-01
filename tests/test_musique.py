# SPDX-License-Identifier: EUPL-1.2
"""Le joueur 6809 et celui de l'atelier écrivent les mêmes registres, battement par battement."""
import random
import shutil
import subprocess

import pytest

from conftest import RACINE, joue
from forge import basic, chaine, musique, projet
from forge.commun import Erreur

node = pytest.mark.skipif(not shutil.which('node'), reason='node absent')


def air(h, pas=40):
    """Un air au hasard : silences longs, coupures, arpèges, bruits."""
    ins = ''
    for s in 'PBTX':
        b = h.choice(['', f' bruit {h.randint(1, 31)}', f' bruit {h.randint(1, 31)} seul'])
        a = h.choice(['', ' arpege ' + ' '.join(str(h.randint(0, 12)) for _ in range(h.randint(1, 6)))])
        ins += f'instrument {s} i{s} ' + ''.join(h.choice('0123456789ABCDEF') for _ in range(h.choice([1, 2, 9, 30]))) + b + a + '\n'

    def case():
        x = h.random()
        return '....' if x < .5 else '====' if x < .6 else h.choice(musique.NOTES) + str(h.randint(1, 7)) + h.choice('PBTX')
    lignes = []
    while len(lignes) < pas:
        lignes += ['.... .... ....'] * h.choice([1, 2, 130]) if h.random() < .08 else [' '.join(case() for _ in range(3))]
    if h.random() < .7:
        lignes.insert(h.randrange(len(lignes)), 'reprise')
    return f'musique air {h.randint(1, 4)}\n{ins}' + '\n'.join(lignes) + '\n'


def effets(h):
    return ''.join(f'effet e{k}\n' + ''.join(f'{h.choice([0, h.randint(1, 4095)])} {h.randint(0, 15)} {h.choice([0, h.randint(1, 31)])}\n' for _ in range(h.randint(1, 20))) for k in range(3))


def attendus(d, n, *quand, mus=True):
    r = subprocess.run(['node', RACINE / 'tests/registres.js', d / 'a.mus' if mus else '-', d / 'b.son', str(n), *quand], capture_output=True, text=True, check=True)
    return [list(map(int, x.split())) for x in r.stdout.splitlines()]


def compare(sortie, modele):
    """Les deux suites, départ calé sur le premier battement ; les registres jamais écrits ne comptent pas."""
    reel = [sortie[i:i + 11] for i in range(0, len(sortie), 11)]
    for debut in range(len(reel) - len(modele) + 1):
        if reel[debut:debut + len(modele)] == modele:
            return True
    d = next((i for i, x in enumerate(reel) if x != reel[0]), 0)
    for k, (a, b) in enumerate(zip(reel[d:], modele)):
        assert a == b, f'battement {k} (à peu près)'
    return False


SOURCE = '''#include "squale.h"
int main(void)
{
    mot k;
    octet r;
    prepare();
    for (r = 0; r < 7; ++r) son(r, 0);
    for (k = 0; k < 150; ++k) trame();
    %s
    for (k = 0; ; ++k) {
        %s
        trame();
    }
}
'''


@node
@pytest.mark.parametrize('graine', range(6))
def test_registres(tmp_path, graine):
    h = random.Random(graine)
    p = projet.nouveau(tmp_path / 'P', 'c')
    d = p.dossier / 'dessins'
    (d / 'a.mus').write_text(air(h))
    (d / 'b.son').write_text(effets(h))
    mus = graine != 5
    quand = sorted((h.randrange(5, 380), h.randrange(3)) for _ in range(6))
    p.sources[0].write_text(SOURCE % ('musique(air);' if mus else '', ' '.join(f'if (k == {k}) bruitage(e{e});' for k, e in quand)))
    s = chaine.construit(p, lambda t: None)
    vu = joue('cartouche', s['cartouche'], 1, 'a:700')
    m = attendus(d, 400, *(f'{k}:{e}' for k, e in quand), mus=mus)
    assert compare(vu, m)


@node
def test_basic_et_asm(tmp_path):
    h = random.Random(77)
    a, e = air(h), effets(h)
    for l, src in (('basic', '10 #CADENCE 1:#MUSIQUE air\n20 #TRAME\n30 GOTO 20\n'),
                   ('asm', '        INCLUDE "depart.inc"\ndebut   JSR prepare\n        LDB #0\nzero    TFR B,A\n        PSHS B\n        CLRB\n        JSR son\n        PULS B\n        INCB\n        CMPB #7\n'
                           '        BNE zero\n        LDX #air\n        JSR musique\nboucle  JSR trame\n        JSR joue\n        BRA boucle\n'
                           '        INCLUDE "dessins.inc"\n        INCLUDE "sprites.inc"\n        INCLUDE "musique.inc"\n        INCLUDE "outils.inc"\n')):
        p = projet.nouveau(tmp_path / l, l)
        (p.dossier / 'dessins/a.mus').write_text(a)
        (p.dossier / 'dessins/b.son').write_text(e)
        p.sources[0].write_text(src)
        s = chaine.construit(p, lambda t: None)
        vu = joue('cartouche', s['cartouche'], 1, 'a:900')
        m = attendus(p.dossier / 'dessins', 250)
        if l == 'asm':
            assert compare(vu, m)
        else:                                                 # le BASIC peut mettre plus d'une image par tour : même suite d'états, durées à part
            def etats(x):
                return [r for i, r in enumerate(x) if not i or r != x[i - 1]]
            reel, voulu = etats([vu[i:i + 11] for i in range(0, len(vu), 11)]), etats(m)[3:40]
            sons = [[r[7:] for r in x] for x in (reel, voulu)]
            assert any(sons[0][i:i + len(voulu)] == sons[1] for i in range(len(reel)))


def test_cadence_et_silence(tmp_path):
    """Cadence 2 : deux fois plus vite. silence() arrête tout, puis note() marche comme avant."""
    fins = []
    for c in (1, 2):
        p = projet.nouveau(tmp_path / f'P{c}', 'c')
        (p.dossier / 'dessins/a.mus').write_text('musique air 50\ninstrument P p F\nC-4P .... ....\n==== .... ....\n')
        p.sources[0].write_text('#include "squale.h"\nint main(void) { prepare(); cadence(%d); musique(air); for (;;) trame(); }\n' % c)
        s = chaine.construit(p, lambda t: None)
        v = joue('cartouche', s['cartouche'], 1, 'a:300')[8::11]
        fins.append(v.count(15))
    assert fins == [50, 25]
    p.sources[0].write_text('#include "squale.h"\nint main(void) { octet k; prepare(); musique(air); for (k = 0; k < 9; ++k) trame(); silence(); note(500, 7); for (;;) trame(); }\n')
    s = chaine.construit(p, lambda t: None)
    r = joue('cartouche', s['cartouche'], 200, 'a:1')
    assert (r[:2], r[7:]) == ([500 & 255, 500 >> 8], [0x38, 7, 0, 0])


@pytest.mark.parametrize('x', ['', 'musique a 0\n', 'musique a 5\n', 'musique a 5\ninstrument P p F\n', 'musique a 5\nC-4P .... ....', 'musique a 5\ninstrument P p F\nC-9P .... ....',
                               'musique a 5\ninstrument P p G\n.... .... ....', 'musique a 5\ninstrument P p F\n.... ....', 'musique a 5\ninstrument P p F arpege 24\nB-8P .... ....',
                               'musique a 5\ninstrument P p F bruit 32\n.... .... ....', 'musique a 5\ninstrument P p F\nE#4P .... ....', 'musique a 5\ninstrument P p F\n.... .... ....\nreprise',
                               'musique a 5\ninstrument P p F\ninstrument P q F\n.... .... ....'])
def test_musique_refusee(tmp_path, x):
    (tmp_path / 'a.mus').write_text(x)
    with pytest.raises(Erreur):
        musique.lit_musique(tmp_path / 'a.mus')


@pytest.mark.parametrize('x', ['', '1 2', 'effet a', 'effet a\n4096 1', 'effet a\n1 16', 'effet a\n1 1 32', 'effet a\n' + '1 1\n' * 256])
def test_bruitage_refuse(tmp_path, x):
    (tmp_path / 'a.son').write_text(x)
    with pytest.raises(Erreur):
        musique.lit_bruitages(tmp_path / 'a.son')


def test_basic_sons():
    t = basic.traduit('#MUSIQUE air:#BRUITAGE b:#SILENCE:#CADENCE 3', [], [], musiques=['air'], effets=['a', 'b'])
    assert t[0][1] == '10 ZZ=USR(500):ZZ=USR(601):ZZ=USR(207):POKE 58864,3:ZZ=USR(208)'


def test_cout(tmp_path):
    """Le joueur laisse l'essentiel de l'image au jeu : trois voies, arpège et bruit."""
    p = projet.nouveau(tmp_path / 'P', 'asm')
    (p.dossier / 'dessins/a.mus').write_text('musique air 1\ninstrument P p FEDCBA98765432 bruit 9 arpege 0 4 7\nreprise\nC-4P E-7P G-7P\nD-7P F-7P A-7P\n')
    p.sources[0].write_text('        INCLUDE "depart.inc"\ndebut   JSR prepare\n        LDX #air\n        JSR musique\n        LDX #0\nencore  JSR joue\n        LEAX 1,X\n        STX $C300\n        BRA encore\n'
                            '        INCLUDE "dessins.inc"\n        INCLUDE "sprites.inc"\n        INCLUDE "musique.inc"\n        INCLUDE "outils.inc"\n')
    s = chaine.construit(p, lambda t: None)
    a, b, c, d = joue('cartouche', s['cartouche'], 50, 'm:C300', 'm:C301', 200, 'm:C300', 'm:C301')
    cycles = 200 * 17472 / ((c - a) * 256 + d - b)
    print(f'joue : {cycles:.0f} cycles')
    assert cycles < 17472 / 6
