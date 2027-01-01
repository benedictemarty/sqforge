# Plan agile

Une histoire est finie quand elle a ses essais automatiques, sa documentation et son entrée au journal.

## Itération 1, version 0.1.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 1.1 Je crée un projet en assembleur, en C ou en BASIC | `unites_test.go`, `test_atelier.js` |
| 1.2 J'en fais une cartouche, une cassette et une disquette qui démarrent | `chaine_test.go` : 3 langages x 3 supports x 2 moniteurs |
| 1.3 J'emploie sprites, images, formes, texte et son depuis les trois langages | `biblio_test.go` ; en BASIC, formes et son sont ceux du langage |
| 1.4 Je dessine sprites et images, j'importe une image | `test_dessin.js`, `test_atelier.js` |
| 1.5 Une erreur me mène à sa ligne | `chaine_test.go`, `test_atelier.js` |
| 1.6 Je lance mon programme sans quitter l'atelier | `test_atelier.js` |

## Itération 2, version 0.2.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.1a Je montre une carte de tuiles, plus grande que l'écran, et je la modifie en marche | `decor_test.go` : cartes au hasard comparées à un modèle, trois langages |
| 2.1b Je dessine tuiles et cartes dans l'atelier | `test_dessin.js`, `test_atelier.js` |
| 2.1c J'ai un exemple complet à imiter | `exemples/mine`, `decor_test.go` |

## Itération 3, version 0.3.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.2a Mon jeu a une musique à trois voies et des bruitages, dans les trois langages | `musique_test.go` |
| 2.2b Je compose au piano ou à la grille, et j'entends ce que jouera le Squale | `test_son.js`, `test_atelier.js`, `musique_test.go` |
| 2.2c J'importe un MIDI, j'exporte un WAV | `test_son.js`, `test_atelier.js` |

## Itération 4, version 0.4.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.7 J'écris mon code avec couleurs, propositions, explications et fautes pendant la frappe | `test_code.js`, `test_langues.js`, `projet_test.go` |
| 2.8 Mon projet réunit toutes ses ressources, et s'échange en un fichier | `projet_test.go`, `test_code.js` |

## Itération 5, version 0.5.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.9 La forge tient en un exécutable, pour Linux, Windows et macOS, et fait les mêmes fichiers qu'avant | comparaison avec la 0.4.0, [décision 0002](adr/0002-go.md) ; `make tests` ; Windows essayé sous Wine, macOS non essayé |

## Itération 6, version 0.6.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.3 Mon programme BASIC est embarqué déjà traduit : il démarre aussitôt et son texte ne prend plus de mémoire | `biblio_test.go` (programme traduit, démarrage), `chaine_test.go` |

## Itération 7, version 0.7.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.10 Chaque ressource ouverte a son onglet, et je la retrouve comme je l'ai laissée | `test_onglets.js` |

## Itération 8, version 0.8.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.5 Je débogue depuis l'atelier : points d'arrêt, pas à pas, variables et mémoire, dans les trois langages | `test_debogue.js`, `test_valeurs.js`, `reperes_test.go` |
| 2.12 L'atelier lance les programmes sans Phosquale installé | `test_atelier.js` |

## Itération 9, version 0.9.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.4 Mon programme garde des scores et lit des niveaux sur sa disquette, dans les trois langages | `fichier_test.go`, avec le moniteur libre et celui d'origine ; `test_debogue.js basic` |

## Itération 10, version 0.10.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.11 J'affiche une ressource à côté de l'éditeur, en lecture seule, pour voir la carte ou les sprites en écrivant le code | `test_apercu.js` |

## Itération 11, version 0.11.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.13 Le panneau de la machine s'escamote quand elle est éteinte, pour laisser la place à l'éditeur ; je le montre ou le cache, et je règle sa largeur | `test_atelier.js` |

## Itération 12, version 0.12.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.1 Je partage des ressources (sprites, sons, cartes…) entre projets par une bibliothèque commune, employées par leur nom et proposées à l'autocomplétion | `biblio_partage_test.go` |

Épopée « Bibliothèques réutilisables » (conception : `docs/adr/0005-bibliotheques.md`).

## Itération 13, version 0.13.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.2 Je partage du code entre projets : routines en assembleur (`INCLUDE`), fonctions en C (`-I` + `.c` liés), avec autocomplétion des symboles | `biblio_partage_test.go` |

## Itération 14, version 0.14.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.3 J'écris du BASIC sans numéros : `GOTO`/`GOSUB`/`ON…GOTO`/`THEN` visent des étiquettes `LABEL`, la forge les résout en numéros et refuse les étiquettes manquantes | `basic_labels_test.go` |

## Itération 15, version 0.15.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.4 Je réutilise du code BASIC : `#import nom` insère le BASIC d'une bibliothèque, ses étiquettes préfixées pour éviter les collisions | `basic_labels_test.go` |

## Itération 16, version 0.16.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.5 L'éditeur propose les noms d'étiquettes (`LABEL`) du document et des onglets ouverts en BASIC | `test_code.js` |

Épopée « Bibliothèques réutilisables » entièrement livrée (A–E).

## À venir, à ordonner avec l'utilisateur

| Histoire | Intérêt |
|---|---|
| 2.6 Essai sur un vrai Squale ou sur FPGA | rien n'y a été essayé |
