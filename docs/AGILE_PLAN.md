# Plan agile

Une histoire est finie quand elle a ses essais automatiques, sa documentation et son entrée au journal.

## Itération 1, version 0.1.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 1.1 Je crée un projet en assembleur, en C ou en BASIC | `test_unites`, `test_atelier.js` |
| 1.2 J'en fais une cartouche, une cassette et une disquette qui démarrent | `test_chaine` : 3 langages x 3 supports x 2 moniteurs |
| 1.3 J'emploie sprites, images, formes, texte et son depuis les trois langages | `test_biblio` ; en BASIC, formes et son sont ceux du langage |
| 1.4 Je dessine sprites et images, j'importe une image | `test_dessin.js`, `test_atelier.js` |
| 1.5 Une erreur me mène à sa ligne | `test_chaine`, `test_atelier.js` |
| 1.6 Je lance mon programme sans quitter l'atelier | `test_atelier.js` |

## Itération 2, version 0.2.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.1a Je montre une carte de tuiles, plus grande que l'écran, et je la modifie en marche | `test_decor` : cartes au hasard comparées à un modèle, trois langages |
| 2.1b Je dessine tuiles et cartes dans l'atelier | `test_dessin.js`, `test_atelier.js` |
| 2.1c J'ai un exemple complet à imiter | `exemples/mine`, `test_decor` |

## À venir, à ordonner avec l'utilisateur

| Histoire | Intérêt |
|---|---|
| 2.2 Musique à trois voies et éditeur de sons | la bibliothèque ne joue qu'une note à la fois |
| 2.3 BASIC embarqué déjà traduit | démarrage plus rapide, mémoire du texte rendue |
| 2.4 Fichiers de données sur la disquette | scores, niveaux |
| 2.5 Débogueur de Phosquale depuis l'atelier | points d'arrêt par étiquette |
| 2.6 Essai sur un vrai Squale ou sur FPGA | rien n'y a été essayé |
