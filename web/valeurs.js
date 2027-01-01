/* SPDX-License-Identifier: EUPL-1.2 */
/* Valeur d'une variable lue dans la mémoire de la machine, selon son type en C, en BASIC ou en assembleur. */
'use strict';
const Valeurs = (() => {
  const hexa = (v, n = 4) => '$' + v.toString(16).toUpperCase().padStart(n, '0');
  const entier = (m, a, n, signe) => { let v = 0; for (let i = 0; i < n; i++) v = v * 256 + m[a + i & 0xFFFF]; return signe && v >= 2 ** (8 * n - 1) ? v - 2 ** (8 * n) : v; };
  /* nombre de SQLBasic : exposant plus 128, puis mantisse de 32 bits dont le premier, toujours à 1, laisse sa place au signe */
  function reel(m, a) {
    const e = m[a];
    if (!e) return 0;
    const v = entier(m, a + 1, 4), x = ((v % 2 ** 31) + 2 ** 31) / 2 ** 32 * 2 ** (e - 128);
    return +(v >= 2 ** 31 ? -x : x).toPrecision(9);
  }
  const lettres = (m, a, n) => '"' + Array.from({ length: Math.min(n, 40) }, (_, i) => { const c = m[a + i & 0xFFFF]; return c > 31 && c < 127 ? String.fromCharCode(c) : '·'; }).join('') + (n > 40 ? '…' : '') + '"';
  const octets = (m, a, n, max = 8) => Array.from({ length: Math.min(n, max) }, (_, i) => hexa(m[a + i & 0xFFFF], 2).slice(1)).join(' ') + (n > max ? ' …' : '');
  const SIMPLES = { 'unsigned char': [1, false], char: [1, true], 'signed char': [1, true], int: [2, true], short: [2, true], 'unsigned int': [2, false], 'unsigned short': [2, false], long: [4, true], 'unsigned long': [4, false] };
  const BASIC = { entier: [(m, a) => entier(m, a, 2, true), 2], 'réel': [reel, 5], 'chaîne': [(m, a) => lettres(m, entier(m, a, 2), entier(m, a + 2, 2)), 4] };
  const UN = { "tableau d'entiers": 'entier', 'tableau de réels': 'réel', 'tableau de chaînes': 'chaîne' };

  function lit({ a, t, o }, m) {
    if (BASIC[t]) return String(BASIC[t][0](m, a));
    if (UN[t]) {                                                  /* nombre de dimensions, taille de chacune, puis les éléments */
      const p = entier(m, a, 2), [f, n] = BASIC[UN[t]];
      if (!p) return 'pas encore dimensionné';
      const d = Array.from({ length: Math.min(8, m[p]) }, (_, i) => entier(m, p + 1 + 2 * i, 2)), total = d.reduce((x, y) => x * y, 1), q = p + 1 + 2 * d.length;
      return `(${d.map(x => x - 1).join(',')}) ${Array.from({ length: Math.min(total, 8) }, (_, i) => f(m, q + i * n)).join(' ; ')}${total > 8 ? ' …' : ''}`;
    }
    const c = t.replace(/\b(const|volatile)\b/g, '').replace(/\s+/g, ' ').trim(), s = SIMPLES[c];
    if (s) { const v = entier(m, a, ...s); return s[0] === 1 && v > 31 && v < 127 && c === 'char' ? `${v} '${String.fromCharCode(v)}'` : String(v); }
    if (/\*$/.test(c)) return hexa(entier(m, a, 2));
    const el = /^(.*?)\[/.exec(c);
    if (el && el[1].trim() === 'char') { let n = 0; while (n < o && m[a + n & 0xFFFF]) n++; return lettres(m, a, n); }
    if (el && SIMPLES[el[1].trim()] && !/\]\s*\[/.test(c)) { const e = SIMPLES[el[1].trim()], n = Math.floor(o / e[0]); return Array.from({ length: Math.min(n, 8) }, (_, i) => entier(m, a + i * e[0], ...e)).join(' ') + (n > 8 ? ' …' : ''); }
    if (t === 'octets' && o === 1) return `${m[a]} = ${hexa(m[a], 2)}`;
    if (t === 'octets' && o === 2) { const v = entier(m, a, 2); return `${v} = ${hexa(v)}`; }
    return octets(m, a, o);
  }
  return { lit, hexa, entier, octets, lettres };
})();
if (typeof module !== 'undefined') module.exports = Valeurs;
