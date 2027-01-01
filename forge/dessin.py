# SPDX-License-Identifier: EUPL-1.2
"""Dessins : sprites (.spr, convertis par outils/sprites.c) et images (.img, convertis ici)."""
import re
from pathlib import Path

from .commun import Erreur, lance, outil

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


def prepare(projet, dossier):
    """Convertit tous les dessins. Rend (source assembleur, noms des sprites, noms des images, noms utiles au C)."""
    source, sprites, images, noms = '', [], [], []
    for f in projet.dessins('.spr'):
        s = dossier / (f.stem + '.spr.inc')
        try:
            lance(outil('sprites'), f, s)
        except Erreur as e:
            raise Erreur(f'dessins/{f.name} : {e}') from None
        source += s.read_text(encoding='utf-8') + '\n'
        sprites += re.findall(rf'^sprite ({NOM}) \d+ \d+\s*$', f.read_text(encoding='utf-8'), re.M)
        noms += re.findall(r'^([A-Za-z]\w*)\s', s.read_text(encoding='utf-8'), re.M)
    for f in projet.dessins('.img'):
        nom, lignes = lit_image(f)
        source += f'{nom}\n' + fcb(code_image(lignes))
        images.append(nom)
        noms.append(nom)
    double = {n for n in sprites + images if (sprites + images).count(n) > 1}
    if double:
        raise Erreur('dessins : nom employé deux fois : ' + ', '.join(sorted(double)))
    return source, sprites, images, noms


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
