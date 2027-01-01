# 0005 : bibliothèques réutilisables entre projets

Date : 2027-01-01. État : accepté. Épopée livrée : A ressources (0.12.0), B code asm/C (0.13.0), C BASIC par labels (0.14.0), D `#import` BASIC (0.15.0). Reste, mineur : E autocomplétion des noms d'étiquettes dans l'éditeur.

Besoin : réutiliser du code et des ressources d'un projet à l'autre au lieu de les recopier, créer ses propres bibliothèques, et que l'autocomplétion les connaisse. Aujourd'hui `biblio/` est la bibliothèque standard, embarquée dans l'exécutable ; un projet ne voit que ses fichiers `src/` et `dessins/`, et rien ne se partage entre projets.

## Décisions

- **Un dossier de bibliothèques partagé, à côté des projets.** Par défaut `bibliotheques/` au même niveau que le dossier des projets (celui de `atelier -d`), surchargé par `$SQUALE_BIBLIO`. Il vit sur le disque, pas dans l'exécutable : l'utilisateur écrit les siennes. `biblio/` (standard, embarquée) reste intouchée et prioritaire en cas de nom identique.
- **Une bibliothèque est un mini-projet.** Un sous-dossier nommé (mêmes règles de nom qu'un projet), avec `src/` (`.inc`, `.h`, `.c`, `.bas`) et `dessins/` (`.spr`, `.son`, `.mus`, `.img`, `.til`, `.map`…). Pas de `sqforge.toml`, pas de support : une bibliothèque ne se construit pas seule, elle est incluse.
- **Le projet déclare ses dépendances.** Nouvelle clé `bibliotheques = ["entrees", "balle"]` dans `sqforge.toml`, validée comme les autres par `regle()`. Ordre significatif (lien, résolution de noms). Une bibliothèque absente est une faute de construction claire.
- **Résolution à la construction, par langage :**
  - **asm** : le dossier `src/` de chaque bibliothèque s'ajoute aux dossiers de recherche d'`INCLUDE`, après `src/` du projet et avant `biblio/asm`. On écrit `INCLUDE "balle.inc"`.
  - **C** : chaque `src/` devient un `-I`, et les `.c` des bibliothèques s'ajoutent à la liste compilée et liée (le multi-source C existe déjà).
  - **BASIC** : voir ci-dessous.
  - Dans tous les langages, les **ressources** (`dessins/`) des bibliothèques sont fusionnées avec celles du projet avant la génération des tables (sprites, sons, cartes). Conflit de nom de ressource = faute.
- **BASIC : `#import` et source à base de labels.** SQLBasic n'a pas d'`INCLUDE`, mais la forge *possède déjà* les numéros de ligne : `traduit` (`basic.go`) attribue un numéro (+10) aux lignes sans numéro, `LABEL` est déjà un mot réservé, et « Renuméroter » existe. On s'appuie dessus :
  - **`#import nom`** (nouvelle macro `#`) splice la source BASIC de la bibliothèque `nom` avant traduction.
  - **Le source reste sans numéros de ligne, à base de labels.** `GOTO`/`GOSUB`/`RESTORE`/`RESUME` visent un label ; la forge numérote et résout label → numéro **en interne à la construction** (SQLBasic reçoit des numéros, comme aujourd'hui). Les numéros ne sont **jamais écrits dans le fichier** : c'est ce qui rend `#import` sûr — deux modules importés ne peuvent pas se télescoper sur un numéro, puisqu'il n'y en a pas dans les sources.
  - Les **ressources** (`dessins/`) de la bibliothèque sont fusionnées comme pour les autres langages.
  - Les labels sont **portés localement** (p. ex. préfixés par le nom de la bibliothèque à l'import, ou espace de noms par module) pour éviter les collisions entre modules.
- **L'autocomplétion suit les bibliothèques.** La Fiche (`serveur.go`, `aide.go`) scanne les bibliothèques déclarées : `routinesAsm`/`routinesC` lisent aussi leurs `src/`, et `ressources()` liste aussi leurs `dessins/`. L'éditeur propose alors les symboles et ressources des bibliothèques comme ceux du projet, sans changement côté web (`code.js` consomme déjà `fiche.mots` et `fiche.ressources`).
- **Confinement.** Les noms de bibliothèque sont validés (pas de `..`, pas de `/`), la résolution reste sous le dossier des bibliothèques, et `lit()` n'élargit pas l'accès disque au-delà. Une dépendance ne peut pas elle-même déclarer de dépendances (pas de graphe transitif dans cette version) : simplicité et pas de cycles.

## Ce que « labels + `#import` » demande, concrètement

L'acquis : `traduit` numérote déjà les lignes sans numéro ; `LABEL` est réservé ; l'éditeur colore les labels ; « Renuméroter » existe. Le nouveau travail :

- **`GOTO`/`GOSUB` par label.** Aujourd'hui `reRenvoi` (`basic.go`) n'accepte qu'un numéro et `controle` signale « renvoi à la ligne absente ». Étendre la résolution : collecter les labels, leur attribuer le numéro de la ligne qu'ils précèdent, réécrire les renvois avant la vérification par SQLBasic.
- **Macro `#import nom`** dans la table `raccourcis`/`traduit` : lire la source de la bibliothèque, préfixer ses labels, l'insérer.
- **Numérotation interne, jamais écrite** : le fichier `.bas` garde labels et absence de numéros ; c'est déjà le cas à l'exécution, on le rend la règle.

Reste une piste séparée (ADR dédiée, non retenue ici) : **macros utilisateur** — ouvrir `raccourcis` à des `#objets` définis par l'utilisateur, au-delà de l'import de code.

## Impacts (fichiers à toucher)

`internal/forge/commun.go` (`lit()`, constantes de dossiers) · `internal/forge/projet.go` (`Ouvre`, `regle()`, `reSource`, résolution des bibliothèques) · `internal/forge/chaine.go` (dossiers `INCLUDE`, `-I`, liste des `.c`, fusion des ressources) · `internal/forge/basic.go` (`traduit`/`controle`/`reRenvoi` : `GOTO`/`GOSUB` par label ; macro `#import`) · `internal/forge/aide.go` (`routinesAsm`, `routinesC`, `ressources`, labels BASIC) · `internal/forge/serveur.go` (structure `fiche`) · `modeles/` et `docs/MANUEL.md` (documenter la clé, `#import` et l'écriture par labels).

## Découpage proposé (épopée, à inscrire au plan agile si acceptée)

- **A. Ressources partagées** (toutes langues) : dossier, clé `bibliotheques`, fusion des `dessins/`, fautes de conflit. Gain élevé, risque faible.
- **B. Code asm/C** : dossiers `INCLUDE`, `-I`, `.c` liés.
- **C. BASIC par labels** : `GOTO`/`GOSUB` par label, numérotation interne — utile en soi, même sans bibliothèque. Préalable à D.
- **D. `#import` BASIC** : splice d'une bibliothèque BASIC, labels préfixés (s'appuie sur C).
- **E. Autocomplétion** : Fiche qui scanne les bibliothèques et les labels (découle de A, B, D).

## Alternatives écartées

- **Bibliothèques dans l'exécutable**, comme `biblio/` : l'utilisateur ne pourrait pas créer les siennes. Rejeté.
- **Copier les fichiers dans chaque projet** (vendoring) à l'ajout : duplication, dérive des versions, à l'opposé du besoin. Rejeté.
- **Cuire les numéros de ligne dans le `.bas` à la sauvegarde** (puis remplacer les labels) : ramène les collisions dès qu'on importe un module, et alourdit les diffs. Rejeté au profit d'une numérotation interne à la construction.
- **Dépendances transitives et versions** : complexité (graphe, cycles, résolution) sans besoin établi à cette échelle. Reporté.
