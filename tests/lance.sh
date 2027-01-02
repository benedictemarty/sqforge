#!/bin/sh
# SPDX-License-Identifier: EUPL-1.2
# Tous les essais, un processus par part ; les parts sont indépendantes. Rend 1 si l'une échoue.
cd "$(dirname "$0")/.." || exit 1
t=$(mktemp -d) && trap 'rm -rf "$t"' EXIT
# Au plus $max parts à la fois (défaut : nombre de cœurs, plafonné à 4) pour ménager la machine ; ESSAIS_MAX pour régler.
max=${ESSAIS_MAX:-$(n=$(nproc 2>/dev/null || echo 4); [ "$n" -gt 4 ] && echo 4 || echo "$n")}
njobs=0
part() {
  n=$1; shift
  ( "$@" > "$t/$n" 2>&1; echo $? > "$t/$n.code" ) &
  njobs=$((njobs + 1))
  [ "$njobs" -ge "$max" ] && { wait; njobs=0; }
}
forme() { l=$(gofmt -l cmd internal ./*.go) && [ -z "$l" ] && go vet ./... && echo OK && return; echo "à passer par gofmt : $l"; return 1; }
part forme forme
part forge go test -count=1 -p "$max" -parallel "$max" ./...
part dessin node --test tests/test_dessin.js
part langues node --test tests/test_langues.js
part valeurs node --test tests/test_valeurs.js
part son node --test tests/test_son.js
part code node tests/test_code.js
part atelier node tests/test_atelier.js
part projet node tests/test_projet.js
part vscode node tests/test_vscode.js
part onglets node tests/test_onglets.js
part apercu node tests/test_apercu.js
for l in asm c basic; do part debogue-$l node tests/test_debogue.js $l; done
wait
r=0
for c in "$t"/*.code; do
  n=${c%.code}
  if [ "$(cat "$c")" = 0 ]; then echo "$(basename "$n") : $(grep -E '^ok|^# pass|OK' "$n" | tail -1)"; else r=1; echo "===== ÉCHEC $(basename "$n")"; tail -60 "$n"; fi
done
exit $r
