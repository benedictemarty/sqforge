# SPDX-License-Identifier: EUPL-1.2
"""Ligne de commande : sqforge --help."""
import argparse
import subprocess
import sys
from pathlib import Path

from . import chaine, dessin, projet
from .commun import RACINE, VERSION, Erreur, lance, phosquale


def emulateur():
    d = phosquale()
    if not d:
        raise Erreur('émulateur absent : mettre Phosquale, construit, à côté de ce dossier, ou son chemin dans la variable PHOSQUALE')
    return d / 'phosquale'


def options_support(support, fichier):
    return {'cartouche': ['-c', fichier], 'cassette': ['-t', fichier, '--turbo-tape', '--type-keys', 'e'],
            'disquette': ['--disk', fichier]}[support]


def choisit(p, support):
    support = support or p.supports[0]
    if support not in p.supports:
        raise Erreur(f'{p.nom} ne fabrique pas de {support} : voir « supports » dans sqforge.toml')
    return support


def ecran(p, support, sortie, images=400, touches=None, dit=print):
    """Lance sans fenêtre et copie l'écran ; .png si Pillow est là, sinon .ppm."""
    support = choisit(p, support)
    f = chaine.construit(p, dit)[support]
    ppm = Path(sortie).with_suffix('.ppm')
    plus = ['--type-keys', touches, '--type-at', str(images // 2)] if touches and support != 'cassette' else []
    lance(emulateur(), '--rom', 'libre', '--no-config', '-n', '-f', images, *options_support(support, f), *plus, '--screenshot', ppm)
    if Path(sortie).suffix == '.png':
        from PIL import Image
        Image.open(ppm).save(sortie)
        ppm.unlink()
    return sortie


def main(argv=None):
    a = argparse.ArgumentParser(prog='sqforge', description='Forge logicielle pour le Squale d\'Apollo 7 : assembleur, C et BASIC.')
    a.add_argument('-V', '--version', action='version', version=f'SqForge {VERSION}')
    s = a.add_subparsers(dest='commande', required=True, metavar='COMMANDE')
    c = s.add_parser('nouveau', help='crée un projet')
    c.add_argument('langage', choices=list(projet.LANGAGES))
    c.add_argument('dossier')
    c = s.add_parser('construire', help='fabrique cartouche, cassette et disquette')
    c.add_argument('dossier', nargs='?', default='.')
    c = s.add_parser('lancer', help='construit, puis ouvre l\'émulateur')
    c.add_argument('dossier', nargs='?', default='.')
    c.add_argument('-s', '--support', choices=projet.SUPPORTS)
    c = s.add_parser('ecran', help='construit, lance sans fenêtre et copie l\'écran')
    c.add_argument('dossier')
    c.add_argument('sortie', help='fichier .png ou .ppm')
    c.add_argument('-s', '--support', choices=projet.SUPPORTS)
    c.add_argument('-f', '--images', type=int, default=400, help='durée, 50 images par seconde')
    c = s.add_parser('importer', help='convertit une image PNG, JPEG... en .img')
    c.add_argument('source')
    c.add_argument('sortie')
    c.add_argument('-l', '--largeur', type=int)
    c.add_argument('-H', '--hauteur', type=int)
    c.add_argument('--garder-noir', action='store_true', help='trace aussi le noir, sinon transparent')
    c = s.add_parser('atelier', help='ouvre l\'atelier dans le navigateur')
    c.add_argument('-d', '--dossier', default=str(RACINE / 'projets'), help='dossier des projets')
    c.add_argument('-p', '--port', type=int, default=8095)
    c.add_argument('--sans-navigateur', action='store_true')
    o = a.parse_args(argv)
    try:
        if o.commande == 'nouveau':
            p = projet.nouveau(o.dossier, o.langage)
            print(f'{p.dossier} créé : modifier {p.sources[0].relative_to(p.dossier)}, puis « sqforge lancer {o.dossier} »')
        elif o.commande == 'construire':
            chaine.construit(projet.Projet(o.dossier))
        elif o.commande == 'lancer':
            p = projet.Projet(o.dossier)
            support = choisit(p, o.support)
            e = emulateur()
            f = chaine.construit(p)[support]
            return subprocess.call([e, '--rom', 'libre', *options_support(support, f)], cwd=p.build)
        elif o.commande == 'ecran':
            print(ecran(projet.Projet(o.dossier), o.support, o.sortie, o.images))
        elif o.commande == 'importer':
            l, h, n = dessin.importe(o.source, o.sortie, largeur=o.largeur, hauteur=o.hauteur, fond=not o.garder_noir)
            print(f'{o.sortie} : {l} x {h} points, {n} octets dans le programme')
        else:
            from .serveur import sert
            sert(Path(o.dossier), o.port, not o.sans_navigateur)
    except Erreur as e:
        print(e, file=sys.stderr)
        return 1
    except KeyboardInterrupt:
        return 130
    return 0


if __name__ == '__main__':
    sys.exit(main())
