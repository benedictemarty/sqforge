# SqForge

Forge logicielle pour le Squale d'Apollo 7 (6809, 1984) : écrire en **assembleur**, en **C** ou en **BASIC**, dessiner, puis fabriquer une **cartouche**, une **cassette** et une **disquette** qui démarrent seules.

![L'atelier : dessin d'un sprite, et le programme dans l'émulateur](docs/atelier.png)

![L'éditeur de cartes, et l'exemple « mine » en marche](docs/carte.png)

![L'éditeur de musique](docs/musique.png)

![L'éditeur de code](docs/code.png)

**Version 0.4.0.** Essayé dans l'émulateur Phosquale, avec le moniteur libre et le moniteur d'origine ; **jamais sur un vrai Squale**.

⚠️ Avertissement : ce programme est un programme généré par Claude Code sous la supervision d'un être humain : il a été utilisé pour améliorer, développer, rendre compatible ou traduire ce logiciel.

## Installer

Il faut Linux, `make`, `gcc` et Python 3.11 ou plus récent.

```sh
make             # les outils ; suffit pour l'assembleur et le BASIC
make cmoc        # le compilateur C : télécharge et compile lwtools et CMOC dans build/ ; demande curl, g++, flex et bison
```

Pour lancer les programmes, mettre [Phosquale](https://github.com/benedictemarty/Phosquale), construit, à côté de ce dossier, ou son chemin dans la variable `PHOSQUALE`. L'émulateur intégré à l'atelier demande aussi son `make web`.

## Commencer

```sh
./sqforge atelier                  # dans le navigateur : éditeur, dessin, construction, émulateur
```

ou en ligne de commande :

```sh
./sqforge nouveau c projets/JEU    # ou asm, ou basic
./sqforge lancer projets/JEU       # construit et ouvre l'émulateur ; -s cassette, -s disquette
./sqforge construire projets/JEU   # build/jeu.rom, build/jeu.wav, build/jeu.imd
```

| Exemple | Langage | Montre |
|---|---|---|
| `exemples/vitrine` | assembleur | image, disque, polygone, petites lettres, sprite sans clignotement, son |
| `exemples/cueille` | C | un petit jeu complet : collisions, points, temps |
| `exemples/mine` | C | un décor en tuiles de deux écrans, murs, objets, musique et bruitages |
| `exemples/etoiles` | BASIC | un vaisseau au clavier |

## Documents

[Manuel](docs/MANUEL.md) · [Architecture](docs/ARCHITECTURE.md) · [Plan agile](docs/AGILE_PLAN.md) · [Décisions](docs/adr)

`make -j4 tests` lance tous les essais ; il faut pytest, et Phosquale à côté. Node et Playwright servent à l'essai de l'atelier, sauté s'ils manquent.

## Origine et licence

EUPL 1.2, voir [LICENSE](LICENSE). Les outils de `outils/`, l'amorce et les bibliothèques `outils.inc`, `sprites.inc` et `petit.inc` viennent de Phosquale (d95b6d5) ; l'interpréteur de `biblio/basic` et son banc d'essai, de [SQLBasic](https://github.com/benedictemarty/SQLBasic) 0.9.0 (43ceb73) ; tous du même auteur. L'éditeur de code est [CodeMirror 6](https://codemirror.net), sous licence MIT (`web/codemirror.LICENCE.txt`).
[CMOC](http://sarrazip.com/dev/cmoc.html) (Pierre Sarrazin) et [lwtools](http://www.lwtools.ca/) (William Astle), sous GPL 3, ne sont pas inclus : `make cmoc` les télécharge.
