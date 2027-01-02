# Manuel

## Un projet

```
JEU/
  sqforge.toml
  src/main.asm | main.c | main.bas
  dessins/*.spr  sprites      dessins/*.img  images
                 dessins/*.til  tuiles       dessins/*.map  cartes
                 dessins/*.mus  musiques     dessins/*.son  bruitages
                 dessins/*.fil  objets 3D    dessins/*.dat  fichiers
  build/         résultat
```

```toml
nom = "JEU"                     # huit lettres ou chiffres au plus ; c'est aussi le nom sur la disquette
langage = "c"                   # asm, c ou basic
supports = ["cartouche", "cassette", "disquette"]
sources = ["src/main.c", "src/niveaux.c"]     # facultatif ; plusieurs en C seulement
bibliotheques = ["commun"]                    # facultatif ; ressources partagées entre projets
```

`sqforge aide` montre toutes les commandes.

| Support | Fichier | Sur la machine |
|---|---|---|
| cartouche | `.rom`, 64 Ko au plus | démarre seule |
| cassette | `.wav` | commande `E` du moniteur ; environ 90 secondes de bande pour 10 Ko |
| disquette | `.imd`, format FLEX | démarre seule ; le programme y est un fichier `.CMD` |

### Bibliothèques partagées

Pour réutiliser des ressources **et du code** d'un projet à l'autre au lieu de les recopier, on les met dans une **bibliothèque** : un dossier rangé à côté des projets, sous `bibliotheques/`, avec un `dessins/` (sprites, images, tuiles, cartes, musiques, bruitages) et un `src/` (`.inc` en assembleur, `.h`/`.c` en C).

```
bibliotheques/
  commun/
    dessins/*.spr *.son ...
    src/*.inc | *.h *.c
JEU/
  sqforge.toml        # bibliotheques = ["commun"]
  ...
```

Un projet déclare `bibliotheques = ["commun", ...]` dans son `sqforge.toml` :

- Les **ressources** des bibliothèques s'ajoutent aux siennes, utilisables par leur nom (`#SPRITE coeur,…` en BASIC, comme si elles étaient dans le projet). Un nom employé à la fois dans le projet et dans une bibliothèque est une faute.
- En **assembleur**, les `src/` des bibliothèques s'ajoutent aux dossiers de recherche d'`INCLUDE` : on écrit `INCLUDE "cadre.inc"`.
- En **C**, ils deviennent des `-I` (les `.h` sont trouvés) et les `.c` des bibliothèques sont compilés et liés avec le projet.
- En **BASIC**, une ligne `#import nom` insère le BASIC de la bibliothèque (ses `src/*.bas`). Ses étiquettes sont préfixées par `nom_` pour ne pas heurter celles du projet : un sous-programme `LABEL pose` de la bibliothèque `physique` s'appelle `GOSUB physique_pose`.
- Les symboles ainsi rendus disponibles (ressources, routines, fonctions, constantes) sont proposés par l'autocomplétion de l'éditeur.

L'emplacement par défaut, `bibliotheques/` à côté des projets, se change avec la variable d'environnement `SQUALE_BIBLIO`.

## Atelier

`./sqforge atelier [-d DOSSIER] [-p PORT]`. Il n'est ouvert qu'à cet ordinateur. Les projets sont dans `projets/`, à côté de l'exécutable, ou dans DOSSIER.

**Ctrl+S** enregistre, **Ctrl+B** construit, **Ctrl+Entrée** lance, **Ctrl+Maj+Entrée** débogue. Construire enregistre d'abord. À la première erreur, l'atelier montre la ligne.

### Le projet

Un projet réunit tout : code, sprites, images, tuiles, cartes, musiques et bruitages. La colonne de gauche les range par genre ; le **+** d'un genre en ajoute un.

- **Fiche du projet** : nom et supports, sources à compiler en C, et la liste des ressources avec leurs emplois dans le code. Une ressource sans emploi prend quand même de la place dans le programme. Un clic sur un nom l'ouvre.
- **Exporter le projet** donne un fichier `.zip` avec tout, sauf `build/`. **Importer un projet** le recrée ; si le nom est pris, la copie s'appelle `mine2`, et rien n'est remplacé.

### Les onglets

Chaque fichier ouvert a son onglet, et la fiche du projet aussi. On y retrouve la ressource comme on l'a laissée : annulation, zoom, place, sprite ou tuile choisis. Quitter un onglet enregistre. Le projet rouvert retrouve ses onglets, sans les annulations.

| Geste ou touches | Effet |
|---|---|
| clic ; Alt+Page suivante, Alt+Page précédente | changer d'onglet |
| × ; clic du milieu ; Alt+W | fermer l'onglet ; le fichier reste dans le projet |
| tirer l'onglet ; Alt+Maj+Page suivante ou précédente | le déplacer |

Un fichier modifié par un autre programme est relu quand on revient à son onglet ; l'annulation repart alors de zéro.

### L'aperçu à côté

Le bouton ▥ d'un onglet (visible au survol ou au focus), ou l'onglet tiré dans le panneau, affiche une ressource **à côté de l'éditeur, en lecture seule** : voir la carte ou les sprites en écrivant le code. Les sprites, tuiles, images et cartes sont dessinés ; le reste est montré comme texte. L'aperçu se rafraîchit quand on enregistre le fichier montré (ou une tuile d'une carte montrée). On tire le séparateur, ou on le pousse aux flèches ←→ une fois choisi, pour régler la largeur ; la croix le ferme. L'aperçu revient avec le projet et après rechargement.

### L'éditeur de code

Les fautes se montrent pendant la frappe, sans enregistrer : la forge compile une copie du projet à chaque pause. En bas, la taille du programme ou le nombre de fautes.

| Touches | Effet |
|---|---|
| Ctrl+Espace, ou en tapant | propositions : bibliothèque, dessins, musiques, mots du langage, noms du projet ; Entrée ou Tab accepte |
| souris sur un nom | explication ; sur un nombre, ses trois écritures |
| F12, ou Ctrl+clic | définition ; sur un dessin ou un air, ouvre son éditeur ; en BASIC, sur un numéro, va à la ligne |
| Maj+F12 | usages : les emplois du symbole au curseur (mot entier), listés dans les résultats |
| Ctrl+F ; « Dans tout le projet » | chercher et remplacer ; chercher dans tous les sources |
| Ctrl+/ | mettre en commentaire |
| Alt+glisser ; Ctrl+D | sélection en colonne ; choisir aussi le mot suivant identique, pour écrire aux deux endroits |
| Ctrl+Z, Ctrl+Y | annuler, rétablir ; gardés quand on passe d'un fichier à l'autre |

- **Aller à…** liste les fonctions, étiquettes ou remarques du fichier.
- **Renuméroter** (BASIC) : de dix en dix, `GOTO`, `GOSUB`, `THEN`, `ELSE`, `RESTORE` et `RESUME` compris. Refusé si un renvoi vise une ligne absente.
- **Assembleur** : Tab va à la colonne suivante, Entrée revient en colonne 8 ; une instruction inconnue est en rouge.

### Éditer hors de l'atelier (serveur de langage)

`sqforge lsp` ouvre un serveur de langage (LSP) sur l'entrée/sortie standard, pour éditer un projet sqforge dans un éditeur compatible (VS Code…) sans l'atelier. Il donne, dans les trois langages, les **propositions** contextuelles (mots du langage, ressources et bibliothèques du projet, symboles locaux du fichier — filtrées selon l'endroit : une instruction en deuxième colonne de l'assembleur, une ressource après une directive BASIC comme `#SPRITE`, rien dans un commentaire), le **survol** qui explique un mot, les **fautes** pendant la frappe (la même construction que l'atelier), l'**aller à la définition**, la **liste des usages** d'un symbole à travers les sources du projet et de ses bibliothèques, et le **renommage** d'un symbole partout dans le projet. Le renommage ne touche que les fichiers du projet : un symbole défini dans une bibliothèque partagée n'y est pas renommable (il faudrait le renommer dans la bibliothèque, pour tous les projets qui s'en servent), et la demande est alors refusée. Le projet est celui qui contient le `sqforge.toml` au-dessus du fichier ouvert.

Pour VS Code, l'extension minimale `editeur-vscode/` branche ce serveur : `npm install` dans ce dossier (elle dépend de `vscode-languageclient`), `sqforge` accessible dans le `PATH` (ou réglé par `sqforge.chemin`), puis « Run Extension » (F5) ou un paquet `.vsix`. Elle s'active dès qu'un dossier ouvert contient un `sqforge.toml`, sur les fichiers `.asm`, `.inc`, `.c`, `.h` et `.bas`. Toute l'intelligence reste dans le serveur ; l'extension ne fait que le lancer.

### La machine et le débogueur

**Lancer** démarre le programme dans la machine de l'atelier, à droite. Un clic sur l'écran lui donne le clavier. Manette : celle du PC, ou le pavé numérique (8, 2, 4, 6 ; 0 pour tirer). **Déboguer** démarre de même, mais s'arrête à la première ligne.

Le panneau de la machine **s'escamote** tant qu'elle est éteinte, pour laisser toute la largeur à l'éditeur ; **Lancer** ou **Déboguer** le ramènent, **Éteindre** le replie. Le bouton **Machine** de l'en-tête le montre ou le cache à la main, et on tire son bord gauche pour régler sa largeur.

| Geste ou touches | Effet |
|---|---|
| clic dans la marge de l'éditeur ; F9 | poser ou ôter un point d'arrêt, même en marche ; retenus avec le projet |
| F8 | continuer ; ou pause, à la prochaine ligne du programme |
| F10 « Ligne » | exécuter la ligne, sous-programmes compris |
| F11 « Entrer » | ligne suivante, en entrant dans les sous-programmes |
| Maj+F11 « Sortir » | aller jusqu'au retour du sous-programme |
| « Instruction » | une instruction du 6809 |
| « Redémarrer » | repartir du début, sans reconstruire |

- **Variables** : celles du programme, avec leur valeur selon leur type, et en C celles de la fonction en cours. Ce qui a changé est en jaune. À l'arrêt, la souris sur un nom du source montre aussi sa valeur.
- **surveiller** arrête le programme dès que la variable change.
- **Appels** : les sous-programmes en cours, relevés dans la pile ; un clic mène à la ligne. Un appel par une adresse calculée (`JSR ,X`) n'y est pas.
- **Registres et code**, **Mémoire** : à partir d'une adresse (`$1000`), d'un registre ou d'un nom.

Un point d'arrêt sur une ligne sans code vaut pour la ligne suivante qui en a. Une ligne `for` du C n'arrête qu'à l'entrée de la boucle. En BASIC, l'arrêt se fait au début d'une ligne numérotée ou non, pas entre deux `:`. Si le source change pendant la marche, les lignes montrées peuvent être décalées jusqu'au lancement suivant. Les routines de la bibliothèque ne se parcourent qu'instruction par instruction.

### Les dessins

- **Sprites** : crayon, ligne, cadre, rectangle, disque, pot, pipette ; bouton droit : gomme. À l'enregistrement, la durée de chaque tracé s'affiche, en cycles ; une image en compte environ 17 500.
- **Tuiles et cartes** : *Ajouter un fichier* `decors.til`, puis `niveau.map`. Dans une carte, choisir une tuile et peindre avec les mêmes outils ; le bouton droit remet la première tuile du jeu. Les traits jaunes marquent les limites d'un écran.
- **Importer une image** : PNG, JPEG… ramenés à 256 points et aux 15 couleurs du Squale. Le noir devient transparent. En ligne de commande : `./sqforge importer photo.png dessins/titre.img -l 128`, pour un PNG, un JPEG ou un GIF.
- **Cassette** : l'atelier tape `E` tout seul ; dans Phosquale, le taper.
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

## Musique et bruitages

Le circuit de son a trois voies. Une **musique** (`.mus`) les occupe toutes ; un **bruitage** (`.son`) prend la troisième le temps de sonner, puis la rend. Mettre le chant et la basse dans les voies 1 et 2, la batterie ou l'accompagnement dans la 3.

| C | Assembleur (`musique.inc`) | BASIC | Effet |
|---|---|---|---|
| `musique(air)` | `musique` : X | `#MUSIQUE air` | lance l'air depuis le début |
| `bruitage(saut)` | `bruitage` : X | `#BRUITAGE saut` | lance le bruitage |
| `trame()` | `trame` puis `joue` | `#TRAME` | attend l'image suivante et avance la musique d'un cinquantième de seconde |
| `cadence(2)` | `cadence` : variable | `#CADENCE 2` | deux battements par `trame` : pour une boucle qui dure deux images |
| `silence()` | `arrete` | `#SILENCE` | arrête tout |

- **La musique n'avance que dans `trame`.** Un tracé long, comme un changement d'écran, la suspend. Le Squale n'offre pas d'horloge pour la jouer toute seule.
- **Coût** : environ 2 100 cycles par image dans le pire cas mesuré, soit 12 % du temps. Sans musique ni bruitage, presque rien.
- `note` et `son` restent utilisables quand rien d'autre ne joue.

**Plusieurs bruitages à la fois, avec priorités** (assembleur) : au-delà de `bruitage` (un son sur la voie C), `son_lance` lance un bruitage sur la voie de son choix, avec une priorité.

| Assembleur (`musique.inc`) | Entrée | Effet |
|---|---|---|
| `son_lance` | `X` = `.son`, `B` = voie (0 = A, 1 = B, 2 = C), `A` = priorité (0 = la plus basse) | lance un bruitage sur la voie ; remplace celui en cours si la priorité est **supérieure ou égale** (à égalité, le nouveau l'emporte) ; un bruitage plus prioritaire n'est pas coupé. La musique reprend la voie à la fin |
| `son_stop` | `B` = voie | arrête le bruitage et le fond de la voie ; la musique la reprend |
| `son_fond` | `X` = `.son`, `B` = voie, `A` = volume (0 = muet, 15 = plein) | installe un **bruitage de fond en boucle** sur la voie, à la priorité la plus basse (souffle, moteur…) ; un bruitage lancé par-dessus le couvre, puis le fond **reprend tout seul** à la fin |
| `son_fond_v` | `B` = voie, `A` = volume | change le volume du fond en marche |
| `son_trame` | — | fait avancer le son **tout seul** sous l'interruption de trame de l'EF9365 |

Le bruit (un seul générateur) et le mélangeur vont à la voie active la plus prioritaire qui en demande ; chaque voie active son propre bruit dans le mélangeur. `bruitage X` équivaut à `son_lance` sur la voie C à la priorité 0.

**Avance automatique** : `son_trame` installe une routine qui, à chaque trame, appelle `joue` puis remet le circuit de son sur le registre 14 (celui que lit `touches` pour la manette). À appeler **après `prepare`**. Une fois en place : ne plus appeler `joue` soi-même, et laisser `cadence` à 1 (un battement par trame). Un programme qui a lui aussi besoin de l'interruption de trame ($EFFA) doit chaîner : garder l'ancien contenu du vecteur et l'appeler depuis sa propre routine.

**Trames stables** : quand il ne reste que des fonds d'un seul battement (ou rien du tout), la sortie du circuit de son ne change plus ; `joue` le repère et **ne réécrit plus les registres** tant qu'un événement (musique, `son_lance`, `son_stop`, `son_fond`, `arrete`, changement de volume de fond) ne relance pas le calcul. Conséquence : un programme qui écrit lui-même dans les registres du son après coup n'est **pas** corrigé à la trame suivante ; pour reprendre la main sur une voie, passer par les entrées du joueur.

### L'éditeur de musique

*Ajouter un fichier* `theme.mus`. L'écoute imite le circuit du Squale et suit les mêmes règles que le joueur de la machine : mêmes instruments, mêmes arpèges, mêmes coupures.

**Piano** : cliquer pour poser une note, tirer pour l'allonger ; tirer une note pour la déplacer, son bord droit pour l'étirer ; bouton droit pour l'effacer. Les notes des autres voies restent visibles en transparence, et un clic dessus change de voie. Choisir une gamme ramène les notes posées dans cette gamme.

**Grille** : une ligne par pas, une colonne par voie, et tout au clavier.

| Touches | Effet |
|---|---|
| Espace ; Échap | écouter depuis le curseur, arrêter ; lâcher la sélection |
| rangées W S X D C… et A É Z " E… (clavier AZERTY) | deux octaves de piano, à partir de « Octave » |
| & (touche 1) | coupure : la voie se tait |
| Maj + tirer, Maj + flèches, ou tirer sur la règle | choisir des pas ; la règle prend les trois voies |
| ↑ ↓ sur une sélection, avec Maj | transposer d'un demi-ton, d'une octave |
| Ctrl+C, X, V, D, A | copier, couper, coller, répéter à la suite, tout choisir |
| Suppr ; Ctrl+Z, Ctrl+Y | effacer ; annuler, rétablir |

- **Saisie** : allumée, les notes du clavier s'écrivent au curseur ; pendant la lecture, elles s'écrivent en mesure. Un clavier MIDI branché fait de même.
- **Instruments** : dessiner à la souris le volume, battement par battement, et l'arpège, qui fait entendre un accord sur une seule voie. Bouton droit : couper la courbe ici. Le bruit sert aux percussions ; les trois voies partagent le même réglage de bruit.
- **Reprise au curseur** : l'air y recommence sans fin. Sans reprise, il s'arrête.
- **Importer un MIDI** : trois voix au plus par pas, sur une grille de quatre pas par noire ; la plus aiguë en voie 1, la plus grave en voie 2. Le journal compte les notes laissées. L'import remplace l'air ; Ctrl+Z le rend.

### L'éditeur de bruitages

*Ajouter un fichier* `bruits.son` ; un fichier en contient plusieurs. Tirer un modèle (saut, tir, explosion, pièce…), le varier, puis retoucher à la souris la hauteur, le volume et le bruit.

### Les fichiers

```
musique theme 6                       effet saut
instrument P piano FEDCBA98           400 13
instrument T caisse DA740 bruit 9 seul    360 12
instrument M mineur C arpege 0 3 7    320 11 9
reprise
A-4P A-2M C-3T
.... .... ....
==== .... C-3T
```

Musique : nom et battements par pas ; instruments (signe, nom, volumes en hexadécimal) ; puis un pas par ligne : note, octave, instrument ; `....` rien, `====` coupure. Bruitage : par battement, période (fréquence = 109 375 / période ; 0 : pas de note), volume, bruit. Les commentaires après `;` sont lus, mais les éditeurs ne les gardent pas.

## Objets 3D en fil de fer

Pour un jeu vectoriel (objets qui tournent dans l'espace), la bibliothèque `objet3d.inc` tourne, place, projette et trace des objets en fil de fer. Un modèle est un fichier `dessins/*.fil`, en texte :

```
objet vaisseau
point nez    60   0   0      ; X vers l'avant, Y de côté, Z vers le haut ; entiers de -255 à 255
point aila    0  40 -10
point ailb    0 -40 -10
point queue -40   0  10
trait nez aila queue ailb nez   ; ligne brisée reliant des points déjà nommés
trait aila ailb
```

Un fichier peut tenir plusieurs `objet`. La forge en fait les tables (`NOM_d` pour `o3_modele`) et réserve ce qu'il faut ; pas d'outil extérieur. Limites : 63 points par objet, coordonnées de −255 à 255 ; tous les traits d'un objet sont de la même couleur ; pas de faces cachées.

Côté programme, inclure `math.inc`, `trig.inc`, `view.inc`, `clip.inc`, `gfx.inc` et `objet3d.inc` ; ouvrir la fenêtre par `clip_init` puis régler `clip_ymin` (0 à 127). Poser `o3_modele` (sur `NOM_d`), `o3_sortie` (un tampon de 4 octets par point) et `o3_teinte`. L'objet est décrit par un bloc (pointé par `U`) : angle (lacet) et roulis en octets, puis distance, côté et hauteur en mots.

| Entrée | Rôle |
|---|---|
| `o3_matrice` / `o3_matrice3` | prépare la rotation (lacet + roulis ; `matrice3` ajoute le tangage dans `A`) |
| `o3_dessine` | trace tout objet, même très près ou derrière (coupe au plan proche si besoin) |
| `o3_visible`, `o3_produits`, `o3_points`, `o3_liste` | chemin rapide, pour plusieurs objets bien devant |
| `o3_glisse`, `o3_decale` | rejouent la forme de la trame précédente, déplacée, sans tout recalculer |
| `o3_forme` | un trait plat 2D (donné autour de 0,0 en octets signés) agrandi et placé autour d'un centre — explosion, objet qui approche, titre qui grandit |

Usage simple : `o3_matrice` (ou `o3_matrice3`), puis `o3_dessine`. Projection : `x = 128 + 256 × côté / distance`, de même pour la hauteur vers le haut. L'exemple `objet3d` (une maison et une flèche qui tournent et traversent l'écran) montre la boucle complète avec la liste d'affichage anti-scintillement.

`o3_forme` trace une figure plate (pas un modèle 3D) : `U` pointe le nombre de traits (un octet) puis `x0, y0, x1, y1` par trait, en octets signés autour de (0, 0) ; `A` est la taille en seizièmes (16 = taille d'origine) ; la couleur est `o3_teinte` et le centre `o3_fx`, `o3_fy` (deux mots). La croissance et la durée restent au programme — d'où une explosion, un objet qui approche ou un titre qui grandit.

Dès qu'un projet a un `.fil`, la forge définit elle-même `O3_POINTS` (le plus gros objet) et réserve `o3_prod` : ne pas les redéfinir. Réserver le tampon `o3_sortie` (4 octets par point) **après** `INCLUDE "dessins.inc"`, pour que `O3_POINTS` soit déjà connu (`RMB 4*O3_POINTS`).

### Un message passager sur une scène animée

Dans une scène vectorielle, les traits passent sur le texte : un message doit être réécrit à chaque tour. `outils.inc` offre pour cela deux routines. `msg_lance` (X → texte terminé par 0, `A` = durée en tours) pose un message qui remplace le précédent. `msg_trame`, appelée une fois par tour **après** le tracé, réécrit le texte dans la couleur `msg_teinte`, et l'efface dans la couleur du fond `msg_fond` quand il change ou que sa durée est écoulée. La place est réglée par `msg_x`, `msg_y`. Les textes, leur place et leur durée restent au programme.

## Fichiers de la disquette

Un programme peut relire et garder des données sur sa disquette : scores, réglages, niveaux trop gros pour la mémoire. Chaque fichier est décrit dans `dessins/`, en `.dat` (« Données » dans l'atelier) :

```
; une note
fichier scores
mots 5000,3000,1000
octets 1,2,$FF
texte "AAA"
place 100
```

`mots` : 16 bits ; `place` : octets à zéro. Le nom a huit lettres ou chiffres au plus ; sur la disquette, c'est `SCORES.DAT`. **Le fichier garde la taille décrite ici** : prévoir toute la place.

| Langage | Lire | Garder |
|---|---|---|
| C | `e = lis_fichier(scores, tableau, n)` | `e = garde_fichier(scores, tableau, n)` |
| Assembleur | `JSR lis_fichier` : X = `scores`, Y = mémoire, D = octets ; A = erreur | `JSR garde_fichier` |
| BASIC | `#LIT E,scores,T%` | `#GARDE E,scores,T%` |

- **Assembleur** : inclure `fichiers.inc`, avant `outils.inc`. **C** : `TAILLE_FICHIER(scores)` donne la taille.
- **BASIC** : un tableau d'entiers (`T%`, un mot par élément) ou de réels (`T`, cinq octets), déjà dimensionné ; l'échange s'arrête au plus petit des deux. À deux dimensions, la dernière avance le plus vite.
- **Erreurs** : 0 tout va bien ; 1 disquette du programme absente ; 2 secteur illisible ; 3 disquette protégée ; 4 plus d'octets que le fichier ; 5 (BASIC) tableau pas encore dimensionné. Toujours en tenir compte : le programme doit pouvoir continuer sans ses scores.
- **Durée**, sous l'émulateur, moteur en marche : 2520 octets lus en 0,9 seconde, écrits et relus en 4,8. Compter une demi-seconde pour garder des scores. Le son est coupé pendant ce temps, et la musique reprend au `trame` suivant.
- **Cartouche et cassette** : les données n'y sont pas. Le programme les trouve si la disquette du même projet est dans un lecteur ; sinon, erreur 1. Une disquette étrangère n'est jamais écrite.
- **Dans l'atelier** : « Lancer » reconstruit la disquette, donc remet les fichiers à neuf ; « Redémarrer » repart du début avec la disquette telle que le programme l'a laissée. Elle n'est pas gardée quand on éteint.
- Une coupure de courant pendant l'écriture peut abîmer le secteur en cours, jamais le programme ni le catalogue.

## Assembleur

Modèle dans `modeles/asm`. Syntaxe : `NOM EQU`, `ORG`, `FCB`, `FDB`, `FCC "texte",0`, `RMB`, `INCLUDE` ; `$hex`, `%binaire`, `'c` ; une étiquette qui commence par un point est locale ; commentaires après `;`.

Assemblage conditionnel : `IFDEF sym` / `IFNDEF sym` … `[ELSE]` … `ENDC` (ou `ENDIF`), imbrication permise. « Défini » veut dire défini plus tôt dans le source. C'est ainsi qu'un projet règle un paramètre de bibliothèque avant l'`INCLUDE` : par exemple `GFX_SEGMAX EQU 500` avant `INCLUDE "gfx.inc"` agrandit ses listes d'affichage ; sans cette ligne, le défaut de la bibliothèque s'applique (la bibliothèque enveloppe son défaut dans `IFNDEF … ENDC`).

Commencer par `INCLUDE "depart.inc"`, qui va à l'étiquette `debut`. Finir par les bibliothèques voulues, `outils.inc` en dernier.

| Fichier | Contenu |
|---|---|
| `dessins.inc` | les dessins du projet |
| `petit.inc` | `petit` : lettres de 3 x 5, 64 par ligne |
| `image.inc` | `image` |
| `decor.inc` | décors, avant `sprites.inc` |
| `musique.inc` | musique et bruitages, avant `outils.inc` |
| `fichiers.inc` | `lis_fichier`, `garde_fichier` ; avant `outils.inc` |
| `sprites.inc` | `sprite`, `motif`, `disque`, `polygon`, `prend`, `pose`, `copie`, `touche` |
| `math.inc` | calculs pour les jeux : `mul16u`, `mul16s` (produit 32 bits signé dans `m_r`), `div32s` (`d_q` = `d_n` 32 bits / `d_d`, signé, saturé ±32767) ; gros-boutien, variables de travail en $C200-$C20F |
| `trig.inc` | `sin8`, `cos8` : A = angle (256 pas par tour) → D = sinus/cosinus en Q15 ; `sinx`, `cosx` (après `math.inc`) : angle 16 bits dans D (octet haut = pas, octet bas = fraction, 65536 pas par tour) → D interpolé |
| `view.inc` | perspective et rotation 3D (après `math.inc` et `trig.inc`) : `vp_k` (D = profondeur ≥ 256) puis `persp1` (D = coordonnée vue → D = offset écran, à centrer) ; `rotation` (A = angle, X → x,y 16 bits → `rot_x`, `rot_y`) ou, pour un objet entier, `rot_angle` (A = angle, une fois) puis `rot_point` (X → point) par point, cos et sin n'étant calculés qu'une fois |
| `gfx.inc` | segments vectoriels (après `prepare`) : `dl_line` (trace un segment, couleur dans A, X → x0,y0,x1,y1) ; liste d'affichage anti-scintillement à slots : `gfx_lists`, `dl_begin`, `dl_slot`, `dl_recopie` (décor immobile, slot « inchangé » d'office), `dl_decale` (slot déplacé, A=dx, B=dy signés, objet qui glisse sans tourner), `dl_compare` (avant `trame`) / `dl_trace` (après) ou `dl_flush` (les deux) ; octant et écarts pré-calculés dès `dl_line` ; `GFX_SEGMAX` segments par liste, `gf_over` = 1 si dépassement, `dl_recopie`, `dl_flush` |
| `clip.inc` | découpage de segments (après `math.inc`) : `clip_init` (fenêtre 0..255) ou `clip_xmin/xmax/ymin/ymax` ; `clip_line` (X → 4 mots signés → `clip_seg` 4 octets + `clip_vis`) |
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
| Disquette | voir « Fichiers de la disquette » |
| Son | `note(periode, volume)`, `son(registre, valeur)`, `silence()` |

Dans un bloc `asm { }`, une variable nommée `x`, `y`, `a`, `b`… se confond avec un registre. `printf` n'est pas branché à l'écran : employer `ecris` et `nombre`.

## BASIC

Le langage est celui de [SQLBasic](https://github.com/benedictemarty/SQLBasic/blob/main/docs/MANUEL.md), BASIC libre compatible avec le SBASIC ; il est embarqué dans le programme. Le SBASIC d'origine n'est ni fourni ni employé.
Les numéros de ligne sont facultatifs : la forge les attribue. Pour se repérer sans eux, on pose une étiquette avec `LABEL nom` et l'on y saute par `GOTO nom`, `GOSUB nom`, `ON … GOTO nom,…` ou `IF … THEN nom` ; la forge résout l'étiquette en numéro et refuse celles qui manquent. Une ligne qui commence par `'` est une note, qui ne va pas dans le programme. La forge ajoute :

| Raccourci | Effet |
|---|---|
| `#SPRITE balle,X,Y` | trace |
| `#EFFACE balle,X,Y` | efface |
| `#IMAGE titre,X,Y` | image |
| `#TRAME` | attend l'image suivante |
| `#CARTE`, `#VUE`, `#GENRE`, `#TUILE`, `#POSE`, `#RETRACE` | voir « Décors en tuiles » |
| `#MUSIQUE`, `#BRUITAGE`, `#CADENCE`, `#SILENCE` | voir « Musique et bruitages » |
| `#LIT`, `#GARDE` | voir « Fichiers de la disquette » |
| `T=#TOUCHES` | 1 gauche, 2 droite, 4 tir, 8 haut, 16 bas, additionnés |

Ils deviennent des `POKE` et des `USR` : la variable `ZZ` leur est réservée, et le vecteur de `USR` n'est plus libre. Le texte donné à SQLBasic est dans `build/tmp/programme.bas`.
`RND(0)` tire un nombre nouveau ; `RND(1)` répète le dernier.
`#import nom` insère le BASIC d'une bibliothèque partagée, ses étiquettes préfixées (voir « Bibliothèques partagées »).

La construction signale les instructions inconnues, les parenthèses, les renvois à une ligne absente, les étiquettes inconnues et ce que l'interpréteur refuse à la saisie. Le reste (types, arguments) ne se voit qu'en marche : `ERREUR n LIGNE n`.
Le programme est embarqué déjà traduit : il démarre dès qu'il est chargé, quelle que soit sa longueur, et son texte n'occupe pas la mémoire.

## Mémoire

| Adresses | Assembleur et C | BASIC |
|---|---|---|
| `$0000-$0FFF` | libre | SQLBasic, dès `$0100` |
| `$1000-$BDFF` | programme ; en C, bibliothèque et dessins à la fin | programme, variables |
| `$BE00-$C1FF` | libre en marche ; sert au chargement | variables |
| `$C200-$DEFF` | libre, pile sous `$DF00` | variables, puis dessins |
| `$E000-$E1FF` | `polygon`, `polygone` | |
| `$E600-$FFFF` | moniteur et circuits | moniteur et circuits |
