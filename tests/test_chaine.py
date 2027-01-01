# SPDX-License-Identifier: EUPL-1.2
"""Chaque langage, par chaque support, dans l'émulateur : la balle est tracée au bon endroit et suit les touches."""
import os
from pathlib import Path

import pytest

from conftest import RACINE, joue, lit_ppm
from forge import chaine, projet
from forge.commun import Erreur, lance, outil

ATTENTE = {'cartouche': 400, 'cassette': 6000, 'disquette': 500}
ORIGINE = Path(os.environ.get('PHOSQUALE') or RACINE.parent / 'Phosquale') / 'roms/sqmon_2r1.bin'
BALLE = ['77444477', '74004447', '40044444', '40444444', '44444444', '4444444C', '744444C7', '7744CC77']


@pytest.fixture(scope='module', params=['asm', 'c', 'basic'])
def construit(request, tmp_path_factory):
    p = projet.nouveau(tmp_path_factory.mktemp('p') / request.param.upper(), request.param)
    return request.param, chaine.construit(p, lambda t: None)


def balle(ecran):
    for y in range(20, 249):
        x = ecran[y].find('77444477')
        while x >= 0:
            if [ecran[y + i][x:x + 8] for i in range(8)] == BALLE:
                return x, 255 - y
            x = ecran[y].find('77444477', x + 1)
    return None


@pytest.mark.parametrize('moniteur', ['libre', 'origine'])
@pytest.mark.parametrize('support', projet.SUPPORTS)
def test_support(construit, support, moniteur, tmp_path):
    langage, sorties = construit
    if moniteur == 'origine' and not ORIGINE.exists():
        pytest.skip('moniteur d\'origine absent')
    f, g, h = (tmp_path / f'{i}.ppm' for i in 'abc')
    n = ATTENTE[support] * (3 if (support, langage) == ('cassette', 'basic') else 1)
    debut = ['50', 'k:e'] if support == 'cassette' else []
    joue(support, sorties[support], *debut, n, f's:{f}', '+d', 60, '-d', 20, f's:{g}', '+h', 60, '-h', 20, f's:{h}', moniteur='libre' if moniteur == 'libre' else ORIGINE)
    a, b, c = (balle(lit_ppm(x)) for x in (f, g, h))
    assert a == (124, 130)
    assert b and b[0] > a[0] + 10 and b[1] == a[1]
    assert c and c[1] > b[1] + 10 and c[0] == b[0]


def test_disquette_saine(construit):
    _, s = construit
    lance(outil('disque'), 'controler', s['disquette'])
    assert construit[0].upper() + '.CMD' in lance(outil('disque'), 'lister', s['disquette']).replace(' ', '')


@pytest.mark.parametrize('langage,source,motif', [
    ('asm', '        INCLUDE "depart.inc"\ndebut   LDA #rien\nfin\n', r'main\.asm:2'),
    ('asm', 'debut   RTS\n', 'depart.inc'),
    ('asm', '        INCLUDE "depart.inc"\ndebut   RTS\n        ORG $BDFF\n        FDB 1\nfin\n', 'trop long'),
    ('c', '#include "squale.h"\nint main(void)\n{\n    rien();\n}\n', r'main\.c:4'),
    ('c', '#include "squale.h"\nconst octet t[50000] = {1};\nint main(void) { return t[0]; }\n', '.'),
    ('basic', '10 PRINT 1\n20 PRINT )(\n', r'main\.bas:2')])
def test_fautes(tmp_path, langage, source, motif):
    p = projet.nouveau(tmp_path / 'F', langage)
    chaine.construit(p, lambda t: None)
    p.sources[0].write_text(source)
    with pytest.raises(Erreur, match=motif):
        chaine.construit(p, lambda t: None)
    assert not any(p.sortie(s).exists() for s in projet.SUPPORTS)      # pas de vieille sortie laissée pour neuve
