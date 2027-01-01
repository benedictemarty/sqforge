# SPDX-License-Identifier: EUPL-1.2
"""Musiques (.mus) et bruitages (.son), vers les octets lus par biblio/asm/musique.inc."""
import re
from pathlib import Path

from .commun import Erreur
from .dessin import NOM, fcb

NOTES = ('C-', 'C#', 'D-', 'D#', 'E-', 'F-', 'F#', 'G-', 'G#', 'A-', 'A#', 'B-')
CASE = re.compile(r'([A-G][-#])([1-8])([A-Za-z0-9])')


def _lignes(f):
    try:
        t = Path(f).read_text(encoding='utf-8').splitlines()
    except UnicodeDecodeError:
        raise Erreur(f'{Path(f).name} : ce n\'est pas un fichier texte') from None
    return [(n, x.split(';')[0].strip()) for n, x in enumerate(t, 1) if x.split(';')[0].strip()]


def _instrument(x):
    """« instrument SIGNE NOM VOLUMES [bruit N] [seul] [arpege A B ...] » : rend (signe, octets, plus haut demi-ton) ou None."""
    m = re.fullmatch(r'instrument ([A-Za-z0-9]) ([A-Za-z]\w{0,23}) ([0-9A-F]{1,64})(?: bruit (\d+)( seul)?)?(?: arpege((?: \d+){1,16}))?', x)
    if not m:
        return None
    bruit, arpege = int(m[4] or 0), [int(k) for k in (m[6] or '0').split()]
    if not (bruit <= 31 and (bruit or not m[4]) and max(arpege) <= 24):
        return None
    v = [int(c, 16) for c in m[3]]
    return m[1], bytes([bruit | (128 if m[5] else 0), len(arpege), *arpege, len(v), *v]), max(arpege)


def lit_musique(f):
    """Rend (nom, source assembleur)."""
    nom_f, t = Path(f).name, _lignes(f)
    m = re.fullmatch(rf'musique ({NOM}) (\d+)', t[0][1]) if t else None
    if not m or not 1 <= int(m[2]) <= 255:
        raise Erreur(f'{nom_f} : première ligne « musique NOM BATTEMENTS » attendue, avec 1 à 255 battements par pas')
    nom, instruments, pas, reprise = m[1], {}, [], None
    for n, x in t[1:]:
        def faute(quoi):
            raise Erreur(f'{nom_f}:{n} : {quoi}')
        if x.startswith('instrument'):
            i = _instrument(x)
            if not i:
                faute('« instrument SIGNE NOM VOLUMES [bruit 1 à 31 [seul]] [arpege 0 à 24 ...] » attendu')
            if i[0] in instruments or len(instruments) == 60:
                faute('signe déjà pris' if i[0] in instruments else 'soixante instruments au plus')
            instruments[i[0]] = (len(instruments), i[1], i[2])
        elif x == 'reprise':
            if reprise is not None:
                faute('une seule reprise')
            reprise = len(pas)
        else:
            c = x.split()
            if len(c) != 3:
                faute('trois cases attendues, par exemple « C-4P .... ==== »')
            o = []
            for k in c:
                if k in ('....', '===='):
                    o.append(b'\0' if k == '....' else b'\1')
                    continue
                m = CASE.fullmatch(k)
                if not m or m[1] not in NOTES:
                    faute(f'« {k} » : note de C-1 à B-8, puis un instrument')
                if m[3] not in instruments:
                    faute(f'instrument « {m[3]} » inconnu')
                note, i = NOTES.index(m[1]) + 12 * (int(m[2]) - 1), instruments[m[3]]
                if note + i[2] > 95:
                    faute(f'« {k} » : trop aigu avec son arpège')
                o.append(bytes([2 + note, i[0]]))
            pas.append(b''.join(o))
    if not pas:
        raise Erreur(f'{nom_f} : aucun pas')
    if reprise == len(pas):
        raise Erreur(f'{nom_f} : rien après la reprise')

    def suite(p):
        o, vides = bytearray(), 0
        for x in [*p, None]:
            if x == b'\0\0\0' and vides < 127:
                vides += 1
                continue
            if vides:
                o.append(0x7F + vides)
                vides = 0
            if x == b'\0\0\0':
                vides = 1
            elif x:
                o += x
        return bytes(o)
    r = reprise if reprise is not None else len(pas)
    # les noms internes ne se voient pas du C : le point les attache au nom de la musique
    return nom, (f'{nom}\n        FCB {t[0][1].split()[2]}\n        FDB .table,{".reprise" if reprise is not None else 0}\n' + fcb(suite(pas[:r]))
                 + '.reprise\n' + fcb(suite(pas[r:])) + '        FCB $FF\n'
                 + '.table\n' + ''.join(f'        FDB .i{i}\n' for i in range(len(instruments)))
                 + ''.join(f'.i{i}\n' + fcb(o) for i, o, _ in instruments.values()))


def lit_bruitages(f):
    """.son : « effet NOM », puis une ligne par battement : période, volume, bruit facultatif. Rend [(nom, source)]."""
    nom_f, r = Path(f).name, []
    for n, x in _lignes(f):
        if m := re.fullmatch(rf'effet ({NOM})', x):
            r.append((m[1], []))
            continue
        m = re.fullmatch(r'(\d+) (\d+)(?: (\d+))?', x)
        p, v, b = (int(m[i] or 0) for i in (1, 2, 3)) if m else (9999, 0, 0)
        if not r or p > 4095 or v > 15 or b > 31:
            raise Erreur(f'{nom_f}:{n} : « effet NOM », ou « période (0 à 4095) volume (0 à 15) bruit (0 à 31) » attendu')
        r[-1][1].append((p, v, b))
    if not r:
        raise Erreur(f'{nom_f} : aucun effet')
    for nom, b in r:
        if not 1 <= len(b) <= 255:
            raise Erreur(f'{nom_f} : {nom} : de 1 à 255 battements')
    return [(nom, f'{nom}\n' + fcb(bytes([len(b)]) + b''.join(bytes([v << 4 | p >> 8, p & 255, k]) for p, v, k in b))) for nom, b in r]
