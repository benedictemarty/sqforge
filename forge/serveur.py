# SPDX-License-Identifier: EUPL-1.2
"""Atelier : serveur local. Il n'écoute que 127.0.0.1, et refuse les demandes venues d'une autre page du navigateur."""
import json
import mimetypes
import re
import shutil
import threading
import webbrowser
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import unquote, urlsplit

from . import aide, chaine, dessin, projet
from .commun import RACINE, VERSION, Erreur, lance, outil, phosquale

TAILLE = 1 << 20
SOURCE = re.compile(r'(sqforge\.toml|(src|dessins)/[A-Za-z0-9_-]{1,40}\.(asm|inc|c|h|bas|spr|img|til|map|mus|son|txt))')
TYPES = {'.js': 'text/javascript', '.wasm': 'application/wasm', '.css': 'text/css', '.html': 'text/html; charset=utf-8',
         '.svg': 'image/svg+xml', '.json': 'application/json'}


class Atelier(ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self, dossier, port):
        self.dossier = Path(dossier).resolve()
        self.dossier.mkdir(parents=True, exist_ok=True)
        self.verrou_essai = threading.Lock()
        self.verrou = threading.Lock()                        # une construction à la fois
        super().__init__(('127.0.0.1', port), Demande)


class Demande(BaseHTTPRequestHandler):
    server_version = 'SqForge'
    protocol_version = 'HTTP/1.1'

    def log_message(self, *a):
        pass

    # ---------- réponses ----------
    def repond(self, code, corps, type_='application/json'):
        if not isinstance(corps, bytes):
            corps = json.dumps(corps, ensure_ascii=False).encode()
        self.send_response(code)
        self.send_header('Content-Type', type_)
        self.send_header('Content-Length', str(len(corps)))
        self.send_header('Cache-Control', 'no-store')
        self.send_header('X-Content-Type-Options', 'nosniff')
        self.send_header('Content-Security-Policy', "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; "
                         "img-src 'self' data: blob:; media-src 'self' blob:; worker-src 'self' blob:; frame-ancestors 'self'")
        self.end_headers()
        if self.command != 'HEAD':
            self.wfile.write(corps)

    def statique(self, racine, nom):
        p = (racine / (nom or 'index.html')).resolve()
        if not p.is_relative_to(racine.resolve()) or not p.is_file():
            return self.repond(404, {'erreur': 'introuvable'})
        self.repond(200, p.read_bytes(), TYPES.get(p.suffix) or mimetypes.guess_type(p.name)[0] or 'application/octet-stream')

    # ---------- contrôles ----------
    def permis(self):
        port = self.server.server_address[1]
        hotes = {f'127.0.0.1:{port}', f'localhost:{port}'}
        origine = self.headers.get('Origin')
        return self.headers.get('Host') in hotes and (origine is None or urlsplit(origine).netloc in hotes)

    def dossier_projet(self, nom):
        if not re.fullmatch(r'[A-Za-z][A-Za-z0-9]{0,7}', nom):
            raise Erreur('nom de projet incorrect')
        d = self.server.dossier / nom
        if not (d / 'sqforge.toml').is_file():
            raise Erreur(f'projet « {nom} » absent')
        return d

    def chemin(self, d, nom):
        if not SOURCE.fullmatch(nom):
            raise Erreur(f'« {nom} » : src/ ou dessins/, lettres, chiffres, _ et -, en .asm .inc .c .h .bas .spr .img .til .map .mus .son .txt')
        p = d / nom
        if not p.resolve().is_relative_to(d.resolve()):
            raise Erreur('fichier hors du projet')
        return p

    def corps(self):
        n = int(self.headers.get('Content-Length') or 0)
        if not 0 <= n <= TAILLE:
            self.close_connection = True
            raise Erreur('trop gros : 1 Mo au plus')
        return self.rfile.read(n)

    # ---------- aiguillage ----------
    def traite(self):
        if not self.permis():
            self.close_connection = True
            return self.repond(403, {'erreur': 'demande refusée'})
        try:
            corps = self.corps()
            mots = [unquote(m) for m in urlsplit(self.path).path.strip('/').split('/')]
            if mots[0] == 'api':
                return self.api(mots[1:], corps)
            if self.command not in ('GET', 'HEAD'):
                return self.repond(405, {'erreur': 'méthode refusée'})
            if mots[0] == 'emu':
                d = phosquale()
                if not d or not (d / 'build/web/index.html').is_file():
                    return self.repond(404, {'erreur': 'émulateur web absent : « make web » dans Phosquale'})
                return self.statique(d / 'build/web', '/'.join(mots[1:]))
            if mots[0] == 'sortie' and len(mots) == 3 and re.fullmatch(r'[a-z0-9]+\.(rom|wav|imd)', mots[2]):
                return self.statique(self.dossier_projet(mots[1]) / 'build', mots[2])
            return self.statique(RACINE / 'web', '/'.join(mots))
        except Erreur as e:
            self.repond(400, {'erreur': str(e)})
        except (ValueError, KeyError, TypeError, AttributeError) as e:
            self.repond(400, {'erreur': f'demande incorrecte : {e}'})
        except OSError as e:
            self.repond(500, {'erreur': f'fichier : {e.strerror}'})

    do_GET = do_HEAD = do_PUT = do_POST = do_DELETE = traite

    def api(self, mots, corps):
        methode, s = self.command, self.server
        if methode == 'GET' and mots == ['etat']:
            d = phosquale()
            return self.repond(200, {'version': VERSION, 'dossier': str(s.dossier), 'couleurs': dessin.COULEURS,
                                     'emulateur': bool(d and (d / 'build/web/index.html').is_file())})
        if mots == ['projets']:
            if methode == 'GET':
                return self.repond(200, sorted(p.parent.name for p in s.dossier.glob('*/sqforge.toml')))
            if methode == 'POST':
                j = json.loads(corps)
                if not re.fullmatch(r'[A-Za-z][A-Za-z0-9]{0,7}', j['nom']):
                    raise Erreur('nom : une lettre, puis lettres ou chiffres, huit au plus')
                projet.nouveau(s.dossier / j['nom'], j['langage'])
                return self.repond(201, {'nom': j['nom']})
        if methode == 'POST' and mots == ['archives']:
            return self.repond(201, {'nom': projet.desarchive(corps, s.dossier, SOURCE)})
        if methode == 'POST' and mots == ['sprites']:             # essai d'un dessin : durées annoncées par l'outil
            return self.repond(200, {'message': essai_sprites(corps.decode())})
        if len(mots) >= 2 and mots[0] == 'projets':
            d = self.dossier_projet(mots[1])
            if len(mots) == 2 and methode == 'GET':
                return self.repond(200, [n for p in sorted(d.rglob('*')) if p.is_file() and SOURCE.fullmatch(n := p.relative_to(d).as_posix())])
            if mots[2:] == ['fiche'] and methode == 'GET':
                try:
                    p = projet.Projet(d)
                    f = {'nom': p.nom, 'langage': p.langage, 'supports': p.supports, 'sources': [x.relative_to(p.dossier).as_posix() for x in p.sources], 'mots': aide.mots(p.langage)}
                except Erreur as e:                           # réglages fautifs : les ressources se montrent quand même
                    f = {'faute': str(e), 'nom': d.name, 'langage': '', 'supports': [], 'sources': [], 'mots': []}
                return self.repond(200, {**f, 'ressources': aide.ressources(d)})
            if mots[2:] == ['reglages'] and methode == 'PUT':
                projet.regle(projet.Projet(d), json.loads(corps))
                return self.repond(200, {})
            if mots[2:] == ['archive'] and methode == 'GET':
                return self.repond(200, projet.archive(projet.Projet(d), SOURCE), 'application/zip')
            if mots[2:] == ['verifier'] and methode == 'POST':
                j = json.loads(corps)
                self.chemin(d, j['fichier'])
                with s.verrou_essai:
                    taille, fautes = chaine.essaie(d, j['fichier'], j['texte'])
                return self.repond(200, {'taille': taille, 'fautes': fautes})
            if mots[2:] == ['construire'] and methode == 'POST':
                texte = []
                with s.verrou:
                    try:
                        r = chaine.construit(projet.Projet(d), texte.append)
                    except Erreur as e:
                        return self.repond(200, {'ok': False, 'message': '\n'.join([*texte, str(e)])})
                return self.repond(200, {'ok': True, 'message': '\n'.join(texte), 'sorties': {k: f'/sortie/{mots[1]}/{f.name}' for k, f in r.items()}})
            if len(mots) >= 4 and mots[2] == 'fichiers':
                nom = '/'.join(mots[3:])
                p = self.chemin(d, nom)
                if methode == 'GET':
                    return self.repond(200, p.read_bytes(), 'text/plain; charset=utf-8')
                if methode == 'PUT':
                    corps.decode()
                    p.parent.mkdir(exist_ok=True)
                    t = p.with_name(p.name + '.neuf')
                    t.write_bytes(corps)
                    t.replace(p)
                    return self.repond(200, {})
                if methode == 'DELETE' and nom != 'sqforge.toml':
                    corbeille = d / 'build' / 'corbeille'             # rien n'est perdu d'un clic
                    corbeille.mkdir(parents=True, exist_ok=True)
                    shutil.move(p, corbeille / p.name)
                    return self.repond(200, {})
        self.repond(404, {'erreur': 'demande inconnue'})


def essai_sprites(texte):
    import tempfile
    with tempfile.TemporaryDirectory() as t:
        f = Path(t) / 'dessin.spr'
        f.write_text(texte, encoding='utf-8')
        try:
            lance(outil('sprites'), f, Path(t) / 's.inc')
            r, nom = [], ''
            for x in (Path(t) / 's.inc').read_text(encoding='utf-8').splitlines():
                if m := re.match(r'([A-Za-z]\w*)\s*$', x):
                    nom = m[1]
                elif m := re.search(r'; (\d+ tracés, environ \d+ cycles)', x):
                    r.append(f'{nom} : {m[1]}')
            return '\n'.join(r)
        except Erreur as e:
            raise Erreur(str(e).replace(t + '/', '')) from None


def sert(dossier, port, navigateur=True):
    try:
        s = Atelier(dossier, port)
    except OSError as e:
        raise Erreur(f'port {port} : {e.strerror} ; en choisir un autre avec --port') from None
    url = f'http://127.0.0.1:{s.server_address[1]}/'
    print(f'Atelier sur {url} ; projets dans {s.dossier} ; Ctrl+C pour arrêter', flush=True)
    if navigateur:
        webbrowser.open(url)
    try:
        s.serve_forever()
    finally:
        s.server_close()
