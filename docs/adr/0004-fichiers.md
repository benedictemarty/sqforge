# 0004 : fichiers de données de taille fixe

Date : 2027-01-01. État : accepté.

- **Récrits sur place**, avec la taille donnée à la construction. Créer ou agrandir un fichier demanderait de tenir le répertoire et la place libre de FLEX : beaucoup de code dans chaque programme, et une disquette abîmée à la première coupure.
- **Place connue à la construction**, plutôt que cherchée par nom : moins de code et de temps. En contrepartie, une copie fichier par fichier sous un DOS ne marche pas ; il faut copier la disquette entière, ce que l'amorce demande déjà.
- **La disquette est reconnue avant chaque accès** : en écrivant à une place connue d'avance, une erreur de disquette détruirait les données d'une autre.
- **Fichiers vrais pour FLEX** : ils se voient au catalogue et se relisent sous un DOS.
