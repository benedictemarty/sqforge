# SPDX-License-Identifier: EUPL-1.2
"""Un projet : un dossier avec sqforge.toml, src/ et dessins/."""
import re
import shutil
import tomllib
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
