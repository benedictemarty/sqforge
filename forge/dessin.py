# SPDX-License-Identifier: EUPL-1.2
"""Dessins : sprites (.spr) et tuiles (.til), convertis par outils/sprites.c ; images (.img) et cartes (.map), converties ici."""
import re
from dataclasses import dataclass, field
from pathlib import Path

from .commun import BIBLIO, Erreur, lance, outil

SIGNES = '0123456789ABCDE'
COULEURS = [(255, 255, 255), (255, 255, 0), (255, 0, 255), (255, 0, 0), (0, 255, 255), (0, 255, 0), (0, 0, 255), (0, 0, 0),
            (150, 150, 150), (150, 150, 0), (150, 0, 150), (150, 0, 0), (0, 150, 150), (0, 150, 0), (0, 0, 150)]
NOM = r'[A-Za-z][A-Za-z0-9_]{0,23}'


def lit_image(f):
    """.img : « image NOM L H », puis H lignes de L signes ; « . » transparent, 0 à E couleur. Rend (nom, lignes)."""
    f = Path(f)
    try:
        t = [x.rstrip() for x in f.read_text(encoding='utf-8').splitlines() if x.strip() and not x.startswith(';')]
    except UnicodeDecodeError:
        raise Erreur(f'{f.name} : ce n\'est pas un fichier texte') from None
    m = re.fullmatch(rf'image ({NOM}) (\d+) (\d+)', t[0]) if t else None
    if not m:
        raise Erreur(f'{f.name} : première ligne « image NOM LARGEUR HAUTEUR » attendue')
    nom, l, h = m[1], int(m[2]), int(m[3])
    if not (1 <= l <= 256 and 1 <= h <= 256):
        raise Erreur(f'{f.name} : 256 points de côté au plus')
    if len(t) - 1 != h:
        raise Erreur(f'{f.name} : {len(t) - 1} lignes de dessin, {h} annoncées')
    for i, x in enumerate(t[1:], 1):
        if len(x) != l or x.strip('.' + SIGNES):
            raise Erreur(f'{f.name} : ligne de dessin {i} incorrecte ({l} signes, « . » ou 0 à E)')
    return nom, t[1:]


def code_image(lignes):
    """Octets lus par « image » (biblio/asm/image.inc)."""
    o = bytearray([len(lignes) & 255, len(lignes[0]) - 1])
    for x in lignes:
        for m in re.finditer(r'(.)\1*', x):
            c = 15 if m[1] == '.' else SIGNES.index(m[1])
            n = len(m[0]) - 1
            o += bytes([c << 4 | n]) if n < 15 else bytes([c << 4 | 15, n])
    return bytes(o)


def decode_image(o):
    """Inverse de code_image, pour les essais."""
    h, l, i, r = o[0] or 256, o[1] + 1, 2, []
    for _ in range(h):
        x = ''
        while len(x) < l:
            c, n = o[i] >> 4, o[i] & 15
            i += 1
            if n == 15:
                n = o[i]
                i += 1
            x += ('.' if c == 15 else SIGNES[c]) * (n + 1)
        r.append(x)
    return r


def fcb(octets, par=24):
    return ''.join('        FCB ' + ','.join(f'${v:02X}' for v in octets[i:i + par]) + '\n' for i in range(0, len(octets), par))


def _lignes(f):
    try:
        t = Path(f).read_text(encoding='utf-8').splitlines()
    except UnicodeDecodeError:
        raise Erreur(f'{Path(f).name} : ce n\'est pas un fichier texte') from None
    return [(n, x.strip()) for n, x in enumerate(t, 1) if x.strip() and not x.lstrip().startswith(';')]


def lit_tuiles(f):
    """.til : « tuiles JEU COTE », puis pour chaque tuile « tuile SIGNE NOM [GENRE] » et COTE lignes. Rend (jeu, côté, [(signe, nom, genre, lignes)])."""
    f, t = Path(f), _lignes(f)
    m = re.fullmatch(rf'tuiles ({NOM}) (8|16|32)', t[0][1]) if t else None
    if not m:
        raise Erreur(f'{f.name} : première ligne « tuiles NOM COTE » attendue, avec un côté de 8, 16 ou 32')
    jeu, cote, r, i = m[1], int(m[2]), [], 1
    while i < len(t):
        n, x = t[i]
        m = re.fullmatch(r'tuile ([!-:<-~]) ([A-Za-z0-9_]{1,24})(?: (\d{1,3}))?', x)
        if not m or int(m[3] or 0) > 255:
            raise Erreur(f'{f.name}:{n} : « tuile SIGNE NOM GENRE » attendu, avec un genre de 0 à 255')
        p = [y for _, y in t[i + 1:i + 1 + cote]]
        if len(p) != cote or any(len(y) != cote or y.strip('.' + SIGNES) for y in p):
            raise Erreur(f'{f.name}:{n} : tuile {m[2]} : {cote} lignes de {cote} signes attendues, « . » ou 0 à E')
        if any(m[1] == a or m[2] == b for a, b, _, _ in r):
            raise Erreur(f'{f.name}:{n} : signe ou nom employé deux fois')
        r.append((m[1], m[2], int(m[3] or 0), p))
        i += 1 + cote
    if not r:
        raise Erreur(f'{f.name} : aucune tuile')
    return jeu, cote, r


def lit_carte(f, jeux):
    """.map : « carte NOM JEU LARGEUR HAUTEUR », puis les lignes, un signe par tuile. Rend (nom, jeu, largeur, hauteur, octets)."""
    f, t = Path(f), _lignes(f)
    m = re.fullmatch(rf'carte ({NOM}) ({NOM}) (\d+) (\d+)', t[0][1]) if t else None
    if not m:
        raise Erreur(f'{f.name} : première ligne « carte NOM TUILES LARGEUR HAUTEUR » attendue')
    nom, jeu, l, h = m[1], m[2], int(m[3]), int(m[4])
    if jeu not in jeux:
        raise Erreur(f'{f.name} : tuiles « {jeu} » inconnues ; connues : ' + (', '.join(jeux) or 'aucunes'))
    if not (1 <= l <= 255 and 1 <= h <= 255):
        raise Erreur(f'{f.name} : 255 tuiles de côté au plus')
    if len(t) - 1 != h:
        raise Erreur(f'{f.name} : {len(t) - 1} lignes, {h} annoncées')
    signes, o = {s: i for i, (s, *_) in enumerate(jeux[jeu])}, bytearray()
    for n, x in t[1:]:
        if len(x) != l:
            raise Erreur(f'{f.name}:{n} : {len(x)} signes, {l} annoncés')
        for s in x:
            if s not in signes:
                raise Erreur(f'{f.name}:{n} : « {s} » n\'est pas une tuile de {jeu}')
            o.append(signes[s])
    return nom, jeu, l, h, bytes(o)


@dataclass
class Dessins:
    source: str = ''                                          # assembleur
    sprites: list = field(default_factory=list)
    images: list = field(default_factory=list)
    cartes: list = field(default_factory=list)
    musiques: list = field(default_factory=list)
    effets: list = field(default_factory=list)
    tuiles: dict = field(default_factory=dict)                # JEU_TUILE : numéro
    noms: list = field(default_factory=list)                  # adresses utiles au C


def _convertit(f, sortie, origine):
    try:
        lance(outil('sprites'), f, sortie)
    except Erreur as e:
        raise Erreur(f'dessins/{origine} : {e}') from None
    return sortie.read_text(encoding='utf-8') + '\n'


def _prepare_tuiles(f, n, tmp, d, jeux):
    jeu, cote, t = lit_tuiles(f)
    if jeu in jeux:
        raise Erreur(f'dessins : tuiles « {jeu} » définies deux fois')
    # le noir est le fond : l'effacement s'en charge, et le tracé est plus court
    traces = {i: [x.replace('7', '.') for x in p] for i, (_, _, _, p) in enumerate(t) if any(x.strip('.7') for x in p)}
    if traces:
        s = tmp / f'{f.stem}.til.spr'
        s.write_text('fond 7\n' + ''.join(f'sprite til{n}_{i} {cote} {cote}\n' + '\n'.join(p) + '\n' for i, p in traces.items()), encoding='utf-8')
        d.source += _convertit(s, tmp / f'{f.stem}.til.inc', f.name)
    d.source += (f'{jeu}\n        FCB {cote.bit_length() - 1},{len(t)}\n        FDB til{n}_genres\n'
                 + ''.join(f'        FDB til{n}_{i},til{n}_{i}_e\n' if i in traces else f'        FDB til{n}_vide,til{n}_vide\n' for i in range(len(t)))
                 + f'til{n}_vide\n        FCB 0\ntil{n}_genres\n' + fcb(bytes(g for _, _, g, _ in t))
                 + ''.join(f'{jeu}_{nom} EQU {i}\n' for i, (_, nom, _, _) in enumerate(t)))
    d.tuiles.update({f'{jeu}_{nom}': i for i, (_, nom, _, _) in enumerate(t)})
    jeux[jeu] = t


def reserves():
    """Noms déjà pris par la bibliothèque."""
    r = {'debut', 'fin', 'depart', 'main'}
    for f in (BIBLIO / 'asm').glob('*.inc'):
        r.update(re.findall(r'^([A-Za-z]\w*)', f.read_text(encoding='utf-8'), re.M))
    r.update(re.findall(r'^[a-z]\w* \**(\w+)\(', (BIBLIO / 'c/squale.h').read_text(encoding='utf-8'), re.M))
    return r


def prepare(projet, dossier):
    """Convertit tous les dessins du projet."""
    d, jeux = Dessins(), {}
    for f in projet.dessins('.spr'):
        s = _convertit(f, dossier / (f.stem + '.spr.inc'), f.name)
        d.source += s
        d.sprites += re.findall(rf'^sprite ({NOM}) \d+ \d+\s*$', f.read_text(encoding='utf-8'), re.M)
        d.noms += re.findall(r'^([A-Za-z]\w*)\s', s, re.M)
    for f in projet.dessins('.img'):
        nom, lignes = lit_image(f)
        d.source += f'{nom}\n' + fcb(code_image(lignes))
        d.images.append(nom)
    for n, f in enumerate(projet.dessins('.til')):
        _prepare_tuiles(f, n, dossier, d, jeux)
    for f in projet.dessins('.map'):
        nom, jeu, l, h, o = lit_carte(f, jeux)
        d.source += f'{nom}\n        FCB {l},{h}\n        FDB {jeu}\n' + fcb(o)
        d.cartes.append(nom)
    from .musique import lit_bruitages, lit_musique
    for f in projet.dessins('.mus'):
        nom, s = lit_musique(f)
        d.source += s
        d.musiques.append(nom)
    for f in projet.dessins('.son'):
        for nom, s in lit_bruitages(f):
            d.source += s
            d.effets.append(nom)
    adresses = d.images + d.cartes + d.musiques + d.effets
    d.noms += adresses
    tous = d.sprites + adresses + list(jeux) + list(d.tuiles)
    if double := {n for n in tous if tous.count(n) > 1}:
        raise Erreur('dessins : nom employé deux fois : ' + ', '.join(sorted(double)))
    if pris := reserves().intersection(tous):
        raise Erreur('dessins : nom réservé à la bibliothèque, en choisir un autre : ' + ', '.join(sorted(pris)))
    return d


def importe(source, sortie, nom=None, largeur=None, hauteur=None, fond=True):
    """Convertit un PNG, un JPEG... en .img ; le noir devient transparent si fond est vrai."""
    try:
        from PIL import Image
    except ImportError:
        raise Erreur('importer demande Pillow : python3 -m pip install pillow (l\'atelier importe sans lui)') from None
    sortie = Path(sortie)
    nom = nom or re.sub(r'\W', '_', sortie.stem)
    if not re.fullmatch(NOM, nom):
        raise Erreur(f'« {nom} » : nom incorrect, une lettre d\'abord, 24 signes au plus')
    try:
        im = Image.open(source).convert('RGBA')
    except (OSError, ValueError) as e:
        raise Erreur(f'{source} : {e}') from None
    if largeur and not hauteur:
        hauteur = max(1, round(im.height * largeur / im.width))
    elif hauteur and not largeur:
        largeur = max(1, round(im.width * hauteur / im.height))
    if not largeur:
        k = min(1, 256 / max(im.size))
        largeur, hauteur = max(1, round(im.width * k)), max(1, round(im.height * k))
    if not (1 <= largeur <= 256 and 1 <= hauteur <= 256):
        raise Erreur('256 points de côté au plus')
    if (largeur, hauteur) != im.size:
        im = im.resize((largeur, hauteur))
    p, cache, lignes = im.load(), {}, []
    for y in range(hauteur):
        x_ = ''
        for x in range(largeur):
            r, v, b, a = p[x, y]
            if a < 128:
                x_ += '.'
                continue
            if (r, v, b) not in cache:
                c = min(range(15), key=lambda i: sum((m - n) ** 2 for m, n in zip(COULEURS[i], (r, v, b))))
                cache[r, v, b] = '.' if c == 7 and fond else SIGNES[c]
            x_ += cache[r, v, b]
        lignes.append(x_)
    sortie.write_text(f'image {nom} {largeur} {hauteur}\n' + '\n'.join(lignes) + '\n', encoding='utf-8')
    return largeur, hauteur, len(code_image(lignes))
