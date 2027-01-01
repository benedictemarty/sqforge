# SPDX-License-Identifier: EUPL-1.2
"""Ce que l'éditeur sait d'un projet : ressources, routines de la bibliothèque et mots des langages, lus dans les fichiers eux-mêmes."""
import re

from .basic import DECOR, DESSINS, INSTRUCTIONS
from .commun import BIBLIO
from .dessin import NOM

FONCTIONS = ('ABS SGN INT SQR SIN COS TAN ATN EXP LOG RND LEN ASC VAL HEX PEEK DPEEK FRE POS CHR$ STR$ INCH$ LEFT$ RIGHT$ MID$ STRING$ INSTR POINT PI ERL ERR USR CVT '
             'THEN ELSE TO STEP ERROR OFF USING TAB SPC NOT AND OR MOD').split()
RACCOURCIS = {'SPRITE': 'trace un sprite', 'EFFACE': 'efface un sprite', 'IMAGE': 'affiche une image', 'CARTE': 'trace une carte, sur un écran vide', 'MUSIQUE': 'lance un air ; #TRAME le fait avancer',
              'BRUITAGE': 'lance un bruitage, sur la troisième voie', 'GENRE': 'genre de la tuile sous un point, 255 hors de la vue', 'TUILE': 'numéro de la tuile sous un point, 255 hors de la vue',
              'RETRACE': 'remet le décor sous un sprite effacé', 'VUE': 'montre une autre partie de la carte', 'POSE': 'change une case de la carte', 'SILENCE': 'arrête musique et bruitage',
              'CADENCE': 'battements de musique par #TRAME', 'TRAME': 'attend l\'image suivante et fait avancer la musique', 'TOUCHES': '1 gauche, 2 droite, 4 tir, 8 haut, 16 bas, additionnés'}
SORTES = {'.spr': 'sprite', '.img': 'image', '.til': 'tuiles', '.map': 'carte', '.mus': 'musique', '.son': 'bruitage'}

_BR = {'RA': 'toujours', 'RN': 'jamais', 'HI': 'si plus grand, sans signe', 'LS': 'si plus petit ou égal, sans signe', 'CC': 'si C = 0', 'HS': 'si plus grand ou égal, sans signe', 'CS': 'si C = 1',
       'LO': 'si plus petit, sans signe', 'NE': 'si différent (Z = 0)', 'EQ': 'si égal (Z = 1)', 'VC': 'si V = 0', 'VS': 'si V = 1', 'PL': 'si positif (N = 0)', 'MI': 'si négatif (N = 1)',
       'GE': 'si plus grand ou égal, avec signe', 'LT': 'si plus petit, avec signe', 'GT': 'si plus grand, avec signe', 'LE': 'si plus petit ou égal, avec signe'}
_MEM = {'NEG': 'oppose', 'COM': 'inverse tous les bits', 'LSR': 'décale à droite, 0 entre, le bit sorti va dans C', 'ROR': 'tourne à droite à travers C', 'ASR': 'décale à droite en gardant le signe',
        'ASL': 'décale à gauche, 0 entre, le bit sorti va dans C', 'LSL': 'comme ASL', 'ROL': 'tourne à gauche à travers C', 'DEC': 'retire 1, sans changer C', 'INC': 'ajoute 1, sans changer C',
        'TST': 'compare à zéro', 'CLR': 'met à zéro'}
_ACC = {'SUB': 'soustrait de {}', 'CMP': 'compare à {}, sans le changer', 'SBC': 'soustrait de {}, avec la retenue C', 'AND': 'ET avec {}', 'BIT': 'ET avec {}, sans le changer', 'LD': 'charge {}',
        'ST': 'range {}', 'EOR': 'OU exclusif avec {}', 'ADC': 'ajoute à {}, avec la retenue C', 'OR': 'OU avec {}', 'ADD': 'ajoute à {}'}


def instructions():
    """{instruction du 6809 ou directive: explication}."""
    r = {'NOP': 'ne fait rien', 'SYNC': 'attend une interruption', 'DAA': 'corrige A après une addition décimale', 'SEX': 'étend le signe de B dans A', 'RTS': 'retour de sous-programme',
         'ABX': 'ajoute B, sans signe, à X', 'RTI': 'retour d\'interruption', 'MUL': 'D = A x B, sans signe', 'SWI': 'interruption logicielle', 'SWI2': 'interruption logicielle 2', 'SWI3': 'interruption logicielle 3',
         'ORCC': 'met à 1 des bits de CC', 'ANDCC': 'met à 0 des bits de CC', 'CWAI': 'ET avec CC, puis attend une interruption', 'EXG': 'échange deux registres', 'TFR': 'copie un registre dans un autre : TFR source,arrivée',
         'JMP': 'saut', 'JSR': 'appel de sous-programme', 'BSR': 'appel de sous-programme, à moins de 128 octets', 'LBSR': 'appel de sous-programme, n\'importe où',
         'INCLUDE': 'insère un fichier', 'EQU': 'donne une valeur à une étiquette', 'ORG': 'adresse de la suite', 'RMB': 'réserve des octets', 'FCB': 'octets', 'FDB': 'mots de 16 bits', 'FCC': 'texte', 'SETDP': 'page directe supposée'}
    for k, v in _BR.items():
        r['B' + k], r['LB' + k] = f'branchement court : {v}', f'branchement long : {v}'
    for k, v in _MEM.items():
        r[k] = v + ' : un octet en mémoire'
        r.update({k + x: f'{v} : {x}' for x in 'AB'})
    for k, v in _ACC.items():
        r.update({k + x: v.format(x) for x in 'AB'})
    for x in ('D', 'X', 'Y', 'U', 'S'):
        r.update({k + x: _ACC[k].format(x) for k in ('CMP', 'LD', 'ST')})
    r.update(ADDD=_ACC['ADD'].format('D'), SUBD=_ACC['SUB'].format('D'))
    r.update({'LEA' + x: f'calcule une adresse dans {x}' for x in 'XYSU'})
    for x in 'SU':
        r['PSH' + x], r['PUL' + x] = f'empile des registres sur {x}', f'dépile des registres de {x}'
    return r


def ressources(d):
    """Noms déclarés par les fichiers de dessins/ : [{n, s sorte, f fichier, l ligne, d détail, x noms dérivés}]. Un fichier fautif donne ce qu'on y lit."""
    r = []
    for f in sorted((d / 'dessins').glob('*')):
        s = SORTES.get(f.suffix)
        if not s:
            continue
        nom, jeu = f'dessins/{f.name}', None
        for n, x in enumerate(f.read_text(encoding='utf-8', errors='replace').splitlines(), 1):
            if s == 'sprite':
                if m := re.match(rf'sprite ({NOM}) (\d+) (\d+)\s*$', x):
                    r.append({'n': m[1], 's': s, 'f': nom, 'l': n, 'd': f'{m[2]} x {m[3]} points', 'x': [m[1] + '_e']})
                elif (m := re.match(r'glisse (-?\d+) (-?\d+)', x)) and r and r[-1]['f'] == nom:
                    r[-1]['x'].append(f'{r[-1]["n"]}_g{len(r[-1]["x"]) - 1}')
            elif s == 'tuiles':
                if m := re.match(rf'tuiles ({NOM}) (\d+)', x):
                    jeu = m[1]
                    r.append({'n': jeu, 's': s, 'f': nom, 'l': n, 'd': f'tuiles de {m[2]} points', 'x': []})
                elif (m := re.match(rf'tuile (\S) ({NOM})(?: (\d+))?\s*$', x)) and jeu:
                    r[-1]['x'].append(f'{jeu}_{m[2]}')
            elif m := re.match(rf'(image|carte|musique|effet) ({NOM})\b(.*)', x):
                r.append({'n': m[2], 's': s, 'f': nom, 'l': n, 'd': {'image': ' x '.join(m[3].split()) + ' points', 'carte': m[3].strip(), 'musique': f'{m[3].strip()} battements par pas'}.get(m[1], ''), 'x': []})
    textes = '\n'.join(p.read_text(encoding='utf-8', errors='replace') for p in sorted((d / 'src').glob('*')) if p.is_file())
    for x in r:
        x['u'] = len(re.findall(r'\b(?:' + '|'.join([x['n'], *x['x']]) + r')\b', textes))
        if x['s'] == 'tuiles':                                # un jeu sert par ses cartes
            x['u'] += sum(y['s'] == 'carte' and y['d'].split()[:1] == [x['n']] for y in r)
    return r


def routines_c():
    t, r = (BIBLIO / 'c/squale.h').read_text(encoding='utf-8'), []
    for m in re.finditer(r'^([a-z]\w*) \**(\w+)\((.*?)\);[ \t]*(?:/\* (.*?) \*/)?$', t, re.M):
        r.append({'n': m[2], 's': 'routine', 'g': m[0].split(';')[0], 'a': [] if m[3] == 'void' else [a.split()[-1].strip('*') for a in m[3].split(',')], 'd': m[4] or ''})
    for m in re.finditer(r'enum \{(.*?)\}', t):
        r += [{'n': x.split('=')[0].strip(), 's': 'constante', 'd': ''} for x in m[1].split(',')]
    r += [{'n': n, 's': 'type', 'd': d} for n, d in (('octet', '0 à 255'), ('mot', '0 à 65535'), ('rect_t', 'x, y du haut, l, h'))]
    return r + [{'n': 'SOMBRE', 's': 'constante', 'd': 'ajouté à une couleur, la rend sombre'}, {'n': 'TAILLE_CARTE', 's': 'constante', 'd': 'octets d\'une carte, pour en garder une copie'}]


def routines_asm():
    """Étiquettes de la bibliothèque précédées d'un commentaire, et variables que ces commentaires citent entre « »."""
    r = []
    for f in sorted((BIBLIO / 'asm').glob('*.inc')):
        t = f.read_text(encoding='utf-8')
        trouve = [(m[2], ' '.join(x.strip('; ') for x in m[1].splitlines())) for m in re.finditer(r'((?:^;.*\n)+)^([a-z]\w*) ', t, re.M) if not re.match(r'(car|mus|pol|spr)_', m[2])]
        cites = {c for _, d in trouve for c in re.findall(r'« (\w+) »', d)}
        r += [{'n': n, 's': 'routine', 'g': f.name, 'd': d} for n, d in trouve]
        r += [{'n': n, 's': 'variable', 'g': f.name, 'd': 'variable de la bibliothèque'} for n in sorted(cites) if re.search(rf'^{n}\s+(RMB|FCB|FDB)', t, re.M) and n not in dict(trouve)]
        if f.name == 'adresses.inc':
            r += [{'n': m[1], 's': 'constante', 'g': f.name, 'd': m[2] + (' ; ' + m[3].strip() if m[3] else '')} for m in re.finditer(r'^([A-Z]\w*)\s+EQU\s+(\S+)[ \t]*(?:; *(.*))?$', t, re.M)]
    return r


def mots(langage):
    if langage == 'c':
        return routines_c()
    if langage == 'asm':
        return routines_asm() + [{'n': k, 's': 'instruction', 'd': v} for k, v in instructions().items()]
    modeles = {k: v[0] for k, v in (*DESSINS.items(), *DECOR.items())}
    return ([{'n': '#' + k, 's': 'routine', 'g': f'#{k} {modeles.get(k, "")}'.strip(), 'a': [a for a in modeles.get(k, '').split(',') if a], 'd': d} for k, d in RACCOURCIS.items()]
            + [{'n': k, 's': 'instruction', 'd': ''} for k in INSTRUCTIONS if k != '?'] + [{'n': k, 's': 'fonction', 'd': ''} for k in FONCTIONS])
