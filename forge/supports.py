# SPDX-License-Identifier: EUPL-1.2
"""Du programme (des morceaux de mémoire et une adresse de lancement) à la cartouche, la cassette et la disquette."""
from dataclasses import dataclass

from .commun import BIBLIO, Erreur, lance, outil


@dataclass
class Programme:
    morceaux: list          # [(adresse, octets)], triés, disjoints
    lancement: int

    def __post_init__(self):
        self.morceaux = sorted((a, bytes(d)) for a, d in self.morceaux if d)
        fin = 0
        for a, d in self.morceaux:
            if a < fin:
                raise Erreur(f'deux morceaux du programme se recouvrent en ${a:04X}')
            fin = a + len(d)
        if fin > 0xE600:
            raise Erreur(f'le programme va jusqu\'à ${fin - 1:04X} ; la mémoire du moniteur commence en $E600')

    @property
    def taille(self):
        return sum(len(d) for _, d in self.morceaux)

    def evite(self, debut, fin, quoi):
        for a, d in self.morceaux:
            if a <= fin and a + len(d) > debut:
                raise Erreur(f'{quoi} : la mémoire de ${debut:04X} à ${fin:04X} doit rester libre, elle sert au chargement ; '
                             f'un morceau va de ${a:04X} à ${a + len(d) - 1:04X}')


def lit_flex(d, trou=256):
    """Fichier binaire FLEX ($02 adresse nombre octets, $16 lancement). Les trous de moins de « trou » octets, les RMB, sont mis à zéro."""
    m, lancement, i = [], None, 0
    while i < len(d):
        if d[i] == 0:
            i += 1
        elif d[i] == 2 and i + 4 <= len(d):
            a, n = d[i + 1] << 8 | d[i + 2], d[i + 3]
            m.append((a, d[i + 4:i + 4 + n]))
            i += 4 + n
        elif d[i] == 0x16 and i + 3 <= len(d):
            lancement = d[i + 1] << 8 | d[i + 2]
            i += 3
        else:
            raise Erreur('fichier binaire FLEX abîmé')
    r = []
    for a, o in sorted(m):
        if r and 0 <= a - r[-1][0] - len(r[-1][1]) < trou:
            r[-1][1].extend(bytes(a - r[-1][0] - len(r[-1][1])) + o)
        else:
            r.append((a, bytearray(o)))
    return r, lancement


def ecrit_flex(p):
    o = bytearray()
    for a, d in p.morceaux:
        for i in range(0, len(d), 252):
            b = d[i:i + 252]
            o += bytes([2, (a + i) >> 8, (a + i) & 255, len(b)]) + b
    return bytes(o + bytes([0x16, p.lancement >> 8, p.lancement & 255]))


def cartouche(p, sortie, tmp):
    p.evite(0xC100, 0xC1FF, 'cartouche')
    lance(outil('asmram'), BIBLIO / 'asm/cartouche.asm', tmp / 'amorce.rom', '-r', 'C100', 'C1FF')
    o = bytearray((tmp / 'amorce.rom').read_bytes())
    for a, d in p.morceaux:
        o += a.to_bytes(2, 'big') + len(d).to_bytes(2, 'big') + d
    o += p.lancement.to_bytes(2, 'big') + b'\0\0'
    if len(o) > 65536:
        raise Erreur(f'cartouche : {len(o)} octets, 65536 au plus')
    sortie.write_bytes(o)


def cassette(p, sortie, tmp):
    f = []
    for a, d in p.morceaux:
        n = tmp / f'k7_{a:04X}.bin'
        n.write_bytes(d)
        f.append(f'{n}@{a:04X}')
    lance(outil('cassette'), 'creer', sortie, '-l', f'{p.lancement:04X}', *f)


def disquette(p, sortie, tmp, nom):
    p.evite(0xBE00, 0xC1FF, 'disquette')
    cmd = tmp / f'{nom}.CMD'
    cmd.write_bytes(ecrit_flex(p))
    lance(outil('asmram'), BIBLIO / 'asm/amorce.asm', tmp / 'amorce.bin', '-r', 'C100', 'C1FF')
    d = outil('disque')
    neuve = tmp / 'neuve.imd'
    lance(d, 'creer', neuve, '-n', nom, '-v', '1', '-s')
    lance(d, 'ajouter', neuve, '-b', cmd, cmd.name)
    lance(d, 'amorce', neuve, tmp / 'amorce.bin', cmd.name)
    lance(d, 'controler', neuve)
    neuve.replace(sortie)
