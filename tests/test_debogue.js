/* SPDX-License-Identifier: EUPL-1.2 */
/* test_debogue.js [asm|c|basic]. Le débogueur dans Chrome : points d'arrêt, pas à pas, variables et mémoire, en assembleur, en C et en BASIC, sur les trois supports. */
'use strict';
const { spawn, execSync } = require('node:child_process'), fs = require('node:fs'), os = require('node:os'), path = require('node:path'), a = require('node:assert');
let pw;
try { pw = require('playwright'); } catch { try { pw = require(path.join(execSync('npm root -g 2>/dev/null').toString().trim(), 'playwright')); } catch { console.log('debogue : OK, non essayé, Playwright manque'); process.exit(0); } }
const ASM = `        INCLUDE "depart.inc"
debut   JSR prepare
        CLR n
boucle  INC n
        LDA n
        JSR double
        STA d
        JSR trame
        BRA boucle
double  ASLA
        INCA
        RTS
n       RMB 1
d       RMB 1
        INCLUDE "outils.inc"
`, C = `#include "squale.h"
typedef struct { octet x, y; } point;
int score = 300;
octet table[4] = {1, 2, 3, 4};
static point p;
char nom[] = "ABC";
int fois(int n, int m)
{
    int r = n * m;
    return r;
}
int main(void)
{
    int i;
    prepare();
    for (i = 0; i < 3; ++i) {
        score += fois(i, -2);
        p.x = i;
    }
    while (1)
        trame();
}
`, BASIC = `A%=-5:B=3.25:C$="SALUT":DIM T(3),N$(2)
B=-0.1
GOSUB 100
Z%=3
50 Z%=Z%+1
GOTO 50
100 T(1)=7.5:N$(2)="OUI"
RETURN
`;
const voulu = l => !process.argv[2] || process.argv[2] === l;
(async () => {
  const d = fs.mkdtempSync(path.join(os.tmpdir(), 'sqforge-')), racine = path.join(__dirname, '..'), forge = path.join(racine, 'sqforge');
  for (const [n, l, f, t] of [['PA', 'asm', 'main.asm', ASM], ['PC', 'c', 'main.c', C], ['PB', 'basic', 'main.bas', BASIC]]) { execSync(`"${forge}" nouveau ${l} ${n}`, { cwd: d }); fs.writeFileSync(path.join(d, n, 'src', f), t); }
  execSync(`"${forge}" nouveau asm BALLE`, { cwd: d }); fs.cpSync(path.join(racine, 'exemples/mine'), path.join(d, 'mine'), { recursive: true, filter: f => !f.includes(`mine${path.sep}build`) });
  const s = spawn(forge, ['atelier', '-d', d, '-p', '0', '--sans-navigateur']);
  let nav;
  try {
    const url = await new Promise((ok, non) => { let t = ''; s.stdout.on('data', x => { t += x; const m = /http:\S+/.exec(t); if (m) ok(m[0]); }); s.stderr.on('data', x => non(new Error(String(x)))); });
    nav = await pw.chromium.launch({ channel: process.env.CANAL || undefined }).catch(() => pw.chromium.launch({ channel: 'chrome' }));
    const p = await nav.newPage({ viewport: { width: 1400, height: 900 } }), fautes = [];
    p.on('pageerror', e => fautes.push(e.message)); p.on('console', m => { if (m.type() === 'error') fautes.push(m.text()); });
    p.setDefaultTimeout(25000); await p.goto(url); await p.waitForFunction(() => Code.etat.fichier);
    const projet = async (n, support) => { await p.selectOption('#projet', n); await p.waitForFunction(x => E.projet === x && E.fichier.startsWith('src/main'), n); await p.selectOption('#support', support); };
    const etat = async m => { try { await p.waitForFunction(x => new RegExp(x).test(document.getElementById('m-etat').textContent) && (!x.includes(':') || document.querySelector('.cm-ici')), m, { timeout: 60000 }); } catch { throw new Error(`attendu « ${m} », lu « ${await p.textContent('#m-etat')} » ; ${await p.textContent('#journal')}`); } };
    const v = async n => { const r = await p.evaluate(x => { const t = [...document.querySelectorAll('#m-vars tr')].find(t => t.firstChild.textContent === x); return t ? t.children[1].textContent : null; }, n); return r; };
    const point = n => p.evaluate(x => { const v = Code.etat.vue, y = v.lineBlockAt(v.state.doc.line(x).from).top + v.documentTop + 8, g = document.querySelector('.cm-arrets').getBoundingClientRect(); return [g.left + g.width / 2, y]; }, n).then(([x, y]) => p.mouse.click(x, y));
    const ici = () => p.textContent('.cm-ici'), pas = async (b, m) => { await p.click('#m-' + b); await etat(m); };

    if (voulu('c')) {
    /* C, par cartouche : arrêt dans une fonction, appels, variables locales, sortie, pas à pas */
    await projet('PC', 'cartouche'); await point(9); a.equal(await p.locator('.cm-arrets .arret:visible').count(), 1); await p.click('#lancer'); await etat("Point d'arrêt, main.c:9");
    a.match(await ici(), /int r = n \* m/); a.equal(await v('n'), '0'); a.equal(await v('m'), '-2'); a.equal(await v('score'), '300'); a.equal(await v('table'), '1 2 3 4'); a.equal(await v('nom'), '"ABC"');
    a.ok(await p.evaluate(() => [...document.querySelectorAll('#m-vars tr')].every(t => t.offsetHeight < 45)), 'colonnes écrasées');
    a.deepEqual(await p.evaluate(() => Debogue.etat.appels.map(x => [x.nom, x.ou && x.ou.l])), [['fois', 9], ['main', 17]]);
    await pas('ligne', 'Arrêté, main.c:10'); a.equal(await v('r'), '0'); await pas('sort', 'Arrêté, main.c:17'); a.equal(await v('i'), '0'); await pas('marche', "Point d'arrêt, main.c:9"); await pas('ligne', 'Arrêté, main.c:10'); a.equal(await v('r'), '-2');
    a.equal(await p.evaluate(() => Debogue.valeur('r')), 'r = -2');
    await pas('sort', 'Arrêté, main.c:17'); await pas('ligne', 'Arrêté, main.c:18'); a.equal(await v('score'), '298'); await pas('ligne', 'Arrêté, main.c:16'); a.equal(await v('p'), '01 00');
    /* F9 ôte le point ; « Ligne » passe alors par-dessus l'appel, « Entrer » y entre */
    await p.evaluate(() => Code.va(9)); await p.keyboard.press('F9'); a.equal(await p.locator('.cm-arrets .arret:visible').count(), 0); await p.keyboard.press('F10'); await etat('Arrêté, main.c:17'); await p.keyboard.press('F11'); await etat('Arrêté, main.c:9'); await p.keyboard.press('Shift+F11'); await etat('Arrêté, main.c:17');
    /* registres, mémoire par nom */
    await p.click('#m-instr'); await p.waitForFunction(() => document.getElementById('m-code').textContent.includes('>')); a.match(await p.textContent('#m-code'), /^main \+ \d+ :\n> \$1[0-9A-F]{3} /);
    await p.click('#m-memoire summary'); await p.fill('#m-adr', 'table'); await p.press('#m-adr', 'Enter'); await p.waitForFunction(() => /^\$[0-9A-F]{4} {2}01 02 03 04 /.test(document.getElementById('m-vidage').textContent));
    if (process.env.CAPTURE) await p.screenshot({ path: process.env.CAPTURE.replace('.png', '-debogue.png') });
    /* en marche, puis pause : la bibliothèque tourne, on montre la ligne du programme */
    await p.click('#m-marche'); await etat('En marche'); await p.waitForFunction(() => Machine.images() > 120); await p.click('#m-marche'); await etat('Arrêté, main.c:21');

    /* clavier et son : la balle du modèle suit la flèche, l'exemple « mine » joue sa musique */
    await projet('BALLE', 'cartouche'); await p.click('#lancer'); await p.waitForFunction(() => Machine.marche() && Machine.images() > 250);
    const gauche = () => p.evaluate(() => { const o = document.getElementById('ecran').getContext('2d').getImageData(0, 60, 256, 196).data; for (let x = 0; x < 256; x++) for (let y = 0; y < 196; y++) { const i = (y * 256 + x) * 4; if (o[i] + o[i + 1] + o[i + 2] > 200) return x; } return -1; });
    const x0 = await gauche(); a.ok(x0 > 0); await p.keyboard.down('ArrowRight'); await p.waitForTimeout(500); await p.keyboard.up('ArrowRight'); await p.waitForTimeout(150); const x1 = await gauche(); a.ok(x1 > x0 + 8, `${x0} ${x1}`); await p.waitForTimeout(200); a.equal(await gauche(), x1);
    await projet('mine', 'cartouche'); await p.evaluate(() => { window.sons = 0; const f = MessagePort.prototype.postMessage; MessagePort.prototype.postMessage = function (m, ...r) { if (m instanceof Int16Array) window.sons += m.some(x => Math.abs(x) > 500); return f.call(this, m, ...r); }; });
    await p.click('#lancer'); await p.waitForFunction(() => Machine.marche() && Machine.images() > 100); await p.keyboard.press('Space'); await p.waitForFunction(() => window.sons > 20);
    }
    if (voulu('asm')) {
    /* assembleur, par disquette : première ligne, pas à pas, surveillance */
    await projet('PA', 'disquette'); await etat('Machine éteinte'); await p.click('#deboguer'); await etat('Arrêté, main.asm:2'); await pas('ligne', 'main.asm:3'); await pas('ligne', 'main.asm:4'); await pas('ligne', 'main.asm:5'); a.equal(await v('n'), '1 = $01');
    await pas('ligne', 'main.asm:6'); await pas('entre', 'main.asm:10'); a.deepEqual(await p.evaluate(() => Debogue.etat.appels.map(x => x.nom)), ['double', 'boucle']); await pas('sort', 'main.asm:7'); await pas('ligne', 'main.asm:8'); a.equal(await v('d'), '3 = $03');
    await p.click('#m-vars tr:has-text("surveiller") button >> nth=1'); await pas('marche', 'd a changé, main.asm:8'); a.equal(await v('d'), '5 = $05'); a.equal(await p.locator('#m-vars .change').count(), 2);
    /* point posé en marche, puis source retouché : le point suit sa ligne, et revient après rechargement */
    await p.click('#m-vars [aria-pressed=true]'); await p.click('#m-marche'); await etat('En marche'); await point(11); await etat("Point d'arrêt, main.asm:11");
    await p.evaluate(() => Code.etat.vue.dispatch({ changes: { from: 0, insert: '; essai\n' } })); await p.click('#m-marche'); await etat("Point d'arrêt"); a.deepEqual(await p.evaluate(() => Debogue.lisArrets('src/main.asm')), [12]);
    await p.click('#deboguer'); await etat('Arrêté, main.asm:3'); await pas('marche', "Point d'arrêt, main.asm:12"); await p.reload(); await p.waitForFunction(() => E.fichier === 'src/main.asm'); a.equal(await p.locator('.cm-arrets .arret:visible').count(), 1);

    }
    if (voulu('basic')) {
    /* BASIC, par cassette : lignes, GOSUB, toutes les sortes de variables */
    await projet('PB', 'cassette'); await p.click('#deboguer'); await etat('Arrêté, main.bas:1'); await pas('ligne', 'main.bas:2'); a.equal(await v('A%'), '-5'); a.equal(await v('B'), '3.25'); a.equal(await v('C$'), '"SALUT"');
    await pas('ligne', 'main.bas:3'); a.equal(await v('B'), '-0.1'); await pas('entre', 'main.bas:7'); await pas('ligne', 'main.bas:8'); a.equal(await v('T'), '(3) 0 ; 7.5 ; 0 ; 0'); a.match(await v('N$'), /^\(2\) .* ; "OUI"$/); await pas('ligne', 'main.bas:4');
    await p.click('#m-marche'); await etat('En marche'); await p.waitForTimeout(300); await point(6); await etat("Point d'arrêt, main.bas:6"); a.ok(+await v('Z%') > 4); await pas('ligne', 'main.bas:5'); await pas('marche', "Point d'arrêt, main.bas:6");
    await projet('PB', 'cartouche'); await point(6); await point(7); await p.click('#lancer'); await etat("Point d'arrêt, main.bas:7"); await pas('sort', 'main.bas:4'); if (process.env.CAPTURE) await p.screenshot({ path: process.env.CAPTURE.replace('.png', '-basic.png') });
    /* fichier de la disquette : créé dans l'atelier, écrit par le programme, gardé par « Redémarrer », neuf après « Lancer » */
    await p.click('[data-plus=dat]'); await p.fill('#d-nom', 'score'); await p.click('#dialogue [value=oui]'); await p.waitForFunction(() => E.fichier === 'dessins/score.dat');
    await p.click('[data-onglet="src/main.bas"] [role=tab]'); await p.waitForFunction(() => E.fichier === 'src/main.bas');
    await p.evaluate(() => { const v = Code.etat.vue; v.dispatch({ changes: { from: 0, to: v.state.doc.length, insert: 'DIM S%(2)\n#LIT E%,score,S%\nS%(0)=S%(0)+1\n#GARDE E%,score,S%\nX%=S%(0)\n100 GOTO 100\n' } }); }); await p.evaluate(() => Debogue.arrets('src/main.bas', [6]));
    const vide = () => p.evaluate(() => { document.getElementById('m-etat').textContent = ''; });
    await vide(); await p.click('#lancer'); await etat("Point d'arrêt, main.bas:6"); a.equal(await v('E%'), '1'); a.match(await p.textContent('#journal'), /que sur la disquette/);
    await p.selectOption('#support', 'disquette');
    for (const n of ['1', '2', '3']) { await vide(); await p.click(n === '1' ? '#lancer' : '#m-redemarre'); await etat("Point d'arrêt, main.bas:6"); a.equal(await v('E%'), '0'); a.equal(await v('X%'), n) }
    await vide(); await p.click('#lancer'); await etat("Point d'arrêt, main.bas:6"); a.equal(await v('X%'), '1');
    await p.click('#m-coupe'); await etat('Machine éteinte'); a.equal(await p.locator('.cm-ici').count(), 0);
    }
    a.deepEqual(fautes, []);
    console.log('debogue : OK');
  } finally { if (nav) await nav.close(); s.kill(); fs.rmSync(d, { recursive: true, force: true }); }
})().catch(e => { console.error(e); process.exit(1); });
