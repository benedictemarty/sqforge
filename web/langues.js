/* SPDX-License-Identifier: EUPL-1.2 */
/* Ce que l'éditeur comprend des trois langages : couleurs, symboles, renumérotation. Sans page ni CodeMirror, pour les essais. */
'use strict';
const Langues = (() => {
  const genre = f => ({ c: 'c', h: 'c', asm: 'asm', inc: 'asm', bas: 'basic' })[f.split('.').pop()] || '';
  /* lecteurs ligne à ligne, au format StreamLanguage de CodeMirror ; mots : ensembles de noms connus */
  function asm(instructions) {
    return {
      startState: () => ({ n: 0 }), languageData: { commentTokens: { line: ';' } },
      token(s, e) {
        if (s.sol()) e.n = 0;
        if (s.sol() && s.match(/^[*].*/)) return 'comment';
        if (s.eatSpace()) { if (!e.n) e.n = 1; return null; }
        if (s.match(/^;.*/)) return 'comment';
        if (!e.n) { e.n = 1; if (s.match(/^[.\w$]+:?/)) return 'labelName'; }
        if (e.n === 1 && s.match(/^\w+/)) { e.n = 2; return instructions.has(s.current().toUpperCase()) ? 'keyword' : 'invalid'; }
        if (s.match(/^"[^"]*"?/) || s.match(/^'./)) return 'string';
        if (s.match(/^(\$[0-9A-Fa-f]+|%[01]+|\d+)\b/)) return 'number';
        if (s.match(/^(D|X|Y|U|S|PC|PCR|A|B|CC|DP)\b/i)) return 'atom';
        if (s.match(/^[A-Za-z_.][\w.]*/)) return 'variableName';
        s.next(); return 'operator';
      }
    };
  }
  function basic(instructions, fonctions) {
    return {
      startState: () => ({}), languageData: { commentTokens: { line: "'" } },
      token(s) {
        if (s.match(/^\s*['].*/) && !s.column() || s.sol() && s.match(/^\s*[';].*/)) return 'comment';
        if (s.sol() && s.match(/^\s*\d+/)) return 'labelName';
        if (s.eatSpace()) return null;
        if (s.match(/^REM\b.*/i)) return 'comment';
        if (s.match(/^"[^"]*"?/)) return 'string';
        if (s.match(/^#[A-Z]+/)) return 'macroName';
        if (s.match(/^(\d+\.?\d*|\.\d+)(E[+-]?\d+)?/i) || s.match(/^\$[0-9A-F]+/i)) return 'number';
        if (s.match(/^[A-Za-z]\w*[$%]?/)) { const m = s.current().toUpperCase(); return instructions.has(m) ? 'keyword' : fonctions.has(m) ? 'atom' : 'variableName'; }
        s.next(); return 'operator';
      }
    };
  }

  /* ---------- symboles : [{ n nom, l ligne à partir de 1, s sorte }] ---------- */
  function symboles(texte, g) {
    const r = [];
    texte.split('\n').forEach((x, k) => {
      let m;
      const met = (n, s) => r.push({ n, l: k + 1, s });
      if (g === 'asm') { if ((m = /^([A-Za-z_]\w*)[ \t:]*(\w*)/.exec(x))) met(m[1], /^(EQU|RMB|FCB|FDB|FCC)$/i.test(m[2]) ? 'donnée' : 'étiquette'); }
      else if (g === 'c') {
        if ((m = /^[ \t]*#[ \t]*define[ \t]+(\w+)/.exec(x))) met(m[1], 'constante');
        else if (!/^(return|else|typedef|#)/.test(x) && (m = /^[A-Za-z_][\w \t]*?[ \t*]+(\w+)[ \t]*\([^;]*$/.exec(x))) met(m[1], 'fonction');
        else if ((m = /^typedef\b.*[ \t}](\w+)[ \t]*;/.exec(x))) met(m[1], 'type');
        else if (/^[A-Za-z_]/.test(x) && !/^(return|typedef|else|enum|extern)\b/.test(x) && (m = /^(?:\w+[ \t*]+)+(\w+)[ \t]*(?:[\[=;,])/.exec(x))) met(m[1], 'variable');
      } else if (g === 'basic') {
        if ((m = /^\s*(?:\d+\s+)?(SUB|LABEL)\s+([A-Z]\w*)/i.exec(x))) met(m[2], 'étiquette');
        else if ((m = /^\s*(?:\d+\s+REM\b|['])\s*(\S.*)/i.exec(x))) met(m[1].slice(0, 50), 'titre');
      }
    });
    return r;
  }

  /* ---------- BASIC : renumérote de dix en dix, renvois compris ---------- */
  function numeros(lignes) {                                      /* numéro de chaque ligne, comme internal/forge/basic.go : sans numéro, le précédent plus dix */
    let n = 0;
    return lignes.map((x, k) => {
      const t = x.trim();
      if (!t || /^[';]/.test(t)) return null;
      const m = /^(\d+)/.exec(t), v = m ? +m[1] : n + 10;
      if (v <= n && n) throw new Error(`ligne ${k + 1} : numéro ${v} après ${n}`);
      return n = v;
    });
  }
  function renumerote(texte) {
    const lignes = texte.split('\n'), vieux = numeros(lignes), neuf = new Map();
    let n = 0;
    for (const v of vieux) if (v !== null) neuf.set(v, n += 10);
    return lignes.map((x, k) => {
      if (vieux[k] === null) return x;
      const change = v => { if (+v === 0) return v; if (!neuf.has(+v)) throw new Error(`ligne ${k + 1} : renvoi à la ligne ${v}, absente`); return String(neuf.get(+v)); };
      const m = /^(\s*)(\d+)?(.*)$/.exec(x);
      let s = m[3], o = m[1] + (m[2] ? neuf.get(vieux[k]) : ''), debut = true;
      while (s) {
        let y;
        const garde = (t, d) => { o += t; s = s.slice(t.length); debut = d; };
        if ((y = /^\s+/.exec(s))) garde(y[0], debut);
        else if (debut && /^REM/i.test(s)) garde(s, false);
        else if (debut && (y = /^DATA(?:"[^"]*"?|[^:"])*/i.exec(s))) garde(y[0], false);
        else if ((y = /^"[^"]*"?/.exec(s))) garde(y[0], false);
        else if ((y = /^(GOTO|GOSUB|RESTORE|RESUME|THEN|ELSE)(\s*)(\d+(?:\s*,\s*\d+)*)/i.exec(s))) { o += y[1] + y[2] + y[3].replace(/\d+/g, change); s = s.slice(y[0].length); debut = false; }
        else if ((y = /^(THEN|ELSE)/i.exec(s))) garde(y[0], true);
        else if ((y = /^[A-Za-z]\w*?(?=GOTO|GOSUB|THEN|ELSE)/i.exec(s))) garde(y[0], false);
        else if ((y = /^(?!GOTO|GOSUB|RESTORE|RESUME)[A-Za-z]\w*[$%]?/i.exec(s))) garde(y[0], false);
        else garde(s[0], s[0] === ':');
      }
      return o;
    }).join('\n');
  }
  /* ligne où un nom ou un numéro est défini, ou 0 */
  function definition(texte, g, mot) {
    if (g === 'basic' && /^\d+$/.test(mot)) { try { return numeros(texte.split('\n')).indexOf(+mot) + 1; } catch { return 0; } }
    const s = symboles(texte, g).find(x => x.s !== 'titre' && (g === 'basic' ? x.n.toUpperCase() === mot.toUpperCase() : x.n === mot));
    return s ? s.l : 0;
  }
  return { genre, asm, basic, symboles, renumerote, definition };
})();
if (typeof module !== 'undefined') module.exports = Langues;
