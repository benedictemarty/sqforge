# SPDX-License-Identifier: EUPL-1.2
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

RACINE = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(RACINE))
PILOTE = RACINE / 'build' / 'pilote'


def joue(support, fichier, *ordres, moniteur='libre'):
    """Lance un programme dans l'émulateur ; rend les octets demandés par m:ADR."""
    if not PILOTE.exists():
        pytest.skip('build/pilote absent : Phosquale manque')
    r = subprocess.run([PILOTE, moniteur, {'cartouche': 'c', 'cassette': 't', 'disquette': 'd'}[support], fichier, *map(str, ordres)],
                       capture_output=True, text=True, timeout=120)
    assert r.returncode == 0, r.stdout + r.stderr
    return [int(x) for x in r.stdout.split()]


def lit_ppm(f):
    """Écran en lignes de signes de couleur, 7 pour le noir."""
    from forge.dessin import COULEURS, SIGNES
    d = Path(f).read_bytes()
    p, x = {bytes(c): s for c, s in zip(reversed(COULEURS), reversed(SIGNES))}, d[-256 * 256 * 3:]
    return [''.join(p[x[i:i + 3]] for i in range(y * 768, y * 768 + 768, 3)) for y in range(256)]


def copie_projet(source, dest):
    return Path(shutil.copytree(source, dest, ignore=shutil.ignore_patterns('build')))
