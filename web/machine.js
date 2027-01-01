/* SPDX-License-Identifier: EUPL-1.2 */
/* Le Squale embarqué : écran, son, clavier, et de quoi l'arrêter. Le cœur est dans coeur.js, fait depuis outils/machine/machine.c. */
'use strict';
const Machine = (() => {
  const SHIFT = 0x20, CTRL = 0x40, LIBRE = 0, D = { LIGNE: 1, POINT: 2, ECRITURE: 4 };
  const SPECIALES = { Escape: 0x21, Enter: 0x27, Backspace: 0x16, Delete: 0x16, ArrowUp: 0x07, ArrowLeft: 0x57, ArrowRight: 0x67, ArrowDown: 0x77 }, PAVE = { Numpad8: 8, Numpad2: 4, Numpad4: 2, Numpad6: 1, Numpad0: 0x80 };
  let M = null, hote, ecran, dessin, trame, duree = 20, marche = false, boucle = 0, avant = 0, retard = 0, images = 0, bande = false, son = null, noeud = null;
  const appel = (nom, rend, types = [], args = []) => M.ccall(nom, rend, types, args);

  async function prete() {
    if (M) return;
    const c = await Coeur({ print() {}, printErr: t => console.warn(t) });
    if (!c._md_debut()) throw new Error('mémoire insuffisante pour la machine');
    M = c; duree = M._md_duree() / 1000;
  }
  /* ---------- clavier : on tape un caractère, la touche du Squale qui le donne s'enfonce, trois images au moins ---------- */
  const file = [], tenues = new Map(), lachee = new Array(128).fill(-9);
  let physique = 0, attente = 0, essais = 0, pave = 0;
  function mods() { let v = physique; for (const k of tenues.values()) if (k.mods !== null) v = k.mods; M._md_mods(v); }
  function leve(o, k) { tenues.delete(o); if (![...tenues.values()].some(x => x.t === k.t)) M._md_touche(k.t, 0); lachee[k.t] = images; }
  function clavier() {
    if (attente && attente-- > 1) return;
    while (file.length) {
      const e = file[0], k = tenues.get(e.o);
      if (e.type === 'mods') { M._md_mods(e.v); file.shift(); attente = 5; return; }
      if (!e.bas) {
        if (k && images - k.depuis < 3) return;
        if (k) { leve(e.o, k); mods(); }
        file.shift(); continue;
      }
      if (essais < 2 && M._md_verrou()) { essais++; file.unshift({ type: 'mods', v: SHIFT }, { type: 'mods', v: 0 }); continue; }
      const gene = [...tenues].filter(([, x]) => x.mods !== e.mods);      /* autre Shift ou Ctrl : relâcher d'abord */
      if (gene.length) { if (gene.some(([, x]) => images - x.depuis < 3)) return; for (const [o, x] of gene) leve(o, x); mods(); attente = 3; return; }
      if (images - lachee[e.t] < 3) return;
      tenues.set(e.o, { t: e.t, mods: e.mods, depuis: images }); M._md_touche(e.t, 1); mods(); file.shift();
    }
  }
  function lacheTout() { file.length = 0; physique = pave = 0; if (!M) return; for (const [o, k] of [...tenues]) leve(o, k); M._md_mods(0); M._md_manette(0, joue = 0); }
  function appuie(e) {
    if (!M || e.metaKey || /^(F\d+|Tab)$/.test(e.key) || (e.ctrlKey && /^(Enter|s|b)$/i.test(e.key))) return;      /* raccourcis de l'atelier */
    if (e.key === 'Shift') { physique |= SHIFT; if (!tenues.size) mods(); return; }
    if (PAVE[e.code]) { e.preventDefault(); pave |= PAVE[e.code]; return; }
    if (/^(Control|Alt|AltGraph)$/.test(e.key)) return;
    const ctrl = e.ctrlKey && !e.getModifierState('AltGraph');
    let t = SPECIALES[e.key], m = physique | (ctrl ? CTRL : 0);
    if (t === undefined && e.key.length === 1) { const c = M._md_cherche((ctrl ? e.key.toLowerCase() : e.key).charCodeAt(0)); if (c >= 0) { t = c & 0x7F; m = (c & 256 ? SHIFT : 0) | (ctrl ? CTRL : 0); } }
    if (t === undefined) return;
    e.preventDefault(); if (!e.repeat) file.push({ bas: true, o: e.code, t, mods: m });
  }
  function relache(e) {
    if (!M) return;
    if (e.key === 'Shift') { physique &= ~SHIFT; if (!tenues.size) mods(); }
    if (PAVE[e.code]) pave &= ~PAVE[e.code];
    file.push({ bas: false, o: e.code });
  }
  /* ---------- marche ---------- */
  async function ouvreSon() {
    if (son) { son.resume().catch(() => {}); return; }
    try {
      son = new AudioContext({ sampleRate: 44100 }); await son.audioWorklet.addModule('haut-parleur.js');
      noeud = new AudioWorkletNode(son, 'haut-parleur', { numberOfInputs: 0, outputChannelCount: [1] }); noeud.connect(son.destination);
    } catch { noeud = null; }
  }
  let joue = 0;
  function manettes() {                                            /* la première manette du PC, avec le pavé numérique */
    const g = navigator.getGamepads ? [...navigator.getGamepads()].find(p => p && p.connected) : null, b = n => g.buttons[n] && g.buttons[n].pressed;
    const v = pave | (g ? (g.axes[0] < -.4 || b(14) ? 2 : 0) | (g.axes[0] > .4 || b(15) ? 1 : 0) | (g.axes[1] < -.4 || b(12) ? 8 : 0) | (g.axes[1] > .4 || b(13) ? 4 : 0) | ([0, 1, 2, 3].some(b) ? 0x80 : 0) : 0);
    if (v !== joue) M._md_manette(0, joue = v);
  }
  /* une image ; vrai si la machine continue */
  function image() {
    clavier(); manettes();
    if (bande && images === 50) appel('md_tape', null, ['string'], ['e']);      /* commande « E » du moniteur : charge la cassette */
    const r = M._md_image();
    if (r < 0) { marche = false; lacheTout(); montre(); hote.arret(-r - 1); return false; }
    images++;
    const n = r & 65535;
    if (n && noeud && !(r & 65536)) { const p = M._md_son() >> 1; noeud.port.postMessage(M.HEAP16.slice(p, p + n)); }
    image.lit = !!(r & 65536);
    return true;
  }
  function montre() { const p = M._md_points(!marche); trame.data.set(M.HEAPU8.subarray(p, p + 262144)); dessin.putImageData(trame, 0, 0); }
  function tourne(t) {
    boucle = marche ? requestAnimationFrame(tourne) : 0;
    if (!marche) return;
    retard += Math.min(t - avant, 100); avant = t;
    let fait = false;
    while (marche && retard >= duree) {
      retard -= duree; fait = true;
      if (image() && image.lit) { const fin = performance.now() + 12; while (performance.now() < fin && image() && image.lit); retard = 0; }      /* cassette : au plus vite */
    }
    if (fait && marche) { montre(); hote.image(images); }
  }
  function repars(mode = LIBRE) { M._md_repars(mode); part(); }
  function part() { marche = true; if (son) son.resume().catch(() => {}); if (!boucle) { avant = performance.now(); retard = duree; boucle = requestAnimationFrame(tourne); } }
  let redemarre = () => {};
  function debute() { lacheTout(); essais = attente = images = 0; lachee.fill(-9); ouvreSon(); part(); }
  async function charge(nom, octets, { entree, basic }, pause, marques) {
    await prete(); coupe();
    const genre = { rom: 'c', wav: 't', imd: 'd' }[nom.split('.').pop()], f = '/programme.' + nom.split('.').pop();
    M.FS.writeFile(f, octets);
    M._md_oublie(7); M._md_basic(...(basic ? [basic.goline, basic.curl, basic.csp] : [0, 0, 0]));
    const recharge = () => appel('md_charge', 'number', ['number', 'string', 'number', 'number'], [genre.charCodeAt(0), f, entree, pause ? 1 : 0]);
    if (!recharge()) throw new Error(`${nom} : illisible par la machine`);
    redemarre = () => { if (genre === 'd') M._md_redemarre(entree, pause ? 1 : 0); else recharge(); debute(); };      /* la disquette reste comme elle est */
    bande = genre === 't'; marques(); debute();
  }
  function coupe() { marche = false; if (boucle) cancelAnimationFrame(boucle); boucle = 0; lacheTout(); if (son) son.suspend().catch(() => {}); }
  const registres = () => Object.fromEntries(['pc', 'a', 'b', 'x', 'y', 'u', 's', 'dp', 'cc', 'touchee', 'actif', 'cycle', 'ligne'].map((n, i) => [n, M._md_registre(i)]));
  const memoire = () => { const p = M._md_memoire(); return M.HEAPU8.slice(p, p + 65536); };
  const instruction = a => { const t = appel('md_desassemble', 'string', ['number'], [a]); return { n: +t[0], t: t.slice(1) }; };
  function branche(h, cv) {
    hote = h; ecran = cv; dessin = cv.getContext('2d', { alpha: false }); trame = dessin.createImageData(256, 256);
    cv.addEventListener('keydown', appuie); cv.addEventListener('keyup', relache); cv.addEventListener('blur', lacheTout);
  }
  return { D, branche, charge, redemarre: () => redemarre(), repars, coupe, registres, memoire, instruction, arrete: () => M._md_arrete(), oublie: q => M._md_oublie(q), marque: (a, q) => M._md_marque(a, q), marche: () => marche, images: () => images };
})();
