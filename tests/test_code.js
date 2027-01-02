/* SPDX-License-Identifier: EUPL-1.2 */
/* L'éditeur de code et la fiche du projet, dans Chrome, au clavier. */
'use strict';
const { spawn, execSync } = require('node:child_process'), fs = require('node:fs'), os = require('node:os'), path = require('node:path'), a = require('node:assert');
let pw;
try { pw = require('playwright'); } catch { try { pw = require(path.join(execSync('npm root -g 2>/dev/null').toString().trim(), 'playwright')); } catch { console.log('code : OK, non essayé, Playwright manque'); process.exit(0); } }
(async () => {
  const d = fs.mkdtempSync(path.join(os.tmpdir(), 'sqforge-')), racine = path.join(__dirname, '..');
  for (const e of ['mine', 'vitrine', 'etoiles']) fs.cpSync(path.join(racine, 'exemples', e), path.join(d, e), { recursive: true, filter: f => !f.includes(`${e}${path.sep}build`) });
  const s = spawn(path.join(racine, 'sqforge'), ['atelier', '-d', d, '-p', '0', '--sans-navigateur']);
  let nav;
  try {
    const url = await new Promise((ok, non) => { let t = ''; s.stdout.on('data', x => { t += x; const m = /http:\S+/.exec(t); if (m) ok(m[0]); }); s.stderr.on('data', x => non(new Error(String(x)))); });
    nav = await pw.chromium.launch({ channel: process.env.CANAL || undefined }).catch(() => pw.chromium.launch({ channel: 'chrome' }));
    const p = await nav.newPage({ viewport: { width: 1400, height: 900 } }), fautes = [];
    p.on('pageerror', e => fautes.push(e.message)); p.on('console', m => { if (m.type() === 'error') fautes.push(m.text()); });
    p.on('response', async r => { if (r.status() >= 400) fautes.push(`${r.request().method()} ${r.url()} ${await r.text().catch(() => '')}`); });
    p.setDefaultTimeout(12000); await p.goto(url); await p.waitForFunction(() => Code.etat.fichier);
    const texte = () => p.evaluate(() => Code.texte()), va = async (motif, apres = true) => p.evaluate(([m, x]) => { const v = Code.etat.vue, i = v.state.doc.toString().indexOf(m); if (i < 0) throw new Error(`absent : ${m}`); v.dispatch({ selection: { anchor: i + (x ? m.length : 0) }, scrollIntoView: true }); v.focus(); }, [motif, apres]);
    const etat = (t, ms = 15000) => p.waitForFunction(x => (x === 'faute' ? /^\d+ faute/.test(document.getElementById('c-fautes').textContent) : document.getElementById('c-fautes').textContent.includes(x)), t, { timeout: ms }), propose = t => p.waitForFunction(x => [...document.querySelectorAll('.cm-tooltip-autocomplete li')].some(l => l.textContent.includes(x)), t).then(() => p.waitForTimeout(120));
    const projet = async (n, f) => { await p.selectOption('#projet', n); await p.waitForFunction(x => Code.etat.fichier === x && Code.etat.fiche.nom === x.split('|')[1] || Code.etat.fichier === x, f); };
    const ligne = () => p.evaluate(() => { const e = Code.etat.vue.state; return e.doc.lineAt(e.selection.main.head).number; });

    /* changer de projet pendant qu'un autre s'ouvre */
    await p.evaluate(async () => { const l = ['mine', 'vitrine', 'etoiles', 'vitrine']; for (const n of l) { const s = document.getElementById('projet'); s.value = n; s.onchange(); await new Promise(r => setTimeout(r, 15)); } });
    await p.waitForFunction(() => Code.etat.fichier === 'src/main.asm');

    /* C : couleurs, proposition avec ses arguments, faute montrée sans enregistrer, corrigée, annulations gardées d'un fichier à l'autre */
    await projet('mine', 'src/main.c'); await etat('sans faute'); a.ok(await p.locator('.cm-line span').count() > 50);
    const bon = await texte(); await va('    prepare();\n'); await p.keyboard.type('    rectan'); await propose('rectangle'); await p.keyboard.press('Enter'); await p.keyboard.type('1'); await p.keyboard.press('Tab'); await p.keyboard.type('2');
    a.ok((await texte()).includes('    rectangle(1, 2, l, h)'), (await texte()).split('\n').filter(x => x.includes('rect')).join('|')); await p.keyboard.press('Escape'); await etat('faute'); await p.waitForSelector('.cm-lintRange-error');
    a.equal(fs.readFileSync(path.join(d, 'mine/src/main.c'), 'utf8'), bon); if (process.env.CAPTURE) { await va('    sprite(mx, my, mineur);\n    musi'); await p.keyboard.press('Control+Space'); await p.waitForTimeout(400); await p.screenshot({ path: process.env.CAPTURE.replace('.png', '-code.png') }); await p.keyboard.press('Escape'); }
    await p.evaluate(t => Code.ecris(t), bon); await etat('sans faute');
    await va('bruitage(tin'); await p.keyboard.press('F12'); await p.waitForSelector('[data-f="dessins/mine.son"][aria-current=true]'); a.equal(await p.inputValue('#s-nom'), 'tinte');
    await p.click('[data-f="src/main.c"]'); await p.waitForFunction(() => Code.etat.fichier === 'src/main.c'); await va('        parti'); await p.keyboard.press('Control+z'); a.notEqual(await texte(), bon); await p.keyboard.press('Control+y'); a.equal(await texte(), bon);
    await va('        parti'); await p.keyboard.press('F12'); /* F12 consulte le serveur de langage : navigation asynchrone */
    await p.waitForFunction(n => Code.etat.vue.state.doc.lineAt(Code.etat.vue.state.selection.main.head).number === n, bon.split('\n').findIndex(x => x.startsWith('static void partie')) + 1);
    await p.fill('#c-cherche', 'genre_en'); await p.press('#c-cherche', 'Enter'); await p.waitForSelector('#c-resultats button'); await p.click('#c-resultats button'); a.match(bon.split('\n')[await ligne() - 1], /genre_en/);
    await va('void partie'); await p.keyboard.press('Shift+F12'); await p.waitForSelector('#c-resultats button'); /* usages via le serveur de langage */
    a.ok(await p.locator('#c-resultats button').count() >= 1); await p.click('#c-resultats button'); a.match(bon.split('\n')[await ligne() - 1], /partie/);
    await p.selectOption('#c-plan', { index: 4 }); a.ok(await ligne() > 1);
    await va('    prepare();'); await p.keyboard.press('Control+/'); a.ok((await texte()).includes('    // prepare();')); await p.keyboard.press('Control+/');
    const bulle = async (motif, vu) => { await va(motif); await p.waitForTimeout(150); const r = await p.evaluate(m => { const v = Code.etat.vue, i = v.state.doc.toString().indexOf(m) + m.length - 2, c = v.coordsAtPos(i); return [c.left, c.top + 8]; }, motif); await p.mouse.move(5, 5); await p.waitForTimeout(100); await p.mouse.move(...r, { steps: 3 }); await p.waitForFunction(x => [...document.querySelectorAll('.bulle')].some(b => b.textContent.includes(x)), vu); };
    await bulle('sprite(mx, my, mineur', '12 x 12 points'); await bulle('define HAUT 223', '$DF'); await bulle('    prepare', 'à appeler en premier');

    /* la fiche : ressources, emplois, réglages, export puis import */
    await p.click('#ouvre-fiche'); await p.waitForSelector('#f-table tr'); a.equal(await p.locator('#f-table tr').count(), 6); a.match(await p.textContent('#f-bilan'), /^6 ressources$/);
    a.deepEqual(await p.locator('#fichiers h2').evaluateAll(l => l.map(x => x.firstChild.textContent)), ['Code', 'Sprites', 'Images', 'Tuiles', 'Cartes', 'Musiques', 'Bruitages', 'Données', 'Réglages']);
    if (process.env.CAPTURE) await p.screenshot({ path: process.env.CAPTURE.replace('.png', '-fiche.png') });
    await p.uncheck('#f-reglages [value=cassette]'); await p.click('#f-reglages .fort'); await p.waitForFunction(() => document.getElementById('journal').textContent.includes('Réglages')); a.match(fs.readFileSync(path.join(d, 'mine/sqforge.toml'), 'utf8'), /supports = \["cartouche", "disquette"\]/);
    const [z] = await Promise.all([p.waitForEvent('download'), p.click('#f-exporte')]); a.equal(z.suggestedFilename(), 'mine.zip');
    await p.setInputFiles('#importe', { name: 'mine.zip', mimeType: 'application/zip', buffer: fs.readFileSync(await z.path()) }); await p.waitForFunction(() => document.getElementById('journal').textContent.includes('mine2')); a.equal(await p.inputValue('#projet'), 'mine2');
    await p.click('[data-plus=spr]'); await p.fill('#d-nom', 'bloc'); await p.press('#d-nom', 'Enter'); await p.waitForSelector('[data-f="dessins/bloc.spr"][aria-current=true]'); await p.click('#ouvre-fiche'); await p.waitForFunction(() => /7 ressources, dont 1 sans emploi/.test(document.getElementById('f-bilan').textContent));

    /* assembleur : instruction et routine proposées, retour en colonne 8, faute */
    await projet('vitrine', 'src/main.asm'); await etat('sans faute'); await va('debut ', false); await p.keyboard.type('; essai'); await p.keyboard.press('Enter'); await p.keyboard.type('ici'); await p.keyboard.press('Tab'); await p.keyboard.type('JS'); await propose('JSR'); await p.keyboard.press('Enter'); await p.keyboard.type(' ecr'); await propose('ecris'); await p.keyboard.press('Enter'); await p.keyboard.press('Enter'); await p.keyboard.type('LDA #inconnue'); await p.keyboard.press('Escape'); await p.keyboard.press('Enter');
    a.ok((await texte()).includes('; essai\nici     JSR ecris\n        LDA #inconnue\n        debut'), (await texte()).slice(0, 700)); await etat('faute');

    /* BASIC : dessins proposés après le raccourci, renumérotation */
    await projet('etoiles', 'src/main.bas'); await etat('sans faute'); await p.evaluate(() => Code.ecris('5 CLS\n7 GOTO 5\n')); await va('5 CLS\n'); await p.keyboard.type('6 #SPRITE vai'); await propose('vaisseau'); await p.keyboard.press('Enter'); await p.keyboard.type(',1,2\n'); await p.click('#c-renum');
    a.equal(await texte(), '10 CLS\n20 #SPRITE vaisseau,1,2\n30 GOTO 10\n'); await etat('sans faute');
    /* une étiquette du document est proposée */
    await p.evaluate(() => Code.ecris('LABEL depart\nPLOT 1,1\nGOTO \n')); await va('GOTO '); await p.keyboard.type('dep'); await propose('depart'); await p.keyboard.press('Escape');
    await p.evaluate(() => Code.ecris('10 CLS\n20 #SPRITE vaisseau,1,2\n30 GOTO 10\n')); await etat('sans faute');
    await p.click('#enregistrer'); await p.waitForFunction(() => !document.getElementById('enregistrer').textContent.includes('•')); a.equal(fs.readFileSync(path.join(d, 'etoiles/src/main.bas'), 'utf8'), '10 CLS\n20 #SPRITE vaisseau,1,2\n30 GOTO 10\n');
    a.deepEqual(fautes, []);
    console.log('code : OK');
  } finally { if (nav) await nav.close(); s.kill(); fs.rmSync(d, { recursive: true, force: true }); }
})().catch(e => { console.error(e); process.exit(1); });
