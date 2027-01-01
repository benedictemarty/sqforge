# SPDX-License-Identifier: EUPL-1.2
"""Un projet : un dossier avec sqforge.toml, src/ et dessins/."""
import io
import json
import re
import shutil
import tempfile
import tomllib
import zipfile
import zlib
from pathlib import Path

from .commun import RACINE, Erreur

SUPPORTS = ('cartouche', 'cassette', 'disquette')
LANGAGES = {'asm': 'main.asm', 'c': 'main.c', 'basic': 'main.bas'}
EXTENSIONS = {'cartouche': '.rom', 'cassette': '.wav', 'disquette': '.imd'}


class Projet:
    def __init__(self, dossier):
        self.dossier = Path(dossier).resolve()
        f = self.dossier / 'sqforge.toml'
        try:
            t = tomllib.loads(f.read_text(encoding='utf-8'))
        except FileNotFoundError:
            raise Erreur(f'{self.dossier} : pas de sqforge.toml, ce n\'est pas un projet') from None
        except (tomllib.TOMLDecodeError, UnicodeDecodeError) as e:
            raise Erreur(f'sqforge.toml : {e}') from None
        self.nom = str(t.get('nom', self.dossier.name)).upper()
        if not re.fullmatch(r'[A-Z][A-Z0-9]{0,7}', self.nom):
            raise Erreur(f'sqforge.toml : nom « {self.nom} » : une lettre, puis lettres ou chiffres, huit au plus')
        self.langage = t.get('langage')
        if self.langage not in LANGAGES:
            raise Erreur('sqforge.toml : langage = "asm", "c" ou "basic"')
        sources = t.get('sources', ['src/' + LANGAGES[self.langage]])
        if not isinstance(sources, list) or not sources or not all(isinstance(s, str) for s in sources):
            raise Erreur('sqforge.toml : sources = ["src/..."]')
        if len(sources) > 1 and self.langage != 'c':
            raise Erreur('sqforge.toml : plusieurs sources en C seulement ; en assembleur, employer INCLUDE')
        self.sources = [self.fichier(s) for s in sources]
        self.supports = t.get('supports', list(SUPPORTS))
        if not isinstance(self.supports, list) or not self.supports or any(s not in SUPPORTS for s in self.supports):
            raise Erreur('sqforge.toml : supports = ["cartouche", "cassette", "disquette"], au moins un')
        self.build = self.dossier / 'build'

    def fichier(self, nom):
        p = (self.dossier / nom).resolve()
        if not p.is_relative_to(self.dossier):
            raise Erreur(f'{nom} : hors du projet')
        if not p.is_file():
            raise Erreur(f'{nom} : absent du projet')
        return p

    def dessins(self, ext):
        return sorted((self.dossier / 'dessins').glob('*' + ext))

    def sortie(self, support):
        return self.build / (self.nom.lower() + EXTENSIONS[support])


def nouveau(dossier, langage):
    d = Path(dossier)
    if langage not in LANGAGES:
        raise Erreur('langage : asm, c ou basic')
    if not re.fullmatch(r'[A-Za-z][A-Za-z0-9]{0,7}', d.name):
        raise Erreur(f'« {d.name} » : une lettre, puis lettres ou chiffres, huit au plus')
    if d.exists():
        raise Erreur(f'{d} existe déjà')
    shutil.copytree(RACINE / 'modeles' / langage, d)
    f = d / 'sqforge.toml'
    f.write_text(f.read_text(encoding='utf-8').replace('@NOM@', d.name.upper()), encoding='utf-8')
    return Projet(d)


def regle(projet, reglages):
    """Change nom, supports ou sources dans sqforge.toml ; le reste du fichier, commentaires compris, est gardé."""
    f = projet.dossier / 'sqforge.toml'
    avant = t = f.read_text(encoding='utf-8')
    for cle, v in reglages.items():
        if cle not in ('nom', 'supports', 'sources') or not (isinstance(v, str) or isinstance(v, list) and all(isinstance(x, str) for x in v)):
            raise Erreur(f'réglage « {cle} » incorrect')
        ligne = f'{cle} = ' + json.dumps(v, ensure_ascii=False)
        motif = rf'^{cle}[ \t]*=[ \t]*(?:"[^"\n]*"|\[[^\]]*\])'
        t = re.sub(motif, lambda _: ligne, t, count=1, flags=re.M) if re.search(motif, t, re.M) else ligne + '\n' + t
    f.write_text(t, encoding='utf-8')
    try:
        return Projet(projet.dossier)
    except Erreur:
        f.write_text(avant, encoding='utf-8')
        raise


def archive(projet, permis):
    """Le projet entier, sans build/, en un fichier zip."""
    b = io.BytesIO()
    with zipfile.ZipFile(b, 'w', zipfile.ZIP_DEFLATED) as z:
        for p in sorted(projet.dossier.rglob('*')):
            n = p.relative_to(projet.dossier).as_posix()
            if p.is_file() and permis.fullmatch(n):
                z.write(p, f'{projet.dossier.name}/{n}')
    return b.getvalue()


def desarchive(octets, racine, permis, maxi=8 << 20):
    """Crée un projet depuis un zip fait par « archive » ; rend son nom. Un projet existant n'est jamais touché."""
    try:
        with zipfile.ZipFile(io.BytesIO(octets)) as z:
            l = [i for i in z.infolist() if not i.is_dir()]
            if sum(i.file_size for i in l) > maxi or len(l) > 1000:
                raise Erreur('archive trop grosse')
            base = {i.filename.split('/')[0] for i in l}
            noms = {i.filename.partition('/')[2]: z.read(i) for i in l}
    except (zipfile.BadZipFile, NotImplementedError, RuntimeError, EOFError, zlib.error):
        raise Erreur('ce n\'est pas une archive zip lisible') from None
    if len(base) != 1 or 'sqforge.toml' not in noms or not re.fullmatch(r'[A-Za-z][A-Za-z0-9]{0,7}', nom := base.pop()):
        raise Erreur('ce n\'est pas un projet SqForge : un dossier avec sqforge.toml est attendu')
    if f := next((n for n in noms if not permis.fullmatch(n)), None):
        raise Erreur(f'fichier inattendu dans l\'archive : {f}')
    libre, k = nom, 2
    while (racine / libre).exists():
        libre, k = nom[:8 - len(str(k))] + str(k), k + 1
    with tempfile.TemporaryDirectory(dir=racine, prefix='.import-') as t:
        d = Path(t) / libre
        for n, o in noms.items():
            (d / n).parent.mkdir(parents=True, exist_ok=True)
            (d / n).write_bytes(o)
        Projet(d)                                             # refusé s'il est incorrect
        d.rename(racine / libre)
    return libre
