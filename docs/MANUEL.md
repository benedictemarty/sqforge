# Manuel

## Un projet

```
JEU/
  sqforge.toml
  src/main.asm | main.c | main.bas
  dessins/*.spr  sprites      dessins/*.img  images
  build/         résultat
```

```toml
nom = "JEU"                     # huit lettres ou chiffres au plus ; c'est aussi le nom sur la disquette
langage = "c"                   # asm, c ou basic
supports = ["cartouche", "cassette", "disquette"]
sources = ["src/main.c", "src/niveaux.c"]     # facultatif ; plusieurs en C seulement
```

| Support | Fichier | Sur la machine |
|---|---|---|
| cartouche | `.rom`, 64 Ko au plus | démarre seule |
| cassette | `.wav` | commande `E` du moniteur ; environ 90 secondes de bande pour 10 Ko |
| disquette | `.imd`, format FLEX | démarre seule ; le programme y est un fichier `.CMD` |

## Atelier

`./sqforge atelier [-d DOSSIER] [-p PORT]`. Il n'est ouvert qu'à cet ordinateur. Les projets sont dans `projets/`, que git ignore.

- **Ctrl+S** enregistre, **Ctrl+B** construit, **Ctrl+Entrée** lance. Construire enregistre d'abord. À la première erreur, l'atelier montre la ligne.
- **Sprites** : crayon, ligne, cadre, rectangle, disque, pot, pipette ; bouton droit : gomme. À l'enregistrement, la durée de chaque tracé s'affiche, en cycles ; une image en compte environ 17 500.
- **Importer une image** : PNG, JPEG… ramenés à 256 points et aux 15 couleurs du Squale. Le noir devient transparent. En ligne de commande : `./sqforge importer photo.png dessins/titre.img -l 128` (demande Pillow).
- **Cassette** : dans l'émulateur, taper `E`.
- Un fichier retiré va dans `build/corbeille`.

## Écran

256 x 256 points. x va vers la droite, **y vers le haut**, 0 en bas. Un dessin se place par son coin **haut** gauche, un texte par son coin **bas** gauche.
Couleurs : 0 blanc, 1 jaune, 2 rose, 3 rouge, 4 cyan, 5 vert, 6 bleu, 7 noir ; 8 à E : les mêmes en sombre.

## Dessins

Ce sont des textes ; `.` est transparent.

```
fond 7
sprite balle 4 3
glisse 1 0
.44.
4444
.44.
```

- Un sprite fait 32 points de côté au plus. Il donne `balle` (le dessin), `balle_e` (son effacement), `balle_l` et `balle_h` (sa taille), et `balle_g0`, `balle_g1`… (un par ligne `glisse`, x puis y vers le haut).
- **Un glissement** déplace le sprite sans l'effacer, donc sans clignotement : le tracer à la *nouvelle* place, le sprite étant à l'ancienne.
- Une image, `image NOM LARGEUR HAUTEUR`, fait 256 points de côté au plus.
- Le Squale n'a pas de sprites câblés : un sprite efface le décor sur lequel il passe. Garder x entre 0 et 256 moins la largeur.

## Assembleur

Modèle dans `modeles/asm`. Syntaxe : `NOM EQU`, `ORG`, `FCB`, `FDB`, `FCC "texte",0`, `RMB`, `INCLUDE` ; `$hex`, `%binaire`, `'c` ; une étiquette qui commence par un point est locale ; commentaires après `;`.

Commencer par `INCLUDE "depart.inc"`, qui va à l'étiquette `debut`. Finir par les bibliothèques voulues, `outils.inc` en dernier.

| Fichier | Contenu |
|---|---|
| `dessins.inc` | les dessins du projet |
| `petit.inc` | `petit` : lettres de 3 x 5, 64 par ligne |
| `image.inc` | `image` |
| `sprites.inc` | `sprite`, `motif`, `disque`, `polygon`, `prend`, `pose`, `copie`, `touche` |
| `outils.inc` | `prepare`, `efface`, `attente`, `trame`, `carre`, `ecris`, `dessin`, `touches`, `note`, `silence`, `son` |

L'usage de chaque routine est au-dessus d'elle, dans `biblio/asm`. Le plus souvent : A = x, B = y, X = données, et la couleur dans la variable `couleur` (constantes `BLANC` à `NOIR`).
Un `RMB` de moins de 256 octets est mis à zéro ; un plus grand n'est pas dans le programme, et son contenu de départ est quelconque.

## C

Le compilateur est CMOC : un sous-ensemble du C, `int` de 16 bits. `#include "squale.h"` donne tout :

| | |
|---|---|
| Machine | `prepare()` en premier, `efface()`, `trame()`, `touches()` |
| Tracés | `couleur(c)`, `point`, `ligne`, `rectangle`, `disque`, `polygone`, `ecris`, `petit`, `nombre` |
| Dessins | `sprite(x, y, balle)`, `sprite(x, y, balle_e)`, `image(x, y, titre)`, `collision(&a, &b)` |
| Son | `note(periode, volume)`, `son(registre, valeur)`, `silence()` |

Dans un bloc `asm { }`, une variable nommée `x`, `y`, `a`, `b`… se confond avec un registre. `printf` n'est pas branché à l'écran : employer `ecris` et `nombre`.

## BASIC

Le langage est celui de [SQLBasic](https://github.com/benedictemarty/SQLBasic/blob/main/docs/MANUEL.md), BASIC libre compatible avec le SBASIC ; il est embarqué dans le programme. Le SBASIC d'origine n'est ni fourni ni employé.
Les numéros de ligne sont facultatifs (`LABEL` sert de repère), et une ligne qui commence par `'` est une note, qui ne va pas dans le programme. La forge ajoute :

| Raccourci | Effet |
|---|---|
| `#SPRITE balle,X,Y` | trace |
| `#EFFACE balle,X,Y` | efface |
| `#IMAGE titre,X,Y` | image |
| `#TRAME` | attend l'image suivante |
| `T=#TOUCHES` | 1 gauche, 2 droite, 4 tir, 8 haut, 16 bas, additionnés |

Ils deviennent des `POKE` et des `USR` : la variable `ZZ` leur est réservée, et le vecteur de `USR` n'est plus libre. Le texte réellement tapé est dans `build/tmp/programme.bas`.
`RND(0)` tire un nombre nouveau ; `RND(1)` répète le dernier.

La construction signale les instructions inconnues, les parenthèses, les renvois à une ligne absente et ce que l'interpréteur refuse à la saisie. Le reste (types, arguments) ne se voit qu'en marche : `ERREUR n LIGNE n`.
Au démarrage, la machine relit le texte avant de lancer. Ce texte reste en mémoire, en plus du programme.

## Mémoire

| Adresses | Assembleur et C | BASIC |
|---|---|---|
| `$0000-$0FFF` | libre | SQLBasic, dès `$0100` |
| `$1000-$BDFF` | programme ; en C, bibliothèque et dessins à la fin | programme, variables |
| `$BE00-$C1FF` | libre en marche ; sert au chargement | variables |
| `$C200-$DEFF` | libre, pile sous `$DF00` | variables, puis texte et dessins |
| `$E000-$E1FF` | `polygon`, `polygone` | |
| `$E600-$FFFF` | moniteur et circuits | moniteur et circuits |
