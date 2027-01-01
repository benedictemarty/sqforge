/* SPDX-License-Identifier: EUPL-1.2 */
'use strict';
const a = require('node:assert'), test = require('node:test'), Son = require('../web/son.js');
const vide = n => Array.from({ length: n }, () => [null, null, null]), voie = (p, v = 0) => p.map(x => x[v] === null ? '.' : x[v] === 'x' ? 'x' : x[v].n).join(' ');
test('notes : poser, recouvrir, couper', () => {
  const p = vide(10), N = (d, f, n) => ({ d, f, n, i: 'P' });
  Son.ajouteNote(p, 0, N(2, 6, 40)); a.equal(voie(p), '. . 40 . . . x . . .');
  Son.ajouteNote(p, 0, N(4, 8, 41)); a.equal(voie(p), '. . 40 . 41 . . . x .');
  Son.ajouteNote(p, 0, N(1, 10, 42)); a.equal(voie(p), '. 42 . . . . . . . .');
  Son.ajouteNote(p, 0, N(3, 5, 42), 1); a.equal(voie(p), '. . . 42 . x . . . .');
  const q = vide(6); q[0][1] = 'x'; Son.ajouteNote(q, 1, N(3, 4, 9)); a.equal(voie(q, 1), 'x . . 9 x .', 'la coupure du début sert à la reprise');
  Son.ajouteNote(q, 1, N(0, 2, 8)); a.equal(voie(q, 1), '8 . x 9 x .');
});
test('notes : relire ce qui est écrit, au hasard', () => {
  let g = 7; const h = n => (g = g * 1103515245 + 12345 & 0x7fffffff) % n;
  for (let t = 0; t < 300; t++) {
    const p = vide(24);
    for (let k = 0; k < 12; k++) { const d = h(23), x = { d, f: Math.min(24, d + 1 + h(8)), n: h(96), i: 'P' }; Son.ajouteNote(p, 2, x); const l = Son.notes(p, 2); a.ok(l.some(y => y.d === x.d && y.f === x.f && y.n === x.n)); for (let j = 1; j < l.length; j++) a.ok(l[j - 1].f <= l[j].d); }
  }
});
test('le la est juste, le WAV aussi', () => {
  const i = { signe: 'P', nom: 'p', volumes: [15], bruit: 0, seul: false, arpege: [0] }, p = vide(50); p[0][0] = { n: 45, i: 'P' };
  const s = Son.rend({ nom: 'a', tempo: 1, reprise: null, instruments: [i], pas: p }); a.equal(s.length, 44100);
  let m = 0, n = 0; for (const x of s) m += x / s.length; for (let k = 1; k < s.length; k++) if (s[k - 1] < m && s[k] >= m) n++;
  a.ok(Math.abs(n - 440) <= 2, `${n} Hz`); a.equal(Son.wav(s).byteLength, 44 + 88200);
});
test('bruitages tirés : toujours écrits dans les bornes', () => {
  for (const [n, f] of Object.entries(Son.MODELES)) for (let k = 0; k < 200; k++) for (const b of [f(Math.random), Son.varie(f(Math.random), Math.random)]) { a.ok(b.length >= 1 && b.length <= 255, n); a.equal(Son.litEffets(Son.ecritEffets([{ nom: 'e', b }]))[0].b.length, b.length); }
});
test('fichiers refusés', () => {
  for (const t of ['', 'musique a 5', 'musique a 5\ninstrument P p F\nH-4P .... ....', 'musique a 5\ninstrument P p F\nC-4Q .... ....', 'musique a 5\ninstrument P p F\n.... ....']) a.throws(() => Son.litMusique(t), t);
  for (const t of ['', 'effet a', '1 2', 'effet a\n1 16']) a.throws(() => Son.litEffets(t), t);
  for (const o of [[], [1, 2, 3], [0x4D, 0x54, 0x68, 0x64, 0, 0, 0, 6, 0, 0, 0, 1, 0, 96], [0x4D, 0x54, 0x68, 0x64, 0, 0, 0, 6, 0, 0, 0, 1, 0, 96, 0x4D, 0x54, 0x72, 0x6B, 0, 0, 0, 3, 0x80, 0x80, 0x80]]) a.throws(() => Son.litMidi(new Uint8Array(o).buffer));
});
