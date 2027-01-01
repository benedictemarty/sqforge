# SPDX-License-Identifier: EUPL-1.2
import http.client
import json
import threading

import pytest

from forge.serveur import Atelier


@pytest.fixture
def s(tmp_path):
    a = Atelier(tmp_path, 0)
    threading.Thread(target=a.serve_forever, daemon=True).start()
    port = a.server_address[1]

    def f(methode, chemin, corps=None, **tetes):
        c = http.client.HTTPConnection('127.0.0.1', port, timeout=60)
        c.request(methode, chemin, corps if isinstance(corps, (str, bytes, type(None))) else json.dumps(corps), {k.capitalize(): v for k, v in tetes.items()})
        r = c.getresponse()
        d = r.read()
        c.close()
        return r.status, json.loads(d) if 'json' in r.getheader('Content-Type') else d
    f.port, f.dossier = port, tmp_path
    yield f
    a.shutdown()
    a.server_close()


def test_parcours(s):
    assert s('GET', '/api/projets') == (200, [])
    assert s('POST', '/api/projets', {'nom': 'Essai', 'langage': 'asm'})[0] == 201
    assert s('POST', '/api/projets', {'nom': 'Essai', 'langage': 'asm'})[0] == 400
    assert 'src/main.asm' in s('GET', '/api/projets/Essai')[1]
    assert s('PUT', '/api/projets/Essai/fichiers/src/plus.inc', '; é'.encode())[0] == 200
    assert s('GET', '/api/projets/Essai/fichiers/src/plus.inc')[1].decode() == '; é'
    r = s('POST', '/api/projets/Essai/construire')[1]
    assert r['ok'] and set(r['sorties']) == {'cartouche', 'cassette', 'disquette'}
    assert all(s('GET', u)[0] == 200 for u in r['sorties'].values())
    assert s('DELETE', '/api/projets/Essai/fichiers/src/plus.inc')[0] == 200
    assert (s.dossier / 'Essai/build/corbeille/plus.inc').read_text() == '; é'
    s('PUT', '/api/projets/Essai/fichiers/src/main.asm', 'debut   RIEN\n')
    r = s('POST', '/api/projets/Essai/construire')[1]
    assert not r['ok'] and 'main.asm:1' in r['message']
    assert s('GET', '/sortie/Essai/essai.rom')[0] == 404


@pytest.mark.parametrize('chemin', ['src/../../x.asm', 'src/%2e%2e/x.asm', 'src/..%2f..%2fx.asm', '/etc/passwd', 'src/a.sh', 'build/x.inc', 'src/a%20b.asm'])
def test_chemins_refuses(s, chemin):
    s('POST', '/api/projets', {'nom': 'E', 'langage': 'c'})
    for m in ('GET', 'PUT', 'DELETE'):
        assert s(m, '/api/projets/E/fichiers/' + chemin, 'x' if m == 'PUT' else None)[0] in (400, 404)
    assert sorted(p.name for p in s.dossier.iterdir()) == ['E']


def test_lien_symbolique(s, tmp_path_factory):
    s('POST', '/api/projets', {'nom': 'E', 'langage': 'c'})
    dehors = tmp_path_factory.mktemp('dehors') / 'x.h'
    dehors.write_text('secret')
    (s.dossier / 'E/src/x.h').symlink_to(dehors)
    assert s('GET', '/api/projets/E/fichiers/src/x.h')[0] == 400


def test_statique(s):
    assert s('GET', '/')[0] == 200
    for c in ('/../VERSION', '/%2e%2e/VERSION', '/..%2fVERSION', '/emu/..%2f..%2fVERSION', '/sortie/E/..%2fx.rom'):
        assert s('GET', c)[0] in (400, 404)


def test_autres_sites(s):
    assert s('GET', '/api/projets', host='mechant.example')[0] == 403
    assert s('POST', '/api/projets', {'nom': 'E', 'langage': 'c'}, origin='http://mechant.example')[0] == 403
    assert s('POST', '/api/projets', {'nom': 'E', 'langage': 'c'}, origin='null')[0] == 403
    assert s('GET', '/api/projets', origin=f'http://127.0.0.1:{s.port}')[0] == 200


def test_demandes_tordues(s):
    for corps in ('', '[]', '{}', '{"nom": 3, "langage": "c"}', '{"nom": "../x", "langage": "c"}', '{"nom": "A", "langage": "perl"}'):
        assert s('POST', '/api/projets', corps)[0] == 400
    assert list(s.dossier.iterdir()) == []


def test_essai_sprites(s):
    assert 'a : 1 tracés' in s('POST', '/api/sprites', 'sprite a 2 1\n11\n')[1]['message']
    assert s('POST', '/api/sprites', 'sprite a 2 1\n1Z\n')[0] == 400
