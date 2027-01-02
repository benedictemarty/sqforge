# SqForge pour VS Code

Extension minimale qui branche le serveur de langage de SqForge (`sqforge lsp`) dans VS Code,
pour éditer un projet SqForge (assembleur 6809, C, BASIC) hors de l'atelier. Elle apporte, dans
les fichiers `.asm`, `.inc`, `.c`, `.h` et `.bas` d'un projet (un dossier contenant `sqforge.toml`) :
propositions, survol, fautes, aller à la définition, liste des usages et renommage. Toute
l'intelligence est dans le serveur ; l'extension ne fait que le lancer et le brancher.

## Installation (depuis les sources)

1. `sqforge` doit être construit et accessible (dans le `PATH`, ou réglé par `sqforge.chemin`).
2. Dans ce dossier : `npm install` (récupère `vscode-languageclient`).
3. Ouvrir ce dossier dans VS Code et lancer « Run Extension » (F5), ou empaqueter avec
   `vsce package` puis installer le `.vsix`.

## Réglage

- `sqforge.chemin` : chemin de l'exécutable `sqforge` (par défaut `sqforge` dans le `PATH`).

L'extension s'active dès qu'un dossier ouvert contient un `sqforge.toml`.
