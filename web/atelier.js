/* SPDX-License-Identifier: EUPL-1.2 */
'use strict';
const $ = id => document.getElementById(id);
const E = { projet: '', fichier: '', neuf: false, couleurs: [], emulateur: false, mode: '', sprites: null, image: null, n: 0, outil: 'crayon', c: '0', passe: [], futur: [] };

function journal(t, faute = false) { $('journal').textContent = t; $('journal').classList.toggle('faute', faute); }
async function api(chemin, options = {}) {
  const r = await fetch('/api/' + chemin, options), type = r.headers.get('Content-Type') || '';
  const d = type.includes('json') ? await r.json() : await r.text();
  if (!r.ok) throw new Error(d.erreur || r.statusText);
  return d;
}
const url = f => `projets/${E.projet}/fichiers/${f}`;
const surete = f => async (...a) => { try { await f(...a); } catch (e) { journal(e.message, true); } };
function marque(v) { E.neuf = v; $('enregistrer').textContent = v ? 'Enregistrer •' : 'Enregistrer'; }

function demande(titre, texte, langage = false) {
  const d = $('dialogue');
  $('d-titre').textContent = titre; $('d-texte').textContent = texte; $('d-nom').value = ''; $('d-choix').hidden = !langage;
  d.returnValue = 'non'; d.showModal(); $('d-nom').focus();
  return new Promise(ok => d.addEventListener('close', () => ok(d.returnValue === 'oui' ? $('d-nom').value.trim() : ''), { once: true }));
}
/* Entrée valide : le premier bouton du formulaire serait « Annuler » */
$('d-nom').addEventListener('keydown', e => { if (e.key === 'Enter') { e.preventDefault(); if ($('d-nom').value.trim()) $('dialogue').close('oui'); } });

/* ---------- projets et fichiers ---------- */
async function projets(choix) {
  const l = await api('projets');
  $('projet').replaceChildren(...l.map(n => new Option(n, n)));
  if (!l.length) return;
  await ouvreProjet(l.includes(choix) ? choix : l[0]);
}
async function ouvreProjet(nom) {
  await enregistre();
  E.projet = $('projet').value = nom; localStorage.setItem('projet', nom);
  E.fichier = '';
  const l = await fichiers();
  await ouvre(l.find(f => /^src\/main\./.test(f)) || l[0]);
}
async function fichiers() {
  const l = await api('projets/' + E.projet);
  $('fichiers').replaceChildren(...l.map(f => {
    const li = document.createElement('li'), b = document.createElement('button');
    b.textContent = f; b.dataset.f = f; b.onclick = surete(() => ouvre(f)); li.append(b);
    if (f !== 'sqforge.toml' && !/^src\/main\./.test(f)) {
      const x = document.createElement('button');
      x.textContent = '×'; x.title = `Retirer ${f} (gardé dans build/corbeille)`; x.setAttribute('aria-label', x.title);
      x.onclick = surete(async () => {
        await enregistre();
        await api(url(f), { method: 'DELETE' });
        const l = await fichiers();
        if (E.fichier === f) { E.fichier = ''; await ouvre(l.find(g => /^src\/main\./.test(g)) || 'sqforge.toml'); }
      });
      li.append(x);
    }
    return li;
  }));
  return l;
}
async function ouvre(f) {
  await enregistre();
  const t = await api(url(f));
  E.fichier = f; E.passe = []; E.futur = []; E.mode = 'texte'; E.sprites = E.image = null;
  try {
    if (f.endsWith('.spr')) { E.sprites = Dessin.litSprites(t); E.mode = 'sprites'; E.n = 0; }
    if (f.endsWith('.img')) { E.image = Dessin.litImage(t); E.mode = 'image'; }
  } catch (e) { E.mode = 'texte'; E.sprites = E.image = null; journal(`${f} : ${e.message} ; ouvert comme un texte`, true); }
  for (const b of document.querySelectorAll('#fichiers [data-f]')) b.setAttribute('aria-current', b.dataset.f === f);
  $('accueil').hidden = true; $('texte').hidden = E.mode !== 'texte'; $('dessin').hidden = E.mode === 'texte'; $('choix-sprite').hidden = E.mode !== 'sprites';
  if (E.mode === 'texte') { $('code').value = t; $('code').scrollTop = 0; numeros(); }
  else {
    if (E.mode === 'sprites' && !E.sprites.sprites.length) E.sprites.sprites.push({ nom: 'dessin', l: 16, h: 16, glisse: [], p: Dessin.vide(16, 16) });
    $('zoom').value = E.mode === 'image' ? 3 : 20; montre();
  }
  marque(false);
}
async function enregistre() {
  if (!E.neuf || !E.fichier) return;
  if (E.mode === 'sprites') lisGlisse();
  const t = E.mode === 'texte' ? $('code').value : E.mode === 'image' ? Dessin.ecritImage(E.image) : Dessin.ecritSprites(E.sprites);
  const f = E.fichier;
  marque(false);
  try { await api(url(f), { method: 'PUT', body: t }); } catch (e) { marque(true); throw e; }
  if (E.mode === 'sprites') try { $('info').textContent = (await api('sprites', { method: 'POST', body: t })).message; } catch (e) { journal(e.message, true); }
}
function numeros() {
  const n = $('code').value.split('\n').length;
  if ($('numeros').dataset.n !== String(n)) { $('numeros').dataset.n = n; $('numeros').textContent = Array.from({ length: n }, (_, i) => i + 1).join('\n'); }
  $('numeros').scrollTop = $('code').scrollTop;
}

/* ---------- construction ---------- */
async function construit() {
  if (!E.projet) throw new Error('aucun projet');
  await enregistre();
  journal('Construction…'); $('construire').disabled = $('lancer').disabled = true;
  try {
    const r = await api(`projets/${E.projet}/construire`, { method: 'POST' });
    journal(r.message, !r.ok);
    $('liens').replaceChildren(...Object.entries(r.sorties || {}).map(([k, u]) => { const a = document.createElement('a'); a.href = u; a.download = u.split('/').pop(); a.textContent = a.download; return a; }));
    const m = !r.ok && /([\w-]+\.(?:asm|inc|c|h|bas))[:(](\d+)/.exec(r.message);
    if (m) await va(m[1], +m[2]);
    return r;
  } finally { $('construire').disabled = $('lancer').disabled = false; }
}
async function va(nom, ligne) {                                   /* première erreur : montre la ligne */
  const f = [...document.querySelectorAll('#fichiers [data-f]')].map(b => b.dataset.f).find(x => x === 'src/' + nom);
  if (!f) return;
  const j = $('journal').textContent;
  if (f !== E.fichier) { await ouvre(f); journal(j, true); }
  const l = $('code').value.split('\n'), d = l.slice(0, ligne - 1).join('\n').length + (ligne > 1);
  $('code').focus(); $('code').setSelectionRange(d, d + (l[ligne - 1] || '').length); $('code').scrollTop = Math.max(0, (ligne - 8) * 19); numeros();
}
async function lance() {
  const r = await construit();
  if (!r.ok) return;
  const u = r.sorties[$('support').value];
  if (!u) throw new Error(`ce projet ne fabrique pas de ${$('support').value} : voir « supports » dans sqforge.toml`);
  if (!E.emulateur) throw new Error('Émulateur web absent : « make web » dans Phosquale. « sqforge lancer » ouvre la version PC.');
  $('emu').src = '/emu/index.html?media=' + encodeURIComponent(u) + '&t=' + Date.now();
  $('emu').onload = () => {                                       /* la page attend un clic sur « Démarrer » ; celui de « Lancer » suffit */
    const d = $('emu').contentDocument, fin = Date.now() + 15000;
    (function attend() {
      const b = d && d.getElementById('depart');
      if (b && !b.disabled) { $('emu').contentWindow.focus(); b.click(); }
      else if (d === $('emu').contentDocument && Date.now() < fin) setTimeout(attend, 50);
    })();
  };
}

/* ---------- dessin ---------- */
const courant = () => E.mode === 'image' ? E.image : E.sprites.sprites[E.n];
const maxi = () => E.mode === 'image' ? 256 : 32;
const couleur = c => c === '.' ? null : `rgb(${E.couleurs[Math.min(14, parseInt(c, 16))]})`;
function peint(cv, p, z, grille) {
  const l = p[0].length, h = p.length, g = cv.getContext('2d');
  cv.width = l * z; cv.height = h * z;
  for (let y = 0; y < h; y++) for (let x = 0; x < l; x++) {
    const c = couleur(p[y][x]);
    if (c) { g.fillStyle = c; g.fillRect(x * z, y * z, z, z); }
    else if (grille) { g.fillStyle = (x + y) & 1 ? '#1a1f28' : '#10141a'; g.fillRect(x * z, y * z, z, z); }
  }
  if (grille && z >= 6) {
    g.strokeStyle = '#ffffff22'; g.beginPath();
    for (let x = 0; x <= l; x++) { g.moveTo(x * z + .5, 0); g.lineTo(x * z + .5, h * z); }
    for (let y = 0; y <= h; y++) { g.moveTo(0, y * z + .5); g.lineTo(l * z, y * z + .5); }
    g.stroke();
  }
}
function dessine(p = courant().p) { peint($('grille'), p, +$('zoom').value, true); peint($('apercu'), p, E.mode === 'image' ? 1 : 2, false); }
function montre() {
  const d = courant();
  if (E.mode === 'sprites') { $('sprite').replaceChildren(...E.sprites.sprites.map((s, i) => new Option(s.nom, i))); $('sprite').value = E.n; $('glisse').value = d.glisse.map(g => g.join(',')).join(' '); }
  $('nom').value = d.nom; $('largeur').value = d.l; $('hauteur').value = d.h; $('largeur').max = $('hauteur').max = maxi();
  $('info').textContent = ''; boutons(); dessine();
}
function boutons() {
  for (const b of document.querySelectorAll('[data-outil]')) b.setAttribute('aria-pressed', b.dataset.outil === E.outil);
  for (const b of $('palette').children) b.setAttribute('aria-pressed', b.dataset.c === E.c);
  $('defait').disabled = !E.passe.length; $('refait').disabled = !E.futur.length;
}
function change(p) {                                              /* remplace les points, avec retour possible */
  const d = courant();
  E.passe.push([E.n, d.p]); if (E.passe.length > 200) E.passe.shift();
  E.futur = []; met(d, p);
}
function met(d, p) { d.p = p; d.l = p[0].length; d.h = p.length; marque(true); $('largeur').value = d.l; $('hauteur').value = d.h; boutons(); dessine(); }
function remonte(de, vers) {
  const e = de.pop();
  if (!e) return;
  if (E.mode === 'sprites' && e[0] !== E.n) { E.n = e[0]; montre(); }
  vers.push([E.n, courant().p]); met(courant(), e[1]);
}
function lisGlisse() {
  const g = $('glisse').value.trim(), l = g ? g.split(/\s+/).map(x => x.split(',').map(Number)) : [];
  if (l.length > 16 || l.some(x => x.length !== 2 || x.some(v => !Number.isInteger(v) || Math.abs(v) > 16))) throw new Error('glissements : des couples « x,y » séparés par des blancs, de -16 à 16, seize au plus');
  courant().glisse = l;
}
const place = e => { const r = $('grille').getBoundingClientRect(), z = +$('zoom').value; return [Math.floor((e.clientX - r.left) / z), Math.floor((e.clientY - r.top) / z)]; };
let trace = null;
function forme(x, y) {
  const t = trace, o = E.outil;
  if (o === 'crayon') { Dessin.ligne(t.p, t.u, t.v, x, y, t.c); t.u = x; t.v = y; return t.p; }
  const p = Dessin.copie(t.base);
  if (o === 'ligne') Dessin.ligne(p, t.x, t.y, x, y, t.c);
  else if (o === 'disque') Dessin.disque(p, t.x, t.y, x, y, t.c);
  else Dessin.rectangle(p, t.x, t.y, x, y, t.c, o === 'plein');
  return t.p = p;
}
$('grille').addEventListener('pointerdown', e => {
  e.preventDefault();
  const [x, y] = place(e), d = courant(), c = e.button === 2 ? '.' : E.c;
  if (!d.p[y] || d.p[y][x] === undefined) return;
  if (E.outil === 'pipette') { E.c = d.p[y][x] === 'F' ? '7' : d.p[y][x]; E.outil = 'crayon'; boutons(); return; }
  const p = Dessin.copie(d.p);
  if (E.outil === 'pot') { Dessin.pot(p, x, y, c); change(p); return; }
  trace = { base: d.p, p, x, y, u: x, v: y, c };
  try { $('grille').setPointerCapture(e.pointerId); } catch { /* pointeur simulé */ }
  dessine(forme(x, y));
});
$('grille').addEventListener('pointermove', e => { if (trace) dessine(forme(...place(e))); });
$('grille').addEventListener('pointerup', () => { if (trace) { const p = trace.p; trace = null; change(p); } });
$('grille').addEventListener('pointercancel', () => { trace = null; dessine(); });
$('grille').addEventListener('contextmenu', e => e.preventDefault());

function branche() {
  for (const c of ['.', ...Dessin.SIGNES]) {
    const b = document.createElement('button'), noms = 'blanc jaune rose rouge cyan vert bleu noir'.split(' '), i = parseInt(c, 16);
    b.dataset.c = c; b.textContent = c; b.title = c === '.' ? 'transparent (ou bouton droit)' : noms[i % 8] + (i > 7 ? ' sombre' : '');
    b.style.background = couleur(c) || 'repeating-conic-gradient(#333 0 25%, #555 0 50%) 0 0 / 12px 12px';
    b.onclick = () => { E.c = c; boutons(); }; $('palette').append(b);
  }
  for (const b of document.querySelectorAll('[data-outil]')) b.onclick = () => { E.outil = b.dataset.outil; boutons(); };
  for (const b of document.querySelectorAll('[data-pas]')) b.onclick = () => change(Dessin.decale(courant().p, ...b.dataset.pas.split(',').map(Number)));
  for (const n of ['miroirh', 'miroirv', 'tourne']) $(n).onclick = () => change(Dessin[n](courant().p));
  $('defait').onclick = () => remonte(E.passe, E.futur); $('refait').onclick = () => remonte(E.futur, E.passe);
  $('zoom').oninput = () => dessine();
  $('tailler').onclick = surete(async () => {
    const l = +$('largeur').value, h = +$('hauteur').value;
    if (![l, h].every(v => Number.isInteger(v) && v >= 1 && v <= maxi())) throw new Error(`taille : de 1 à ${maxi()}`);
    change(Dessin.taille(courant().p, l, h));
  });
  $('nom').onchange = surete(async () => {
    const n = $('nom').value.trim();
    if (!/^[A-Za-z][A-Za-z0-9_]{0,23}$/.test(n)) { $('nom').value = courant().nom; throw new Error('nom : une lettre, puis lettres, chiffres ou _, 24 au plus'); }
    courant().nom = n; marque(true); if (E.mode === 'sprites') $('sprite').options[E.n].text = n;
  });
  $('glisse').onchange = surete(async () => { lisGlisse(); marque(true); });
  $('sprite').onchange = surete(async () => { const n = +$('sprite').value; try { lisGlisse(); } catch (e) { $('sprite').value = E.n; throw e; } E.n = n; montre(); });
  const ajoute = s => { const noms = E.sprites.sprites.map(x => x.nom); let i = 2; const b = s.nom.replace(/\d+$/, ''); while (noms.includes(s.nom)) s.nom = b + i++; E.sprites.sprites.push(s); E.n = E.sprites.sprites.length - 1; marque(true); montre(); };
  $('sprite-neuf').onclick = surete(async () => { lisGlisse(); ajoute({ nom: 'dessin', l: 16, h: 16, glisse: [], p: Dessin.vide(16, 16) }); });
  $('sprite-double').onclick = surete(async () => { lisGlisse(); const d = courant(); ajoute({ ...d, glisse: d.glisse.map(g => g.slice()), p: Dessin.copie(d.p) }); });
  $('sprite-ote').onclick = surete(async () => {
    if (E.sprites.sprites.length < 2) throw new Error('un fichier garde au moins un sprite');
    E.sprites.sprites.splice(E.n, 1); E.n = 0; E.passe = []; E.futur = []; marque(true); montre();
  });

  $('projet').onchange = surete(() => ouvreProjet($('projet').value));
  $('nouveau').onclick = surete(async () => {
    const nom = await demande('Nouveau projet', 'Nom, huit signes au plus :', true);
    if (!nom) return;
    await enregistre();
    await api('projets', { method: 'POST', body: JSON.stringify({ nom, langage: $('d-langage').value }) });
    await projets(nom);
  });
  $('ajouter').onclick = surete(async () => {
    if (!E.projet) throw new Error('aucun projet');
    let f = await demande('Ajouter un fichier', 'Nom (.asm .inc .c .h .bas, .spr sprites, .img image) :');
    if (!f) return;
    if (!f.includes('/')) f = (/\.(spr|img)$/.test(f) ? 'dessins/' : 'src/') + f;
    if ([...document.querySelectorAll('#fichiers [data-f]')].some(b => b.dataset.f === f)) throw new Error(`${f} existe déjà`);
    const nom = f.split('/').pop().replace(/\.\w+$/, '').replace(/\W/g, '_');
    const t = f.endsWith('.spr') ? `fond 7\nsprite ${nom} 16 16\n${('.'.repeat(16) + '\n').repeat(16)}` : f.endsWith('.img') ? `image ${nom} 128 128\n${('.'.repeat(128) + '\n').repeat(128)}` : '';
    await enregistre(); await api(url(f), { method: 'PUT', body: t }); await fichiers(); await ouvre(f);
  });
  $('import').onchange = surete(async () => {
    const s = $('import').files[0]; $('import').value = '';
    if (!s) return;
    if (!E.projet) throw new Error('aucun projet');
    const b = await createImageBitmap(s), k = Math.min(1, 256 / Math.max(b.width, b.height)), l = Math.max(1, Math.round(b.width * k)), h = Math.max(1, Math.round(b.height * k));
    const cv = document.createElement('canvas'); cv.width = l; cv.height = h;
    const g = cv.getContext('2d'); g.drawImage(b, 0, 0, l, h);
    const o = g.getImageData(0, 0, l, h).data, p = Dessin.vide(l, h);
    for (let y = 0; y < h; y++) for (let x = 0; x < l; x++) { const i = (y * l + x) * 4; if (o[i + 3] > 127) p[y][x] = Dessin.proche(E.couleurs, o[i], o[i + 1], o[i + 2]); }
    let nom = s.name.replace(/\.\w+$/, '').normalize('NFD').replace(/[^A-Za-z0-9_]/g, '').slice(0, 20); if (!/^[A-Za-z]/.test(nom)) nom = ('image' + nom).slice(0, 20);
    const pris = [...document.querySelectorAll('#fichiers [data-f]')].map(b => b.dataset.f), base = nom;
    for (let i = 2; pris.includes(`dessins/${nom}.img`); i++) nom = base + i;
    const f = `dessins/${nom}.img`;
    await enregistre(); await api(url(f), { method: 'PUT', body: Dessin.ecritImage({ nom, l, h, p }) }); await fichiers(); await ouvre(f);
    journal(`${f} : ${l} × ${h} points, ramenés aux 15 couleurs du Squale ; le noir est transparent`);
  });
  $('enregistrer').onclick = surete(enregistre); $('construire').onclick = surete(construit); $('lancer').onclick = surete(lance);
  $('code').oninput = () => { marque(true); numeros(); }; $('code').onscroll = numeros;
  $('code').onkeydown = e => { if (e.key === 'Tab' && !e.shiftKey && !e.ctrlKey) { e.preventDefault(); const a = $('code').selectionStart - ($('code').value.lastIndexOf('\n', $('code').selectionStart - 1) + 1); $('code').setRangeText(' '.repeat(8 - a % 8), $('code').selectionStart, $('code').selectionEnd, 'end'); marque(true); numeros(); } };
  addEventListener('keydown', e => {
    if (!(e.ctrlKey || e.metaKey) || $('dialogue').open) return;
    const k = e.key.toLowerCase(), b = { s: 'enregistrer', b: 'construire', enter: 'lancer' }[k] || (E.mode !== 'texte' && document.activeElement.tagName !== 'INPUT' && { z: 'defait', y: 'refait' }[k]);
    if (b) { e.preventDefault(); $(b).click(); }
  });
  addEventListener('beforeunload', e => { if (E.neuf) e.preventDefault(); });
}
surete(async () => {
  const e = await api('etat');
  E.couleurs = e.couleurs; E.emulateur = e.emulateur; branche();
  journal(`SqForge ${e.version} ; projets dans ${e.dossier}` + (e.emulateur ? '' : ' ; émulateur web absent : « make web » dans Phosquale'));
  await projets(localStorage.getItem('projet'));
})();
