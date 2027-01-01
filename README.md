# SqForge

Forge logicielle pour le Squale d'Apollo 7 (6809, 1984) : écrire en **assembleur**, en **C** ou en **BASIC**, dessiner, puis fabriquer une **cartouche**, une **cassette** et une **disquette** qui démarrent seules.

![L'atelier : dessin d'un sprite, et le programme dans l'émulateur](docs/atelier.png)

![L'éditeur de cartes, et l'exemple « mine » en marche](docs/carte.png)

![L'éditeur de musique](docs/musique.png)

![L'éditeur de code](docs/code.png)

![Le débogueur : arrêté dans une fonction C](docs/debogue.png)

**Version 0.9.0.** Essayé dans l'émulateur Phosquale, avec le moniteur libre et le moniteur d'origine ; **jamais sur un vrai Squale**.

⚠️ Avertissement : ce programme est un programme généré par Claude Code sous la supervision d'un être humain : il a été utilisé pour améliorer, développer, rendre compatible ou traduire ce logiciel.

## Installer

La forge est un seul exécutable, `sqforge`, sans rien d'autre à installer pour l'assembleur et le BASIC. Le faire demande Go 1.24 ou plus récent :

```sh
make               # ./sqforge ; sans make : go build ./cmd/sqforge
make executables   # Linux, Windows et macOS, dans build/executables
make cmoc          # le compilateur C, sous Linux : télécharge et compile lwtools et CMOC dans build/ ; demande curl, g++, flex et bison
```

Le programme Windows a été essayé sous Wine, sans le C ; celui de macOS, jamais. Ailleurs que sous Linux, le C demande `cmoc` et `lwasm` dans le PATH.

L'atelier a sa propre machine et son débogueur, sans rien installer. Les commandes `lancer` et `ecran` demandent [Phosquale](https://github.com/benedictemarty/Phosquale), construit, à côté du dossier de `sqforge`, ou son chemin dans la variable `PHOSQUALE`. Avec son `make web`, l'atelier propose aussi d'y ouvrir le programme.

## Commencer

```sh
./sqforge atelier                  # dans le navigateur : éditeur, dessin, construction, machine, débogueur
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
| `exemples/record` | BASIC | un jeu de réflexes dont les records restent sur la disquette |

## Documents

[Manuel](docs/MANUEL.md) · [Architecture](docs/ARCHITECTURE.md) · [Plan agile](docs/AGILE_PLAN.md) · [Décisions](docs/adr)

`make -j4 tests` lance tous les essais ; il faut `gcc`, Node, et Phosquale à côté. Playwright sert à l'essai de l'atelier, sauté s'il manque.

## Origine et licence

EUPL 1.2, voir [LICENSE](LICENSE). L'assembleur, les convertisseurs et les supports de `internal/`, portés du C en Go, l'amorce et les bibliothèques `outils.inc`, `sprites.inc` et `petit.inc` viennent de Phosquale (d95b6d5) ; l'interpréteur de `biblio/basic` et son banc d'essai (`internal/sqlbasic`), de [SQLBasic](https://github.com/benedictemarty/SQLBasic) 0.9.0 (43ceb73) ; la machine de l'atelier (`web/coeur.js`, `web/coeur.wasm`) est le cœur de Phosquale (a7e5764), avec son moniteur libre ; tous du même auteur. L'éditeur de code est [CodeMirror 6](https://codemirror.net), sous licence MIT (`web/codemirror.LICENCE.txt`).
[CMOC](http://sarrazip.com/dev/cmoc.html) (Pierre Sarrazin) et [lwtools](http://www.lwtools.ca/) (William Astle), sous GPL 3, ne sont pas inclus : `make cmoc` les télécharge.
