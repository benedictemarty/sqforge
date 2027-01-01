/* SPDX-License-Identifier: EUPL-1.2 */
/* Éditeurs de musiques et de bruitages. L'air est toujours dans S.air, au format de son.js ; piano et grille en sont deux vues. */
'use strict';
const Studio = (() => {
  const $ = id => document.getElementById(id), VOIES = ['#4dabf7', '#ffa94d', '#69db7c'], GOUT = 54, REGLE = 28;
  const GAMMES = { chromatique: null, majeure: [0, 2, 4, 5, 7, 9, 11], mineure: [0, 2, 3, 5, 7, 8, 10], 'mineure harmonique': [0, 2, 3, 5, 7, 8, 11], 'pentatonique majeure': [0, 2, 4, 7, 9], 'pentatonique mineure': [0, 3, 5, 7, 10], blues: [0, 3, 5, 6, 7, 10] };
  const ins = (nom, volumes, bruit = 0, seul = false, arpege = [0]) => ({ nom, volumes, bruit, seul, arpege }), pente = (a, b, n) => Array.from({ length: n }, (_, k) => Math.round(a + (b - a) * k / (n - 1)));
  const MODELES = { Piano: ins('piano', pente(14, 5, 16)), Basse: ins('basse', pente(13, 7, 9)), Orgue: ins('orgue', [11]), Nappe: ins('nappe', pente(2, 10, 20)), Cloche: ins('cloche', pente(15, 0, 40), 0, false, [0, 12]), Pincée: ins('pincee', pente(14, 0, 10)),
    'Accord majeur': ins('majeur', pente(12, 8, 12), 0, false, [0, 4, 7]), 'Accord mineur': ins('mineur', pente(12, 8, 12), 0, false, [0, 3, 7]),
    'Grosse caisse': ins('caisse', [15, 13, 10, 6, 3, 0], 31, false, [0]), 'Caisse claire': ins('claire', [14, 12, 9, 7, 4, 2, 0], 12, true), Charleston: ins('charley', [9, 5, 2, 0], 2, true) };
  /* places physiques des touches : deux octaves de piano, quelle que soit la disposition du clavier */
  const TOUCHES = {};
  'KeyZ KeyS KeyX KeyD KeyC KeyV KeyG KeyB KeyH KeyN KeyJ KeyM'.split(' ').forEach((c, i) => { TOUCHES[c] = i; });
  'KeyQ Digit2 KeyW Digit3 KeyE KeyR Digit5 KeyT Digit6 KeyY Digit7 KeyU KeyI Digit9 KeyO Digit0 KeyP'.split(' ').forEach((c, i) => { TOUCHES[c] = 12 + i; });
  const S = { mode: '', air: null, effets: null, n: 0, voix: 0, ins: '', vue: 'piano', curseur: 0, sel: null, saisie: { piano: false, grille: true }, longueur: 2, muet: [false, false, false], seule: -1, boucle: false, joue: false, place: -1, passe: [], futur: [] };
  let hote, ctx = null, fil = null, presse = null, geste = null;

  /* ---------- son ---------- */
  async function audio() {
    if (!ctx) {
      const c = new AudioContext();
      try {
        await c.audioWorklet.addModule('son.js');
        fil = new AudioWorkletNode(c, 'squale', { numberOfInputs: 0, outputChannelCount: [1] });
      } catch (e) { c.close(); throw new Error(`son indisponible : ${e.message}`); }
      fil.port.onmessage = ({ data }) => { S.place = data; if (S.joue && data < 0 && S.mode === 'musique') { S.joue = false; boutonJoue(); } if (data >= 0) suit(); dessine(); };
      fil.connect(c.destination); ctx = c;
    }
    if (ctx.state !== 'running') await ctx.resume();
  }
  const envoie = m => { if (fil) fil.port.postMessage(m); };
  const envoieMuet = () => envoie({ muet: S.muet.map((m, k) => S.seule >= 0 ? k !== S.seule : m) });
  const boutonJoue = () => { $('s-joue').textContent = S.joue ? 'Arrêter' : 'Écouter'; };
  async function joue() {
    if (S.mode === 'sons') { await audio(); envoie({ arrete: true, effet: S.effets[S.n] }); return; }
    if (S.joue) { arrete(); return; }
    await audio(); envoieMuet();
    const b = S.boucle && S.sel, d = b ? S.sel.d : Math.min(S.curseur, S.air.pas.length - 1);
    S.joue = true; boutonJoue();
    envoie({ lance: S.air, pas: d, debut: d, fin: b ? S.sel.f : null });
  }
  function arrete() { envoie({ arrete: true }); S.joue = false; S.place = -1; boutonJoue(); dessine(); }
  async function entend(n, v = S.voix) { await audio(); envoie({ note: [v, n, instrument()] }); }
  const tais = (v = S.voix) => envoie({ relache: v });

  /* ---------- état, annulation ---------- */
  const texte = () => S.mode === 'musique' ? Son.ecritMusique(S.air) : Son.ecritEffets(S.effets);
  const instrument = () => S.air.instruments.find(i => i.signe === S.ins) || S.air.instruments[0];
  function lit(t) {
    if (S.mode === 'musique') { S.air = Son.litMusique(t); S.ins = instrument().signe; S.curseur = Math.min(S.curseur, S.air.pas.length - 1); if (S.sel && S.sel.f > S.air.pas.length) S.sel = null; }
    else { S.effets = Son.litEffets(t); S.n = Math.min(S.n, S.effets.length - 1); }
  }
  function retiens(avant) { if (avant === texte()) return; S.passe.push(avant); if (S.passe.length > 200) S.passe.shift(); S.futur = []; suiteChange(); }
  function suiteChange() { hote.marque(); if (S.joue) envoie({ air: S.air }); montre(); }
  function change(f) { const avant = texte(); try { f(); } catch (e) { lit(avant); montre(); throw e; } retiens(avant); montre(); }
  function remonte(de, vers) { if (!de.length) return; vers.push(texte()); lit(de.pop()); suiteChange(); }
  function ouvre(mode, t, g) { Object.assign(S, { mode, n: 0, curseur: 0, sel: null, passe: [], futur: [], place: -1, joue: false }, g && g.etat); lit(t); if (g) $('s-zoom').value = g.zoom; }
  const garde = () => ({ etat: Object.fromEntries(['n', 'curseur', 'sel', 'voix', 'ins', 'vue', 'passe', 'futur'].map(k => [k, S[k]])), zoom: $('s-zoom').value, x: zone().scrollLeft, y: zone().scrollTop });
  function revient(g) { entree(); if (g) { zone().scrollLeft = g.x; zone().scrollTop = g.y; dessine(); } }
  function ferme() { if (S.mode) { envoie({ arrete: true }); S.joue = false; S.mode = ''; presse = null; geste = null; } }

  /* ---------- notes ---------- */
  const copie = pas => pas.map(p => p.slice());
  function allonge(n) {                                         /* une note tenue jusqu'à la fin garde sa durée */
    const p = S.air.pas, l = p.length;
    n = Math.min(Son.MAXPAS, n);
    if (n <= l) { p.length = n; if (S.air.reprise >= n) S.air.reprise = null; return; }
    const tenues = [0, 1, 2].filter(v => { const t = Son.notes(p, v); return t.length && t[t.length - 1].f === l; });
    while (p.length < n) p.push([null, null, null]);
    for (const v of tenues) p[l][v] = 'x';
  }
  function dansGamme(n) {
    const g = GAMMES[$('s-gamme').value], t = +$('s-tonique').value;
    if (!g) return n;
    for (let d = 0; d < 12; d++) for (const k of [n - d, n + d]) if (k >= 0 && k < Son.NOTES && g.includes((k - t + 120) % 12)) return k;
    return n;
  }
  const borne = (n, i = instrument()) => Math.max(0, Math.min(Son.NOTES - 1 - Math.max(...i.arpege), n));
  const choisie = (x, v) => S.sel && v >= S.sel.v && v <= S.sel.w && x.d >= S.sel.d && x.d < S.sel.f;
  function pourChoisies(f) {
    if (!S.sel) throw new Error('rien de choisi : tirer avec Maj sur les notes');
    change(() => { for (let k = S.sel.d; k < S.sel.f; k++) for (let v = S.sel.v; v <= S.sel.w; v++) { const c = S.air.pas[k][v]; if (c && c !== 'x') S.air.pas[k][v] = f(c); } });
  }
  const transpose = d => pourChoisies(c => ({ ...c, n: borne(c.n + d, S.air.instruments.find(i => i.signe === c.i)) }));
  let presse_papiers = null;
  function prend() { if (!S.sel) return false; presse_papiers = S.air.pas.slice(S.sel.d, S.sel.f).map(p => p.slice(S.sel.v, S.sel.w + 1)); return true; }
  function vide() { change(() => { for (let k = S.sel.d; k < S.sel.f; k++) for (let v = S.sel.v; v <= S.sel.w; v++) S.air.pas[k][v] = null; }); }
  function colle(ici = S.curseur) {
    const b = presse_papiers;
    if (!b) return;
    change(() => {
      if (ici + b.length > S.air.pas.length) allonge(ici + b.length);
      const v0 = Math.min(S.voix, 3 - b[0].length), fin = Math.min(Son.MAXPAS, ici + b.length);
      for (let k = ici; k < fin; k++) b[k - ici].forEach((c, v) => { S.air.pas[k][v0 + v] = c && c !== 'x' && !S.air.instruments.some(i => i.signe === c.i) ? { ...c, i: S.ins } : c; });
      S.sel = { d: ici, f: fin, v: v0, w: v0 + b[0].length - 1 }; S.curseur = Math.min(S.air.pas.length - 1, fin);
    });
    suit(S.curseur);
  }
  /* note venue d'un clavier : on l'entend ; en saisie, elle s'écrit */
  function frappe(n) {
    n = borne(n); entend(n).catch(e => hote.journal(e.message, true));
    if (!S.saisie[S.vue]) return;
    const direct = S.joue && S.place >= 0, k = direct ? S.place : S.curseur;
    change(() => { S.air.pas[k][S.voix] = { n, i: S.ins }; });
    if (!direct) avance(+$('s-saut').value);
  }
  function avance(d) { S.curseur = Math.max(0, Math.min(S.air.pas.length - 1, S.curseur + d)); suit(S.curseur); montre(); }

  /* ---------- tracé des notes ---------- */
  const zone = () => $('s-zone'), large = () => S.vue === 'piano' ? +$('s-zoom').value : 118, haut = () => S.vue === 'piano' ? 14 : 20;
  const colonnes = () => Math.min(Son.MAXPAS, S.air.pas.length + 32);
  function suit(k = S.place) {
    const z = zone();
    if (S.vue === 'piano') { const x = k * large(), l = z.clientWidth - GOUT; if (x < z.scrollLeft || x > z.scrollLeft + l - 2 * large()) z.scrollLeft = Math.max(0, x - l / 8); }
    else { const y = k * haut(), h = z.clientHeight - REGLE; if (y < z.scrollTop || y > z.scrollTop + h - 2 * haut()) z.scrollTop = Math.max(0, y - h / 3); }
  }
  let attente = 0;
  function dessine() { if (!attente) attente = requestAnimationFrame(() => { attente = 0; if (S.mode === 'musique' && S.air) (S.vue === 'piano' ? piano : grille)(toile()); }); }
  function etendue() { const e = $('s-etendue').style; e.width = (S.vue === 'piano' ? GOUT + colonnes() * large() : GOUT + 3 * large()) + 'px'; e.height = REGLE + (S.vue === 'piano' ? Son.NOTES : S.air.pas.length) * haut() + 'px'; }
  function toile() {
    const z = zone(), c = $('s-notes'), d = devicePixelRatio || 1, l = z.clientWidth, h = z.clientHeight;
    etendue();
    if (c.width !== Math.round(l * d) || c.height !== Math.round(h * d)) { c.width = Math.round(l * d); c.height = Math.round(h * d); c.style.width = l + 'px'; c.style.height = h + 'px'; }
    const g = c.getContext('2d'); g.setTransform(d, 0, 0, d, 0, 0); g.clearRect(0, 0, l, h); g.font = '11px system-ui, sans-serif'; g.textBaseline = 'middle';
    return g;
  }
  function piano(g) {
    const z = zone(), w = large(), h = haut(), L = z.clientWidth, H = z.clientHeight, sx = z.scrollLeft, sy = z.scrollTop, X = k => GOUT + k * w - sx, Y = n => REGLE + (Son.NOTES - 1 - n) * h - sy;
    const gamme = GAMMES[$('s-gamme').value], t = +$('s-tonique').value, l = S.air.pas.length;
    for (let n = 0; n < Son.NOTES; n++) {
      const y = Y(n), noire = [1, 3, 6, 8, 10].includes(n % 12), hors = gamme ? !gamme.includes((n - t + 120) % 12) : noire;
      if (y < REGLE - h || y > H) continue;
      g.fillStyle = hors ? '#0f131a' : '#1a202a'; g.fillRect(GOUT, y, L, h - 1);
    }
    for (let k = Math.floor(sx / w); k <= colonnes() && X(k) < L; k++) { g.fillStyle = k % 16 === 0 ? '#5a6b85' : k % 4 === 0 ? '#344052' : '#222936'; if (k % 4 === 0 || w >= 9) g.fillRect(X(k), REGLE, 1, H); }
    if (S.sel) { g.fillStyle = '#ffd43b22'; g.fillRect(X(S.sel.d), REGLE, (S.sel.f - S.sel.d) * w, H); }
    g.fillStyle = '#000000a0'; g.fillRect(Math.max(GOUT, X(l)), REGLE, L, H);
    for (const v of [0, 1, 2].filter(v => v !== S.voix).concat(S.voix)) for (const x of Son.notes(S.air.pas, v)) {
      const a = X(x.d), b = X(x.f), y = Y(x.n);
      if (b < GOUT || a > L || y < REGLE - h || y > H) continue;
      g.globalAlpha = v === S.voix ? 1 : .4; g.fillStyle = VOIES[v]; g.fillRect(a + 1, y, Math.max(3, b - a - 1), h - 1);
      if (choisie(x, v)) { g.strokeStyle = '#fff'; g.lineWidth = 2; g.strokeRect(a + 2, y + 1, Math.max(2, b - a - 3), h - 3); }
      if (b - a > 26 && v === S.voix) { g.fillStyle = '#0b0e13'; g.fillText(`${x.i} ${Son.nomNote(x.n)}`, a + 5, y + h / 2, b - a - 8); }
      g.globalAlpha = 1;
    }
    g.fillStyle = '#ffffff90'; g.fillRect(X(S.curseur), REGLE, 1, H);
    if (S.place >= 0) { g.fillStyle = '#ffd43b'; g.fillRect(X(S.place), REGLE, 2, H); }
    g.fillStyle = '#0b0e13'; g.fillRect(0, 0, GOUT, H);
    for (let n = 0; n < Son.NOTES; n++) {
      const y = Y(n), noire = [1, 3, 6, 8, 10].includes(n % 12);
      if (y < REGLE - h || y > H) continue;
      g.fillStyle = noire ? '#20262f' : '#dfe4ea'; g.fillRect(0, y, noire ? 34 : GOUT - 2, h - 1);
      if (n % 12 === 0) { g.fillStyle = '#14181f'; g.fillText(Son.nomNote(n), 24, y + h / 2); }
    }
    g.fillStyle = '#1c222c'; g.fillRect(0, 0, L, REGLE);
    for (let k = Math.floor(sx / w); k < colonnes() && X(k) < L; k++) if (k % (w < 12 ? 16 : 4) === 0 && X(k) >= GOUT - 2) { g.fillStyle = k % 16 ? '#7b8798' : '#e6eaf0'; g.fillText(String(k), X(k) + 3, 9); }
    drapeau(g, X(l), '#ff8787', 'fin'); if (S.air.reprise !== null) drapeau(g, X(S.air.reprise), '#ffd43b', '↻');
    g.fillStyle = '#1c222c'; g.fillRect(0, 0, GOUT, REGLE);
  }
  function drapeau(g, x, c, t) { if (x < GOUT - 1) return; g.fillStyle = c; g.fillRect(x, 0, 2, REGLE); g.fillRect(x, REGLE - 11, t === 'fin' ? 20 : 15, 11); g.fillStyle = '#14181f'; g.fillText(t, x + 4, REGLE - 5); }
  function grille(g) {
    const z = zone(), w = large(), h = haut(), L = z.clientWidth, H = z.clientHeight, sy = z.scrollTop, Y = k => REGLE + k * h - sy, X = v => GOUT + v * w - z.scrollLeft;
    g.font = '13px ui-monospace, monospace';
    for (let k = Math.floor(sy / h); k < S.air.pas.length && Y(k) < H; k++) {
      g.fillStyle = k % 16 === 0 ? '#2a3342' : k % 4 === 0 ? '#1d2430' : '#12161d'; g.fillRect(0, Y(k), L, h - 1);
      if (k === S.place) { g.fillStyle = '#ffd43b40'; g.fillRect(0, Y(k), GOUT + 3 * w, h - 1); }
      g.fillStyle = k === S.air.reprise ? '#ffd43b' : '#7b8798'; g.fillText((k === S.air.reprise ? '↻ ' : '') + k, 6, Y(k) + h / 2);
      for (let v = 0; v < 3; v++) {
        const c = S.air.pas[k][v];
        if (S.sel && k >= S.sel.d && k < S.sel.f && v >= S.sel.v && v <= S.sel.w) { g.fillStyle = '#ffd43b30'; g.fillRect(X(v), Y(k), w - 4, h - 1); }
        if (k === S.curseur && v === S.voix) { g.strokeStyle = '#fff'; g.strokeRect(X(v) + .5, Y(k) + .5, w - 5, h - 2); }
        g.fillStyle = c ? VOIES[v] : '#465264'; g.fillText(c === null ? '·  ·  ·' : c === 'x' ? '═ ═ ═' : `${Son.nomNote(c.n).padEnd(6)} ${c.i}`, X(v) + 10, Y(k) + h / 2);
      }
    }
    g.fillStyle = '#1c222c'; g.fillRect(0, 0, L, REGLE);
    for (let v = 0; v < 3; v++) { g.fillStyle = VOIES[v]; g.fillText(`Voie ${v + 1}`, X(v) + 10, REGLE / 2); }
  }

  /* ---------- souris sur les notes ---------- */
  function ou(e) {
    const r = $('s-notes').getBoundingClientRect(), x = e.clientX - r.left, y = e.clientY - r.top, z = zone();
    if (S.vue === 'piano') { const c = (x - GOUT + z.scrollLeft) / large(); return { x, y, c, k: Math.max(0, Math.min(Son.MAXPAS - 1, Math.floor(c))), n: Math.max(0, Math.min(Son.NOTES - 1, Son.NOTES - 1 - Math.floor((y - REGLE + z.scrollTop) / haut()))) }; }
    return { x, y, k: Math.max(0, Math.min(S.air.pas.length - 1, Math.floor((y - REGLE + z.scrollTop) / haut()))), v: Math.max(0, Math.min(2, Math.floor((x - GOUT + z.scrollLeft) / large()))) };
  }
  function sous(p) {                                              /* note sous la souris : la voie active d'abord */
    for (const v of [S.voix, 0, 1, 2]) { const x = Son.notes(S.air.pas, v).find(x => x.n === p.n && p.k >= x.d && p.k < x.f); if (x) return { ...x, v }; }
    return null;
  }
  function choisit(a, b, v, w) { S.sel = { d: Math.min(a, b), f: Math.min(S.air.pas.length, Math.max(a, b) + 1), v: Math.min(v, w), w: Math.max(v, w) }; if (S.sel.f <= S.sel.d) S.sel = null; }
  function pose(p, sonne) {                                       /* refait le geste depuis l'état d'avant */
    const g = geste, x = { ...g.note };
    S.air.pas = copie(g.base); S.air.reprise = g.reprise;
    if (g.genre === 'bouge') { const t = x.f - x.d; x.d = Math.max(0, Math.min(Son.MAXPAS - t, g.note.d + p.k - g.k)); x.f = x.d + t; x.n = p.n === g.n ? g.note.n : borne(dansGamme(p.n), S.air.instruments.find(i => i.signe === x.i)); }
    else x.f = Math.max(x.d + 1, Math.min(Son.MAXPAS, Math.round(p.c + (g.genre === 'cree' ? .5 : 0))));
    if (g.genre === 'cree' && !g.tire) x.f = Math.min(Son.MAXPAS, x.d + S.longueur);
    if (x.f > S.air.pas.length) allonge(Math.min(Son.MAXPAS, Math.ceil(x.f / 16) * 16));
    Son.ajouteNote(S.air.pas, S.voix, x, g.genre === 'cree' ? null : g.note.d);
    if (sonne && g.dit !== x.n) { entend(x.n).catch(e => hote.journal(e.message, true)); g.dit = x.n; }
    S.curseur = x.d; g.fin = x;
  }
  function appuie(e) {
    const p = ou(e), droit = e.button === 2;
    if (e.button > 2 || e.button === 1) return;
    e.preventDefault(); zone().focus({ preventScroll: true });
    try { $('s-notes').setPointerCapture(e.pointerId); } catch { /* pointeur simulé */ }
    if (S.vue === 'grille') {
      if (p.y < REGLE || p.x < GOUT) { if (p.x < GOUT && p.y >= REGLE) { S.curseur = p.k; S.sel = null; } montre(); return; }
      if (droit) { change(() => { S.air.pas[p.k][p.v] = null; }); return; }
      S.voix = p.v; S.curseur = p.k; S.sel = null; geste = { genre: 'choix', k: p.k, v: p.v }; montre(); return;
    }
    if (p.x < GOUT) { if (p.y >= REGLE) { geste = { genre: 'clavier' }; entend(borne(p.n)).catch(x => hote.journal(x.message, true)); } return; }
    const dedans = Math.min(p.k, S.air.pas.length - 1);
    if (p.y < REGLE || e.shiftKey) { S.curseur = dedans; S.sel = null; geste = { genre: 'choix', k: dedans, v: p.y < REGLE ? 0 : S.voix, w: p.y < REGLE ? 2 : S.voix }; montre(); return; }
    const x = sous(p);
    if (droit) { if (x) change(() => { S.voix = x.v; Son.metNotes(S.air.pas, x.v, Son.notes(S.air.pas, x.v).filter(y => y.d !== x.d)); }); else { S.sel = null; montre(); } return; }
    S.sel = null;
    const avant = texte();
    if (x) { S.voix = x.v; S.ins = x.i; geste = { genre: (x.f - p.c) * large() < Math.min(8, (x.f - x.d) * large() / 3) ? 'etire' : 'bouge', note: { d: x.d, f: x.f, n: x.n, i: x.i }, k: p.k, n: p.n }; }
    else geste = { genre: 'cree', note: { d: p.k, f: p.k + 1, n: borne(dansGamme(p.n)), i: S.ins }, k: p.k, n: p.n };
    Object.assign(geste, { avant, base: copie(S.air.pas), reprise: S.air.reprise });
    if (x) { entend(x.n).catch(y => hote.journal(y.message, true)); geste.dit = x.n; geste.fin = geste.note; } else pose(p, true);
    montre();
  }
  function glisse(e) {
    const p = ou(e), g = geste;
    if (!g) { if (S.vue === 'piano' && p.x > GOUT && p.y > REGLE) { const x = sous(p); $('s-notes').style.cursor = !x ? 'crosshair' : (x.f - p.c) * large() < Math.min(8, (x.f - x.d) * large() / 3) ? 'ew-resize' : 'grab'; dit(`pas ${p.k}, ${Son.nomNote(p.n)}` + (x ? ` ; voie ${x.v + 1}, ${x.i}, ${x.f - x.d} pas` : '')); } else $('s-notes').style.cursor = 'default'; return; }
    if (g.genre === 'clavier') return;
    if (g.genre === 'choix') { if (S.vue === 'grille') choisit(g.k, p.k, g.v, p.v); else choisit(g.k, Math.min(p.k, S.air.pas.length - 1), g.v, g.w); dessine(); return; }
    if (p.k !== g.k) g.tire = true;
    pose(p, g.genre === 'bouge'); dit(`pas ${g.fin.d}, ${Son.nomNote(g.fin.n)}, ${g.fin.f - g.fin.d} pas`); dessine();
  }
  function lache(annule) {
    const g = geste; geste = null;
    if (!g) return;
    tais();
    if (!g.base) { montre(); return; }
    if (annule) { lit(g.avant); montre(); return; }
    S.longueur = g.fin.f - g.fin.d; retiens(g.avant); montre();
  }
  const dit = t => { $('s-info').textContent = t; };

  /* ---------- courbes : volumes, arpèges, bruitages ---------- */
  /* d : { n() longueur, max() colonnes, v(k) de 0 à 1, met(k, y de 0 à 1), long(n), dit(k), c couleur, crans } ; bouton droit : coupe ici */
  function courbe(id, d) {
    const c = $(id);
    let avant = null, dernier = null, ici = 0;
    const vues = () => Math.min(d.max(), Math.max(16, d.n() + Math.max(2, Math.ceil(d.n() / 8))));
    let figees = 0;
    c.trace = () => {
      const r = devicePixelRatio || 1, l = c.clientWidth, h = c.clientHeight;
      if (!l || !h) return;
      c.width = Math.round(l * r); c.height = Math.round(h * r);
      const g = c.getContext('2d'), w = l / (figees || vues()), n = d.n(); g.scale(r, r);
      for (let k = 0; k < n; k++) { const y = Math.max(2, d.v(k) * (h - 4)); g.fillStyle = k % 2 ? d.c : d.c + 'cc'; g.fillRect(k * w, h - y, Math.max(1, w - 1), y); }
      if (document.activeElement === c) { g.strokeStyle = '#fff'; g.strokeRect(ici * w + .5, .5, Math.max(2, w - 1), h - 1); }
    };
    const place = e => { const r = c.getBoundingClientRect(); return [Math.max(0, Math.min((figees || vues()) - 1, Math.floor((e.clientX - r.left) / r.width * (figees || vues())))), Math.max(0, Math.min(1, 1 - (e.clientY - r.top - 2) / (r.height - 4)))]; };
    const peint = e => {
      const [k, y] = place(e), [a, b] = dernier || [k, y], p = Math.abs(k - a);
      for (let j = 0; j <= p; j++) { const x = a + Math.sign(k - a) * j; if (x >= d.n()) d.long(x + 1); d.met(x, p ? b + (y - b) * j / p : y); }
      dernier = [k, y]; ici = k; dit(d.dit(k)); c.trace();
    };
    c.addEventListener('pointerdown', e => {
      e.preventDefault(); c.focus({ preventScroll: true });
      const k = place(e)[0];
      if (e.button === 2) { change(() => d.long(Math.max(1, k))); return; }
      if (e.button) return;
      try { c.setPointerCapture(e.pointerId); } catch { /* pointeur simulé */ }
      avant = texte(); figees = vues(); dernier = null; peint(e);
    });
    c.addEventListener('pointermove', e => { if (avant) peint(e); });
    const fin = e => { if (!avant) return; const a = avant; avant = null; figees = 0; if (e.type === 'pointercancel') lit(a); else retiens(a); montre(); if (S.mode === 'sons') joue().catch(x => hote.journal(x.message, true)); };
    c.addEventListener('pointerup', fin); c.addEventListener('pointercancel', fin); c.addEventListener('contextmenu', e => e.preventDefault());
    c.addEventListener('focus', () => c.trace()); c.addEventListener('blur', () => c.trace());
    c.addEventListener('keydown', e => {                          /* mêmes réglages sans souris */
      if (e.ctrlKey || e.metaKey || e.altKey) return;
      const k = e.key, dy = { ArrowUp: 1, ArrowDown: -1 }[k], dx = { ArrowLeft: -1, ArrowRight: 1 }[k];
      if (dx) ici = Math.max(0, Math.min(d.max() - 1, ici + dx));
      else if (dy) change(() => { if (ici >= d.n()) d.long(ici + 1); d.met(ici, Math.max(0, Math.min(1, d.v(ici) + dy / d.crans))); });
      else if (k === 'Delete' || k === 'Backspace') change(() => d.long(Math.max(1, ici)));
      else return;
      e.preventDefault(); e.stopPropagation(); if (ici < d.n()) dit(d.dit(ici)); c.trace();
    });
  }
  const etend = (l, n, neuf) => { while (l.length < n) l.push(neuf(l[l.length - 1])); l.length = n; };
  const effet = () => S.effets[S.n].b, GRAVE = Son.periode(0);
  const ton = p => p ? Math.max(.01, Math.min(1, Math.log2(GRAVE / p) / 8)) : 0;
  function courbes() {
    courbe('s-volume', { n: () => instrument().volumes.length, max: () => 64, crans: 15, c: '#4dabf7', v: k => (instrument().volumes[k] ?? 0) / 15, met: (k, y) => { instrument().volumes[k] = Math.round(y * 15); }, long: n => etend(instrument().volumes, n, x => x), dit: k => `battement ${k} : volume ${instrument().volumes[k]}` });
    courbe('s-arpege', { n: () => instrument().arpege.length, max: () => 16, crans: 24, c: '#ffa94d', v: k => (instrument().arpege[k] ?? 0) / 24, long: n => etend(instrument().arpege, n, () => 0), dit: k => `battement ${k} : ${instrument().arpege[k]} demi-tons`,
      met: (k, y) => { const i = instrument(), h = Math.max(0, ...S.air.pas.flat().filter(c => c && c.i === i.signe).map(c => c.n)); i.arpege[k] = Math.min(Son.NOTES - 1 - h, Math.round(y * 24)); } });
    const e = (id, c, crans, v, met, d) => courbe(id, { n: () => effet().length, max: () => 255, crans, c, v: k => effet()[k] ? v(effet()[k]) : 0, met: (k, y) => met(effet()[k], y), long: n => etend(effet(), n, x => [...x]), dit: k => `battement ${k} : ${d(effet()[k])}` });
    e('s-hauteur', '#4dabf7', 96, b => ton(b[0]), (b, y) => { b[0] = y < .01 ? 0 : Math.max(1, Math.round(GRAVE / 2 ** (y * 8))); }, b => b[0] ? `période ${b[0]}, ${Math.round(109375 / b[0])} Hz` : 'pas de note');
    e('s-evolume', '#ffa94d', 15, b => b[1] / 15, (b, y) => { b[1] = Math.round(y * 15); }, b => `volume ${b[1]}`);
    e('s-ebruit', '#69db7c', 31, b => b[2] / 31, (b, y) => { b[2] = Math.round(y * 31); }, b => b[2] ? `bruit ${b[2]}` : 'pas de bruit');
  }

  /* ---------- affichage ---------- */
  function montre() {
    if (!S.mode) return;
    for (const x of document.querySelectorAll('#studio [data-pour]')) x.hidden = x.dataset.pour !== S.mode;
    $('s-defait').disabled = !S.passe.length; $('s-refait').disabled = !S.futur.length; boutonJoue();
    if (S.mode === 'musique') {
      const a = S.air, i = instrument();
      $('s-nom').value = a.nom; $('s-tempo').value = a.tempo; $('s-long').value = a.pas.length; $('s-bpm').textContent = `${Math.round(750 / a.tempo)} noires par minute`;
      $('s-ins').replaceChildren(...a.instruments.map(x => new Option(`${x.signe} ${x.nom}`, x.signe))); $('s-ins').value = i.signe;
      $('s-insnom').value = i.nom; $('s-bruit').value = i.bruit; $('s-seul').checked = i.seul; $('s-seul').disabled = !i.bruit; $('s-donne').disabled = !S.sel;
      for (const b of document.querySelectorAll('[data-vue]')) b.setAttribute('aria-pressed', b.dataset.vue === S.vue);
      for (const b of document.querySelectorAll('[data-voie]')) b.setAttribute('aria-pressed', +b.dataset.voie === S.voix);
      for (const b of document.querySelectorAll('[data-muet]')) b.setAttribute('aria-pressed', S.muet[+b.dataset.muet]);
      for (const b of document.querySelectorAll('[data-seule]')) b.setAttribute('aria-pressed', S.seule === +b.dataset.seule);
      $('s-saisie').setAttribute('aria-pressed', S.saisie[S.vue]); $('s-boucle').setAttribute('aria-pressed', S.boucle); $('s-reprise').setAttribute('aria-pressed', a.reprise === S.curseur);
      const c = a.pas[S.curseur][S.voix];
      dit(`Curseur : pas ${S.curseur}, voie ${S.voix + 1}, ${c === null ? 'rien' : c === 'x' ? 'coupure' : Son.nomNote(c.n) + ' ' + c.i}` + (S.sel ? ` ; choisis : pas ${S.sel.d} à ${S.sel.f - 1}` : ''));
      $('s-volume').trace(); $('s-arpege').trace(); dessine();
    } else {
      $('s-effet').replaceChildren(...S.effets.map((e, k) => new Option(e.nom, k))); $('s-effet').value = S.n; $('s-nom').value = S.effets[S.n].nom;
      dit(`${effet().length} battements, ${(effet().length / 50).toFixed(2).replace('.', ',')} s, ${effet().length * 3 + 1} octets`);
      for (const k of ['s-hauteur', 's-evolume', 's-ebruit']) $(k).trace();
    }
  }
  function entree() { montre(); if (S.mode === 'musique') { etendue(); const n = Son.notes(S.air.pas, 0).concat(Son.notes(S.air.pas, 1)).map(x => x.n), m = n.length ? (Math.max(...n) + Math.min(...n)) / 2 : 40; if (S.vue === 'piano') zone().scrollTop = Math.max(0, (Son.NOTES - m) * haut() - zone().clientHeight / 2); dessine(); } }

  /* ---------- clavier ---------- */
  function touche(e) {
    if (!S.mode || $('studio').hidden || $('dialogue').open) return;
    const t = e.target, champ = /^(INPUT|SELECT|TEXTAREA)$/.test(t.tagName), ctrl = e.ctrlKey || e.metaKey, k = e.key;
    if (champ || (t.tagName === 'BUTTON' && (k === ' ' || k === 'Enter'))) return;
    const fait = f => { e.preventDefault(); hote.surete(async () => f())(); };
    if (k === ' ') return e.repeat ? e.preventDefault() : fait(joue);
    if (S.mode !== 'musique' || geste) return;
    if (ctrl) {
      const l = k.toLowerCase();
      if (l === 'c' && S.sel) fait(prend); else if (l === 'x' && S.sel) fait(() => { prend(); vide(); }); else if (l === 'v') fait(() => colle());
      else if (l === 'd' && S.sel) fait(() => { prend(); const v = S.voix; S.voix = S.sel.v; colle(S.sel.f); S.voix = v; montre(); });
      else if (l === 'a') fait(() => { S.sel = { d: 0, f: S.air.pas.length, v: 0, w: 2 }; montre(); });
      return;
    }
    if (e.altKey) return;
    if (k === 'Escape') return fait(() => { S.sel = null; if (S.joue) arrete(); montre(); });
    if (k === 'Delete' || k === 'Backspace') return fait(() => { if (S.sel) vide(); else { change(() => { S.air.pas[S.curseur][S.voix] = null; }); if (S.vue === 'grille') avance(k === 'Delete' ? +$('s-saut').value : -1); } });
    const pas = S.vue === 'grille' ? { ArrowUp: -1, ArrowDown: 1, PageUp: -16, PageDown: 16 }[k] : { ArrowLeft: -1, ArrowRight: 1, PageUp: -16, PageDown: 16 }[k];
    const debout = { ArrowUp: 1, ArrowDown: -1 }[k];
    if (S.sel && debout && (S.vue === 'piano' || e.shiftKey === false)) return fait(() => transpose(debout * (e.shiftKey ? 12 : 1)));
    if (pas && e.shiftKey) return fait(() => { const a = S.sel && S.ancre !== undefined ? S.ancre : S.ancre = S.curseur; S.curseur = Math.max(0, Math.min(S.air.pas.length - 1, S.curseur + pas)); choisit(a, S.curseur, S.sel ? S.sel.v : S.voix, S.sel ? S.sel.w : S.voix); suit(S.curseur); montre(); });
    if (pas) return fait(() => { S.sel = null; avance(pas); });
    if (k === 'Home' || k === 'End') return fait(() => { S.sel = null; avance(k === 'Home' ? -Son.MAXPAS : Son.MAXPAS); });
    if (S.vue === 'grille' && (k === 'ArrowLeft' || k === 'ArrowRight')) return fait(() => { S.sel = null; S.voix = Math.max(0, Math.min(2, S.voix + (k === 'ArrowLeft' ? -1 : 1))); montre(); });
    if (e.code === 'Digit1' && !e.shiftKey && S.saisie[S.vue]) return fait(() => { change(() => { S.air.pas[S.curseur][S.voix] = 'x'; }); avance(+$('s-saut').value); });
    if (TOUCHES[e.code] !== undefined) { e.preventDefault(); if (!e.repeat) { presse = e.code; hote.surete(async () => frappe((+$('s-octave').value - 1) * 12 + TOUCHES[e.code]))(); } }
  }

  /* ---------- commandes ---------- */
  const entier = (id, min, max, nom) => { const v = +$(id).value; if (!Number.isInteger(v) || v < min || v > max) { montre(); throw new Error(`${nom} : de ${min} à ${max}`); } return v; };
  const nomme = (id, pris) => { const n = $(id).value.trim(); if (!/^[A-Za-z][A-Za-z0-9_]{0,23}$/.test(n)) { montre(); throw new Error('nom : une lettre, puis lettres, chiffres ou _, 24 au plus'); } if (pris.includes(n)) { montre(); throw new Error(`« ${n} » existe déjà`); } return n; };
  const libre = (base, pris) => { let n = base, k = 2; while (pris.includes(n)) n = base + k++; return n; };
  function ajouteInstrument(m) {
    const l = S.air.instruments, signe = [...m.nom[0].toUpperCase() + 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'].find(c => !l.some(i => i.signe === c));
    if (l.length >= 60 || !signe) throw new Error('soixante instruments au plus');
    change(() => { l.push({ ...m, signe, nom: libre(m.nom.replace(/\d+$/, ''), l.map(i => i.nom)), volumes: [...m.volumes], arpege: [...m.arpege] }); S.ins = signe; });
  }
  function telecharge(octets, nom) { const a = document.createElement('a'), u = URL.createObjectURL(new Blob([octets], { type: 'audio/wav' })); a.href = u; a.download = nom; a.click(); setTimeout(() => URL.revokeObjectURL(u), 10000); }
  function branche(h) {
    hote = h;
    const clic = (id, f) => { $(id).onclick = h.surete(async () => f()); }, regle = (id, f) => { $(id).onchange = h.surete(async () => f()); };
    $('s-tonique').replaceChildren(...'do do♯ ré ré♯ mi fa fa♯ sol sol♯ la la♯ si'.split(' ').map((n, k) => new Option(n, k)));
    $('s-gamme').replaceChildren(...Object.keys(GAMMES).map(n => new Option(n, n)));
    $('s-modele').replaceChildren(new Option('Ajouter…', ''), ...Object.keys(MODELES).map(n => new Option(n, n)));
    const bouton = (texte, titre, donnee, v, f) => { const b = document.createElement('button'); b.textContent = texte; b.title = titre; b.setAttribute('aria-label', titre); b.dataset[donnee] = v; b.onclick = f; return b; };
    for (let v = 0; v < 3; v++) {
      const b = bouton(`Voie ${v + 1}`, `Écrire dans la voie ${v + 1}`, 'voie', v, () => { S.voix = v; S.sel = null; montre(); }); b.style.borderLeftColor = VOIES[v];
      $('s-voies').append(b, bouton('M', `Couper la voie ${v + 1}`, 'muet', v, () => { S.muet[v] = !S.muet[v]; envoieMuet(); montre(); }), bouton('S', `N'écouter que la voie ${v + 1}`, 'seule', v, () => { S.seule = S.seule === v ? -1 : v; envoieMuet(); montre(); }));
    }
    for (const n of Object.keys(Son.MODELES)) $('s-tirages').append(bouton(n[0].toUpperCase() + n.slice(1), `Tirer un bruitage : ${n}`, 'tirage', n, h.surete(async () => { change(() => { S.effets[S.n].b = Son.MODELES[n](Math.random); }); await joue(); })));
    clic('s-varie', async () => { change(() => { S.effets[S.n].b = Son.varie(effet(), Math.random); }); await joue(); });
    clic('s-joue', joue); clic('s-defait', () => remonte(S.passe, S.futur)); clic('s-refait', () => remonte(S.futur, S.passe));
    for (const b of document.querySelectorAll('[data-vue]')) b.onclick = () => { S.vue = b.dataset.vue; zone().scrollTop = zone().scrollLeft = 0; entree(); suit(S.curseur); };
    regle('s-nom', () => { const n = nomme('s-nom', S.mode === 'sons' ? S.effets.filter((_, k) => k !== S.n).map(e => e.nom) : []); change(() => { (S.mode === 'sons' ? S.effets[S.n] : S.air).nom = n; }); });
    regle('s-tempo', () => { const v = entier('s-tempo', 1, 255, 'battements par pas'); change(() => { S.air.tempo = v; }); });
    regle('s-long', () => { const v = entier('s-long', 1, Son.MAXPAS, 'pas'); change(() => { allonge(v); S.curseur = Math.min(S.curseur, v - 1); S.sel = null; }); });
    regle('s-octave', () => entier('s-octave', 1, 7, 'octave')); regle('s-saut', () => entier('s-saut', 0, 16, 'avance')); regle('s-gamme', dessine); regle('s-tonique', dessine);
    clic('s-saisie', () => { S.saisie[S.vue] = !S.saisie[S.vue]; montre(); }); clic('s-boucle', () => { S.boucle = !S.boucle; montre(); });
    clic('s-reprise', () => change(() => { S.air.reprise = S.air.reprise === S.curseur ? null : S.curseur; }));
    $('s-zoom').oninput = () => { dessine(); };
    regle('s-ins', () => { S.ins = $('s-ins').value; montre(); });
    regle('s-insnom', () => { const n = nomme('s-insnom', S.air.instruments.filter(i => i !== instrument()).map(i => i.nom)); change(() => { instrument().nom = n; }); });
    regle('s-modele', () => { const m = MODELES[$('s-modele').value]; $('s-modele').value = ''; if (m) ajouteInstrument(m); });
    clic('s-insdouble', () => ajouteInstrument(instrument()));
    clic('s-insote', () => {
      const i = instrument(), n = S.air.pas.flat().filter(c => c && c.i === i.signe).length;
      if (S.air.instruments.length < 2) throw new Error('un air garde au moins un instrument');
      if (n) throw new Error(`« ${i.nom} » sert à ${n} notes : leur donner d'abord un autre instrument`);
      change(() => { S.air.instruments = S.air.instruments.filter(x => x !== i); S.ins = S.air.instruments[0].signe; });
    });
    regle('s-bruit', () => { const v = entier('s-bruit', 0, 31, 'bruit'); change(() => { const i = instrument(); i.bruit = v; if (!v) i.seul = false; }); });
    regle('s-seul', () => change(() => { instrument().seul = $('s-seul').checked; }));
    clic('s-donne', () => { const i = instrument(); pourChoisies(c => ({ n: borne(c.n, i), i: i.signe })); });
    regle('s-effet', () => { S.n = +$('s-effet').value; montre(); });
    const neuf = b => change(() => { S.effets.push({ nom: libre('effet', S.effets.map(e => e.nom)), b }); S.n = S.effets.length - 1; });
    clic('s-eneuf', () => neuf(Son.MODELES.saut(Math.random))); clic('s-edouble', () => neuf(effet().map(x => [...x])));
    clic('s-eote', () => { if (S.effets.length < 2) throw new Error('un fichier garde au moins un bruitage'); change(() => { S.effets.splice(S.n, 1); S.n = 0; }); });
    regle('s-midi', async () => {
      const f = $('s-midi').files[0]; $('s-midi').value = '';
      if (!f) return;
      const r = Son.litMidi(await f.arrayBuffer());
      change(() => {
        for (const i of Son.INSTRUMENTS) if (!S.air.instruments.some(x => x.signe === i.signe) && r.pas.flat().some(c => c && c.i === i.signe)) S.air.instruments.push({ ...i, volumes: [...i.volumes], arpege: [...i.arpege] });
        for (const c of r.pas.flat()) if (c && c !== 'x') c.n = borne(c.n, S.air.instruments.find(i => i.signe === c.i));
        Object.assign(S.air, { pas: r.pas, tempo: r.tempo, reprise: 0 }); S.curseur = 0; S.sel = null;
      });
      entree(); h.journal(`${f.name} : ${r.pas.length} pas` + (r.perdues ? ` ; ${r.perdues} notes laissées : le Squale n'a que trois voies` : ''));
    });
    clic('s-wav', () => {
      const a = S.mode === 'musique' ? S.air : null, e = S.mode === 'sons' ? S.effets[S.n] : null;
      telecharge(Son.wav(a ? Son.rend(a) : Son.rendEffet(e)), (a || e).nom + '.wav');
    });
    clic('s-clavier', async () => {
      if (!navigator.requestMIDIAccess) throw new Error('ce navigateur ne lit pas les claviers MIDI');
      const m = await navigator.requestMIDIAccess(), l = [...m.inputs.values()];
      for (const i of l) i.onmidimessage = ({ data: [o, n, v] }) => { if (S.mode !== 'musique') return; if (o >> 4 === 9 && v) h.surete(async () => frappe(n - 24))(); else if (o >> 4 === 8 || o >> 4 === 9) tais(); };
      if (!l.length) throw new Error('aucun clavier MIDI branché');
      h.journal(`clavier MIDI : ${l.map(i => i.name).join(', ')}`);
    });
    const c = $('s-notes');
    c.addEventListener('pointerdown', e => { try { appuie(e); } catch (x) { h.journal(x.message, true); } }); c.addEventListener('pointermove', glisse);
    c.addEventListener('pointerup', () => lache(false)); c.addEventListener('pointercancel', () => lache(true)); c.addEventListener('contextmenu', e => e.preventDefault());
    zone().addEventListener('scroll', dessine); new ResizeObserver(() => { if (S.mode) montre(); }).observe(zone()); new ResizeObserver(() => { if (S.mode === 'sons') montre(); }).observe($('s-hauteur'));
    /* après un clic sur un bouton, le clavier revient aux notes */
    $('studio').addEventListener('click', e => { if (e.detail && e.target.closest('button') && S.mode === 'musique') zone().focus({ preventScroll: true }); });
    addEventListener('keydown', touche); addEventListener('keyup', e => { if (presse === e.code) { presse = null; if (S.mode === 'musique') tais(); } });
    courbes();
  }
  const choisit_effet = nom => { if (S.mode === 'sons') S.n = Math.max(0, S.effets.findIndex(e => e.nom === nom)); };
  return { branche, ouvre, ferme, choisit: choisit_effet, texte, montre: revient, garde, etat: S };
})();
