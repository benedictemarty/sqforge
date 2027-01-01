# SPDX-License-Identifier: EUPL-1.2
"""Chemins, erreurs et lancement des outils."""
import os
import shutil
import subprocess
from pathlib import Path

RACINE = Path(__file__).resolve().parent.parent
OUTILS = RACINE / 'build' / 'outils'
BIBLIO = RACINE / 'biblio'
VERSION = (RACINE / 'VERSION').read_text().strip()


class Erreur(Exception):
    """Faute de l'utilisateur ou de son programme : montrée telle quelle, sans trace."""


def outil(nom):
    p = OUTILS / nom
    if not p.exists():
        raise Erreur(f'outil « {nom} » absent : lancer « make » dans {RACINE}')
    return p


def lance(*mots, entree=None, env=None, cwd=None):
    """Lance un outil ; rend ce qu'il affiche, ou lève Erreur avec ses messages."""
    try:
        r = subprocess.run([str(m) for m in mots], input=entree, capture_output=True, env=env, cwd=cwd, timeout=300)
    except subprocess.TimeoutExpired:
        raise Erreur(f'{Path(str(mots[0])).name} : trop long, arrêté') from None
    except OSError as e:
        raise Erreur(f'{mots[0]} : {e.strerror}') from None
    texte = (r.stderr + r.stdout).decode('utf-8', 'replace').strip()
    if r.returncode:
        raise Erreur(texte or f'{Path(str(mots[0])).name} : échec ({r.returncode})')
    return texte


def phosquale():
    """Dossier de l'émulateur : variable PHOSQUALE, sinon ../Phosquale ; None s'il n'y est pas."""
    d = Path(os.environ.get('PHOSQUALE') or RACINE.parent / 'Phosquale')
    return d if (d / 'phosquale').exists() else None


def compilateur_c():
    """(cmoc, environnement) ; lwasm et lwlink doivent être dans le PATH de cmoc."""
    b = RACINE / 'build' / 'cmoc' / 'bin'
    env = dict(os.environ, PATH=f"{b}{os.pathsep}{os.environ.get('PATH', '')}")
    c = shutil.which('cmoc', path=env['PATH'])
    if not c or not shutil.which('lwasm', path=env['PATH']):
        raise Erreur(f'compilateur C absent : lancer « make cmoc » dans {RACINE}')
    return c, env
