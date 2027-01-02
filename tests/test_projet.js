/* SPDX-License-Identifier: EUPL-1.2 */
/* Les parcours projet dans Chrome : ouvrir un projet existant, garder son état au rechargement, ajouter et retirer un fichier, exporter puis réimporter une archive. */
'use strict';
const { spawn, execSync } = require('node:child_process'), fs = require('node:fs'), os = require('node:os'), path = require('node:path'), a = require('node:assert');
let pw;
try { pw = require('playwright'); } catch { try { pw = require(path.join(execSync('npm root -g 2>/dev/null').toString().trim(), 'playwright')); } catch { console.log('projet : OK, non essayé, Playwright manque'); process.exit(0); } }
(async () => {
  const d = fs.mkdtempSync(path.join(os.tmpdir(), 'sqforge-')), racine = path.join(__dirname, '..'), forge = path.join(racine, 'sqforge');
  for (const [l, n] of [['basic', 'UN'], ['asm', 'DEUX']]) execSync(`"${forge}" nouveau ${l} ${n}`, { cwd: d });
  const s = spawn(forge, ['atelier', '-d', d, '-p', '0', '--sans-navigateur']);
  let nav;
  try {
    const url = await new Promise((ok, non) => { let t = ''; s.stdout.on('data', x => { t += x; const m = /http:\S+/.exec(t); if (m) ok(m[0]); }); s.stderr.on('data', x => non(new Error(String(x)))); });
    nav = await pw.chromium.launch({ channel: process.env.CANAL || undefined }).catch(() => pw.chromium.launch({ channel: 'chrome' }));
    const p = await nav.newPage({ viewport: { width: 1400, height: 900 } }), fautes = [];
    p.on('pageerror', e => fautes.push(e.message)); p.on('console', m => { if (m.type() === 'error') fautes.push(m.text()); });
    p.setDefaultTimeout(25000); await p.goto(url); await p.waitForFunction(() => E.projet && E.fichier);
    const existe = f => fs.existsSync(path.join(d, f));

    /* ouvrir un projet existant par le sélecteur : le projet et son src/main changent */
    a.deepEqual(await p.evaluate(() => [...document.getElementById('projet').options].map(o => o.value)), ['DEUX', 'UN']);
    await p.selectOption('#projet', 'UN'); await p.waitForFunction(() => E.projet === 'UN' && E.fichier === 'src/main.bas');
    await p.waitForSelector('[data-f="src/main.bas"][aria-current=true]');
    await p.selectOption('#projet', 'DEUX'); await p.waitForFunction(() => E.projet === 'DEUX' && E.fichier === 'src/main.asm');
    await p.waitForSelector('[data-f="src/main.asm"][aria-current=true]');

    /* un point d'arrêt posé à la gouttière : il est là après rechargement, sur le projet rouvert */
    const point = n => p.evaluate(x => { const v = Code.etat.vue, y = v.lineBlockAt(v.state.doc.line(x).from).top + v.documentTop + 8, g = document.querySelector('.cm-arrets').getBoundingClientRect(); return [g.left + g.width / 2, y]; }, n).then(([x, y]) => p.mouse.click(x, y));
    await point(2); a.equal(await p.locator('.cm-arrets .arret:visible').count(), 1);
    await p.reload(); await p.waitForFunction(() => E.projet === 'DEUX' && E.fichier === 'src/main.asm');
    a.equal(await p.locator('.cm-arrets .arret:visible').count(), 1);
    a.deepEqual(await p.evaluate(() => Debogue.lisArrets('src/main.asm')), [2]);

    /* ajouter un fichier source, puis le retirer : il part dans build/corbeille, pas perdu */
    await p.click('[data-plus=code]'); await p.fill('#d-nom', 'util.inc'); await p.press('#d-nom', 'Enter');
    await p.waitForSelector('[data-f="src/util.inc"][aria-current=true]'); a.ok(existe('DEUX/src/util.inc'));
    await p.click('[aria-label^="Retirer src/util.inc"]');
    await p.waitForSelector('[data-f="src/util.inc"]', { state: 'detached' });
    a.ok(!existe('DEUX/src/util.inc')); a.ok(existe('DEUX/build/corbeille/util.inc'));

    /* exporter l'archive : un zip préfixé du nom du projet, avec les réglages et la source */
    await p.click('#ouvre-fiche'); await p.waitForSelector('#f-exporte:visible');
    const [zip] = await Promise.all([p.waitForEvent('download'), p.click('#f-exporte')]);
    a.equal(zip.suggestedFilename(), 'DEUX.zip');
    const buf = fs.readFileSync(await zip.path());
    a.equal(buf.readUInt32LE(0), 0x04034b50);                       /* en-tête local d'un zip : PK\x03\x04 */
    a.ok(buf.includes(Buffer.from('DEUX/sqforge.toml')) && buf.includes(Buffer.from('DEUX/src/main.asm')));

    /* réimporter cette archive : le nom étant pris, un projet « DEUX2 » est créé et ouvert */
    await p.setInputFiles('#importe', { name: 'DEUX.zip', mimeType: 'application/zip', buffer: buf });
    await p.waitForFunction(() => E.projet === 'DEUX2');
    a.ok(await p.evaluate(() => [...document.getElementById('projet').options].some(o => o.value === 'DEUX2')));
    a.match(await p.textContent('#journal'), /DEUX2.*créé/); a.ok(existe('DEUX2/sqforge.toml'));

    a.deepEqual(fautes, []);
    console.log('projet : OK');
  } finally { if (nav) await nav.close(); s.kill(); fs.rmSync(d, { recursive: true, force: true }); }
})().catch(e => { console.error(e); process.exit(1); });
