# SPDX-License-Identifier: EUPL-1.2
import random

import pytest

from forge import basic, dessin, projet, supports
from forge.commun import Erreur
from forge.supports import Programme


def test_image_aller_retour():
    h = random.Random(1)
    for _ in range(200):
        l, n = h.choice([1, 15, 16, 17, 255, 256, h.randint(1, 256)]), h.choice([1, 2, 30, 256])
        x = [''.join(h.choice('.0123456789ABCDE') * h.choice([1, 1, 3, 15, 16, 17, 256]) for _ in range(l))[:l] for _ in range(n)]
        assert dessin.decode_image(dessin.code_image(x)) == x


@pytest.mark.parametrize('texte', ['', 'image a 2 1\n..\n..', 'image a 2 1\n.F', 'image a 2 1\n...', 'image 1a 1 1\n.', 'image a 257 1\n' + '.' * 257, 'image a 0 0'])
def test_image_refusee(tmp_path, texte):
    (tmp_path / 'a.img').write_text(texte)
    with pytest.raises(Erreur):
        dessin.lit_image(tmp_path / 'a.img')


def test_importer(tmp_path):
    Image = pytest.importorskip('PIL.Image')
    im = Image.new('RGBA', (4, 2), (250, 10, 5, 255))
    im.putpixel((0, 0), (0, 0, 0, 255))
    im.putpixel((1, 0), (0, 0, 0, 0))
    im.save(tmp_path / 'x.png')
    dessin.importe(tmp_path / 'x.png', tmp_path / 'logo.img')
    assert dessin.lit_image(tmp_path / 'logo.img') == ('logo', ['..33', '3333'])
    dessin.importe(tmp_path / 'x.png', tmp_path / 'logo.img', fond=False)
    assert dessin.lit_image(tmp_path / 'logo.img')[1][0] == '7.33'
    Image.new('RGB', (1000, 500)).save(tmp_path / 'g.png')
    assert dessin.importe(tmp_path / 'g.png', tmp_path / 'g.img')[:2] == (256, 128)


def test_flex_aller_retour():
    p = Programme([(0x4000, b'b' * 600), (0x1000, b'a' * 252)], 0x1234)
    m, lance = supports.lit_flex(supports.ecrit_flex(p))
    assert [(a, bytes(d)) for a, d in m] == p.morceaux and lance == 0x1234
    m, _ = supports.lit_flex(bytes([2, 16, 0, 1, 7, 2, 16, 3, 1, 8]))
    assert m == [(0x1000, bytearray([7, 0, 0, 8]))]
    with pytest.raises(Erreur):
        supports.lit_flex(b'\x55')


def test_programme_controle():
    with pytest.raises(Erreur, match='recouvrent'):
        Programme([(0x1000, b'ab'), (0x1001, b'c')], 0)
    with pytest.raises(Erreur, match='moniteur'):
        Programme([(0xE5FF, b'ab')], 0)
    p = Programme([(0xC000, b'a' * 0x101)], 0)
    with pytest.raises(Erreur, match='cartouche'):
        p.evite(0xC100, 0xC1FF, 'cartouche')
    Programme([(0xC000, b'a' * 0x100)], 0).evite(0xC100, 0xC1FF, 'cartouche')


def test_basic_traduit():
    t = basic.traduit("' note\n10 PRINT \"#SPRITE a,1,2\"\n#SPRITE b,X+F(1,2),Y:GOTO 10\n30 IF #TOUCHES=0 THEN #TRAME\n40 #EFFACE a,1,2\n50 #IMAGE i,(3),4\n"
                      '60 PRINT #0,"X"', ['a', 'b'], ['i'])
    assert [x for _, x in t] == ['10 PRINT "#SPRITE a,1,2"', '20 POKE 58864,X+F(1,2):POKE 58865,Y:ZZ=USR(1):GOTO 10', '30 IF USR(201)=0 THEN ZZ=USR(200)',
                                 '40 POKE 58864,1:POKE 58865,2:ZZ=USR(100)', '50 POKE 58864,(3):POKE 58865,4:ZZ=USR(300)', '60 PRINT #0,"X"']
    assert [n for n, _ in t] == [2, 3, 4, 5, 6, 7]


@pytest.mark.parametrize('texte,motif', [('10 #SPRITE z,1,2', 'inconnu'), ('10 #SPRITE a,1', 'attendu'), ('10 #BIDULE', 'inconnu'), ('10 A\n10 B', 'déjà'),
                                         ('20 A\n10 B', 'après'), ('10 PRINT "é"', 'caractère'), ('10 ' + 'A' * 240, 'longue'), ('', 'vide')])
def test_basic_refuse(texte, motif):
    with pytest.raises(Erreur, match=motif):
        basic.traduit(texte, ['a'], [])


def test_basic_verifie():
    basic.verifie([(1, '10 PRINT 1:A=USR(3)'), (2, '20 GOTO 10')])
    with pytest.raises(Erreur, match=r'main.bas:7 : erreur \d+'):
        basic.verifie([(1, '10 PRINT 1'), (7, '20 PRINT "A')])


@pytest.mark.parametrize('bon', ['PRINT "A:B)";(1+2)*3:A$="(":B(1,2)=3', 'IF A>0 THEN 10 ELSE PRINT 1', 'IF A THEN A=1 ELSE 10', 'ON N% GOTO 10,20', 'ON ERROR GOTO 0', 'REM )( GOTO 99',
                                 'DATA A),(:PRINT 1', 'GOTO FIN:LABEL FIN', 'FORI=1TO10:NEXTI', "RESTORE 20:RESUME NEXT", '?1', 'FOR I=1 TO 2 STEP .5', 'if a then print 1',
                                 'EXECUTE "GOTO 99"', 'PRINT USING "##(";1'])
def test_basic_controle_accepte(bon):
    assert basic.controle([(1, '10 ' + bon), (2, '20 END')]) == []


@pytest.mark.parametrize('faute,motif', [('PRNIT 1', 'inconnue'), ('PRINT )(', 'paren'), ('A=(1+2', 'paren'), ('GOTO 99', '99'), ('IF A THEN 99', '99'), ('IF A THEN 10 ELSE 99', '99'),
                                         ('ON N GOSUB 10,99', '99'), ('PRINT 1:X', 'inconnue'), ('ZZ@3', 'inconnue'), ('A=', 'inconnue')])
def test_basic_controle_refuse(faute, motif):
    r = basic.controle([(1, '10 END'), (5, '20 ' + faute)])
    assert len(r) == 1 and r[0][0] == 5 and motif in r[0][1]


def test_projet(tmp_path):
    for l in projet.LANGAGES:
        assert projet.nouveau(tmp_path / f'P{l}', l).nom == f'P{l}'.upper()
    for nom in ('trop_long', '1A', 'ABCDEFGHI'):
        with pytest.raises(Erreur):
            projet.nouveau(tmp_path / nom, 'asm')
    with pytest.raises(Erreur, match='existe'):
        projet.nouveau(tmp_path / 'Pasm', 'asm')
    f = tmp_path / 'Pasm' / 'sqforge.toml'
    for t, motif in (('nom="A"\nlangage="x"', 'langage'), ('nom="A"\nlangage="asm"\nsupports=["clé"]', 'supports'), ('nom="A"\nlangage="asm"\nsources=["../x"]', 'hors'),
                     ('nom="A B"\nlangage="asm"', 'nom'), ('=', 'sqforge'), ('nom="A"\nlangage="asm"\nsources=["src/non.asm"]', 'absent')):
        f.write_text(t)
        with pytest.raises(Erreur, match=motif):
            projet.Projet(tmp_path / 'Pasm')


TIL = 'tuiles t 8\n' + ''.join(f'tuile {s} {n} {g}\n' + (c * 8 + '\n') * 8 for s, n, g, c in (('.', 'vide', 0, '.'), ('#', 'mur', 1, '3')))


def test_tuiles_et_carte(tmp_path):
    (tmp_path / 'a.til').write_text(TIL)
    jeu, cote, t = dessin.lit_tuiles(tmp_path / 'a.til')
    assert (jeu, cote, [x[:3] for x in t]) == ('t', 8, [('.', 'vide', 0), ('#', 'mur', 1)])
    (tmp_path / 'a.map').write_text('carte c t 3 2\n.#.\n##.\n')
    assert dessin.lit_carte(tmp_path / 'a.map', {'t': t}) == ('c', 't', 3, 2, bytes([0, 1, 0, 1, 1, 0]))
    for x in ('carte c u 1 1\n.', 'carte c t 2 1\n.', 'carte c t 1 2\n.', 'carte c t 1 1\nZ', 'carte c t 0 1\n', ''):
        (tmp_path / 'b.map').write_text(x)
        with pytest.raises(Erreur):
            dessin.lit_carte(tmp_path / 'b.map', {'t': t})
    for x in ('', 'tuiles t 9', 'tuiles t 8', TIL + TIL[11:], TIL.replace('mur 1', 'mur 256'), TIL.replace('3' * 8, '3' * 7, 1), TIL.replace('tuile #', 'tuile ;')):
        (tmp_path / 'b.til').write_text(x)
        with pytest.raises(Erreur):
            dessin.lit_tuiles(tmp_path / 'b.til')


def test_noms_de_dessins(tmp_path):
    p = projet.nouveau(tmp_path / 'P', 'asm')
    for nom, motif in (('balle', 'deux fois'), ('retrace', 'réservé')):
        (p.dossier / 'dessins/x.img').write_text(f'image {nom} 1 1\n3\n')
        with pytest.raises(Erreur, match=motif):
            dessin.prepare(p, tmp_path)


def test_basic_decor():
    t = basic.traduit('#CARTE c,0,255\n#GENRE G,X+1,Y\n#TUILE N%,X,Y\n#RETRACE X,Y,8,8\n#VUE 16,0\n#POSE t_mur,C,L\n#POSE N%,1,2', [], [], cartes=['c'], tuiles={'t_mur': 1})
    assert [x.split(' ', 1)[1] for _, x in t] == ['POKE 58864,0:POKE 58865,255:ZZ=USR(400)', 'POKE 58864,X+1:POKE 58865,Y:G=USR(202)', 'POKE 58864,X:POKE 58865,Y:N%=USR(203)',
        'POKE 58864,X:POKE 58865,Y:POKE 58866,8:POKE 58867,8:ZZ=USR(204)', 'POKE 58864,16:POKE 58865,0:ZZ=USR(205)', 'POKE 58864,C:POKE 58865,L:POKE 58866,1:ZZ=USR(206)',
        'POKE 58864,1:POKE 58865,2:POKE 58866,N%:ZZ=USR(206)']
    with pytest.raises(Erreur, match='attendu'):
        basic.traduit('#VUE 1', [], [])
