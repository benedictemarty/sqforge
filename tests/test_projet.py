# SPDX-License-Identifier: EUPL-1.2
"""Le projet comme un tout : ce que l'aide en sait, essai pendant la frappe, réglages, archive."""
import io
import re
import subprocess
import zipfile

import pytest

from conftest import RACINE, copie_projet
from forge import aide, chaine, projet
from forge.commun import Erreur
from forge.serveur import SOURCE


def test_aide_suit_la_bibliotheque():
    """Toute fonction de squale.h, toute instruction connue de l'assembleur est dans l'aide."""
    h = (RACINE / 'biblio/c/squale.h').read_text()
    attendus = set(re.findall(r'^\w+ \**(\w+)\(', h, re.M))
    c = {m['n']: m for m in aide.mots('c')}
    assert attendus and attendus <= set(c) and c['sprite']['a'] == ['x', 'y', 'liste'] and c['trame']['a'] == []
    s = (RACINE / 'outils/asm6809.c').read_text()
    table = s[s.index('{"NOP"'):s.index('{NULL, 0, 0}')]
    i = aide.instructions()
    assert set(re.findall(r'\{"(\w+)",', table)) <= set(i)
    from forge import basic
    assert set(aide.RACCOURCIS) == {*basic.DESSINS, *basic.DECOR, 'TRAME', 'TOUCHES'}
    assert {'ecris', 'sprite', 'couleur', 'JAUNE'} <= {m['n'] for m in aide.mots('asm')}


def test_noms_des_ressources():
    """L'aide nomme les dessins comme la chaîne."""
    from forge import dessin
    import tempfile
    from pathlib import Path
    for e in ('mine', 'vitrine', 'cueille', 'etoiles'):
        p = projet.Projet(RACINE / 'exemples' / e)
        with tempfile.TemporaryDirectory() as t:
            d = dessin.prepare(p, Path(t))
        vus = {n for r in aide.ressources(p.dossier) for n in (r['n'], *r['x'])}
        voulus = {n for n in d.noms if not re.search(r'_[lh]$', n)} | set(d.tuiles)
        assert voulus <= vus and not {r['n'] for r in aide.ressources(p.dossier) if not r['u']}


def test_essai(tmp_path):
    for e, f, avant, apres, ligne in (('cueille', 'src/main.c', 'int main(void)\n{', 'int main(void)\n{\n    inconnu = 3;', None), ('vitrine', 'src/main.asm', 'debut ', 'debut   LDA #rien\nautre ', None),
                                      ('etoiles', 'src/main.bas', '\n', '\n5 PRINT )(\n', 2)):
        d = copie_projet(RACINE / 'exemples' / e, tmp_path / e)
        bon = (d / f).read_text()
        vu = sorted(p.relative_to(d) for p in d.rglob('*'))
        assert chaine.essaie(d, f, bon)[0] > 1000
        mauvais = bon.replace(avant, apres, 1)
        taille, fautes = chaine.essaie(d, f, mauvais)
        assert taille is None and fautes[0]['f'] == f and fautes[0]['grave']
        if ligne is None:
            ligne = next(i for i, (a, b) in enumerate(zip(bon.splitlines(), mauvais.splitlines()), 1) if a != b)
        assert ligne in {x['l'] for x in fautes}
        assert sorted(p.relative_to(d) for p in d.rglob('*')) == vu and (d / f).read_text() == bon


def test_reglages(tmp_path):
    p = projet.nouveau(tmp_path / 'P', 'c')
    f = p.dossier / 'sqforge.toml'
    f.write_text('# à moi\n' + f.read_text())
    (p.dossier / 'src/b.c').write_text('void f(void) { }\n')
    q = projet.regle(p, {'nom': 'JEU2', 'supports': ['cassette'], 'sources': ['src/main.c', 'src/b.c']})
    assert (q.nom, q.supports, len(q.sources)) == ('JEU2', ['cassette'], 2) and f.read_text().count('# à moi') == 1
    avant = f.read_text()
    for x in ({'nom': 'trop long pour lui'}, {'supports': []}, {'sources': ['../x.c']}, {'langage': 'asm'}, {'nom': 3}):
        with pytest.raises(Erreur):
            projet.regle(p, x)
        assert f.read_text() == avant


def test_archive(tmp_path):
    d = copie_projet(RACINE / 'exemples/mine', tmp_path / 'mine')
    (d / 'build').mkdir(exist_ok=True)
    (d / 'build/x.rom').write_bytes(b'x')
    o = projet.archive(projet.Projet(d), SOURCE)
    assert projet.desarchive(o, tmp_path, SOURCE) == 'mine2' and projet.desarchive(o, tmp_path, SOURCE) == 'mine3'

    def contenu(x):
        return {p.relative_to(x).as_posix(): p.read_bytes() for p in x.rglob('*') if p.is_file() and 'build' not in p.parts}
    assert contenu(d) == contenu(tmp_path / 'mine2') and not (tmp_path / 'mine2/build').exists()
    avant = sorted(tmp_path.iterdir())

    def zip_(*l):
        b = io.BytesIO()
        with zipfile.ZipFile(b, 'w') as z:
            for n, t in l:
                z.writestr(n, t)
        return b.getvalue()
    toml = ('A/sqforge.toml', 'nom = "A"\nlangage = "c"\n')
    for x in (b'', b'PK\3\4rien', o[:200], zip_(), zip_(('sqforge.toml', '')), zip_(toml, ('B/src/main.c', '')), zip_(toml, ('A/../../pirate.c', 'x')), zip_(toml, ('A/src/../../x.c', 'x')), zip_(toml, ('A/src/x.sh', 'x')),
              zip_(toml), zip_(('../sqforge.toml', toml[1]), ('../src/main.c', '')), zip_(toml, ('A/src/main.c', ' ' * (9 << 20)))):
        with pytest.raises(Erreur):
            projet.desarchive(x, tmp_path, SOURCE)
    assert sorted(tmp_path.iterdir()) == avant


def test_codemirror_sans_reseau():
    """L'éditeur est dans le dépôt avec sa licence, et la page ne charge rien d'ailleurs."""
    assert 'MIT' in (RACINE / 'web/codemirror.LICENCE.txt').read_text() and (RACINE / 'web/codemirror.js').stat().st_size > 100000
    assert not re.search(r'(src|href)="(https?:)?//', (RACINE / 'web/index.html').read_text())
    assert subprocess.run(['git', 'check-ignore', 'web/codemirror.js'], cwd=RACINE).returncode == 1
