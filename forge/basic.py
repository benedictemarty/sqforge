# SPDX-License-Identifier: EUPL-1.2
"""Source BASIC de la forge : raccourcis « # » pour les dessins, lignes sans numéro, vérification par le vrai interpréteur."""
import re

from .commun import BIBLIO, Erreur, lance, outil

LIGNE = 238                                                   # le tampon de saisie de SQLBasic fait 240 octets
POSX = 0xE5F0                                                 # puis y, largeur ou tuile, hauteur ; voir biblio/basic/pont.inc

# raccourcis : arguments, sorte de dessin, premier numéro de USR
DESSINS = {'SPRITE': ('nom,x,y', 'sprite', 0), 'EFFACE': ('nom,x,y', 'sprite', 100), 'IMAGE': ('nom,x,y', 'image', 300), 'CARTE': ('nom,x,y', 'carte', 400),
           'MUSIQUE': ('nom', 'musique', 500), 'BRUITAGE': ('nom', 'effet', 600)}
DECOR = {'GENRE': ('variable,x,y', 202), 'TUILE': ('variable,x,y', 203), 'RETRACE': ('x,y,largeur,hauteur', 204), 'VUE': ('colonne,ligne', 205),
         'POSE': ('tuile,colonne,ligne', 206), 'SILENCE': ('', 207), 'CADENCE': ('battements', 208)}


def _arguments(s, i):
    """Découpe s à partir de i jusqu'à « : » ou la fin ; virgules hors parenthèses et guillemets. Rend (arguments, position)."""
    args, mot, prof, texte = [], '', 0, False
    while i < len(s) and (texte or s[i] != ':'):
        c = s[i]
        if c == '"':
            texte = not texte
        elif not texte:
            prof += (c == '(') - (c == ')')
            if c == ',' and not prof:
                args.append(mot.strip())
                mot, i = '', i + 1
                continue
        mot += c
        i += 1
    return args + [mot.strip()] if mot.strip() or args else [], i


def traduit(texte, sprites, images, nom='main.bas', cartes=(), tuiles=None, musiques=(), effets=()):
    """Rend [(ligne du source, texte BASIC)], trié par numéro, avec les raccourcis remplacés."""
    r, numero = {}, 0
    for n, s in enumerate(texte.splitlines(), 1):
        s = s.strip()
        if not s or s.startswith(("'", ';')):
            continue

        def faute(m):
            raise Erreur(f'src/{nom}:{n} : {m}')
        if not s.isascii() or not s.isprintable():
            faute('caractère inconnu du Squale (accents et tabulations interdits)')
        m = re.match(r'(\d+)\s*', s)
        if m:
            k, s = int(m[1]), s[m.end():]
            if k <= numero and k not in r:
                faute(f'numéro {k} après {numero}')
        else:
            k = numero + 10
        if k in r:
            faute(f'ligne {k} déjà écrite')
        if not s:
            faute('ligne vide')
        numero, o, i, guillemets = k, '', 0, False
        while i < len(s):
            guillemets ^= s[i] == '"'
            m = None if guillemets else re.match(r'#([A-Z]{3,})\b\s*', s[i:])
            if not m:
                o += s[i]
                i += 1
                continue
            mot, i = m[1], i + m.end()
            if mot == 'TOUCHES':
                o += 'USR(201)'
            elif mot == 'TRAME':
                o += 'ZZ=USR(200)'
            elif mot in DESSINS or mot in DECOR:
                a, i = _arguments(s, i)
                modele = DESSINS[mot][0] if mot in DESSINS else DECOR[mot][0]
                if len(a) != (modele.count(',') + 1 if modele else 0) or not all(a):
                    faute(f'#{mot} {modele}'.strip() + ' attendu')
                if mot in DESSINS:
                    liste, base = {'sprite': sprites, 'image': images, 'carte': cartes, 'musique': musiques, 'effet': effets}[DESSINS[mot][1]], DESSINS[mot][2]
                    if a[0] not in liste:
                        faute(f'#{mot} : dessin « {a[0]} » inconnu ; connus : ' + (', '.join(liste) or 'aucun'))
                    a, numero_usr, rend = a[1:], base + list(liste).index(a[0]), 'ZZ'
                else:
                    numero_usr, rend = DECOR[mot][1], 'ZZ'
                    if mot in ('GENRE', 'TUILE'):
                        rend, a = a[0], a[1:]
                    elif mot == 'POSE':                       # nom d'une tuile, ou calcul
                        a = [a[1], a[2], str((tuiles or {}).get(a[0], a[0]))]
                o += ''.join(f'POKE {POSX + k},{v}:' for k, v in enumerate(a)) + f'{rend}=USR({numero_usr})'
            else:
                faute(f'#{mot} inconnu : ' + ', '.join('#' + x for x in (*DESSINS, *DECOR, 'TRAME', 'TOUCHES')))
        o = f'{k} {o}'
        if len(o) > LIGNE:
            faute(f'ligne trop longue : {len(o)} caractères une fois traduite, {LIGNE} au plus')
        r[k] = (n, o)
    if not r:
        raise Erreur(f'src/{nom} : programme vide')
    return [r[k] for k in sorted(r)]


INSTRUCTIONS = ('LET PRINT IF GOTO GOSUB RETURN FOR NEXT CALL SUB LABEL LOCAL DIM INPUT READ DATA RESTORE REM ON RESUME END STOP CONT RUN NEW LIST CLEAR '
                'POKE DPOKE SWAP DELETE RENUMBER RENUM TRACE BREAK SYSTEM EXIT DIGITS CLS HGR COLOR CLRG PLOT GR TEXT MOVE DASH ARC SYMBOL FILL PLAY CSAVE '
                'CLOAD WINDOW DRAW EXECUTE ?').split()
DEBUT = re.compile('(' + '|'.join(map(re.escape, INSTRUCTIONS)) + r')|[A-Z][A-Z0-9_]*[%$]?\s*(\(.*\))?\s*=\s*\S')


def controle(lignes):
    """Ce que SQLBasic ne dirait qu'en marche : instruction inconnue, parenthèses, renvoi à une ligne absente. Rend [(ligne du source, faute)]."""
    numeros, r = {int(t.split(' ', 1)[0]) for _, t in lignes}, []
    for n, t in lignes:
        # les textes sont remplacés par des « " » pour que leur contenu ne compte pas
        t = re.sub(r'"[^"]*"?', lambda m: '"' * len(m[0]), t.split(' ', 1)[1].upper())
        suite = t
        while suite is not None:
            i = re.match(r'\s*', suite).end()
            if re.match('REM|DATA', suite[i:]):
                fin = re.search(':', suite[i:]) if suite[i:].startswith('DATA') else None
                suite = suite[i + fin.end():] if fin else None
                continue
            # une instruction va jusqu'à « : », THEN ou ELSE
            m = re.search(r':|THEN|ELSE', suite[i:])
            x, suite = (suite[i:i + m.start()], suite[i + m.end():]) if m else (suite[i:], None)
            x = x.strip()
            if x and not x.isdigit() and not DEBUT.match(x):
                r.append((n, f'instruction inconnue : {x}'))
            p = 0
            for c in x:
                p += (c == '(') - (c == ')')
                if p < 0:
                    break
            if p:
                r.append((n, f'parenthèses : {x}'))
            cibles = [x] if x.isdigit() else []
            if m := re.search(r'(?:GOTO|GOSUB|RESTORE|RESUME)\s*([0-9][0-9, ]*)$', x):
                cibles = re.findall(r'\d+', m[1])
            r += [(n, f'renvoi à la ligne {c}, absente') for c in cibles if int(c) not in numeros and not ('ERROR' in x and c == '0')]
    return r


def verifie(lignes, nom='main.bas'):
    """Contrôle le texte, puis tape chaque ligne dans SQLBasic, sur un 6809 simulé : il dit lui-même les fautes qu'il voit à la saisie."""
    if f := controle(lignes):
        raise Erreur('\n'.join(f'src/{nom}:{n} : {m}' for n, m in f))
    sortie = lance(outil('banc'), '-m', '4000000000', BIBLIO / 'basic/sqlbasic.bin',
                   entree=''.join(t + '\n' for _, t in lignes).encode('ascii'))
    # chaque ligne tapée revient en écho, suivie de l'erreur s'il y en a une
    fautes, courante = [], None
    par_texte = {t: n for n, t in lignes}
    for s in sortie.splitlines():
        s = s.strip()
        if s in par_texte:
            courante = par_texte[s]
        elif m := re.match(r'ERREUR (\d+)', s):
            fautes.append(f'src/{nom}:{courante} : erreur {m[1]} de SQLBasic')
    if fautes:
        raise Erreur('\n'.join(fautes))
    return sortie
