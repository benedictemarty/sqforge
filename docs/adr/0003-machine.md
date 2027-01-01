# 0003 : la machine dans l'atelier

Date : 2027-01-01. État : accepté.

- **Le cœur de Phosquale est embarqué**, compilé en WebAssembly avec les commandes du débogueur (bc87cae). La page web de Phosquale n'offre rien pour arrêter un programme, et la modifier lierait les deux projets.
- **« Lancer » s'en sert toujours**, pour que les points d'arrêt valent partout et qu'il n'y ait qu'un chemin. La page de Phosquale reste à un clic, si elle est là : elle seule a le clavier à l'écran, l'imprimante et le crayon optique.
- **Arrêts par adresses**, et non par lignes : la machine ne sait rien des langages, sauf l'endroit où SQLBasic commence une ligne.
- **Moniteur libre seulement** : celui d'origine n'est pas distribué avec la forge.

## Conséquence

Un correctif du cœur de Phosquale demande `make machine`, avec Emscripten. Les essais de la forge (`tests/pilote.c`) tournent sur le Phosquale voisin, et l'atelier sur la copie embarquée.
