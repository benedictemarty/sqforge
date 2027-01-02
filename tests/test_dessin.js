/* SPDX-License-Identifier: EUPL-1.2 */
'use strict';
const a = require('node:assert'), test = require('node:test'), fs = require('node:fs'), path = require('node:path'), D = require('../web/dessin.js'), Son = require('../web/son.js');
const P = (...l) => l.map(x => [...x]), T = p => p.map(x => x.join(''));
test('.spr et .img : aller et retour', () => {
  const ex = path.join(__dirname, '../exemples');
  for (const e of fs.readdirSync(ex)) for (const f of fs.readdirSync(path.join(ex, e, 'dessins'))) {
    if (f.endsWith('.dat') || f.endsWith('.fil')) continue;       /* texte : .dat libre, .fil modèle 3D compilé par la forge */
    const t = fs.readFileSync(path.join(ex, e, 'dessins', f), 'utf8');
    a.equal({ '.spr': x => D.ecritSprites(D.litSprites(x)), '.img': x => D.ecritImage(D.litImage(x)), '.til': x => D.ecritTuiles(D.litTuiles(x)), '.map': x => D.ecritCarte(D.litCarte(x)), '.mus': x => Son.ecritMusique(Son.litMusique(x)), '.son': x => Son.ecritEffets(Son.litEffets(x)) }[path.extname(f)](t), t);
  }
  a.throws(() => D.litSprites('sprite a 2 2\n..')); a.throws(() => D.litSprites('sprite a 2 1\n...')); a.throws(() => D.litImage('image a 2 1\n.Z'));
});
test('tuiles et cartes refusées, signes libres', () => {
  a.throws(() => D.litTuiles('tuiles a 9')); a.throws(() => D.litTuiles('tuiles a 8')); a.throws(() => D.litTuiles('tuiles a 8\ntuile . b 0\n..')); a.throws(() => D.litCarte('carte a b 2 1\n.'));
  const l = []; for (let c; (c = D.signeLibre(l));) l.push({ signe: c }); a.equal(l.length, 93); a.equal(new Set(l.map(t => t.signe)).size, 93); a.ok(!l.some(t => t.signe === ';'));
});
test('tracés', () => {
  let p = D.vide(5, 5); D.ligne(p, 0, 0, 4, 4, '1'); a.deepEqual(T(p), ['1....', '.1...', '..1..', '...1.', '....1']);
  p = D.vide(4, 3); D.rectangle(p, 3, 2, 0, 0, '2', false); a.deepEqual(T(p), ['2222', '2..2', '2222']);
  D.pot(p, 1, 1, '3'); a.deepEqual(T(p), ['2222', '2332', '2222']); D.pot(p, 1, 1, '3'); D.pot(p, 9, 9, '3');
  p = D.vide(5, 5); D.disque(p, 0, 0, 4, 4, '4'); a.deepEqual(T(p), ['.444.', '44444', '44444', '44444', '.444.']);
  p = D.vide(2, 2); D.ligne(p, -3, 0, 5, 0, '1'); a.deepEqual(T(p), ['11', '..']);
});
test('transformations', () => {
  const p = P('12', '34', '56');
  a.deepEqual(T(D.miroirh(p)), ['21', '43', '65']); a.deepEqual(T(D.miroirv(p)), ['56', '34', '12']); a.deepEqual(T(D.tourne(p)), ['531', '642']);
  a.deepEqual(T(D.decale(p, 1, 0)), ['21', '43', '65']); a.deepEqual(T(D.decale(p, 0, 1)), ['56', '12', '34']); a.deepEqual(T(D.taille(p, 3, 1)), ['12.']);
});
