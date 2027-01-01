/* SPDX-License-Identifier: EUPL-1.2 */
/* Débogueur : points d'arrêt du projet, pas à pas, variables, appels, registres et mémoire. La machine s'arrête par adresses ; les repères de la construction les relient aux lignes. */
'use strict';
const Debogue = (() => {
  const $ = id => document.getElementById(id), { hexa } = Valeurs, D = Machine.D;
  const LIBRE = 0, INSTRUCTION = 1, LIGNE = 2, LIGNE_ENTIERE = 3, SORTIE = 4, ECRITURE = 3;
  const S = { projet: '', points: {}, r: null, etat: 'eteinte', mem: null, avant: null, reg: null, regAvant: {}, ou: null, appels: [], surveille: new Set(), vidage: 0x1000, change: false, attente: 0 };
  let hote;

  /* ---------- points d'arrêt, retenus par projet ---------- */
  const cle = () => 'arrets:' + S.projet;
  function projet(nom) {
    eteint(); S.projet = nom;
    try { S.points = JSON.parse(localStorage.getItem(cle())) || {}; } catch { S.points = {}; }
  }
  const lisArrets = f => S.points[f] || [];
  function arrets(f, l, suit = false) {                           /* suit : les lignes ont bougé pendant la frappe */
    l = [...l].sort((a, b) => a - b);
    if (String(l) === String(lisArrets(f))) return;
    if (l.length) S.points[f] = l; else delete S.points[f];
    if (S.projet) localStorage.setItem(cle(), JSON.stringify(S.points));
    if (S.r && !suit) posePoints();
  }
  /* un point d'arrêt sans code va à la ligne suivante qui en a ; rend ceux qui n'en trouvent pas */
  function posePoints() {
    const perdus = [];
    Machine.oublie(D.POINT);
    for (const [f, l] of Object.entries(S.points)) for (const n of l) {
      const k = S.r.fichiers.indexOf(f), x = S.r.lignes.filter(x => x[1] === k && x[2] >= n).sort((a, b) => a[2] - b[2] || a[0] - b[0])[0];
      if (x) Machine.marque(x[0], D.POINT); else perdus.push(`${f}:${n}`);
    }
    return perdus;
  }
  function poseSurveille() {
    Machine.oublie(D.ECRITURE);
    for (const v of S.r.variables) if (S.surveille.has(v.n)) for (let i = 0; i < v.o; i++) Machine.marque(v.a + i, D.ECRITURE);
  }

  /* ---------- des adresses aux lignes ---------- */
  const fonction = a => S.r.fonctions.find(f => f.a <= a && a < f.f);
  function ligneDe(a) {
    let x = null;
    for (const l of S.r.lignes) { if (l[0] > a) break; x = l; }
    if (!x || x[0] !== a && !S.r.basic) { const f = fonction(a); if (!x || !f || x[0] < f.a) return null; }
    if (S.r.basic && x[0] !== a) return null;
    return { f: S.r.fichiers[x[1]], l: x[2] };
  }
  const mot = a => Valeurs.entier(S.mem, a, 2);
  /* retours de sous-programme encore dans la pile : un mot qui suit un appel vers une routine connue */
  function remonte() {
    const debuts = new Set(S.r.fonctions.map(f => f.a)), l = [{ pc: S.reg.pc, nom: fonction(S.reg.pc)?.n, ou: ligneDe(S.reg.pc) }];
    for (let s = S.reg.s, fin = Math.min(65534, s + 256); s < fin && l.length < 24; s++) {
      const w = mot(s), o3 = S.mem[w - 3 & 65535], o2 = S.mem[w - 2 & 65535], f = fonction(w);
      const but = o3 === 0xBD ? mot(w - 2 & 65535) : o3 === 0x17 ? w + mot(w - 2 & 65535) & 65535 : o2 === 0x8D ? w + (S.mem[w - 1 & 65535] << 24 >> 24) & 65535 : -1;
      if (!debuts.has(but) || !f && !ligneDe(w)) continue;
      l.push({ pc: w, nom: f?.n, ou: ligneDe(w - 1) }); s++;
    }
    return l;
  }

  /* ---------- affichage ---------- */
  function dit(t, arrete = false) { $('m-etat').textContent = t; $('m-etat').classList.toggle('arrete', arrete); }
  function boutons() {
    const a = S.etat === 'arret', m = S.etat === 'marche';
    $('m-marche').disabled = !a && !m; $('m-marche').textContent = m ? 'Pause' : 'Continuer'; $('m-coupe').disabled = $('m-redemarre').disabled = !a && !m;
    for (const b of ['m-ligne', 'm-entre', 'm-sort', 'm-instr']) $(b).disabled = !a;
    $('m-debogue').hidden = !a && !m;
    hote?.machine?.(a || m);                                       /* le panneau se replie quand la machine est éteinte */
  }
  function releve() { S.avant = S.mem; S.mem = Machine.memoire(); S.regAvant = S.reg || {}; S.reg = Machine.registres(); }
  const change = (a, n) => { if (S.avant) for (let i = 0; i < n; i++) if (S.avant[a + i & 65535] !== S.mem[a + i & 65535]) return true; return false; };
  function rang(v, a, suivable) {
    const t = document.createElement('tr'), b = document.createElement('button');
    for (const [x, c] of [[v.n, ''], [Valeurs.lit({ ...v, a }, S.mem), change(a, v.o) ? 'change' : ''], [v.t === 'octets' ? `${v.o} o` : v.t, 'genre']]) { const d = document.createElement('td'); d.textContent = x; d.className = c; t.append(d); }
    t.title = `${v.n} en ${hexa(a)}`;
    if (suivable) {
      const d = document.createElement('td'); b.textContent = 'surveiller'; b.title = `S'arrêter quand ${v.n} change`; b.setAttribute('aria-pressed', S.surveille.has(v.n));
      b.onclick = () => { if (!S.surveille.delete(v.n)) S.surveille.add(v.n); poseSurveille(); b.setAttribute('aria-pressed', S.surveille.has(v.n)); }; d.append(b); t.append(d);
    }
    return t;
  }
  function locales() {                                            /* U n'est en place qu'après l'entrée de la fonction */
    if (S.etat !== 'arret' || S.r.langage !== 'c') return null;
    const f = fonction(S.reg.pc), l = f && S.r.lignes.find(x => x[0] >= f.a);
    return f && f.l.length && l && S.reg.pc >= l[0] ? f : null;
  }
  const suivable = v => !/^tableau/.test(v.t) && v.o <= 1024;
  function variables() {
    const f = locales(), titre = t => { const r = document.createElement('tr'), h = document.createElement('th'); h.colSpan = 4; h.textContent = t; r.append(h); return r; };
    $('m-vars').replaceChildren(...(f ? [titre(`dans ${f.n}`), ...f.l.map(v => rang(v, S.reg.u + v.a & 65535)), titre('du programme')] : []), ...S.r.variables.map(v => rang(v, v.a, suivable(v))));
  }
  const nomme = a => { const f = fonction(a); return f ? f.n + (a > f.a ? ` + ${a - f.a}` : '') : hexa(a); };
  function code() {
    $('m-reg').replaceChildren(...['pc', 'a', 'b', 'x', 'y', 'u', 's', 'dp', 'cc'].map(n => {
      const e = document.createElement('span'), v = S.reg[n]; e.className = S.regAvant[n] !== undefined && S.regAvant[n] !== v ? 'change' : '';
      e.textContent = `${n.toUpperCase()} ${n === 'cc' ? [...'EFHINZVC'].map((c, i) => v & 128 >> i ? c : '·').join('') : hexa(v, /^(a|b|dp)$/.test(n) ? 2 : 4)}`; return e;
    }));
    const l = [`${nomme(S.reg.pc)} :`];
    for (let a = S.reg.pc, i = 0; i < 10; i++) { const o = Machine.instruction(a); l.push(`${i ? ' ' : '>'} ${hexa(a)}  ${Valeurs.octets(S.mem, a, o.n).padEnd(15)} ${o.t}`); a = a + o.n & 65535; }
    $('m-code').textContent = l.join('\n');
  }
  function pile() {
    $('m-appels').hidden = !!S.r.basic || S.etat !== 'arret';
    $('m-pile').replaceChildren(...S.appels.map(x => {
      const b = document.createElement('button'); b.textContent = `${x.nom || hexa(x.pc)}${x.ou ? `   ${x.ou.f.replace('src/', '')}:${x.ou.l}` : ''}`; b.disabled = !x.ou;
      b.onclick = hote.surete(async () => { await hote.ouvre(x.ou.f); Code.va(x.ou.l); }); return b;
    }));
  }
  function vidage() {
    const l = [];
    for (let i = 0; i < 16; i++) { const a = S.vidage + i * 8 & 65535; l.push(`${hexa(a)}  ${Valeurs.octets(S.mem, a, 8)}  ${Valeurs.lettres(S.mem, a, 8).slice(1, -1)}`); }
    $('m-vidage').textContent = l.join('\n');
  }
  function peint() { variables(); pile(); if ($('m-6809').open) code(); if ($('m-memoire').open) vidage(); }

  /* ---------- marche ---------- */
  async function arret(raison) {
    clearTimeout(S.attente); S.etat = 'arret'; releve();
    S.appels = S.r.basic ? [] : remonte();
    const la = S.r.basic ? ligneDe(S.reg.ligne) : S.appels.find(x => x.ou)?.ou;      /* dans une routine de la bibliothèque, on montre l'appel */
    S.ou = la || null;
    const v = raison === ECRITURE && S.r.variables.find(v => S.surveille.has(v.n) && v.a <= S.reg.touchee && S.reg.touchee < v.a + v.o), sur = la ? `${la.f.replace('src/', '')}:${la.l}` : hexa(S.reg.pc);
    dit({ 2: `Point d'arrêt, ${sur}`, 3: `${v ? v.n : hexa(S.reg.touchee)} a changé, ${sur}`, 4: `Instruction inconnue du 6809, ${sur}` }[raison] || `Arrêté, ${sur}`, true);
    boutons(); peint();
    const moi = S.ou;
    if (la) await hote.ouvre(la.f);
    if (S.ou === moi) Code.montreIci();
  }
  function repars(mode) {
    if (S.etat !== 'arret') return;
    S.etat = 'marche'; S.ou = null; if (mode === LIBRE) { dit(enMarche()); Code.marqueArrets(); $('ecran').focus({ preventScroll: true }); } boutons(); Machine.repars(mode);
  }
  const enMarche = () => 'En marche' + (S.change ? ' ; source modifié depuis le lancement' : '');
  function pause() {                                              /* à la prochaine ligne du programme ; sinon là où il en est */
    if (S.etat !== 'marche') return;
    Machine.repars(LIGNE); clearTimeout(S.attente); S.attente = setTimeout(() => { if (S.etat === 'marche') Machine.arrete(); }, 400);
  }
  function eteint() {
    clearTimeout(S.attente); Machine.coupe(); S.etat = 'eteinte'; S.r = S.mem = S.avant = S.reg = S.ou = null; S.surveille.clear(); dit('Machine éteinte');
    const e = $('ecran'); e.getContext('2d').clearRect(0, 0, 256, 256); boutons(); Code.marqueArrets();
  }
  async function lance(nom, octets, reperes, pas) {
    eteint(); S.change = false;
    let perdus = [];
    await Machine.charge(nom, octets, reperes, pas, () => {
      S.r = reperes; S.etat = 'marche';
      for (const l of reperes.lignes) Machine.marque(l[0], D.LIGNE);
      perdus = posePoints();
    });
    dit(enMarche()); boutons(); releve(); peint(); $('ecran').focus({ preventScroll: true });
    if (perdus.length) hote.journal(`Points d'arrêt sans code : ${perdus.join(', ')}`);
  }
  function redemarre() {
    if (S.etat === 'eteinte') return;
    clearTimeout(S.attente); S.etat = 'marche'; S.ou = null; Code.marqueArrets(); Machine.redemarre(); dit(enMarche()); boutons(); $('ecran').focus({ preventScroll: true });
  }
  /* valeur d'un nom du source, pour la bulle de l'éditeur */
  function valeur(nom) {
    if (S.etat !== 'arret') return '';
    const f = locales(), g = x => x.n === (S.r.basic ? nom.toUpperCase() : nom), l = f && f.l.find(g), v = l ? { ...l, a: S.reg.u + l.a & 65535 } : S.r.variables.find(g);
    return v ? `${v.n} = ${Valeurs.lit(v, S.mem)}` : '';
  }
  function adresse(t) {
    t = t.trim(); const h = /^(?:\$|0x)?([0-9a-f]{1,4})$/i.exec(t), v = S.r.variables.find(x => x.n.toUpperCase() === t.toUpperCase()), f = S.r.fonctions.find(x => x.n.toUpperCase() === t.toUpperCase());
    if (v) return v.a; if (f) return f.a;
    if (/^(pc|x|y|u|s)$/i.test(t)) return S.reg[t.toLowerCase()];
    if (!h) throw new Error(`« ${t} » : ni une adresse comme $1000, ni un registre, ni un nom connu`);
    return parseInt(h[1], 16);
  }
  function branche(h) {
    hote = h;
    Machine.branche({ arret: h.surete(arret), image(n) { if (n % 25 === 0 && S.r) { releve(); peint(); } } }, $('ecran'));
    $('m-marche').onclick = () => S.etat === 'marche' ? pause() : repars(LIBRE);
    $('m-ligne').onclick = () => repars(LIGNE_ENTIERE); $('m-entre').onclick = () => repars(LIGNE); $('m-sort').onclick = () => repars(SORTIE); $('m-instr').onclick = () => { $('m-6809').open = true; repars(INSTRUCTION); };
    $('m-coupe').onclick = eteint; $('m-redemarre').onclick = redemarre;
    for (const d of ['m-6809', 'm-memoire']) $(d).ontoggle = () => { if (S.mem) peint(); };
    const voit = d => { S.vidage = S.vidage + d & 65535; $('m-adr').value = hexa(S.vidage); vidage(); };
    $('m-ou').onsubmit = e => { e.preventDefault(); h.surete(async () => { S.vidage = adresse($('m-adr').value); vidage(); })(); };
    $('m-avant').onclick = () => voit(-128); $('m-apres').onclick = () => voit(128);
    addEventListener('keydown', e => {
      if (e.ctrlKey || e.altKey || e.metaKey || document.querySelector('dialog[open]')) return;
      const b = { F8: 'm-marche', F10: 'm-ligne', F11: e.shiftKey ? 'm-sort' : 'm-entre' }[e.key];
      if (b && S.etat !== 'eteinte') { e.preventDefault(); if (!e.repeat || b !== 'm-marche') $(b).click(); }
    });
    boutons();
  }
  return { branche, projet, lance, eteint, arrets, lisArrets, ici: f => S.ou && S.ou.f === f ? S.ou.l : 0, valeur, change() { if (S.r && !S.change) { S.change = true; if (S.etat === 'marche') dit(enMarche()); } }, etat: S };
})();
