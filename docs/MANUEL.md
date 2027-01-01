# Manuel

## Un projet

```
JEU/
  sqforge.toml
  src/main.asm | main.c | main.bas
  dessins/*.spr  sprites      dessins/*.img  images
                 dessins/*.til  tuiles       dessins/*.map  cartes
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
- **Tuiles et cartes** : *Ajouter un fichier* `decors.til`, puis `niveau.map`. Dans une carte, choisir une tuile et peindre avec les mêmes outils ; le bouton droit remet la première tuile du jeu. Les traits jaunes marquent les limites d'un écran.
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

## Décors en tuiles

Un décor est une **carte** faite de **tuiles** carrées de 8, 16 ou 32 points. Sa carte peut dépasser l'écran, jusqu'à 255 tuiles de côté : la **vue** en montre une partie.

```
tuiles roches 16            carte niveau roches 5 3
tuile . vide 0              #####
(16 lignes de dessin)       #...#
tuile # mur 1               #####
(16 lignes de dessin)
```

Une tuile a un signe (un seul caractère, sauf l'espace et `;`), un nom et un **genre**, nombre libre de 0 à 255 : 1 pour les murs, 2 pour les objets… Le programme teste le genre sans connaître chaque tuile. Un jeu compte 93 tuiles au plus. Le fond est noir.

| C | Assembleur (`decor.inc`) | BASIC | Effet |
|---|---|---|---|
| `montre_carte(x, y, niveau)` | `montre_carte` : X, A, B | `#CARTE niveau,X,Y` | trace la carte, sur un écran vide, jusqu'aux bords droit et bas |
| `vue_carte(colonne, ligne)` | `vue_carte` : A, B | `#VUE C,L` | montre une autre partie |
| `genre_en(x, y)` | `tuile_en` : A, B ; genre dans B | `#GENRE G,X,Y` | genre sous un point de l'écran ; 255 hors de la vue |
| `tuile_en(x, y)` | `tuile_en` ; numéro dans A | `#TUILE N,X,Y` | numéro de la tuile |
| `pose_tuile(colonne, ligne, roches_mur)` | `pose_tuile` : A, B, `tuile` | `#POSE roches_mur,C,L` | change une case, dans la carte et à l'écran |
| `retrace(x, y, l, h)` | `retrace` : A, B, `large`, `haute` | `#RETRACE X,Y,L,H` | remet le décor sous un sprite effacé |

En BASIC, `G` et `N` sont des variables à vous, où la réponse est rangée.

- **Colonne et ligne** se comptent depuis le haut gauche de la carte, à partir de 0. Celles d'un point de l'écran : `(x - x0) / côté + colonne de la vue` et `(y0 - y) / côté + ligne de la vue`, où x0, y0 est le coin donné à `montre_carte`.
- **Collision avec les murs** : tester le genre aux quatre coins de la nouvelle place. C'est suffisant tant que le sprite n'est pas plus grand qu'une tuile.
- **Sprite sur un décor** : tracer `nom_e`, puis `retrace` à l'ancienne place, puis le sprite à la nouvelle. Sur des cases vides, un glissement suffit, sans clignotement.
- **Changer d'écran** : effacer les sprites et retracer le décor sous eux avant `vue_carte`, qui ne touche que les cases différentes.
- **Recommencer un niveau** : `pose_tuile` modifie la carte elle-même. En C, jouer sur une copie, comme `exemples/mine` ; sa taille est `TAILLE_CARTE(niveau)`.
- **Pas de défilement au point près** : la puce du Squale ne sait pas déplacer l'image. Dans `exemples/mine`, sous l'émulateur, tracer 16 x 14 tuiles prend 0,29 seconde, et passer d'un écran à l'autre 0,25 seconde.

## Assembleur

Modèle dans `modeles/asm`. Syntaxe : `NOM EQU`, `ORG`, `FCB`, `FDB`, `FCC "texte",0`, `RMB`, `INCLUDE` ; `$hex`, `%binaire`, `'c` ; une étiquette qui commence par un point est locale ; commentaires après `;`.

Commencer par `INCLUDE "depart.inc"`, qui va à l'étiquette `debut`. Finir par les bibliothèques voulues, `outils.inc` en dernier.

| Fichier | Contenu |
|---|---|
| `dessins.inc` | les dessins du projet |
| `petit.inc` | `petit` : lettres de 3 x 5, 64 par ligne |
| `image.inc` | `image` |
| `decor.inc` | décors, avant `sprites.inc` |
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
| Décor | voir « Décors en tuiles » |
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
| `#CARTE`, `#VUE`, `#GENRE`, `#TUILE`, `#POSE`, `#RETRACE` | voir « Décors en tuiles » |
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
