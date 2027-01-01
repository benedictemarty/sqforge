# SPDX-License-Identifier: EUPL-1.2
"""Chaîne de fabrication : source -> Programme -> supports."""
import re
import shutil
import tempfile
from pathlib import Path

from . import basic, dessin, supports
from .commun import BIBLIO, Erreur, compilateur_c, lance, outil
from .projet import SUPPORTS, Projet
from .supports import Programme

ASM = BIBLIO / 'asm'
HAUT = 0xBE00                                                 # le programme finit en dessous : au-dessus, l'amorce de disquette
BASE = 0x1000
PASSAGE, DEPLACE = 0x4000, 0x3C00                             # BASIC : arrivée du texte, et programme qui le monte en haut


def symboles(f):
    return {n: int(v, 16) for n, v in (x.rsplit(' ', 1) for x in f.read_text().splitlines())}


def assemble(source, tmp, nom, lancement=BASE, dossiers=()):
    cmd, sym = tmp / f'{nom}.cmd', tmp / f'{nom}.sym'
    i = [x for d in (*dossiers, tmp, ASM) for x in ('-I', d)]
    lance(outil('asmram'), source, cmd, '-l', f'{lancement:X}', '-f', 'E5FF', '-L', tmp / f'{nom}.lst', '-s', sym, *i)
    m, _ = supports.lit_flex(cmd.read_bytes())
    return m, symboles(sym)


def lettres(tmp):
    lance(outil('sprites'), ASM / 'lettres.txt', tmp / 'lettres.inc')


def fait_asm(p, tmp):
    (tmp / 'dessins.inc').write_text(dessin.prepare(p, tmp).source, encoding='utf-8')
    lettres(tmp)
    m, sym = assemble(p.sources[0], tmp, 'programme', dossiers=[p.dossier / 'src'])
    if 'depart' not in sym:
        raise Erreur('le source doit commencer par INCLUDE "depart.inc"')
    fin = sym.get('fin')
    if fin:                                                   # réservations de la fin : à zéro, comme les autres
        for a, d in m:
            if 0 < fin - a - len(d) < 256:
                d.extend(bytes(fin - a - len(d)))
    for a, d in m:
        if a < HAUT < a + len(d):
            raise Erreur(f'programme trop long : il va jusqu\'à ${a + len(d) - 1:04X}, ${HAUT - 1:04X} au plus')
    return Programme(m, sym['depart'])


def en_haut(texte, tmp, nom, haut, dossiers=()):
    """Assemble « texte », où @BASE@ est l'origine, pour qu'il finisse juste sous « haut » ; il doit finir par l'étiquette « fin »."""
    f = tmp / f'{nom}.asm'
    f.write_text(texte.replace('@BASE@', '$2000'), encoding='utf-8')
    _, sym = assemble(f, tmp, nom, dossiers=dossiers)
    base = haut - (sym['fin'] - 0x2000)
    if base < BASE:
        raise Erreur(f'dessins et bibliothèque trop gros : {sym["fin"] - 0x2000} octets')
    f.write_text(texte.replace('@BASE@', f'${base:04X}'), encoding='utf-8')
    m, sym = assemble(f, tmp, nom, dossiers=dossiers)
    o = bytearray(haut - base)
    for a, d in m:
        o[a - base:a - base + len(d)] = d
    return base, o, sym


def fait_c(p, tmp):
    cmoc, env = compilateur_c()
    d = dessin.prepare(p, tmp)
    noms = set(d.noms)
    lettres(tmp)
    base, biblio, sym = en_haut('        INCLUDE "adresses.inc"\n        ORG @BASE@\n' + d.source + ''.join(
        f'        INCLUDE "{n}.inc"\n' for n in ('petit', 'image', 'decor', 'musique', 'sprites', 'outils')), tmp, 'biblio', HAUT)
    (tmp / 'dessins.h').write_text(''.join(
        f'#define {n} {sym[n]}\n' if re.search(r'_[lh]$', n) else f'#define {n} ((octet *)0x{sym[n]:04X})\n'
        for n in d.noms if n in sym) + ''.join(f'#define {n} {v}\n' for n, v in d.tuiles.items()), encoding='utf-8')
    (tmp / 'adresses.h').write_text(''.join(
        f'#define A_{n} 0x{v:04X}\n' for n, v in sym.items() if re.fullmatch(r'[a-z]\w*', n) and n not in noms and n not in d.tuiles), encoding='utf-8')
    sortie = tmp / 'programme.bin'
    p.dit = lance(cmoc, '--void-target', '--raw', f'--org={BASE:X}', f'--limit={base:X}', '--initial-s=DF00', '-i', f'--intdir={tmp}',
          f'-I{tmp}', f'-I{BIBLIO / "c"}', f'-I{p.dossier / "src"}', '-o', sortie, *p.sources, BIBLIO / 'c/squale.c',
          env=env, cwd=p.dossier)
    return Programme([(BASE, sortie.read_bytes()), (base, biblio)], BASE)


def fait_basic(p, tmp):
    d = dessin.prepare(p, tmp)
    sprites, images = d.sprites, d.images
    if len(sprites) > 100:
        raise Erreur('BASIC : cent sprites au plus')
    if max(map(len, (images, d.cartes, d.musiques, d.effets))) > 100:
        raise Erreur('BASIC : cent images, cartes, musiques et bruitages au plus, de chaque')
    try:
        texte = p.sources[0].read_text(encoding='utf-8')
    except UnicodeDecodeError:
        raise Erreur(f'src/{p.sources[0].name} : fichier illisible, UTF-8 attendu') from None
    lignes = basic.traduit(texte, sprites, images, p.sources[0].name, d.cartes, d.tuiles, d.musiques, d.effets)
    basic.verifie(lignes, p.sources[0].name)
    (tmp / 'programme.bas').write_text(''.join(t + '\n' for _, t in lignes), encoding='ascii')
    sq = {n: int(v, 16) for n, v in re.findall(r'^(\w+) EQU \$(\w+)', (BIBLIO / 'basic/sqlbasic.sym').read_text(), re.M)}
    b = bytearray((BIBLIO / 'basic/sqlbasic.bin').read_bytes())
    k, e, h = (sq[n] - 0x100 for n in ('hkey', 'hputc', 'hinit'))

    def table(nom, liste, suffixe=''):
        return nom + '\n' + ''.join(f'        FDB {n}{suffixe}\n' for n in liste)
    frappe = ''.join(t + '\r' for _, t in lignes).encode('ascii') + b'RUN\r'
    base, haut, sym = en_haut(
        '        INCLUDE "adresses.inc"\n'
        f'HKEY    EQU ${sq["hkey"]:04X}\nHPUTC   EQU ${sq["hputc"]:04X}\nNSPR    EQU {len(sprites)}\nNIMG    EQU {len(images)}\nNCAR    EQU {len(d.cartes)}\nNMUS    EQU {len(d.musiques)}\nNBRU    EQU {len(d.effets)}\n'
        '        ORG @BASE@\n        INCLUDE "pont.inc"\n'
        f'avant_k\n{dessin.fcb(b[k:k + 3])}avant_p\n{dessin.fcb(b[e:e + 3])}'
        + table('T_SPR', sprites) + table('T_EFF', sprites, '_e') + table('T_IMG', images) + table('T_CAR', d.cartes) + table('T_MUS', d.musiques) + table('T_BRU', d.effets) + d.source
        + 'texte\n' + dessin.fcb(frappe) + 'textef\n        INCLUDE "image.inc"\n        INCLUDE "decor.inc"\n        INCLUDE "musique.inc"\n        INCLUDE "sprites.inc"\n        INCLUDE "outils.inc"\n',
        tmp, 'pont', basic.POSX, dossiers=[BIBLIO / 'basic'])
    if PASSAGE + len(haut) > HAUT:
        raise Erreur(f'programme et dessins trop gros : {len(haut)} octets, {HAUT - PASSAGE} au plus')
    b[k:k + 3] = bytes([0x7E]) + sym['crochet'].to_bytes(2, 'big')          # JMP crochet
    b[e] = 0x39                                                             # RTS : rien ne s'affiche pendant la frappe
    if b[h] != 0x8E:
        raise Erreur('SQLBasic : « hinit » inattendu')
    b[h + 1:h + 3] = base.to_bytes(2, 'big')                                # haut de la mémoire de SQLBasic
    (tmp / 'deplace.asm').write_text(f"""        ORG ${DEPLACE:04X}
        ORCC #$50
        LDS #$3FF0
        LDX #${PASSAGE + len(haut):04X}
        LDU #${base + len(haut):04X}
suivant LDA ,-X
        STA ,-U
        CMPX #${PASSAGE:04X}
        BNE suivant
        JMP $0100
""")
    m, _ = assemble(tmp / 'deplace.asm', tmp, 'deplace')
    return Programme([(0x100, b), *m, (PASSAGE, haut)], DEPLACE)


def compile_(p, tmp):
    return {'asm': fait_asm, 'c': fait_c, 'basic': fait_basic}[p.langage](p, tmp)


FAUTE = re.compile(r'^(.*?)([\w-]+\.(?:asm|inc|c|h|bas|spr|img|til|map|mus|son)):(\d+)\s*:\s*(?:(warning|error):\s*)?(.*)$')


def essaie(d, fichier, texte):
    """Compile une copie du projet d, où « fichier » vaut « texte » ; rend (octets ou None, [{f, l, grave, m}]). Le projet n'est pas touché."""
    with tempfile.TemporaryDirectory(prefix='sqforge-') as t:
        c = Path(t) / d.name
        shutil.copytree(d, c, ignore=lambda _, noms: [n for n in noms if n == 'build' or n.endswith('.neuf')])
        (c / fichier).write_text(texte, encoding='utf-8')
        taille, sortie = None, ''
        try:
            p = Projet(c)
            p.dit = ''
            (c / 'build/tmp').mkdir(parents=True)
            taille = compile_(p, c / 'build/tmp').taille
            sortie = p.dit
        except Erreur as e:
            sortie = str(e)
        r = []
        for x in sortie.splitlines():
            m = FAUTE.match(x)
            f = m and next((n for n in (f'src/{m[2]}', f'dessins/{m[2]}') if (c / n).is_file()), None)
            if f:
                r.append({'f': f, 'l': int(m[3]), 'grave': m[4] != 'warning', 'm': m[5]})
            elif taille is None and not re.match(r'\d+ erreur', x) and x.strip():
                r.append({'f': '', 'l': 0, 'grave': True, 'm': x.replace(f'{c}/', '')})
        return taille, r


def construit(p, dit=print):
    """Fabrique tout ce que demande le projet ; rend {support: fichier}."""
    tmp = p.build / 'tmp'
    shutil.rmtree(tmp, ignore_errors=True)
    tmp.mkdir(parents=True)
    for s in supports_possibles(p):                           # une vieille sortie ne doit pas passer pour neuve
        s.unlink(missing_ok=True)
    prog = compile_(p, tmp)
    dit(f'{p.nom} : {prog.taille} octets, lancement en ${prog.lancement:04X}')
    for a, d in prog.morceaux:
        dit(f'  ${a:04X}-${a + len(d) - 1:04X}  {len(d)} octets')
    r = {}
    for s in p.supports:
        f = p.sortie(s)
        if s == 'cartouche':
            supports.cartouche(prog, f, tmp)
        elif s == 'cassette':
            supports.cassette(prog, f, tmp)
        else:
            supports.disquette(prog, f, tmp, p.nom)
        r[s] = f
        dit(f'  {s} : {f.relative_to(p.dossier)}, {f.stat().st_size} octets')
    return r


def supports_possibles(p):
    return [p.sortie(s) for s in SUPPORTS]
