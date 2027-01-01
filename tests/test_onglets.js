/* SPDX-License-Identifier: EUPL-1.2 */
/* Les onglets, dans Chrome : chaque ressource se retrouve comme on l'a laissée, et rien ne se perd. */
'use strict';
const { spawn, execSync } = require('node:child_process'), fs = require('node:fs'), os = require('node:os'), path = require('node:path'), a = require('node:assert');
let pw;
try { pw = require('playwright'); } catch { try { pw = require(path.join(execSync('npm root -g 2>/dev/null').toString().trim(), 'playwright')); } catch { console.log('onglets : OK, non essayé, Playwright manque'); process.exit(0); } }
(async () => {
  const d = fs.mkdtempSync(path.join(os.tmpdir(), 'sqforge-')), racine = path.join(__dirname, '..');
  for (const e of ['mine', 'vitrine']) fs.cpSync(path.join(racine, 'exemples', e), path.join(d, e), { recursive: true, filter: f => !f.includes(`${e}${path.sep}build`) });
  const s = spawn(path.join(racine, 'sqforge'), ['atelier', '-d', d, '-p', '0', '--sans-navigateur']);
  let nav;
  try {
    const url = await new Promise((ok, non) => { let t = ''; s.stdout.on('data', x => { t += x; const m = /http:\S+/.exec(t); if (m) ok(m[0]); }); s.stderr.on('data', x => non(new Error(String(x)))); });
    nav = await pw.chromium.launch({ channel: process.env.CANAL || undefined }).catch(() => pw.chromium.launch({ channel: 'chrome' }));
    const p = await nav.newPage({ viewport: { width: 1400, height: 900 } }), fautes = [];
    p.on('pageerror', e => fautes.push(e.message)); p.on('console', m => { if (m.type() === 'error') fautes.push(m.text()); });
    p.setDefaultTimeout(12000); await p.goto(url); await p.waitForFunction(() => Code.etat.fichier);
    const lit = f => fs.readFileSync(path.join(d, 'mine', f), 'utf8');
    const barre = () => p.evaluate(() => [...document.querySelectorAll('#onglets [role=tab]')].map(b => b.lastChild.textContent.replace(' •', '') + (b.getAttribute('aria-selected') === 'true' ? '*' : ''))), voit = async (...l) => { for (let k = 0; k < 120 && String(await barre()) !== String(l); k++) await p.waitForTimeout(50); a.deepEqual(await barre(), l); };
    const nav_ = f => p.click(`#fichiers [data-f="${f}"]`), onglet = f => p.click(`[data-onglet="${f}"] [role=tab]`), croix = f => p.click(`[data-onglet="${f}"] .croix`), sauf = () => p.waitForFunction(() => !E.neuf);

    /* un onglet par ressource ouverte, jamais deux */
    await voit('main.c*'); await nav_('dessins/mineur.spr'); await voit('main.c', 'mineur.spr*'); await nav_('dessins/niveau.map'); await voit('main.c', 'mineur.spr', 'niveau.map*'); await nav_('dessins/mine.mus'); await voit('main.c', 'mineur.spr', 'niveau.map', 'mine.mus*'); await nav_('src/main.c'); await voit('main.c*', 'mineur.spr', 'niveau.map', 'mine.mus');

    /* dessin : zoom, annulation et couleur ; la marque « • » ; enregistré en partant */
    await onglet('dessins/mineur.spr'); await voit('main.c', 'mineur.spr*', 'niveau.map', 'mine.mus');
    const avant = lit('dessins/mineur.spr'); await p.evaluate(() => { const z = document.getElementById('zoom'); z.value = 11; z.oninput(); }); await p.click('#miroirv'); a.match(await p.textContent('#onglets [aria-selected=true]'), /•$/);
    const apres = await p.evaluate(() => Dessin.ecritSprites(E.sprites));
    /* carte : défilement et tuile choisie */
    await onglet('dessins/niveau.map'); await voit('main.c', 'mineur.spr', 'niveau.map*', 'mine.mus'); a.equal(lit('dessins/mineur.spr'), apres); a.notEqual(apres, avant);
    const signe = await p.evaluate(() => { const z = document.getElementById('zoom'); z.value = 5; z.oninput(); const b = [...document.getElementById('tuiles').children].at(-1); b.click(); const t = document.getElementById('toile'); t.scrollLeft = 40; t.scrollTop = 30; return b.dataset.c; });
    /* musique : vue, curseur, annulation */
    await onglet('dessins/mine.mus'); await p.click('[data-vue=grille]'); await p.keyboard.press('ArrowDown'); await p.keyboard.press('ArrowDown'); await p.keyboard.press('KeyZ'); const air = await p.evaluate(() => [Studio.etat.curseur, Studio.etat.passe.length, Studio.texte()]); a.equal(air[1], 1);
    await onglet('src/main.c'); await voit('main.c*', 'mineur.spr', 'niveau.map', 'mine.mus');
    await onglet('dessins/mine.mus'); await voit('main.c', 'mineur.spr', 'niveau.map', 'mine.mus*'); a.deepEqual(await p.evaluate(() => [Studio.etat.curseur, Studio.etat.passe.length, Studio.texte()]), air); a.equal(await p.evaluate(() => Studio.etat.vue), 'grille'); await p.click('#s-defait'); a.notEqual(await p.evaluate(() => Studio.texte()), air[2]);
    await onglet('dessins/niveau.map'); await voit('main.c', 'mineur.spr', 'niveau.map*', 'mine.mus'); a.deepEqual(await p.evaluate(() => [E.signe, document.getElementById('toile').scrollLeft, document.getElementById('toile').scrollTop]), [signe, 40, 30]);
    await onglet('dessins/mineur.spr'); await voit('main.c', 'mineur.spr*', 'niveau.map', 'mine.mus'); a.equal(await p.inputValue('#zoom'), '11'); await p.click('#defait'); await p.click('#enregistrer'); await sauf(); a.equal(await p.evaluate(() => E.futur.length), 1); a.notEqual(lit('dessins/mineur.spr'), apres);
    /* un fichier changé ailleurs est relu, sans vieille annulation */
    await onglet('src/main.c'); await voit('main.c*', 'mineur.spr', 'niveau.map', 'mine.mus'); fs.writeFileSync(path.join(d, 'mine/dessins/mineur.spr'), apres); await onglet('dessins/mineur.spr'); await voit('main.c', 'mineur.spr*', 'niveau.map', 'mine.mus'); a.deepEqual(await p.evaluate(() => [Dessin.ecritSprites(E.sprites), E.futur.length]), [apres, 0]);

    /* retoucher pendant que l'autre onglet se charge ne perd rien */
    await p.route('**/fiche', async r => { await new Promise(x => setTimeout(x, 250)); await r.continue(); });
    await onglet('src/main.c'); await p.click('[data-pas="1,0"]'); const tard = await p.evaluate(() => Dessin.ecritSprites(E.sprites)); a.notEqual(tard, apres); await voit('main.c*', 'mineur.spr', 'niveau.map', 'mine.mus'); a.equal(lit('dessins/mineur.spr'), tard);
    await p.unroute('**/fiche');
    /* un enregistrement lent, puis un aller et retour */
    await onglet('dessins/mineur.spr'); await voit('main.c', 'mineur.spr*', 'niveau.map', 'mine.mus'); await p.route('**/mineur.spr', async r => { if (r.request().method() === 'PUT') await new Promise(x => setTimeout(x, 250)); await r.continue(); });
    await p.click('[data-pas="1,0"]'); const lent = await p.evaluate(() => Dessin.ecritSprites(E.sprites)); await p.click('#enregistrer'); await nav_('dessins/mineur.spr'); await p.waitForTimeout(600); a.equal(await p.evaluate(() => Dessin.ecritSprites(E.sprites)), lent); a.equal(lit('dessins/mineur.spr'), lent); await p.unroute('**/mineur.spr');

    /* clavier : suivant, précédent, déplacer, fermer ; flèches sur la barre */
    await p.keyboard.press('Alt+PageDown'); await voit('main.c', 'mineur.spr', 'niveau.map*', 'mine.mus'); await p.keyboard.press('Alt+PageUp'); await p.waitForFunction(() => E.fichier.endsWith('.spr')); await p.keyboard.press('Alt+PageUp'); await voit('main.c*', 'mineur.spr', 'niveau.map', 'mine.mus');
    await p.evaluate(() => Code.etat.vue.focus()); await p.keyboard.press('Alt+PageUp'); await voit('main.c', 'mineur.spr', 'niveau.map', 'mine.mus*'); await p.keyboard.press('Alt+Shift+PageUp'); await voit('main.c', 'mineur.spr', 'mine.mus*', 'niveau.map');
    await p.focus('#onglets [aria-selected=true]'); await p.keyboard.press('ArrowRight'); await p.keyboard.press('Enter'); await voit('main.c', 'mineur.spr', 'mine.mus', 'niveau.map*'); a.equal(await p.evaluate(() => document.activeElement.getAttribute('aria-selected')), 'true');
    /* souris : tirer un onglet, clic du milieu, croix ; fermer l'onglet montré passe au voisin */
    await p.dragAndDrop('[data-onglet="dessins/niveau.map"]', '[data-onglet="src/main.c"]', { targetPosition: { x: 5, y: 10 } }); await voit('niveau.map*', 'main.c', 'mineur.spr', 'mine.mus');
    if (process.env.CAPTURE) { await p.waitForTimeout(200); await p.screenshot({ path: process.env.CAPTURE.replace('.png', '-onglets.png') }); }
    await p.click('[data-onglet="dessins/mineur.spr"]', { button: 'middle' }); await voit('niveau.map*', 'main.c', 'mine.mus'); await croix('dessins/niveau.map'); await voit('main.c*', 'mine.mus');
    await p.keyboard.press('Alt+w'); await voit('mine.mus*');
    /* la fiche a son onglet ; la liste revient avec le projet et après rechargement */
    await p.click('#ouvre-fiche'); await voit('mine.mus', 'Fiche du projet*'); await nav_('dessins/mine.til'); await voit('mine.mus', 'Fiche du projet', 'mine.til*');
    await p.selectOption('#projet', 'vitrine'); await voit('main.asm*'); await p.selectOption('#projet', 'mine'); await voit('mine.mus', 'Fiche du projet', 'mine.til*');
    await onglet(':fiche'); await voit('mine.mus', 'Fiche du projet*', 'mine.til'); await p.reload(); await voit('mine.mus', 'Fiche du projet*', 'mine.til'); await p.waitForSelector('#f-table tr');
    /* retirer un fichier ferme son onglet ; un fichier disparu aussi, avec un message */
    await p.click('#fichiers button[title^="Retirer dessins/mine.mus"]'); await voit('Fiche du projet*', 'mine.til'); a.deepEqual(fautes, []);
    fs.rmSync(path.join(d, 'mine/dessins/mine.til')); await onglet('dessins/mine.til'); await p.waitForFunction(() => document.getElementById('journal').classList.contains('faute')); await voit('Fiche du projet*'); fautes.length = 0;
    /* tout fermer, puis rouvrir */
    await croix(':fiche'); await p.waitForSelector('#accueil:not([hidden])'); a.ok(await p.isHidden('#onglets')); await p.keyboard.press('Control+z'); await nav_('src/main.c'); await voit('main.c*');
    a.deepEqual(fautes, []);
    console.log('onglets : OK');
  } finally { if (nav) await nav.close(); s.kill(); fs.rmSync(d, { recursive: true, force: true }); }
})().catch(e => { console.error(e); process.exit(1); });
