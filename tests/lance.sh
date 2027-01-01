#!/bin/sh
# SPDX-License-Identifier: EUPL-1.2
# Tous les essais, un processus par part ; les parts sont indépendantes. Rend 1 si l'une échoue.
cd "$(dirname "$0")/.." || exit 1
t=$(mktemp -d) && trap 'rm -rf "$t"' EXIT
part() { n=$1; shift; ( "$@" > "$t/$n" 2>&1; echo $? > "$t/$n.code" ) & }
P="python3 -m pytest -q -p no:cacheprovider"
part unites $P tests/test_unites.py
part serveur $P tests/test_serveur.py
part biblio $P tests/test_biblio.py
part decor-hasard1 $P tests/test_decor.py -k "hasard and (0 or 1 or 2 or 3)"
part decor-hasard2 $P tests/test_decor.py -k "hasard and not (0 or 1 or 2 or 3)"
part decor-jeu $P tests/test_decor.py -k "not hasard"
part musique $P tests/test_musique.py
part fautes $P tests/test_chaine.py -k fautes
part chaine-asm $P tests/test_chaine.py -k "(support or saine) and asm"
part chaine-basic $P tests/test_chaine.py -k "(support or saine) and basic"
part chaine-c $P tests/test_chaine.py -k "(support or saine) and not asm and not basic"
part dessin node --test tests/test_dessin.js
part langues node --test tests/test_langues.js
part projet $P tests/test_projet.py
part code node tests/test_code.js
part son node --test tests/test_son.js
part atelier node tests/test_atelier.js
wait
r=0
for c in "$t"/*.code; do
  n=${c%.code}
  if [ "$(cat "$c")" = 0 ]; then echo "$(basename "$n") : $(grep -E 'passed|^# pass|OK' "$n" | tail -1)"; else r=1; echo "===== ÉCHEC $(basename "$n")"; tail -60 "$n"; fi
done
exit $r
