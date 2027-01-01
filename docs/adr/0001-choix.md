# 0001 : choix de départ

Date : 2027-01-01. État : accepté ; outils et serveur remplacés par la [décision 0002](0002-go.md).

- **Reprendre les outils de Phosquale et de SQLBasic**, copiés ici, plutôt que d'en écrire d'autres : ils servent déjà à des programmes publiés. La copie rend la forge autonome ; un correctif fait là-bas est à reporter.
- **CMOC pour le C** : maintenu, pensé pour le 6809. Il est sous GPL 3, donc téléchargé à la demande et non inclus.
- **SQLBasic pour le BASIC** : libre, et son source donne les adresses à modifier. Le SBASIC d'origine ne peut pas être redistribué.
- **Interpréteur embarqué, et non compilateur BASIC** : tout le langage marche, à sa vitesse habituelle.
- **Atelier dans le navigateur, serveur Python sans dépendance** : l'émulateur web existe déjà, et la ligne de commande fait la même chose.
- **Un seul format intermédiaire**, des morceaux de mémoire : un langage ou un support de plus ne touche pas aux autres.
