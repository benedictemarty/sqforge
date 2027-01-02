# 0006 : éditeur ouvert (serveur de langage)

Date : 2027-01-02. État : accepté. Livré : 4.1 serveur de base — propositions, survol, fautes (0.18.0) ; 4.2 définition et usages (0.19.0) ; 4.3 renommage `textDocument/rename`, limité aux fichiers du projet (0.37.0) ; 4.4 extension VS Code minimale `editeur-vscode/` (0.39.0). En cours : 4.5 atelier client du serveur — socle livré (0.41.0 : l'atelier embarque le serveur de langage en procédure, `NouveauLangage`, et l'expose sur `POST /api/langage`) ; définition (F12) basculée sur cette route (0.42.0, avec repli local) ; survol (bulle) basculé de même (0.49.0 : `textDocument/hover`, valeur du débogueur d'abord puis serveur puis repli local) ; usages (Maj-F12) ajoutés à l'atelier via `textDocument/references` (0.50.0, repli sur la recherche textuelle) ; les fautes NE basculent PAS (décision 0.51.0, voir ci-dessous) ; complétion en deux temps — étape 1 (0.52.0 : le `completion()` du serveur devient contextuel — langage, colonne de l'assembleur, directives BASIC → ressources, commentaires/chaînes, mots-clés C, symboles locaux du tampon, canevas à trous pour les routines) puis étape 2 (0.53.0 : le `complete` de l'atelier demande `textDocument/completion` au serveur et rend chaque candidat par sa mécanique CodeMirror habituelle — position, snippets, tri — avec repli local). **L'épopée 4.5 est close** : l'atelier est client du serveur pour les propositions, le survol, la définition et les usages ; les fautes restent au vrai compilateur (décision 0.51.0).

## Les fautes de l'atelier ne basculent pas (0.51.0)

La bascule de `code.js` vers le serveur visait à supprimer la **double logique à base de regex** entre `aide.go` et `code.js` (propositions, survol, usages, définition réimplémentés en JavaScript). Les **fautes n'en sont pas** : le linter `controle` de `code.js` appelle `hote.verifie`, c'est-à-dire la route `POST verifier` (`essaie`), soit **le vrai compilateur** — la même source de vérité que `textDocument/publishDiagnostics` du serveur, qui passe lui aussi par `controle`/`Construit`. Il n'y a donc aucune réimplémentation à éliminer. De plus, l'affichage de l'atelier donne plus que des diagnostics bruts : la **taille en octets** quand il n'y a pas de faute, le partage fautes/avertissements, et un résumé des **fautes dans les autres fichiers**. Router les fautes par `publishDiagnostics` (modèle « poussé ») serait du remaniement sans gain, avec perte de cette information. Décision : les fautes de l'atelier restent sur la route `verifier`. La capacité `publishDiagnostics` du serveur sert les éditeurs externes (VS Code) ; l'atelier garde son linter, déjà adossé au vrai compilateur.

Besoin : l'outillage d'édition (propositions, fautes pendant la frappe, survol) est aujourd'hui **captif de l'atelier** et **à base d'expressions régulières**. Côté serveur, `aide.go` construit la Fiche (`fiche.mots`, `fiche.ressources`) en scannant les fichiers avec `reRoutineAsm`, `reConstante`, `reFonctionC`, `reEnumC`, `motsBiblio`… ; côté web, `code.js` filtre et propose, à la regex lui aussi. Conséquences : rien n'est réutilisable hors de l'atelier (VS Code, Neovim…), l'outillage est lexical et non sémantique (pas d'aller-à-la-définition inter-fichiers, pas de renommage, pas de survol typé), et la logique est **dédoublée** entre `aide.go` et `code.js`. L'état de l'art (Kick Assembler, llvm-mos, ca65) est un **serveur de langage (LSP)** partagé par tous les éditeurs.

## Décisions

- **Un serveur de langage en Go, qui réutilise l'existant.** Nouveau paquet (`internal/langage`) bâti sur ce qui existe déjà : le modèle de projet (`projet.go`, résolution des bibliothèques), l'extraction de symboles (`aide.go`), la résolution des étiquettes BASIC (`basic.go`) et la construction (`chaine.go`, `controle`). Le serveur n'invente pas l'analyse : il **expose derrière le protocole LSP** ce que la Fiche sait déjà produire, et y ajoute un index de symboles.
- **Deux frontières, une seule logique.**
  - **CLI** : `sqforge lsp` parle LSP sur l'entrée/sortie standard (JSON-RPC sur stdio), pour VS Code et tout éditeur compatible.
  - **Atelier** : `serveur.go` embarque le **même** paquet en procédure (pas de sous-processus) et l'expose sur son HTTP/WebSocket déjà en place. `code.js` devient un **client LSP** et perd progressivement ses heuristiques regex. Plus de double implémentation.
- **Capacités, par étape :**
  - **Propositions** (`textDocument/completion`) : reprennent `fiche.mots` + `ressources` + étiquettes, avec le filtrage par contexte (after `#SPRITE`, colonne d'instruction asm…) déplacé côté serveur.
  - **Fautes** (`textDocument/publishDiagnostics`) : réutilisent `controle`/`Construit` (source de vérité : le vrai assembleur/CMOC/SQLBasic) plutôt qu'une réimplémentation. Déclenchées en différé (debounce) vu leur coût.
  - **Survol typé** (`textDocument/hover`) : porte côté serveur les données que `explique(m)` affiche déjà.
  - **Définition et usages** (`textDocument/definition`, `references`) : nouvel **index symbole → fichier:ligne** sur le projet et ses bibliothèques (routines et constantes asm, fonctions et énums C, étiquettes BASIC, ressources).
  - **Renommage** (`textDocument/rename`) : éditions d'espace de travail, à partir de l'index définition/usages.
- **Extension VS Code minimale.** Un client léger (`editeur-vscode/`) qui lance `sqforge lsp` sur stdio et déclare les types de fichiers (`.asm`, `.inc`, `.c`, `.h`, `.bas`). Pas de logique métier côté extension : tout vient du serveur.
- **Sémantique au juste niveau, pas de second compilateur.** L'index reste lexical/par ligne (ce qu'`aide.go` sait faire), enrichi des bibliothèques résolues. On ne reconstruit **pas** un AST typé de C ou d'assembleur : pour les fautes, on s'appuie sur la vraie chaîne ; pour la navigation, sur l'index. Le confinement disque (`lit()`, noms de bibliothèque validés) vaut aussi pour le serveur.

## Ce que ça réutilise, concrètement

L'acquis : `aide.go` extrait déjà routines, constantes, fonctions, énums et symboles de bibliothèque ; `serveur.go` assemble la Fiche ; `basic.go` résout les étiquettes ; `controle`/`Construit` produisent des fautes localisées à la ligne ; `code.js` sait déjà consommer `fiche.mots`/`fiche.ressources` et explique les symboles. Le nouveau travail :

- **Transport LSP** (JSON-RPC sur stdio et en procédure) : cadre du serveur, cycle de vie des documents ouverts.
- **Index définition/usages** : à partir des mêmes regex que la Fiche, garder la position (`fichier:ligne:colonne`) de chaque définition et de chaque usage, projet + bibliothèques.
- **Renommage** : réécriture multi-fichiers à partir de l'index.
- **Bascule de `code.js`** : du filtrage regex local vers des requêtes au serveur, sans changer l'ergonomie.

## Impacts (fichiers à toucher)

Nouveau `internal/langage/` (serveur, transport, index), s'appuyant sur `internal/forge/aide.go`, `basic.go`, `projet.go`, `chaine.go` · `cmd/sqforge/main.go` (sous-commande `lsp`) · `internal/forge/serveur.go` (l'atelier embarque le serveur et l'expose) · `web/code.js` (devient client LSP, perd ses heuristiques regex) · nouveau `editeur-vscode/` (extension) · `docs/MANUEL.md` (documenter `sqforge lsp` et l'usage dans VS Code).

## Découpage proposé (épopée 4, au plan agile)

- **4.1 Serveur de base** : propositions + fautes + survol, en réutilisant Fiche et `controle`. Gain élevé ; socle de tout le reste.
- **4.2 Définition et usages** : index symbole → `fichier:ligne`, projet et bibliothèques.
- **4.3 Renommage** global (découle de 4.2).
- **4.4 Extension VS Code** (découle de 4.1) : édition hors atelier.
- **4.5 L'atelier consomme le serveur** et retire le regex de `code.js` : une seule source de vérité (découle de 4.1).

## Alternatives écartées

- **Garder le regex dans `code.js` et le réimplémenter pour VS Code** : double maintenance, justement le défaut qu'on corrige. Rejeté.
- **Reconstruire un analyseur typé de C et d'assembleur dans le serveur** : duplique CMOC et lwasm, effort immense, dérive garantie. Rejeté au profit de la vraie chaîne pour les fautes et d'un index par ligne pour la navigation.
- **Un serveur générique tiers** (p. ex. `clangd` pour le C) : ignore les macros `#`, les ressources, le BASIC, l'assembleur 6809 et les bibliothèques de sqforge. Rejeté.
- **Réécrire l'éditeur en Monaco/VS Code-web pour « avoir le LSP gratuitement »** : lourd, et il faudrait quand même le serveur ; le gain est le serveur, pas l'éditeur. Rejeté.

## Risque principal

Les fautes via la vraie construction sont **lentes** à l'échelle de la frappe : à mitiger par un déclenchement différé et, si besoin, une construction incrémentale ou un mode « fautes à l'enregistrement » comme repli. Le reste (propositions, navigation) reste instantané car servi par l'index en mémoire.
