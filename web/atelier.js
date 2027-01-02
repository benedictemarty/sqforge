/* SPDX-License-Identifier: EUPL-1.2 */
'use strict';
const $ = id => document.getElementById(id);
const E = { projet: '', fichier: '', dossier: '', neuf: false, couleurs: [], emulateur: false, mode: '', lu: '', sprites: null, image: null, til: null, carte: null, jeux: {}, signe: '.', n: 0, outil: 'crayon', c: '0', passe: [], futur: [] };

function journal(t, faute = false) { $('journal').textContent = t; $('journal').classList.toggle('faute', faute); }
async function api(chemin, options = {}) {
  const r = await fetch('/api/' + chemin, options), type = r.headers.get('Content-Type') || '';
  const d = type.includes('json') ? await r.json() : await r.text();
  if (!r.ok) throw Object.assign(new Error(d.erreur || r.statusText), { code: r.status });
  return d;
}
const url = f => `projets/${E.projet}/fichiers/${f}`;
const surete = f => async (...a) => { try { await f(...a); } catch (e) { journal(e.message, true); } };

/* ---------- client du serveur de langage embarqué (POST /api/langage) ---------- */
/* Les fichiers sont désignés par une URI file:// bâtie sur le dossier des projets (connu par /api/etat),
   comme le serveur les attend ; chemins POSIX. */
let lspId = 0;
const racineLSP = () => E.dossier.replace(/\\/g, '/') + '/' + E.projet + '/';
const lspURI = f => 'file://' + encodeURI(racineLSP() + f);
function lspFichier(u) { const p = decodeURI(u).replace(/^file:\/\//, ''), b = racineLSP(); return p.startsWith(b) ? p.slice(b.length) : null; }
function deframeLSP(t) {
  const out = [];
  for (let i = 0; i < t.length;) {
    const j = t.indexOf('\r\n\r\n', i); if (j < 0) break;
    const m = /Content-Length:\s*(\d+)/i.exec(t.slice(i, j)); if (!m) break;
    const debut = j + 4, n = +m[1];
    try { out.push(JSON.parse(t.slice(debut, debut + n))); } catch { /* cadre partiel : ignoré */ }
    i = debut + n;
  }
  return out;
}
async function lsp(methode, params, demande) {              /* demande : attend une réponse à son id */
  const msg = { jsonrpc: '2.0', method: methode, params };
  if (demande) msg.id = ++lspId;
  const r = await fetch('/api/langage', { method: 'POST', body: JSON.stringify(msg) });
  if (!demande) return null;
  return deframeLSP(await r.text()).find(m => m.id === msg.id) || null;
}
function marque(v) { E.neuf = v; $('enregistrer').textContent = v ? 'Enregistrer •' : 'Enregistrer'; Onglets.neuf(v); }

/* le panneau machine se replie quand la machine est éteinte, et sa largeur se règle au séparateur */
const princ = document.querySelector('main');
function plieMachine(montre) { princ.classList.toggle('sans-machine', !montre); $('bascule-machine').setAttribute('aria-pressed', montre); }
function largeurMachine(px) { const v = Math.max(260, Math.min(px, Math.round(innerWidth * 0.6))); princ.style.setProperty('--largeur-machine', v + 'px'); localStorage.setItem('largeur-machine', v); }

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
/* chaque ouverture annule la précédente, si elle attend encore le serveur */
let tour = 0;
async function ouvreProjet(nom) {
  const moi = ++tour;
  await enregistre();
  if (moi !== tour) return;
  E.projet = $('projet').value = nom; localStorage.setItem('projet', nom);
  E.fichier = '';
  const l = await fichiers();
  if (moi !== tour) return;
  Code.quitte(); Code.oublie(); gardes.clear(); Debogue.projet(nom);
  Apercu.charge(nom, l);
  await vaOnglet(Onglets.charge(nom, l) || l.find(f => /^src\/main\./.test(f)) || l[0]);
}
/* ---------- onglets : on retrouve chaque ressource comme on l'a laissée, si son fichier n'a pas changé ---------- */
const gardes = new Map();
function retient() {
  if (!E.fichier) return;
  if (E.mode === 'studio') gardes.set(E.fichier, { lu: E.lu, studio: Studio.garde() });
  else if (E.mode !== 'texte') gardes.set(E.fichier, { lu: E.lu, dessin: Object.fromEntries(['mode', 'sprites', 'image', 'til', 'carte', 'n', 'signe', 'passe', 'futur'].map(k => [k, E[k]])), zoom: $('zoom').value, x: $('toile').scrollLeft, y: $('toile').scrollTop });
}
function quitte() { trace = null; retient(); Studio.ferme(); Code.quitte(); E.fichier = ''; }
async function vaOnglet(f) {
  if (f === Onglets.FICHE) return fiche();
  if (f) return ouvre(f);
  const moi = ++tour;                                             /* plus rien d'ouvert */
  await enregistre();
  if (moi !== tour) return;
  quitte(); E.mode = ''; marque(false); courante(''); panneau('accueil'); $('accueil').textContent = 'Choisissez une ressource dans la colonne de gauche.';
}
async function fermeOnglet(f) {
  const actif = f === Onglets.etat.actif;
  if (actif) await vaOnglet(Onglets.voisin(f));
  if (actif && f === Onglets.etat.actif && (E.fichier === f || E.mode === 'fiche' && f === Onglets.FICHE)) return;      /* une autre ouverture est passée devant */
  Onglets.retire(f); gardes.delete(f); Code.oublie(f);
}
function courante(f) { for (const b of document.querySelectorAll('#fichiers [data-f]')) b.setAttribute('aria-current', b.dataset.f === f); }
const GENRES = [['Code', /^src\//, '', '{}'], ['Sprites', /\.spr$/, 'spr', '▚'], ['Images', /\.img$/, 'img', '▣'], ['Tuiles', /\.til$/, 'til', '▦'], ['Cartes', /\.map$/, 'map', '◫'], ['Musiques', /\.mus$/, 'mus', '♪'], ['Bruitages', /\.son$/, 'son', '≋'], ['Données', /\.dat$/, 'dat', '▤'], ['Réglages', /./, null, '≡']];
async function fichiers() {
  const nom = E.projet, l = await api('projets/' + nom), pris = new Set();
  if (nom !== E.projet) return l;
  E.liste = l; Onglets.elague(nom, l);
  const ligne = f => {
    const li = document.createElement('li'), b = document.createElement('button');
    b.textContent = f.split('/').pop(); b.title = f; b.dataset.f = f; b.setAttribute('aria-current', f === E.fichier); b.onclick = surete(() => ouvre(f)); li.append(b);
    if (f !== 'sqforge.toml' && !/^src\/main\./.test(f)) {
      const x = document.createElement('button');
      x.textContent = '×'; x.title = `Retirer ${f} (gardé dans build/corbeille)`; x.setAttribute('aria-label', x.title);
      x.onclick = surete(async () => {
        await enregistre();
        const v = Onglets.voisin(f), actif = E.fichier === f;
        await api(url(f), { method: 'DELETE' });
        await fichiers();
        if (actif) await vaOnglet(v); else if (E.mode === 'fiche') await fiche();
        gardes.delete(f); Code.oublie(f);
      });
      li.append(x);
    }
    return li;
  };
  $('fichiers').replaceChildren(...GENRES.flatMap(([titre, motif, ext]) => {
    const g = l.filter(f => motif.test(f) && !pris.has(f) && pris.add(f));
    if (!g.length && ext === null) return [];
    const h = document.createElement('h2'), u = document.createElement('ul');
    h.textContent = titre; u.setAttribute('aria-label', titre); u.append(...g.map(ligne));
    if (ext !== null) { const b = document.createElement('button'); b.textContent = '+'; b.title = `Ajouter : ${titre.toLowerCase()}`; b.setAttribute('aria-label', b.title); b.dataset.plus = ext || 'code'; b.onclick = surete(() => ajouteFichier(ext)); h.append(b); }
    return [h, u];
  }));
  Apercu.elague(l);
  return l;
}
const lisFiche = () => api(`projets/${E.projet}/fiche`);
function panneau(nom) { for (const p of ['accueil', 'texte', 'dessin', 'studio', 'fiche']) $(p).hidden = p !== nom; $('ouvre-fiche').setAttribute('aria-pressed', nom === 'fiche'); }
/* la fiche : réglages du projet, et toutes ses ressources avec leurs emplois dans le code */
async function fiche() {
  if (!E.projet) throw new Error('aucun projet');
  const moi = ++tour;
  let f;
  do { await enregistre(); f = await lisFiche(); if (moi !== tour) return; } while (E.neuf && E.fichier);
  quitte(); E.mode = 'fiche'; marque(false); Onglets.montre(Onglets.FICHE); panneau('fiche'); courante('');
  $('f-titre').textContent = `${E.projet} : ${{ asm: 'assembleur', c: 'C', basic: 'BASIC' }[f.langage] || 'réglages à corriger'}`; $('f-faute').textContent = f.faute || ''; $('f-reglages').hidden = !!f.faute;
  $('f-nom').value = f.nom; for (const c of document.querySelectorAll('#f-reglages [value]')) c.checked = f.supports.includes(c.value);
  $('f-sources').hidden = f.langage !== 'c';
  $('f-sources').replaceChildren($('f-sources').firstElementChild, ...E.liste.filter(x => /^src\/.*\.c$/.test(x)).map(x => { const l = document.createElement('label'), c = document.createElement('input'); c.type = 'checkbox'; c.dataset.source = x; c.checked = f.sources.includes(x); l.append(c, ' ' + x.slice(4)); return l; }));
  const inutiles = f.ressources.filter(r => !r.u).length, s = n => n > 1 ? 's' : '';
  $('f-bilan').textContent = `${f.ressources.length} ressource${s(f.ressources.length)}` + (inutiles ? `, dont ${inutiles} sans emploi dans le code ; elles prennent quand même de la place` : '');
  $('f-table').replaceChildren(...f.ressources.map(r => {
    const t = document.createElement('tr'), b = document.createElement('button'); b.textContent = r.n; b.onclick = surete(() => ouvre(r.f, r.n));
    for (const x of [b, r.s, r.d, r.f, r.u || 'aucun']) { const c = document.createElement('td'); c.append(x); t.append(c); } if (!r.u) t.lastChild.className = 'inutile';
    return t;
  }));
}
async function ouvre(f, nom) {
  const moi = ++tour;
  let t, fi, j;
  do {                                                            /* encore, si l'on a retouché l'ancien fichier pendant l'attente */
    await enregistre();
    if (moi !== tour) return;
    try { [t, fi, j] = await Promise.all([api(url(f)), lisFiche(), f.endsWith('.map') && jeux()]); } catch (e) { if (e.code === 404 && moi === tour) { Onglets.retire(f); await fichiers(); } throw e; }
    if (moi !== tour) return;
  } while (E.neuf && E.fichier);
  quitte();
  let g = gardes.get(f); if (g && g.lu !== t) g = null;
  E.fichier = f; E.lu = t; E.passe = []; E.futur = []; E.mode = 'texte'; E.sprites = E.image = E.til = E.carte = null;
  try {
    if (g && g.dessin && !f.endsWith('.map')) Object.assign(E, g.dessin);
    else if (f.endsWith('.spr')) { E.sprites = Dessin.litSprites(t); E.mode = 'sprites'; E.n = 0; }
    else if (f.endsWith('.til')) { E.til = Dessin.litTuiles(t); E.mode = 'tuiles'; E.n = 0; }
    if (f.endsWith('.map')) {
      const c = Dessin.litCarte(t);
      E.jeux = j;
      if (!E.jeux[c.jeu]) throw new Error(`tuiles « ${c.jeu} » absentes de dessins/*.til`);
      const s = c.p.flat().find(x => !E.jeux[c.jeu].tuiles.some(u => u.signe === x));
      if (s) throw new Error(`« ${s} » n'est pas une tuile de ${c.jeu}`);
      E.carte = c; E.mode = 'carte'; E.signe = E.jeux[c.jeu].tuiles[Math.min(1, E.jeux[c.jeu].tuiles.length - 1)].signe;
      if (g && g.dessin) {                                        /* les tuiles ont pu changer entre-temps */
        const la = x => E.jeux[c.jeu].tuiles.some(u => u.signe === x), { carte, signe, passe, futur } = g.dessin;
        E.carte = carte; if (la(signe)) E.signe = signe; if ([...passe, ...futur].every(([, p]) => p.every(r => r.every(la)))) Object.assign(E, { passe, futur });
      }
    }
    if (/\.(mus|son)$/.test(f)) { Studio.ouvre(f.endsWith('.mus') ? 'musique' : 'sons', t, g && g.studio); E.mode = 'studio'; }
    else if (f.endsWith('.img') && !E.image) { E.image = Dessin.litImage(t); E.mode = 'image'; }
  } catch (e) { E.mode = 'texte'; E.sprites = E.image = E.til = E.carte = null; journal(`${f} : ${e.message} ; ouvert comme un texte`, true); }
  Onglets.montre(f); courante(f);
  panneau({ texte: 'texte', studio: 'studio' }[E.mode] || 'dessin'); $('choix-sprite').hidden = !liste(); $('zone-glisse').hidden = E.mode !== 'sprites'; $('zone-genre').hidden = E.mode !== 'tuiles';
  $('palette').hidden = E.mode === 'carte'; $('tuiles').hidden = $('zone-jeu').hidden = E.mode !== 'carte'; $('tourne').hidden = E.mode === 'carte'; $('quoi').textContent = E.mode === 'tuiles' ? 'Tuile' : 'Sprite';
  if (E.mode === 'texte') Code.ouvre(f, t, fi);
  else if (E.mode === 'studio') { if (nom) Studio.choisit(nom); Studio.montre(g && g.studio); }
  else {
    if (E.mode === 'sprites' && !E.sprites.sprites.length) E.sprites.sprites.push({ nom: 'dessin', l: 16, h: 16, glisse: [], p: Dessin.vide(16, 16) });
    if (nom && liste()) E.n = Math.max(0, liste().findIndex(x => x.nom === nom));
    $('zoom').value = g && g.dessin ? g.zoom : { image: 3, carte: 2 }[E.mode] || 20; if (E.mode === 'carte') faitTuiles(); montre();
    $('toile').scrollLeft = g && g.x || 0; $('toile').scrollTop = g && g.y || 0;
  }
  marque(false);
}
let envoi = Promise.resolve();                                    /* un enregistrement à la fois ; on attend celui qui est parti */
async function enregistre() {
  await envoi.catch(() => {});
  if (!E.neuf || !E.fichier) return;
  if (E.mode === 'sprites') lisGlisse();
  const t = E.mode === 'texte' ? Code.texte() : { image: () => Dessin.ecritImage(E.image), sprites: () => Dessin.ecritSprites(E.sprites), tuiles: () => Dessin.ecritTuiles(E.til), carte: () => Dessin.ecritCarte(E.carte), studio: Studio.texte }[E.mode]();
  const f = E.fichier;
  marque(false);
  envoi = api(url(f), { method: 'PUT', body: t });
  try { await envoi; E.lu = t; Apercu.rafraichit(f); } catch (e) { marque(true); throw e; }
  if (E.mode === 'sprites') try { $('info').textContent = (await api('sprites', { method: 'POST', body: t })).message; } catch (e) { journal(e.message, true); }
}
/* ---------- construction ---------- */
async function construit() {
  if (!E.projet) throw new Error('aucun projet');
  await enregistre();
  journal('Construction…'); $('construire').disabled = $('lancer').disabled = $('deboguer').disabled = true;
  try {
    const r = await api(`projets/${E.projet}/construire`, { method: 'POST' });
    journal(r.message, !r.ok);
    $('liens').replaceChildren(...Object.entries(r.sorties || {}).map(([k, u]) => { const a = document.createElement('a'); a.href = u; a.download = u.split('/').pop(); a.textContent = a.download; return a; }));
    const m = !r.ok && /([\w-]+\.(?:asm|inc|c|h|bas))[:(](\d+)/.exec(r.message);
    if (m) await va(m[1], +m[2]);
    return r;
  } finally { $('construire').disabled = $('lancer').disabled = $('deboguer').disabled = false; }
}
async function va(nom, ligne) {                                   /* première erreur : montre la ligne */
  const f = [...document.querySelectorAll('#fichiers [data-f]')].map(b => b.dataset.f).find(x => x === 'src/' + nom);
  if (!f) return;
  const j = $('journal').textContent;
  if (f !== E.fichier) { await ouvre(f); journal(j, true); }
  Code.va(ligne);
}
async function lance(pas = false) {                               /* pas : s'arrête à la première ligne */
  const r = await construit();
  if (!r.ok) return;
  const u = r.sorties[$('support').value];
  if (!u) throw new Error(`ce projet ne fabrique pas de ${$('support').value} : voir « supports » dans sqforge.toml`);
  if (E.emulateur) { const a = document.createElement('a'); a.href = '/emu/index.html?media=' + encodeURIComponent(u); a.target = '_blank'; a.textContent = 'ouvrir dans Phosquale'; $('liens').append(a); }
  const projet = E.projet, [reperes, o] = await Promise.all([api(`projets/${projet}/reperes`), fetch(u, { cache: 'no-store' })]);
  if (!o.ok) throw new Error(`${u} : illisible`);
  if (reperes.donnees && $('support').value !== 'disquette') journal(`${$('journal').textContent}\nLes fichiers de données ne sont que sur la disquette : choisir « Lancer par disquette » pour les lire.`);
  if (projet === E.projet) await Debogue.lance(u.split('/').pop(), new Uint8Array(await o.arrayBuffer()), reperes, pas);
}

/* ---------- dessin ---------- */
const liste = () => E.mode === 'sprites' ? E.sprites.sprites : E.mode === 'tuiles' ? E.til.tuiles : null;      /* plusieurs dessins par fichier */
const courant = () => E.image || E.carte || liste()[E.n];
const maxi = () => ({ image: 256, carte: 255 })[E.mode] || 32;
const cote = () => E.mode === 'carte' ? E.jeux[E.carte.jeu].cote : 1;         /* points par case */
const rien = () => E.mode === 'carte' ? E.jeux[E.carte.jeu].tuiles[0].signe : '.';
async function jeux() {                                           /* tous les jeux de tuiles du projet ; un fichier fautif est ignoré */
  const r = {};
  for (const b of document.querySelectorAll('#fichiers [data-f$=".til"]')) try { const t = Dessin.litTuiles(await api(url(b.dataset.f))); r[t.jeu] = t; } catch { /* signalé à la construction */ }
  return r;
}
function faitTuiles() {
  const j = E.jeux[E.carte.jeu];
  $('jeu').replaceChildren(...Object.keys(E.jeux).map(n => new Option(n, n))); $('jeu').value = E.carte.jeu;
  E.vignettes = {};
  $('tuiles').replaceChildren(...j.tuiles.map(t => {
    const b = document.createElement('button'), c = document.createElement('canvas');
    peint(c, t.p, 1, false); E.vignettes[t.signe] = c;
    b.dataset.c = t.signe; b.title = `${t.signe} ${t.nom}, genre ${t.genre}`; b.setAttribute('aria-label', b.title); b.append(c);
    b.onclick = () => { E.signe = t.signe; boutons(); };
    return b;
  }));
}
function peintCarte(p) {
  const cv = $('grille'), k = cote(), z = +$('zoom').value, g = cv.getContext('2d'), l = p[0].length, h = p.length;
  cv.width = l * k * z; cv.height = h * k * z; g.imageSmoothingEnabled = false;
  g.fillStyle = '#000'; g.fillRect(0, 0, cv.width, cv.height);
  for (let y = 0; y < h; y++) for (let x = 0; x < l; x++) g.drawImage(E.vignettes[p[y][x]], x * k * z, y * k * z, k * z, k * z);
  g.beginPath();
  for (let x = 0; x <= l; x++) { g.moveTo(x * k * z + .5, 0); g.lineTo(x * k * z + .5, cv.height); }
  for (let y = 0; y <= h; y++) { g.moveTo(0, y * k * z + .5); g.lineTo(cv.width, y * k * z + .5); }
  g.strokeStyle = '#ffffff22'; g.stroke();
  g.beginPath();                                                  /* un écran entier : 256 points */
  for (let x = 256; x < l * k; x += 256) { g.moveTo(x * z + .5, 0); g.lineTo(x * z + .5, cv.height); }
  for (let y = 256; y < h * k; y += 256) { g.moveTo(0, y * z + .5); g.lineTo(cv.width, y * z + .5); }
  g.strokeStyle = '#ffd43b'; g.stroke();
  $('apercu').width = $('apercu').height = 0;
}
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
function dessine(p = courant().p) {
  if (E.mode === 'carte') return peintCarte(p);
  peint($('grille'), p, +$('zoom').value, true); peint($('apercu'), p, E.mode === 'image' ? 1 : 2, false); }
function montre() {
  const d = courant();
  if (liste()) { $('sprite').replaceChildren(...liste().map((s, i) => new Option(s.nom, i))); $('sprite').value = E.n; }
  if (E.mode === 'tuiles') $('genre').value = d.genre;
  if (E.mode === 'sprites') { $('glisse').value = d.glisse.map(g => g.join(',')).join(' '); }
  $('nom').value = d.nom; $('largeur').value = d.l; $('hauteur').value = d.h; $('largeur').max = $('hauteur').max = maxi();
  $('info').textContent = ''; boutons(); dessine();
}
function boutons() {
  for (const b of document.querySelectorAll('[data-outil]')) b.setAttribute('aria-pressed', b.dataset.outil === E.outil);
  for (const b of $('tuiles').children) b.setAttribute('aria-pressed', b.dataset.c === E.signe);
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
  if (liste() && e[0] !== E.n) { E.n = e[0]; montre(); }
  vers.push([E.n, courant().p]); met(courant(), e[1]);
}
function lisGlisse() {
  const g = $('glisse').value.trim(), l = g ? g.split(/\s+/).map(x => x.split(',').map(Number)) : [];
  if (l.length > 16 || l.some(x => x.length !== 2 || x.some(v => !Number.isInteger(v) || Math.abs(v) > 16))) throw new Error('glissements : des couples « x,y » séparés par des blancs, de -16 à 16, seize au plus');
  courant().glisse = l;
}
const place = e => { const r = $('grille').getBoundingClientRect(), z = +$('zoom').value * cote(); return [Math.floor((e.clientX - r.left) / z), Math.floor((e.clientY - r.top) / z)]; };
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
  const [x, y] = place(e), d = courant(), c = e.button === 2 ? rien() : E.mode === 'carte' ? E.signe : E.c;
  if (!d.p[y] || d.p[y][x] === undefined) return;
  if (E.outil === 'pipette' && E.mode === 'carte') { E.signe = d.p[y][x]; E.outil = 'crayon'; boutons(); return; }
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

async function ajouteFichier(ext) {                                 /* ext : genre connu, seul le nom est demandé */
  if (!E.projet) throw new Error('aucun projet');
  let f = await demande('Ajouter un fichier', ext ? `Nom du fichier .${ext} :` : 'Nom (.asm .inc .c .h .bas, .spr sprites, .img image, .til tuiles, .map carte, .mus musique, .son bruitages, .dat données de la disquette) :');
  if (!f) return;
  if (ext && !f.endsWith('.' + ext)) f += '.' + ext;
  if (!f.includes('/')) f = (/\.(spr|img|til|map|mus|son|dat)$/.test(f) ? 'dessins/' : 'src/') + f;
  if ([...document.querySelectorAll('#fichiers [data-f]')].some(b => b.dataset.f === f)) throw new Error(`${f} existe déjà`);
  const nom = f.split('/').pop().replace(/\.\w+$/, '').replace(/\W/g, '_');
  let debut = null;
  if (f.endsWith('.til')) debut = `tuiles ${nom} 16\ntuile . vide 0\n${('.'.repeat(16) + '\n').repeat(16)}tuile # mur 1\n${('3333333.33333333\n'.repeat(3) + '.'.repeat(16) + '\n' + '333.33333333333.\n'.repeat(3) + '.'.repeat(16) + '\n').repeat(2)}`;
  if (f.endsWith('.map')) {
    const j = Object.values(await jeux())[0];
    if (!j) throw new Error('créer d\'abord des tuiles : un fichier .til');
    const n = 256 / j.cote; debut = `carte ${nom} ${j.jeu} ${n} ${n}\n${(j.tuiles[0].signe.repeat(n) + '\n').repeat(n)}`;
  }
  if (f.endsWith('.mus')) debut = Son.ecritMusique({ nom, tempo: 6, reprise: 0, instruments: Son.INSTRUMENTS, pas: Array.from({ length: 64 }, () => [null, null, null]) });
  if (f.endsWith('.dat')) debut = `; Ce fichier ira sur la disquette. Il garde cette taille : prévoir toute la place.\n; octets 1,2,$FF    mots 5000,-1    texte "ABC"    place 100\nfichier ${nom.replace(/_/g, '').slice(0, 8)}\nmots 0,0,0\n`;
  if (f.endsWith('.son')) debut = Son.ecritEffets([{ nom, b: Son.MODELES.saut(() => .5) }]);
  const t = debut || (f.endsWith('.spr') ? `fond 7\nsprite ${nom} 16 16\n${('.'.repeat(16) + '\n').repeat(16)}` : f.endsWith('.img') ? `image ${nom} 128 128\n${('.'.repeat(128) + '\n').repeat(128)}` : '');
  await enregistre(); await api(url(f), { method: 'PUT', body: t }); await fichiers(); await ouvre(f);
  }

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
    if (E.mode === 'tuiles') {                                    /* toutes les tuiles d'un jeu ont le même côté */
      if (l !== h || ![8, 16, 32].includes(l)) throw new Error('tuiles : 8 x 8, 16 x 16 ou 32 x 32');
      for (const t of E.til.tuiles) { t.p = Dessin.taille(t.p, l, l); t.l = t.h = l; }
      E.til.cote = l; E.passe = []; E.futur = []; marque(true); montre(); return;
    }
    change(Dessin.taille(courant().p, l, h, rien()));
  });
  $('nom').onchange = surete(async () => {
    const n = $('nom').value.trim();
    if (!/^[A-Za-z][A-Za-z0-9_]{0,23}$/.test(n)) { $('nom').value = courant().nom; throw new Error('nom : une lettre, puis lettres, chiffres ou _, 24 au plus'); }
    if (liste() && liste().some((s, i) => i !== E.n && s.nom === n)) { $('nom').value = courant().nom; throw new Error(`« ${n} » existe déjà`); }
    courant().nom = n; marque(true); if (liste()) $('sprite').options[E.n].text = n;
  });
  $('glisse').onchange = surete(async () => { lisGlisse(); marque(true); });
  $('genre').onchange = surete(async () => {
    const g = +$('genre').value;
    if (!Number.isInteger(g) || g < 0 || g > 255) { $('genre').value = courant().genre; throw new Error('genre : de 0 à 255'); }
    courant().genre = g; marque(true);
  });
  $('jeu').onchange = surete(async () => {                         /* un autre jeu : les signes doivent y être aussi */
    const j = E.jeux[$('jeu').value], s = E.carte.p.flat().find(c => !j.tuiles.some(t => t.signe === c));
    if (s) { $('jeu').value = E.carte.jeu; throw new Error(`« ${s} » n'est pas une tuile de ${j.jeu}`); }
    E.carte.jeu = j.jeu; E.signe = j.tuiles[0].signe; marque(true); faitTuiles(); montre();
  });
  $('sprite').onchange = surete(async () => { const n = +$('sprite').value; try { if (E.mode === 'sprites') lisGlisse(); } catch (e) { $('sprite').value = E.n; throw e; } E.n = n; montre(); });
  const signe = () => { const c = Dessin.signeLibre(E.til.tuiles); if (!c) throw new Error('93 tuiles au plus'); return c; };
  const ajoute = s => { const noms = liste().map(x => x.nom); let i = 2; const b = s.nom.replace(/\d+$/, ''); while (noms.includes(s.nom)) s.nom = b + i++; liste().push(s); E.n = liste().length - 1; marque(true); montre(); };
  $('sprite-neuf').onclick = surete(async () => { if (E.mode === 'tuiles') return ajoute({ nom: 'tuile', signe: signe(), genre: 0, l: E.til.cote, h: E.til.cote, p: Dessin.vide(E.til.cote, E.til.cote) }); lisGlisse(); ajoute({ nom: 'dessin', l: 16, h: 16, glisse: [], p: Dessin.vide(16, 16) }); });
  $('sprite-double').onclick = surete(async () => { const d = courant(); if (E.mode === 'tuiles') return ajoute({ ...d, signe: signe(), p: Dessin.copie(d.p) }); lisGlisse(); ajoute({ ...d, glisse: d.glisse.map(g => g.slice()), p: Dessin.copie(d.p) }); });
  $('sprite-ote').onclick = surete(async () => {
    if (liste().length < 2) throw new Error('un fichier garde au moins un dessin');
    liste().splice(E.n, 1); E.n = 0; E.passe = []; E.futur = []; marque(true); montre();
  });

  $('projet').onchange = surete(() => ouvreProjet($('projet').value));
  $('nouveau').onclick = surete(async () => {
    const nom = await demande('Nouveau projet', 'Nom, huit signes au plus :', true);
    if (!nom) return;
    await enregistre();
    await api('projets', { method: 'POST', body: JSON.stringify({ nom, langage: $('d-langage').value }) });
    await projets(nom);
  });
  $('ajouter').onclick = surete(() => ajouteFichier());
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
  $('enregistrer').onclick = surete(enregistre); $('construire').onclick = surete(construit); $('lancer').onclick = surete(() => lance()); $('deboguer').onclick = surete(() => lance(true));
  $('ouvre-fiche').onclick = surete(fiche);
  $('f-reglages').onsubmit = e => { e.preventDefault(); surete(async () => {
    const r = { nom: $('f-nom').value.trim(), supports: [...document.querySelectorAll('#f-reglages [value]:checked')].map(c => c.value) }, l = [...document.querySelectorAll('[data-source]:checked')].map(c => c.dataset.source);
    if (!$('f-sources').hidden) r.sources = l;
    await api(`projets/${E.projet}/reglages`, { method: 'PUT', body: JSON.stringify(r) }); await fiche(); journal('Réglages enregistrés dans sqforge.toml');
  })(); };
  $('f-exporte').onclick = surete(async () => { await enregistre(); const a = document.createElement('a'); a.href = `/api/projets/${E.projet}/archive`; a.download = E.projet + '.zip'; a.click(); });
  $('importe').onchange = surete(async () => {
    const f = $('importe').files[0]; $('importe').value = '';
    if (!f) return;
    await enregistre(); const r = await api('archives', { method: 'POST', body: f });
    await projets(r.nom); await fiche(); journal(`${f.name} : projet « ${r.nom} » créé`);
  });
  addEventListener('keydown', e => {
    if (!(e.ctrlKey || e.metaKey) || $('dialogue').open) return;
    const k = e.key.toLowerCase(), b = { s: 'enregistrer', b: 'construire', enter: e.shiftKey ? 'deboguer' : 'lancer' }[k] || (!['', 'texte', 'fiche'].includes(E.mode) && document.activeElement.tagName !== 'INPUT' && { z: E.mode === 'studio' ? 's-defait' : 'defait', y: E.mode === 'studio' ? 's-refait' : 'refait' }[k]);
    if (b) { e.preventDefault(); $(b).click(); }
  });
  addEventListener('beforeunload', e => { if (E.neuf) e.preventDefault(); });
  const lm = localStorage.getItem('largeur-machine'); if (lm) princ.style.setProperty('--largeur-machine', lm + 'px');
  $('bascule-machine').onclick = () => plieMachine(princ.classList.contains('sans-machine'));
  let bordM = 0;
  $('coupe3').addEventListener('pointerdown', e => { bordM = $('machine').getBoundingClientRect().right; try { $('coupe3').setPointerCapture(e.pointerId); } catch { /* pointeur simulé */ } e.preventDefault(); });
  addEventListener('pointermove', e => { if (bordM) largeurMachine(bordM - e.clientX); });
  addEventListener('pointerup', () => { bordM = 0; });
  $('coupe3').addEventListener('keydown', e => { const d = { ArrowLeft: 24, ArrowRight: -24 }[e.key]; if (d) { e.preventDefault(); largeurMachine($('machine').getBoundingClientRect().width + d); } });
}
Code.branche({ marque: () => { marque(true); Debogue.change(); }, debogable: f => /^src\/.*\.(asm|inc|c|h|bas)$/.test(f), arrets: Debogue.arrets, lisArrets: Debogue.lisArrets, ici: Debogue.ici, valeur: Debogue.valeur, journal, surete, ouvre, verifie: (fichier, texte) => api(`projets/${E.projet}/verifier`, { method: 'POST', body: JSON.stringify({ fichier, texte }) }),
  textes: async () => Object.fromEntries(await Promise.all(E.liste.filter(f => /^src\//.test(f)).map(async f => [f, await api(url(f))]))),
  lspURI, lspFichier, lsp, lspDemande: (methode, params) => lsp(methode, params, true) });
Debogue.branche({ journal, surete, machine: plieMachine, ouvre: async f => { if (f !== E.fichier) await ouvre(f); } });
Studio.branche({ marque: () => marque(true), journal, surete });
Onglets.branche({ va: surete(vaOnglet), ferme: surete(fermeOnglet), cote: f => Apercu.montre(f), icone: f => f === Onglets.FICHE ? '☰' : GENRES.find(x => x[1].test(f))[3] });
Apercu.branche({ couleurs: () => E.couleurs, lisContenu: f => api(url(f)), jeux, icone: f => GENRES.find(x => x[1].test(f))[3] });
surete(async () => {
  const e = await api('etat');
  E.couleurs = e.couleurs; E.emulateur = e.emulateur; E.dossier = e.dossier; branche();
  journal(`SqForge ${e.version} ; projets dans ${e.dossier}`);
  await projets(localStorage.getItem('projet'));
})();
