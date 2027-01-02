/* SPDX-License-Identifier: EUPL-1.2 */
/* L'extension VS Code : elle branche « sqforge lsp » sur les bons fichiers, sans VS Code installé.
   On simule les modules « vscode » et « vscode-languageclient/node », on charge l'extension et on
   appelle activate() ; puis un smoke test lance vraiment « sqforge lsp » et fait le handshake. */
'use strict';
const Module = require('node:module'), path = require('node:path'), fs = require('node:fs'), a = require('node:assert');
const { spawn } = require('node:child_process');
const racine = path.join(__dirname, '..');

/* ---------- 1. le manifeste déclare ce qu'il faut ---------- */
const man = JSON.parse(fs.readFileSync(path.join(racine, 'editeur-vscode/package.json'), 'utf8'));
a.equal(man.main, 'extension.js', 'main doit pointer vers extension.js');
a.ok(man.activationEvents.some(e => e.includes('sqforge.toml')), 'activation sur un projet sqforge');
a.ok(man.dependencies && man.dependencies['vscode-languageclient'], 'dépend de vscode-languageclient');
const exts = man.contributes.languages.flatMap(l => l.extensions);
for (const e of ['.asm', '.inc', '.bas']) a.ok(exts.includes(e), `langage ${e} déclaré`);

/* ---------- 2. activate() branche sqforge lsp sur les bons fichiers ---------- */
let capture = null, demarre = 0;
const faux = {
  vscode: {
    workspace: { getConfiguration: () => ({ get: () => undefined }) }, // chemin non réglé -> défaut
  },
  'vscode-languageclient/node': {
    TransportKind: { stdio: 'stdio' },
    LanguageClient: class {
      constructor(id, nom, serveur, client) { capture = { id, nom, serveur, client }; }
      start() { demarre++; }
      stop() { return Promise.resolve(); }
    },
  },
};
const vraiLoad = Module._load;
Module._load = function (req, ...r) { return Object.prototype.hasOwnProperty.call(faux, req) ? faux[req] : vraiLoad.call(this, req, ...r); };
const ext = require(path.join(racine, 'editeur-vscode/extension.js'));
Module._load = vraiLoad;

const sous = [];
ext.activate({ subscriptions: sous });
a.ok(capture, 'LanguageClient doit être construit');
a.equal(demarre, 1, 'le client doit être démarré une fois');
a.equal(capture.serveur.command, 'sqforge', 'lance « sqforge » par défaut');
a.deepEqual(capture.serveur.args, ['lsp'], 'sous-commande « lsp »');
const motif = capture.client.documentSelector[0].pattern;
for (const e of ['asm', 'inc', 'c', 'h', 'bas']) a.ok(motif.includes(e), `motif couvre .${e}`);
a.equal(sous.length, 1, 'le client est ajouté aux abonnements (libéré à la fermeture)');

/* ---------- 3. smoke test : le binaire que l'extension lance répond au handshake ---------- */
(async () => {
  const forge = path.join(racine, 'sqforge');
  if (!fs.existsSync(forge)) { console.log('vscode : OK (handshake non essayé, sqforge non construit)'); return; }
  const s = spawn(forge, ['lsp']);
  try {
    const req = JSON.stringify({ jsonrpc: '2.0', id: 1, method: 'initialize', params: {} });
    s.stdin.write(`Content-Length: ${Buffer.byteLength(req)}\r\n\r\n${req}`);
    const rep = await new Promise((ok, non) => {
      let t = ''; const minut = setTimeout(() => non(new Error('délai dépassé')), 15000);
      s.stdout.on('data', x => {
        t += x;
        const i = t.indexOf('\r\n\r\n');
        if (i < 0) return;
        const m = /Content-Length: (\d+)/i.exec(t);
        if (m && t.length >= i + 4 + +m[1]) { clearTimeout(minut); ok(JSON.parse(t.slice(i + 4, i + 4 + +m[1]))); }
      });
      s.on('error', e => { clearTimeout(minut); non(e); });
    });
    a.ok(rep.result && rep.result.capabilities, 'le serveur annonce ses capacités');
    a.ok(rep.result.capabilities.renameProvider, 'renommage annoncé');
  } finally { s.kill(); }
  console.log('vscode : OK');
})().catch(e => { console.error(e); process.exit(1); });
