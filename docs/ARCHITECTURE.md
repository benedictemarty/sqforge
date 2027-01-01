# Architecture

```
source + dessins --> Programme (morceaux de mémoire, lancement) --> cartouche .rom
                                                                --> cassette  .wav
                                                                --> disquette .imd
```

| Fichier | Rôle |
|---|---|
| `forge/projet.py` | `sqforge.toml`, modèles |
| `forge/dessin.py` | `.spr` et `.til` par `outils/sprites.c`, `.img`, `.map`, import |
| `forge/chaine.py` | un chemin par langage, qui rend un `Programme` |
| `forge/basic.py` | raccourcis `#`, contrôle du texte |
| `forge/supports.py` | un `Programme` vers chaque support |
| `forge/serveur.py`, `web/` | atelier |
| `outils/` | assembleur, sprites, cassette, disquette, 6809 simulé |

**Cartouche.** Le moniteur charge 256 octets en `$C100` : c'est `cartouche.asm`, qui lit ensuite des morceaux (adresse, nombre, octets) jusqu'à un nombre nul.

**Disquette.** `amorce.asm`, dans le premier secteur, charge le fichier `.CMD` avec un tampon en `$BE00`. D'où les zones que `Programme.evite` interdit. Le DOS n'est pas chargé.

**C.** Bibliothèque et dessins sont assemblés en un bloc qui finit en `$BDFF`. Son adresse dépend de sa taille : premier assemblage pour la mesurer, second à sa place (`en_haut`). Les adresses passent au C par `adresses.h` et `dessins.h`, écrits à chaque fois.

**Décors.** Une carte est une suite de numéros de tuiles, modifiable en mémoire. Chaque tuile a deux listes de traits, dessin et effacement, faites par `outils/sprites.c` : `vue_carte` et `pose_tuile` effacent l'ancienne puis tracent la nouvelle, et seulement si elles diffèrent. Le côté est une puissance de deux, pour diviser par décalages.

**Son.** Aucune source d'interruption régulière n'est câblée pour la musique : elle avance dans `trame`. Le joueur existe deux fois, en 6809 (`biblio/asm/musique.inc`) et en JavaScript (`web/son.js`, qui tourne dans un AudioWorklet). `test_musique` compare leurs onze registres, battement par battement, sur des airs et des bruitages tirés au hasard : changer l'un oblige à changer l'autre. Dans `web/studio.js`, le piano et la grille sont deux vues du même air ; l'annulation garde le texte du fichier.

**Éditeur de code.** CodeMirror 6 est embarqué (`web/codemirror.js`, fait par `make editeur` depuis `outils/editeur`) : l'atelier ne demande rien au réseau. `forge/aide.py` lit noms et explications dans `squale.h`, `biblio/asm` et `dessins/` : rien n'est recopié, sauf les explications des instructions du 6809. `chaine.essaie` compile une copie du projet dans un dossier temporaire pour signaler les fautes pendant la frappe. Dans `web/atelier.js`, chaque ouverture porte un numéro (`tour`) : si une autre commence pendant l'attente du serveur, elle s'arrête.

**BASIC.** L'image de SQLBasic est modifiée en trois endroits, trouvés par sa table de symboles :
- `hinit` : le haut de la mémoire descend sous le bloc du texte et des dessins ;
- `hkey` : va à `crochet`, qui rend les caractères du texte puis `RUN` ;
- `hputc` : `RTS`, rien ne s'affiche pendant ce temps.

Au dernier caractère, `crochet` remet les octets d'origine et donne à `USR` l'adresse de `pont`. Le bloc arrive en `$4000`, loin des zones de chargement ; `deplace.asm` le monte ensuite sous `$E600`.
Pour changer de version de SQLBasic : remplacer `sqlbasic.bin` et `sqlbasic.sym` ensemble, puis `make tests`.

**Atelier.** Il n'écoute que 127.0.0.1 et vérifie `Host` et `Origin` : une page d'un autre site ne peut ni lire ni écrire. Les noms de fichiers sont limités à `src/` et `dessins/`, liens symboliques vers l'extérieur refusés.

## Essais

`make tests` lance en parallèle des parts indépendantes (`tests/lance.sh`). `tests/pilote.c` fait tourner les programmes dans le cœur de Phosquale, touches tenues ; les écrans sont comparés point par point.
