/* SPDX-License-Identifier: EUPL-1.2 */
'use strict';
const V = require('../web/valeurs.js'), { test } = require('node:test'), a = require('node:assert');
const lit = (t, o, ...m) => { const x = new Uint8Array(65536); x.set(m, 0x100); return V.lit({ a: 0x100, t, o }, x); };
test('types du C', () => {
  a.equal(lit('int', 2, 0xFF, 0xFE), '-2'); a.equal(lit('unsigned int', 2, 0xFF, 0xFE), '65534'); a.equal(lit('unsigned char', 1, 200), '200'); a.equal(lit('char', 1, 65), "65 'A'"); a.equal(lit('char', 1, 0xFF), '-1');
  a.equal(lit('long', 4, 0xFF, 0xFF, 0xFF, 0xFF), '-1'); a.equal(lit('unsigned long', 4, 0xFF, 0xFF, 0xFF, 0xFF), '4294967295'); a.equal(lit('const char *', 2, 0x12, 0x34), '$1234'); a.equal(lit('const volatile int', 2, 0, 3), '3');
  a.equal(lit('char[]', 4, 65, 66, 0, 67), '"AB"'); a.equal(lit('int[]', 6, 0, 1, 0, 2, 0xFF, 0xFF), '1 2 -1'); a.equal(lit('unsigned char[]', 9, 1, 2, 3, 4, 5, 6, 7, 8, 9), '1 2 3 4 5 6 7 8 …'); a.equal(lit('struct x', 3, 1, 2, 255), '01 02 FF');
});
test('nombres de SQLBasic', () => {
  for (const [v, ...m] of [['0', 0, 1, 2, 3, 4], ['1', 0x81, 0, 0, 0, 0], ['-1', 0x81, 0x80, 0, 0, 0], ['3.25', 0x82, 0x50, 0, 0, 0], ['0.1', 0x7D, 0x4C, 0xCC, 0xCC, 0xCD], ['32768', 0x90, 0, 0, 0, 0]]) a.equal(lit('réel', 5, ...m), v);
  a.equal(lit('entier', 2, 0x80, 0), '-32768');
});
test('tableaux et chaînes de SQLBasic', () => {
  const m = new Uint8Array(65536); m.set([2, 0], 0x100); m.set([2, 0, 2, 0, 3, 0, 1, 0, 2, 0, 3, 0, 4, 0, 5, 0xFF, 0xFF], 0x200);
  a.equal(V.lit({ a: 0x100, t: "tableau d'entiers", o: 2 }, m), '(1,2) 1 ; 2 ; 3 ; 4 ; 5 ; -1'); a.equal(V.lit({ a: 0x300, t: 'tableau de réels', o: 2 }, m), 'pas encore dimensionné');
  m.set([5, 0, 0, 2], 0x400); m.set([79, 1], 0x500); a.equal(V.lit({ a: 0x400, t: 'chaîne', o: 4 }, m), '"O·"');
});
test('assembleur', () => { a.equal(lit('octets', 1, 10), '10 = $0A'); a.equal(lit('octets', 2, 1, 0), '256 = $0100'); a.equal(lit('octets', 3, 1, 2, 3), '01 02 03'); });
