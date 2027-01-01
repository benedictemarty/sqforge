# SPDX-License-Identifier: EUPL-1.2
"""Décors : cartes tirées au hasard, comparées point par point à un modèle."""
import random

import pytest

from conftest import RACINE, copie_projet, joue, lit_ppm
from forge import chaine, dessin, projet

SIGNES = '.#ABCDEF'


class Modele:
    """Une carte, sa vue, et l'écran qu'on doit voir."""

    def __init__(self, h, cote, l, n, x, y):
        self.cote, self.l, self.n, self.x, self.y, self.c, self.i = cote, l, n, x, y, 0, 0
        self.tuiles = [[['7'] * cote for _ in range(cote)]] + [[[h.choice('.0123456789ABCDE') if h.random() < .4 else h.choice('35') for _ in range(cote)] for _ in range(cote)] for _ in SIGNES[1:]]
        self.genres = [h.randrange(256) for _ in SIGNES]
        self.carte = [[h.randrange(len(SIGNES)) for _ in range(l)] for _ in range(n)]
        self.w, self.v = min(l, (256 - x) // cote), min(n, (y + 1) // cote)

    def fichiers(self, d):
        (d / 't.til').write_text(f'tuiles jeu {self.cote}\n' + ''.join(
            f'tuile {s} n{i} {self.genres[i]}\n' + '\n'.join(''.join(x) for x in self.tuiles[i]) + '\n' for i, s in enumerate(SIGNES)))
        (d / 'c.map').write_text(f'carte terrain jeu {self.l} {self.n}\n' + '\n'.join(''.join(SIGNES[t] for t in x) for x in self.carte) + '\n')

    def vue(self, c, i):
        self.c, self.i = min(c, self.l - self.w), min(i, self.n - self.v)

    def sous(self, x, y):
        if x < self.x or y > self.y:
            return 255, 255
        k, m = (x - self.x) // self.cote, (self.y - y) // self.cote
        if k >= self.w or m >= self.v:
            return 255, 255
        t = self.carte[m + self.i][k + self.c]
        return t, self.genres[t]

    def ecran(self):
        e = [['7'] * 256 for _ in range(256)]
        for m in range(self.v):
            for k in range(self.w):
                for b, x in enumerate(self.tuiles[self.carte[m + self.i][k + self.c]]):
                    e[255 - self.y + m * self.cote + b][self.x + k * self.cote:self.x + (k + 1) * self.cote] = ['7' if p == '.' else p for p in x]
        return [''.join(x) for x in e]


CAS = [(8, 70, 9, 3, 200), (8, 32, 32, 0, 255), (16, 20, 20, 0, 223), (16, 5, 3, 250, 100), (16, 40, 6, 17, 255), (32, 11, 9, 0, 255), (32, 3, 3, 100, 120)]


@pytest.mark.parametrize('cas', range(len(CAS)))
def test_hasard(tmp_path, cas):
    h = random.Random(cas)
    m = Modele(h, *CAS[cas])
    p = projet.nouveau(tmp_path / 'P', 'c')
    m.fichiers(p.dossier / 'dessins')
    # le dernier tiers des actions : retracer sous des zones noircies, dans la vue, à ses bords et dehors
    actes, attendus = [], []
    for k in range(36):
        if k % 3 == 0:
            c, i = h.randrange(m.l + 3), h.randrange(m.n + 3)
            m.vue(c, i)
            actes.append(f'vue_carte({c}, {i});')
        elif k % 3 == 1:
            c, i, t = (h.choice([m.c, m.c + m.w - 1, h.randrange(m.l + 2)]) & 255, h.choice([m.i, h.randrange(m.n + 2)]), h.randrange(len(SIGNES) + 1))
            if c < m.l and i < m.n and t < len(SIGNES):
                m.carte[i][c] = t
            actes.append(f'pose_tuile({c}, {i}, {t});')
        else:
            x, y, l, n = h.randrange(256), h.randrange(256), h.randrange(1, 40), h.randrange(1, 40)
            actes.append(f'noircit({x}, {y}, {l}, {n});')
    points = [(h.randrange(256), h.randrange(256)) for _ in range(40)] + [(m.x, m.y), (255, 0), (0, 255), (min(255, m.x + m.w * m.cote), m.y)]
    for x, y in points:
        attendus += m.sous(x, y)
        actes.append(f'*r++ = tuile_en({x}, {y}); *r++ = genre_en({x}, {y});')
    # sans « #include » de plus : un fichier par suite d'actions suffit au compilateur
    p.sources[0].write_text('''#include "squale.h"
static void noircit(octet x, octet y, octet l, octet h)
{
    octet k = 255 - x, n = y;                                 /* la part du rectangle qui est dans l'écran */
    couleur(NOIR);
    rectangle(x, y, l - 1 > k ? k + 1 : l, h - 1 > n ? n + 1 : h);
    retrace(x, y, l, h);
}
int main(void)
{
    octet *r = (octet *)0xC300;
    prepare();
    montre_carte(%d, %d, terrain);
    %s
    *(octet *)0xC2FF = 77;
    for (;;) ;
}
''' % (m.x, m.y, '\n    '.join(actes)))
    s = chaine.construit(p, lambda t: None)
    f = tmp_path / 'e.ppm'
    fin, *lus = joue('cartouche', s['cartouche'], 2500, 'm:C2FF', *(f'm:{0xC300 + i:X}' for i in range(len(attendus))), f's:{f}')
    assert fin == 77
    assert lus == attendus
    assert lit_ppm(f) == m.ecran()


SOURCES = {
    'asm': '        INCLUDE "depart.inc"\ndebut   JSR prepare\n        LDX #terrain\n        LDA #16\n        LDB #199\n        JSR montre_carte\n'
           '        LDA #2\n        STA tuile\n        LDA #3\n        LDB #1\n        JSR pose_tuile\n        LDA #4\n        LDB #2\n        JSR vue_carte\nici     BRA ici\n'
           '        INCLUDE "dessins.inc"\n        INCLUDE "decor.inc"\n        INCLUDE "sprites.inc"\n        INCLUDE "outils.inc"\n',
    'basic': '10 HGR:COLOR 7:CLRG\n20 #CARTE terrain,16,199\n30 #POSE jeu_n2,3,1\n40 #VUE 4,2\n50 #SPRITE balle,100,100\n60 #EFFACE balle,100,100\n70 #RETRACE 100,100,8,8\n'
             '80 #TUILE N,40,150:#GENRE G,40,150:#GENRE H,2,2\n90 POKE 58800,N:POKE 58801,G:POKE 58802,H\n95 POKE 58803,77\n99 GOTO 99\n'}


@pytest.mark.parametrize('langage', SOURCES)
def test_autres_langages(tmp_path, langage):
    m = Modele(random.Random(9), 16, 30, 20, 16, 199)
    p = projet.nouveau(tmp_path / 'P', langage)
    m.fichiers(p.dossier / 'dessins')
    p.sources[0].write_text(SOURCES[langage])
    m.carte[1][3] = 2
    m.vue(4, 2)
    f = tmp_path / 'e.ppm'
    s = chaine.construit(p, lambda t: None)
    # 58800 = E5B0 : dans le bloc de la forge ; l'essai n'écrit qu'après le dernier appel
    lus = joue('cartouche', s['cartouche'], 900, *(['m:E5B0', 'm:E5B1', 'm:E5B2', 'm:E5B3'] if langage == 'basic' else []), f's:{f}')
    assert lit_ppm(f) == m.ecran()
    if langage == 'basic':
        assert lus == [*m.sous(40, 150), 255, 77]


def test_mine_carte():
    """Chaque gemme et la porte s'atteignent depuis le départ, et le compte du programme est juste."""
    d = RACINE / 'exemples/mine'
    jeux = {j: t for j, _, t in [dessin.lit_tuiles(d / 'dessins/mine.til')]}
    _, j, l, n, o = dessin.lit_carte(d / 'dessins/niveau.map', jeux)
    genre = [jeux[j][t][2] for t in o]
    vus, pile = {l + 1}, [l + 1]
    while pile:
        k = pile.pop()
        for v in (k - 1, k + 1, k - l, k + l):
            if genre[v] != 1 and v not in vus:
                vus.add(v)
                pile.append(v)
    assert all(k in vus for k, g in enumerate(genre) if g in (2, 3)) and genre.count(3) == 1
    assert f'#define GEMMES {genre.count(2)}\n' in (d / 'src/main.c').read_text()


def test_mine_jouee(tmp_path):
    """Un couloir sur deux écrans : gemme prise, changement d'écran, aller et retour, porte, victoire."""
    d = copie_projet(RACINE / 'exemples/mine', tmp_path / 'p')
    (d / 'dessins/niveau.map').write_text('carte niveau roches 32 14\n' + '#' * 32 + '\n#..g' + '.' * 26 + 'S#\n' + ('#' * 32 + '\n') * 12)
    c = d / 'src/main.c'
    c.write_text(c.read_text().replace('#define GEMMES 12', '#define GEMMES 1'))
    s = chaine.construit(projet.Projet(d), lambda t: None)
    f = [tmp_path / f'{i}.ppm' for i in range(4)]
    joue('cartouche', s['cartouche'], 150, '+e', 10, '-e', 90, f's:{f[0]}', '+d', 190, '-d', 5, f's:{f[1]}', '+g', 120, '-g', 5, f's:{f[2]}', '+d', 400, '-d', 5, f's:{f[3]}')
    a, b, c, e = map(lit_ppm, f)
    assert [x[48:64] for x in a[51:59]] != ['7' * 16] * 8                   # la gemme, puis plus rien
    assert all(x[48:64] == '7' * 16 for x in c[49:63])
    assert b[48][224:240] == '1' * 16 and a[48][224:240] == '7' * 16        # la porte n'est que sur le second écran
    assert c[48][224:240] == '7' * 16
    assert sum(x.count('5') for x in e[115:130]) > 40 and '3' not in ''.join(e)   # GAGNE, mur disparu
