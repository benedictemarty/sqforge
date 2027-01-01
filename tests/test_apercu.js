/* SPDX-License-Identifier: EUPL-1.2 */
/* Le second panneau, dans Chrome : une ressource s'affiche à côté en lecture seule, se rafraîchit à l'enregistrement, et revient avec le projet. */
'use strict';
const { spawn, execSync } = require('node:child_process'), fs = require('node:fs'), os = require('node:os'), path = require('node:path'), a = require('node:assert');
let pw;
try { pw = require('playwright'); } catch { try { pw = require(path.join(execSync('npm root -g 2>/dev/null').toString().trim(), 'playwright')); } catch { console.log('apercu : OK, non essayé, Playwright manque'); process.exit(0); } }
(async () => {
  const d = fs.mkdtempSync(path.join(os.tmpdir(), 'sqforge-')), racine = path.join(__dirname, '..');
  fs.cpSync(path.join(racine, 'exemples', 'mine'), path.join(d, 'mine'), { recursive: true, filter: f => !f.includes(`mine${path.sep}build`) });
  const s = spawn(path.join(racine, 'sqforge'), ['atelier', '-d', d, '-p', '0', '--sans-navigateur']);
  let nav;
  try {
    const url = await new Promise((ok, non) => { let t = ''; s.stdout.on('data', x => { t += x; const m = /http:\S+/.exec(t); if (m) ok(m[0]); }); s.stderr.on('data', x => non(new Error(String(x)))); });
    nav = await pw.chromium.launch({ channel: process.env.CANAL || undefined }).catch(() => pw.chromium.launch({ channel: 'chrome' }));
    const p = await nav.newPage({ viewport: { width: 1400, height: 900 } }), fautes = [];
    p.on('pageerror', e => fautes.push(e.message)); p.on('console', m => { if (m.type() === 'error') fautes.push(m.text()); });
    p.setDefaultTimeout(12000); await p.goto(url); await p.waitForFunction(() => Code.etat.fichier);
    const cote = f => p.evaluate(s => document.querySelector(`[data-onglet="${s}"] .cote`).click(), f);
    const nav_ = f => p.click(`#fichiers [data-f="${f}"]`), sauf = () => p.waitForFunction(() => !E.neuf);
    const vu = () => p.isVisible('#apercu2'), scinde = () => p.evaluate(() => document.getElementById('centre').classList.contains('scinde'));
    const titre = () => p.textContent('#a-titre'), toile = () => p.evaluate(() => { const c = document.querySelector('#a-vue canvas'); return c ? c.width : 0; });

    /* on ouvre trois onglets, l'éditeur reste sur le code */
    await p.waitForFunction(() => Code.etat.fichier.endsWith('main.c'));
    await nav_('dessins/niveau.map'); await nav_('dessins/mineur.spr'); await nav_('src/main.c');
    await p.waitForFunction(() => E.fichier.endsWith('main.c'));

    /* une carte s'affiche à côté sans changer l'éditeur */
    await cote('dessins/niveau.map');
    a.ok(await vu()); a.ok(await scinde()); a.match(await titre(), /niveau\.map/);
    await p.waitForFunction(() => { const c = document.querySelector('#a-vue canvas'); return c && c.width > 0; });
    a.ok(await toile() > 0); a.ok((await p.evaluate(() => E.fichier)).endsWith('main.c'));

    /* le code s'affiche en texte ; il se rafraîchit à l'enregistrement */
    await cote('src/main.c'); await p.waitForSelector('#a-vue .a-code');
    const avant = await p.textContent('#a-vue .a-code'); a.ok(avant.length > 0);
    await p.click('#code .cm-content'); await p.keyboard.press('Control+Home'); await p.keyboard.type('/* ZZ */\n');
    await p.click('#enregistrer'); await sauf();
    await p.waitForFunction(() => document.querySelector('#a-vue .a-code')?.textContent.includes('ZZ'));
    a.notEqual(await p.textContent('#a-vue .a-code'), avant);

    /* glisser un onglet dans le panneau l'y affiche */
    await p.dragAndDrop('[data-onglet="dessins/mineur.spr"]', '#a-vue');
    await p.waitForFunction(() => document.getElementById('a-titre').textContent.includes('mineur.spr'));
    await p.waitForFunction(() => document.querySelector('#a-vue canvas'));

    /* le séparateur élargit le panneau, et c'est retenu */
    const large0 = await p.evaluate(() => getComputedStyle(document.getElementById('centre')).getPropertyValue('--largeur-apercu'));
    await p.focus('#coupe2'); await p.keyboard.press('ArrowLeft'); await p.keyboard.press('ArrowLeft');
    const large1 = await p.evaluate(() => getComputedStyle(document.getElementById('centre')).getPropertyValue('--largeur-apercu'));
    a.ok(parseInt(large1) > parseInt(large0));

    /* il revient avec le projet après rechargement */
    await p.reload(); await p.waitForFunction(() => Code.etat.fichier);
    a.ok(await vu()); a.match(await titre(), /mineur\.spr/);
    a.equal(await p.evaluate(() => getComputedStyle(document.getElementById('centre')).getPropertyValue('--largeur-apercu').trim()), large1.trim());

    /* la croix ferme le panneau */
    await p.click('#a-ferme'); await p.waitForSelector('#apercu2', { state: 'hidden' });
    a.ok(!(await scinde())); a.ok(!(await p.evaluate(() => localStorage.getItem('apercu:mine'))));

    /* la fiche n'a pas de bouton « à côté » */
    await p.click('#ouvre-fiche'); await p.waitForSelector('#f-table tr');
    a.equal(await p.evaluate(() => document.querySelector('[data-onglet=":fiche"] .cote')), null);

    a.deepEqual(fautes, []);
    console.log('apercu : OK');
  } finally { if (nav) await nav.close(); s.kill(); fs.rmSync(d, { recursive: true, force: true }); }
})().catch(e => { console.error(e); process.exit(1); });
