/* SPDX-License-Identifier: EUPL-1.2 */
'use strict';
const a = require('node:assert'), test = require('node:test'), L = require('../web/langues.js');
test('renumérotation : renvois, textes, remarques', () => {
  a.equal(L.renumerote("' titre\n5 PRINT \"GOTO 7\":GOTO 7\n7 IF X=5 THEN 5 ELSE GOSUB 12:GOTO 7\nPRINT 7\n\n18 REM GOTO 5\n20 ON X GOTO 5, 7,12\n"
    .replace('\n18', '\n19 DATA 5,7:GOTO 5\n18').replace('18 REM', '20 REM').replace('20 ON', '30 ON').replace(/12/g, '17')),
  "' titre\n10 PRINT \"GOTO 7\":GOTO 20\n20 IF X=5 THEN 10 ELSE GOSUB 30:GOTO 20\nPRINT 7\n\n40 DATA 5,7:GOTO 10\n50 REM GOTO 5\n60 ON X GOTO 10, 20,30\n");
  a.equal(L.renumerote('5 ON ERROR GOTO 0\n6 IF A THEN100\n100 RESTORE 6'), '10 ON ERROR GOTO 0\n20 IF A THEN30\n30 RESTORE 20');
  a.throws(() => L.renumerote('10 GOTO 50'), /ligne 1 : renvoi à la ligne 50/); a.throws(() => L.renumerote('20 CLS\n10 CLS'), /ligne 2/);
  const t = '10 A=1\n20 GOTO 10'; a.equal(L.renumerote(t), t);
});
test('symboles et définitions', () => {
  a.deepEqual(L.symboles('#define N 3\nstatic octet x, y;\nstatic void f(octet a)\n{\n    g(1);\n    return;\n}\nvoid h(void);\ntypedef struct { int a; } p_t;\nint main(void) {\n', 'c').map(x => `${x.n} ${x.s} ${x.l}`), ['N constante 1', 'x variable 2', 'f fonction 3', 'p_t type 9', 'main fonction 10']);
  a.deepEqual(L.symboles('; x\ndebut   JSR a\n        LDA #1\n.loc    RTS\nbx      FCB 1', 'asm').map(x => `${x.n} ${x.s} ${x.l}`), ['debut étiquette 2', 'bx donnée 5']);
  a.equal(L.definition('10 CLS\nPRINT 1\n30 GOTO 20', 'basic', '20'), 2); a.equal(L.definition('10 CLS', 'basic', '20'), 0); a.equal(L.definition('10 SUB AIDE', 'basic', 'aide'), 1);
});
/* un flux comme celui de CodeMirror, en petit */
class Flux { constructor(s) { this.string = s; this.pos = this.start = 0; } sol() { return !this.pos; } eol() { return this.pos >= this.string.length; } next() { return this.string[this.pos++]; } column() { return this.start; }
  match(r) { const m = r.exec(this.string.slice(this.pos)); if (!m || m.index) return null; this.pos += m[0].length; return m; } eatSpace() { const p = this.pos; while (/\s/.test(this.string[this.pos] || '')) this.pos++; return this.pos > p; } current() { return this.string.slice(this.start, this.pos); } }
function jetons(l, s) { const f = new Flux(s), e = l.startState(), r = []; while (!f.eol()) { f.start = f.pos; const t = l.token(f, e); a.ok(f.pos > f.start, `bloqué en ${f.pos} : ${s}`); if (t) r.push(`${f.current()}/${t}`); } return r.join(' '); }
test('couleurs', () => {
  const A = L.asm(new Set(['LDA', 'FCC'])), B = L.basic(new Set(['PRINT', 'IF']), new Set(['THEN']));
  a.equal(jetons(A, 'ici     LDA #$1F,X ; note'), 'ici/labelName LDA/keyword #/operator $1F/number ,/operator X/atom ; note/comment');
  a.equal(jetons(A, '        LDQ bx'), 'LDQ/invalid bx/variableName'); a.equal(jetons(A, '; tout'), '; tout/comment'); a.equal(jetons(A, '        FCC "a;b"'), 'FCC/keyword "a;b"/string');
  a.equal(jetons(B, '10 IF A$="x" THEN #SPRITE b,1'), '10/labelName IF/keyword A$/variableName =/operator "x"/string THEN/atom #SPRITE/macroName b/variableName ,/operator 1/number');
  a.equal(jetons(B, "' rem"), "' rem/comment"); a.equal(jetons(B, '10 REM x'), '10/labelName REM x/comment'); for (const x of ['@é~', '"', "''", '10', '%', '$']) { jetons(A, x); jetons(B, x); }
});
