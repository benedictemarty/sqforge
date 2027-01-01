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
    /* la machine est repliée tant qu'aucun programme ne tourne ; le bouton la montre et la cache */
    const pliee = () => p.evaluate(() => document.querySelector('main').classList.contains('sans-machine'));
    a.ok(await pliee()); await p.click('#bascule-machine'); a.ok(!(await pliee())); await p.click('#bascule-machine'); a.ok(await pliee());
    /* une faute : la ligne est montrée */
    const bon = await p.evaluate(() => Code.texte());
    await p.evaluate(() => Code.ecris('10 PRINT 1\n20 PRINT )(\n')); await p.click('#construire'); await journal('main.bas:2');
    a.equal(await p.evaluate(() => { const e = Code.etat.vue.state, r = e.selection.main; return e.sliceDoc(r.from, r.to); }), '20 PRINT )(');
    await p.evaluate(t => Code.ecris(t), bon);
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
    /* une carte large défile dans son cadre, sans déborder de sa colonne */
    await p.fill('#largeur', '60'); await p.click('#tailler');
    a.ok(await p.evaluate(() => { const t = document.getElementById('toile'), r = x => x.getBoundingClientRect(); return t.scrollWidth > t.clientWidth && r(t).right <= r(document.getElementById('centre')).right + 1; }));
    await p.click('#defait'); await p.click('#enregistrer'); await p.waitForFunction(() => !document.getElementById('enregistrer').textContent.includes('•'));
    /* musique : poser, étirer, déplacer, effacer au piano ; grille ; sélection ; instruments ; lecture */
    await ajoute('air.mus');
    const pas = () => p.evaluate(() => Studio.etat.air.pas.flatMap((q, k) => q.flatMap((c, v) => c ? [`${k}/${v} ${Son.ecritCase(c)}`] : []))), tient = async (...l) => a.deepEqual(await pas(), l);
    const oz = async (k, n) => p.evaluate(([k, n]) => { const r = document.getElementById('s-notes').getBoundingClientRect(), z = document.getElementById('s-zone'); return [r.left + 54 + (k + .5) * 18 - z.scrollLeft, r.top + 28 + (95 - n + .5) * 14 - z.scrollTop]; }, [k, n]);
    const tire = async (x, y, o = {}) => { await p.mouse.move(...x); await p.mouse.down(o); await p.mouse.move((x[0] + y[0]) / 2, (x[1] + y[1]) / 2); await p.mouse.move(...y); await p.mouse.up(o); };
    await p.mouse.click(...await oz(0, 40)); await tient('0/0 E-4P', '2/0 ====');
    await tire(await oz(4, 43), await oz(7, 43)); await tient('0/0 E-4P', '2/0 ====', '4/0 G-4P', '8/0 ====');
    await tire(await oz(5, 43), await oz(6, 45)); await tient('0/0 E-4P', '2/0 ====', '5/0 A-4P', '9/0 ====');
    const bord = await oz(8, 45); await tire([bord[0] + 7, bord[1]], [bord[0] + 7 + 36, bord[1]]); await tient('0/0 E-4P', '2/0 ====', '5/0 A-4P', '11/0 ====');
    await p.click('#s-defait'); await p.click('#s-defait'); await p.click('#s-refait'); await tient('0/0 E-4P', '2/0 ====', '5/0 A-4P', '9/0 ====');
    await p.mouse.click(...await oz(0, 40), { button: 'right' }); await tient('5/0 A-4P', '9/0 ====');
    await p.keyboard.down('Shift'); await tire(await oz(5, 47), await oz(9, 47)); await p.keyboard.up('Shift');
    await p.keyboard.press('ArrowUp'); await p.keyboard.press('Shift+ArrowDown'); await tient('5/0 A#3P', '9/0 ====');
    await p.keyboard.press('Control+d'); await tient('5/0 A#3P', '9/0 ====', '10/0 A#3P', '14/0 ====');
    await p.click('[data-vue=grille]'); await p.keyboard.press('Home'); await p.keyboard.press('ArrowRight'); await p.keyboard.press('KeyZ'); await p.keyboard.press('KeyW'); await p.keyboard.press('Digit1');
    await tient('0/1 C-4P', '1/1 D-5P', '2/1 ====', '5/0 A#3P', '9/0 ====', '10/0 A#3P', '14/0 ====');
    await p.selectOption('#s-modele', 'Accord mineur'); await p.keyboard.press('Escape');
    const vol = await p.locator('#s-volume').boundingBox(); await tire([vol.x + 2, vol.y + vol.height - 1], [vol.x + vol.width - 2, vol.y + 2]);
    const neuf = await p.evaluate(() => Studio.etat.air.instruments.at(-1)); a.equal(neuf.signe, 'M'); a.deepEqual(neuf.arpege, [0, 3, 7]); a.equal(neuf.volumes[0], 0); a.ok(neuf.volumes.includes(15));
    await p.click('#s-joue'); await p.waitForFunction(() => Studio.etat.place > 3); await p.click('#s-joue'); await p.waitForFunction(() => Studio.etat.place < 0 && !Studio.etat.joue);
    /* un vrai fichier MIDI : do-mi-sol ensemble, puis un do grave, 120 à la noire */
    const mid = [0x4D, 0x54, 0x68, 0x64, 0, 0, 0, 6, 0, 0, 0, 1, 0, 96, 0x4D, 0x54, 0x72, 0x6B, 0, 0, 0, 40, 0, 0xFF, 0x51, 3, 7, 0xA1, 0x20, 0, 0x90, 60, 99, 0, 64, 99, 0, 67, 99, 96, 60, 0, 0, 64, 0, 0, 67, 0, 0, 0x90, 36, 99, 48, 0x80, 36, 0, 0, 0xFF, 0x2F, 0];
    await p.click('[data-vue=piano]'); const avant = await pas(); await p.setInputFiles('#s-midi', { name: 'a.mid', mimeType: 'audio/midi', buffer: Buffer.from(mid) }); await journal('a.mid : 6 pas');
    await tient('0/0 G-4P', '0/1 C-4B', '0/2 E-4P', '4/0 ====', '4/1 C-2B', '4/2 ====');
    await p.click('#s-defait'); await tient(...avant);
    const [wav] = await Promise.all([p.waitForEvent('download'), p.click('#s-wav')]); const w = fs.readFileSync(await wav.path()); a.equal(wav.suggestedFilename(), 'air.wav'); a.equal(w.readUInt32LE(24), 44100); a.equal(w.length, 44 + 2 * 882 * 64 * 6);
    a.ok(w.subarray(44).some(x => x)); await p.click('#enregistrer'); await p.waitForFunction(() => !document.getElementById('enregistrer').textContent.includes('•'));
    a.match(lit('dessins/air.mus'), /^musique air 6\n[^]*reprise\n\.\.\.\. C-4P \.\.\.\.\n/);
    /* bruitages : tirer, dessiner, annuler */
    await ajoute('bruits.son'); await p.click('[data-tirage=explosion]'); a.ok(await p.evaluate(() => Studio.etat.effets[0].b.length >= 22 && Studio.etat.effets[0].b[0][2] > 0));
    const hau = await p.locator('#s-hauteur').boundingBox(); await tire([hau.x + 3, hau.y + 3], [hau.x + 100, hau.y + 30]); a.ok(await p.evaluate(() => Studio.etat.effets[0].b[0][0] > 0));
    await p.click('#s-defait'); a.equal(await p.evaluate(() => Studio.etat.effets[0].b[0][0]), 0); await p.click('#s-eneuf'); await p.click('#s-varie');
    if (process.env.CAPTURE) await p.screenshot({ path: process.env.CAPTURE.replace('.png', '-son.png') });
    await p.click('#enregistrer'); await p.waitForFunction(() => !document.getElementById('enregistrer').textContent.includes('•')); a.match(lit('dessins/bruits.son'), /^effet bruits\n[^]*\neffet effet\n/);
    fs.writeFileSync(path.join(d, 'DEMO/src/main.bas'), lit('src/main.bas').replace('30 X=', '27 #MUSIQUE air:#BRUITAGE bruits\n30 X='));
    /* construire et lancer */
    await p.click('#lancer'); await journal('disquette :');
    await p.waitForFunction(() => Machine.marche() && Machine.images() > 450);
    a.ok(!(await pliee()));                                          /* lancer a montré la machine */
    if (process.env.CAPTURE) { await p.click('[data-f="dessins/sprites.spr"]'); await p.waitForTimeout(300); await p.screenshot({ path: process.env.CAPTURE }); }
    const bleus = await p.evaluate(() => { const o = document.getElementById('ecran').getContext('2d').getImageData(0, 0, 256, 256).data; let n = 0; for (let i = 0; i < o.length; i += 4) if (o[i] < 60 && o[i + 1] > 200 && o[i + 2] > 200) n++; return n; });
    a.ok(bleus > 1000, `carte absente de l'écran : ${bleus} points`);
    await p.click('#m-coupe'); a.ok(await pliee());                 /* éteindre la replie */
    a.deepEqual(fautes, []);
    console.log('atelier : OK');
  } finally { if (nav) await nav.close(); s.kill(); fs.rmSync(d, { recursive: true, force: true }); }
})().catch(e => { console.error(e); process.exit(1); });
