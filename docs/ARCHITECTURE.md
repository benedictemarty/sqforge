# Architecture

```
source + dessins --> Programme (morceaux de mémoire, lancement) --> cartouche .rom
                                                                --> cassette  .wav
                                                                --> disquette .imd
```

| Fichier | Rôle |
|---|---|
| `cmd/sqforge` | ligne de commande |
| `ressources.go` | embarque `biblio/`, `modeles/`, `web/` et `VERSION` dans l'exécutable |
| `internal/forge/projet.go`, `toml.go` | `sqforge.toml`, modèles, archive |
| `internal/forge/dessin.go`, `musique.go`, `importe.go` | dessins et sons vers l'assembleur ; import d'images |
| `internal/forge/fichier.go` | fichiers de données de la disquette |
| `internal/forge/chaine.go` | un chemin par langage, qui rend un `Programme` |
| `internal/forge/basic.go` | raccourcis `#`, contrôle du texte |
| `internal/forge/supports.go` | un `Programme` vers chaque support |
| `internal/forge/reperes.go` | des adresses vers les lignes et les variables, pour le débogueur |
| `internal/forge/serveur.go`, `aide.go`, `web/` | atelier |
| `outils/machine/machine.c` | commandes du débogueur autour du cœur de Phosquale ; donne `web/coeur.js` et `web/coeur.wasm` |
| `internal/asm`, `sprites`, `cassette`, `disque` | assembleur 6809, listes de traits, bandes, disquettes FLEX |
| `internal/sqlbasic` | 6809 simulé, pour taper le programme dans SQLBasic |

Aucun programme extérieur n'est lancé, sauf CMOC pour le C et Phosquale pour `lancer` et `ecran`. Une faute de l'utilisateur est une `Erreur`, montrée telle quelle ; toute autre erreur est un défaut de la forge ou du disque.

**Cartouche.** Le moniteur charge 256 octets en `$C100` : c'est `cartouche.asm`, qui lit ensuite des morceaux (adresse, nombre, octets) jusqu'à un nombre nul.

**Disquette.** `amorce.asm`, dans le premier secteur, charge le fichier `.CMD` avec un tampon en `$BE00`. D'où les zones que `Programme.evite` interdit. Le DOS n'est pas chargé.

**Fichiers de données.** `fichier.go` les met en tête de la disquette, avant le `.CMD` : piste et secteur de départ sont connus avant la compilation, et vont dans le programme avec la taille. `biblio/asm/fichiers.inc` suit la chaîne des secteurs FLEX par les appels du moniteur ($12 unité, $14 lit, $15 écrit, $16 relit, $11 densité) et récrit sur place : ni le répertoire ni la place libre ne changent. Avant chaque accès, il compare le nom et le numéro du volume (secteur 3 de la piste 0) à ceux du programme ; ce numéro résume noms et tailles des fichiers. Chaque secteur doit aussi porter le numéro attendu.

**C.** Bibliothèque et dessins sont assemblés en un bloc qui finit en `$BDFF`. Son adresse dépend de sa taille : premier assemblage pour la mesurer, second à sa place (`en_haut`). Les adresses passent au C par `adresses.h` et `dessins.h`, écrits à chaque fois.

**Décors.** Une carte est une suite de numéros de tuiles, modifiable en mémoire. Chaque tuile a deux listes de traits, dessin et effacement, faites par `internal/sprites` : `vue_carte` et `pose_tuile` effacent l'ancienne puis tracent la nouvelle, et seulement si elles diffèrent. Le côté est une puissance de deux, pour diviser par décalages.

**Son.** Aucune source d'interruption régulière n'est câblée pour la musique : elle avance dans `trame`. Le joueur existe deux fois, en 6809 (`biblio/asm/musique.inc`) et en JavaScript (`web/son.js`, qui tourne dans un AudioWorklet). `musique_test.go` compare leurs onze registres, battement par battement, sur des airs et des bruitages tirés au hasard : changer l'un oblige à changer l'autre. Dans `web/studio.js`, le piano et la grille sont deux vues du même air ; l'annulation garde le texte du fichier.

**Éditeur de code.** CodeMirror 6 est embarqué (`web/codemirror.js`, fait par `make editeur` depuis `outils/editeur`) : l'atelier ne demande rien au réseau. `aide.go` lit noms et explications dans `squale.h`, `biblio/asm` et `dessins/` : rien n'est recopié, sauf les explications des instructions du 6809. `essaie` compile une copie du projet dans un dossier temporaire pour signaler les fautes pendant la frappe. Dans `web/atelier.js`, chaque ouverture porte un numéro (`tour`) : si une autre commence pendant l'attente du serveur, elle s'arrête.

**Onglets.** `web/onglets.js` ne connaît que la liste des noms, gardée par projet dans le navigateur. `atelier.js` n'a qu'une ressource ouverte à la fois : en la quittant, il l'enregistre, puis `retient` son état (`gardes`) avec le texte du fichier ; en revenant, cet état ne sert que si le fichier a toujours ce texte. Une ouverture recommence si l'ancienne ressource a été retouchée pendant l'attente du serveur, et un enregistrement attend la fin du précédent.

**Machine et débogueur.** `make machine` compile le cœur de Phosquale et `outils/machine/machine.c` en WebAssembly ; le résultat est dans le dépôt, et se refait depuis une version validée de Phosquale. Une table de 65536 drapeaux dit, pour chaque adresse, si elle commence une ligne, porte un point d'arrêt ou est surveillée ; `arret` la consulte avant chaque instruction. `web/machine.js` tient l'écran, le son et le clavier ; `web/debogue.js`, le panneau ; `web/valeurs.js` lit une valeur selon son type.
La construction écrit `build/tmp/reperes.json` (`reperes.go`) :
- assembleur : l'adresse de chaque ligne, rendue par `internal/asm` ; une étiquette de données est une variable ;
- C : les listes de CMOC (`* Line`, `* FUNCTION`, décalages par rapport à U) et la carte de l'éditeur de liens. Changer de version de CMOC peut changer ces textes : `reperes_test.go` le verrait ;
- BASIC : l'adresse de chaque ligne traduite et la table des symboles. L'arrêt se fait à `goline` de SQLBasic, avec l'adresse de la ligne dans X ; la profondeur des `GOSUB` se compte dans sa pile de contrôle, dont les tailles de cadres sont recopiées dans `profondeur`.

**BASIC.** Pendant la construction, le 6809 simulé tape le source dans SQLBasic. La forge relève ensuite le programme traduit, la table des symboles et leurs trois pointeurs : ce que `CSAVE` mettrait sur une cassette. L'image de SQLBasic est modifiée en trois endroits, trouvés par sa table de symboles :
- `hinit` : le haut de la mémoire descend sous le bloc des dessins ; la frappe simulée se fait déjà avec cette valeur, car les symboles sont rangés dessous et le programme contient leurs adresses ;
- `hkey` : va à `crochet`, qui tape `RUN` ;
- `hputc` : `RTS`, rien ne s'affiche avant `RUN`.

Au dernier caractère, `crochet` pose les pointeurs comme `CLOAD`, rend le premier octet du programme, que le démarrage a effacé, remet les octets d'origine et donne à `USR` l'adresse de `pont`. Le programme est chargé à sa place définitive, suivi des symboles et des dessins ; `deplace.asm` monte ceux-ci sous `$E5F0`.
Pour changer de version de SQLBasic : remplacer `biblio/basic/sqlbasic.bin` et `sqlbasic.sym` ensemble, puis `make tests`.

**Atelier.** Il n'écoute que 127.0.0.1 et vérifie `Host` et `Origin` : une page d'un autre site ne peut ni lire ni écrire. Les noms de fichiers sont limités à `src/` et `dessins/`, liens symboliques vers l'extérieur refusés.

## Essais

`make tests` lance en parallèle des parts indépendantes (`tests/lance.sh`). Les essais de la forge sont en Go, à côté du code ; ceux de la page, en JavaScript dans `tests/`. `tests/pilote.c` fait tourner les programmes dans le cœur de Phosquale, touches tenues ; les écrans sont comparés point par point.
