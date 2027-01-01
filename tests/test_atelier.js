/* SPDX-License-Identifier: EUPL-1.2 */
/* L'atelier dans Chrome : créer, écrire, dessiner, construire, lancer. */
'use strict';
const { spawn, execSync } = require('node:child_process'), fs = require('node:fs'), os = require('node:os'), path = require('node:path'), a = require('node:assert');
let pw;
try { pw = require('playwright'); } catch { try { pw = require(path.join(execSync('npm root -g').toString().trim(), 'playwright')); } catch { console.log('atelier : OK, non essayé, Playwright manque'); process.exit(0); } }
(async () => {
  const d = fs.mkdtempSync(path.join(os.tmpdir(), 'sqforge-')), racine = path.join(__dirname, '..');
  const s = spawn(path.join(racine, 'sqforge'), ['atelier', '-d', d, '-p', '0', '--sans-navigateur']);
  let nav;
  try {
    const url = await new Promise((ok, non) => { let t = ''; s.stdout.on('data', x => { t += x; const m = /http:\S+/.exec(t); if (m) ok(m[0]); }); s.stderr.on('data', x => non(new Error(String(x)))); });
    nav = await pw.chromium.launch({ channel: process.env.CANAL || undefined }).catch(() => pw.chromium.launch({ channel: 'chrome' }));
    const p = await nav.newPage({ viewport: { width: 1400, height: 900 } }), fautes = [];
    p.on('pageerror', e => fautes.push(e.message)); p.on('console', m => { if (m.type() === 'error') fautes.push(m.text()); });
    await p.goto(url);
    const journal = t => p.waitForFunction(x => document.getElementById('journal').textContent.includes(x), t, { timeout: 30000 });
    const lit = f => fs.readFileSync(path.join(d, 'DEMO', f), 'utf8');
    await p.click('#nouveau'); await p.fill('#d-nom', 'DEMO'); await p.selectOption('#d-langage', 'basic'); await p.press('#d-nom', 'Enter');
    await p.waitForSelector('[data-f="src/main.bas"][aria-current=true]');
    /* une faute : la ligne est montrée */
    const bon = await p.inputValue('#code');
    await p.fill('#code', '10 PRINT 1\n20 PRINT )(\n'); await p.click('#construire'); await journal('main.bas:2');
    a.equal(await p.evaluate(() => { const c = document.getElementById('code'); return c.value.slice(c.selectionStart, c.selectionEnd); }), '20 PRINT )(');
    await p.fill('#code', bon);
    /* dessin d'un sprite : un trait, annuler, rétablir, transformer, enregistrer */
    await p.click('[data-f="dessins/sprites.spr"]'); await p.waitForSelector('#grille');
    await p.click('#sprite-neuf'); await p.fill('#nom', 'croix'); await p.press('#nom', 'Tab');
    await p.click('#palette [data-c="3"]'); await p.click('[data-outil=ligne]');
    const g = await p.locator('#grille').boundingBox(), z = 20, pt = (x, y) => [g.x + x * z + 10, g.y + y * z + 10];
    await p.mouse.move(...pt(2, 2)); await p.mouse.down(); await p.mouse.move(...pt(10, 2)); await p.mouse.up();
    await p.click('#defait'); a.ok(await p.isDisabled('#defait')); await p.click('#refait');
    await p.click('#miroirv'); await p.fill('#glisse', '1,0 -1,0'); await p.click('#enregistrer');
    await p.waitForFunction(() => document.getElementById('info').textContent.includes('croix'));
    a.match(lit('dessins/sprites.spr'), /sprite croix 16 16\nglisse 1 0\nglisse -1 0\n(\.{16}\n){13}\.\.333333333\.{5}\n(\.{16}\n){2}$/);
    a.match(lit('src/main.bas'), /SPRITE balle/);
    /* image importée */
    const png = await p.evaluate(() => { const c = document.createElement('canvas'); c.width = 20; c.height = 10; const x = c.getContext('2d'); x.fillStyle = '#f00'; x.fillRect(0, 0, 10, 10); return c.toDataURL().split(',')[1]; });
    await p.setInputFiles('#import', { name: 'été 1.png', mimeType: 'image/png', buffer: Buffer.from(png, 'base64') });
    await journal('20 × 10'); a.equal(lit('dessins/ete1.img'), 'image ete1 20 10\n' + ('3'.repeat(10) + '.'.repeat(10) + '\n').repeat(10));
    /* tuiles et carte : créer, dessiner, peindre la carte, la voir à l'écran */
    const ajoute = async n => { await p.click('#ajouter'); await p.fill('#d-nom', n); await p.press('#d-nom', 'Enter'); await p.waitForSelector(`[data-f="dessins/${n}"][aria-current=true]`); };
    await ajoute('sol.til'); await p.click('#sprite-neuf'); await p.fill('#nom', 'eau'); await p.press('#nom', 'Tab'); await p.fill('#genre', '7'); await p.press('#genre', 'Tab');
    await p.click('#palette [data-c="4"]'); await p.click('[data-outil=pot]'); await p.click('#grille', { position: { x: 30, y: 30 } });
    await ajoute('ile.map'); await p.click('#tuiles [data-c="A"]'); await p.click('[data-outil=plein]');
    const k = await p.locator('#grille').boundingBox(), c = (x, y) => [k.x + x * 32 + 16, k.y + y * 32 + 16];
    await p.mouse.move(...c(1, 1)); await p.mouse.down(); await p.mouse.move(...c(3, 2)); await p.mouse.up();
    await p.click('#tuiles [data-c="#"]'); await p.click('[data-outil=crayon]'); await p.mouse.click(...c(0, 0)); await p.mouse.click(...c(2, 1), { button: 'right' });
    if (process.env.CAPTURE) await p.screenshot({ path: process.env.CAPTURE.replace('.png', '-carte.png') });
    await p.click('#enregistrer'); await p.waitForFunction(() => !document.getElementById('enregistrer').textContent.includes('•'));
    a.match(lit('dessins/sol.til'), /\ntuile A eau 7\n(4{16}\n){16}$/);
    a.equal(lit('dessins/ile.map'), 'carte ile sol 16 16\n#' + '.'.repeat(15) + '\n.A.A' + '.'.repeat(12) + '\n.AAA' + '.'.repeat(12) + '\n' + ('.'.repeat(16) + '\n').repeat(13));
    fs.writeFileSync(path.join(d, 'DEMO/src/main.bas'), lit('src/main.bas').replace('30 X=', '25 #CARTE ile,0,255\n30 X='));
    /* une carte large défile dans son cadre, sans passer sous l'émulateur */
    await p.fill('#largeur', '60'); await p.click('#tailler');
    a.ok(await p.evaluate(() => { const t = document.getElementById('toile'), r = x => x.getBoundingClientRect(); return t.scrollWidth > t.clientWidth && r(t).right <= r(document.getElementById('machine')).left; }));
    await p.click('#defait'); await p.click('#enregistrer'); await p.waitForFunction(() => !document.getElementById('enregistrer').textContent.includes('•'));
    /* construire et lancer dans l'émulateur */
    await p.click('#lancer'); await journal('disquette :');
    const etat = await (await p.request.get(url + 'api/etat')).json();
    if (etat.emulateur) {
      const cadre = await (await p.waitForSelector('#emu')).contentFrame();
      await cadre.waitForURL(/emu/); await cadre.waitForSelector('canvas');
      await p.waitForTimeout(9000);
      if (process.env.CAPTURE) { await p.click('[data-f="dessins/sprites.spr"]'); await p.waitForTimeout(300); await p.screenshot({ path: process.env.CAPTURE }); }
      const bleus = await cadre.evaluate(() => { let n = 0; for (const c of document.querySelectorAll('canvas')) { const x = document.createElement('canvas'); x.width = c.width; x.height = c.height; const k = x.getContext('2d'); k.drawImage(c, 0, 0); const o = k.getImageData(0, 0, x.width, x.height).data; for (let i = 0; i < o.length; i += 4) if (o[i] < 60 && o[i + 1] > 200 && o[i + 2] > 200) n++; } return n; });
      a.ok(bleus > 1000, `carte absente de l'émulateur : ${bleus} points`);
    }
    a.deepEqual(fautes, []);
    console.log('atelier : OK' + (etat.emulateur ? '' : ', sans l\'émulateur web'));
  } finally { if (nav) await nav.close(); s.kill(); fs.rmSync(d, { recursive: true, force: true }); }
})().catch(e => { console.error(e); process.exit(1); });
