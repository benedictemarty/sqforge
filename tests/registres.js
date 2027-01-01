/* SPDX-License-Identifier: EUPL-1.2 */
/* registres.js AIR.mus|- EFFETS.son|- N [BATTEMENT:EFFET...] : registres 0 à 10 du circuit de son après chaque battement, d'après web/son.js ; pour test_musique.py */
'use strict';
const fs = require('node:fs'), Son = require('../web/son.js'), [mus, son, n, ...quand] = process.argv.slice(2), j = new Son.Joueur();
if (mus !== '-') j.lance(Son.litMusique(fs.readFileSync(mus, 'utf8')));
const e = son !== '-' ? Son.litEffets(fs.readFileSync(son, 'utf8')) : [];
for (let k = 0; k < +n; k++) { for (const q of quand) { const [a, b] = q.split(':'); if (+a === k) j.bruitage(e[+b]); } console.log([...j.battement()].join(' ')); }
