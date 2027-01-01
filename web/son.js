/* SPDX-License-Identifier: EUPL-1.2 */
/* Musiques et bruitages : fichiers, joueur et circuit de son. Chargé par la page, par le fil audio (registerProcessor) et par node, pour les essais.
 * « Joueur » suit biblio/asm/musique.inc registre par registre : toute modification de l'un vaut pour l'autre. */
'use strict';
const Son = (() => {
  const NOMS = ['C-', 'C#', 'D-', 'D#', 'E-', 'F-', 'F#', 'G-', 'G#', 'A-', 'A#', 'B-'], FR = ['do', 'do♯', 'ré', 'ré♯', 'mi', 'fa', 'fa♯', 'sol', 'sol♯', 'la', 'la♯', 'si'];
  const MAXPAS = 2000, NOTES = 96;
  const PERIODES = NOMS.map((_, n) => Math.round(109375 / (440 * 2 ** ((n - 45) / 12))));
  function periode(n) { let p = PERIODES[n % 12], c = 0; for (let k = Math.floor(n / 12); k > 0; k--) { c = p & 1; p >>= 1; } return p + c; }
  const nomNote = n => FR[n % 12] + (Math.floor(n / 12) + 1);

  /* ---------- fichiers ---------- */
  /* air : { nom, tempo, reprise (numéro de pas ou null), instruments: [{signe, nom, volumes, bruit, seul, arpege}], pas: [[case, case, case]] } ; case : null, 'x' (coupure) ou {n, i} */
  const propre = texte => texte.split(/\r?\n/).map(x => x.split(';')[0].trim()).filter(Boolean);
  function litMusique(texte) {
    const t = propre(texte), m = /^musique (\w+) (\d+)$/.exec(t[0] || ''), r = { nom: m && m[1], tempo: m && +m[2], reprise: null, instruments: [], pas: [] };
    if (!m) throw new Error('« musique NOM BATTEMENTS » attendu');
    for (const x of t.slice(1)) {
      const i = /^instrument ([A-Za-z0-9]) (\w+) ([0-9A-F]{1,64})(?: bruit (\d+)( seul)?)?(?: arpege((?: \d+){1,16}))?$/.exec(x), c = x.split(/\s+/);
      if (i) r.instruments.push({ signe: i[1], nom: i[2], volumes: [...i[3]].map(v => parseInt(v, 16)), bruit: +(i[4] || 0), seul: !!i[5], arpege: i[6] ? i[6].trim().split(' ').map(Number) : [0] });
      else if (x === 'reprise') r.reprise = r.pas.length;
      else if (c.length === 3) r.pas.push(c.map(k => {
        if (k === '....') return null;
        if (k === '====') return 'x';
        const n = NOMS.indexOf(k.slice(0, 2)), o = +k[2];
        if (k.length !== 4 || n < 0 || !(o >= 1 && o <= 8) || !r.instruments.some(j => j.signe === k[3])) throw new Error(`case incorrecte : ${k}`);
        return { n: n + 12 * (o - 1), i: k[3] };
      }));
      else throw new Error(`ligne incomprise : ${x}`);
    }
    if (!r.pas.length || !r.instruments.length) throw new Error('il faut un instrument et un pas au moins');
    if (r.reprise === r.pas.length) r.reprise = null;
    return r;
  }
  const ecritCase = c => c === null ? '....' : c === 'x' ? '====' : NOMS[c.n % 12] + (Math.floor(c.n / 12) + 1) + c.i;
  function ecritMusique(a) {
    const l = [`musique ${a.nom} ${a.tempo}`, ...a.instruments.map(i => `instrument ${i.signe} ${i.nom} ${i.volumes.map(v => v.toString(16).toUpperCase()).join('')}` +
      (i.bruit ? ` bruit ${i.bruit}${i.seul ? ' seul' : ''}` : '') + (i.arpege.length > 1 || i.arpege[0] ? ' arpege ' + i.arpege.join(' ') : ''))];
    a.pas.forEach((p, n) => { if (n === a.reprise) l.push('reprise'); l.push(p.map(ecritCase).join(' ')); });
    return l.join('\n') + '\n';
  }
  function litEffets(texte) {
    const r = [];
    for (const x of propre(texte)) {
      const e = /^effet (\w+)$/.exec(x), b = /^(\d+) (\d+)(?: (\d+))?$/.exec(x);
      if (e) r.push({ nom: e[1], b: [] });
      else if (b && r.length && +b[1] < 4096 && +b[2] < 16 && +(b[3] || 0) < 32) r[r.length - 1].b.push([+b[1], +b[2], +(b[3] || 0)]);
      else throw new Error(`ligne incomprise : ${x}`);
    }
    if (!r.length || r.some(e => !e.b.length)) throw new Error('un effet a au moins un battement');
    return r;
  }
  const ecritEffets = l => l.map(e => `effet ${e.nom}\n` + e.b.map(([p, v, k]) => `${p} ${v}${k ? ' ' + k : ''}\n`).join('')).join('');

  /* ---------- notes longues, pour le piano : une note dure jusqu'à la case suivante de sa voie ---------- */
  function notes(pas, v) {
    const r = [];
    let c = null;
    pas.forEach((p, k) => { if (p[v] === null) return; if (c) { c.f = k; c = null; } if (p[v] !== 'x') r.push(c = { d: k, f: pas.length, n: p[v].n, i: p[v].i }); });
    return r;
  }
  function metNotes(pas, v, liste) {
    const seules = [];                                          /* coupures sans note avant elles : elles servent à la reprise */
    let ouverte = false;
    pas.forEach((p, k) => { if (p[v] === 'x') { if (!ouverte) seules.push(k); ouverte = false; } else if (p[v]) ouverte = true; p[v] = null; });
    for (const x of liste) if (x.f < pas.length) pas[x.f][v] = 'x';
    for (const x of liste) if (x.d >= 0 && x.d < pas.length) pas[x.d][v] = { n: x.n, i: x.i };
    for (const k of seules) if (!pas[k][v] && !liste.some(x => x.d <= k && k < x.f)) pas[k][v] = 'x';
  }
  /* place une note : celles qu'elle recouvre sont raccourcies ou retirées */
  function ajouteNote(pas, v, x, sauf = null) {
    const l = notes(pas, v).filter(y => !(sauf !== null && y.d === sauf)).filter(y => !(y.d >= x.d && y.d < x.f));
    for (const y of l) if (y.d < x.d && y.f > x.d) y.f = x.d;
    metNotes(pas, v, [...l, x].sort((a, b) => a.d - b.d));
  }

  /* ---------- joueur ---------- */
  class Joueur {
    constructor() { this.r = new Uint16Array(11); this.r[7] = 0x38; this.arrete(); this.muet = [false, false, false]; }
    arrete() { this.air = null; this.effet = null; this.ferme = false; this.v = []; this.r[8] = this.r[9] = this.r[10] = 0; this.r[7] = 0x38; this.place = -1; }
    lance(air, pas = 0, fin = null, debut = 0) { this.air = air; this.k = pas; this.t = 1; this.v = [0, 1, 2].map(() => ({ n: -1, i: null, a: 0, g: 0 })); this.fin = fin; this.debut = debut; this.place = -1; }
    bruitage(e) { this.effet = e; this.e = 0; }
    /* une note seule, pour l'essayer, jusqu'à « relache » */
    essaie(v, n, i) { if (!this.air) { this.lance({ tempo: Infinity, reprise: null, instruments: [i], pas: [] }); this.t = Infinity; } this.v[v] = { n, i, a: 0, g: 0, essai: true }; }
    relache(v) { if (this.v[v] && this.v[v].essai) this.v[v].n = -1; }
    lit() {
      const a = this.air;
      if (this.fin !== null && this.k >= this.fin) this.k = this.debut;       /* boucle sur la sélection : seulement dans l'atelier */
      if (this.k >= a.pas.length) {
        if (a.reprise === null || a.reprise >= a.pas.length) { this.air = null; this.place = -1; this.r[8] = this.r[9] = this.r[10] = 0; return; }
        this.k = a.reprise;
      }
      this.place = this.k;
      a.pas[this.k++].forEach((c, v) => {
        if (c === 'x') this.v[v].n = -1;
        else if (c) { const i = a.instruments.find(j => j.signe === c.i); if (i) this.v[v] = { n: c.n, i, a: 0, g: 0 }; }
      });
    }
    battement() {
      const r = this.r;
      if (!this.air && !this.effet && !this.ferme) return r;
      let m = 0x38;
      if (this.air && --this.t === 0) { this.t = this.air.tempo; this.lit(); }
      if (this.air) this.v.forEach((v, k) => {
        let vol = 0, n = 0;
        if (v.n >= 0) {
          n = v.n + v.i.arpege[v.g % v.i.arpege.length];
          v.g = (v.g + 1) % v.i.arpege.length;
          vol = v.i.volumes[Math.min(v.a, v.i.volumes.length - 1)];
          if (v.a < v.i.volumes.length) v.a++;
        }
        if (k === 2 && this.effet) return;
        r[8 + k] = this.muet[k] ? 0 : vol;
        if (v.n < 0) return;
        if (v.i.bruit) { r[6] = v.i.bruit; if (!this.muet[k]) m &= ~(8 << k); if (v.i.seul) { m |= 1 << k; return; } }
        const p = periode(Math.min(n, NOTES - 1));
        r[2 * k] = p & 255; r[2 * k + 1] = p >> 8;
      });
      if (this.effet) {
        const [p, v, b] = this.effet.b[this.e++];
        if (b) { r[6] = b; m &= ~0x20; }
        if (p) { r[4] = p & 255; r[5] = p >> 8; } else m |= 4;
        r[10] = v;
        if (this.e >= this.effet.b.length) this.effet = null;
        this.ferme = true;
      } else if (this.ferme) { this.ferme = false; if (!this.air) r[10] = 0; }
      r[7] = m;
      return r;
    }
  }

  /* ---------- circuit : trois carrés et un bruit, échelle de volume logarithmique ---------- */
  const NIVEAU = Array.from({ length: 16 }, (_, v) => v ? 2 ** ((v - 15) / 2) : 0);
  class Circuit {
    constructor(taux) { this.pas = 109375 * 2 / taux; this.c = [0, 0, 0]; this.o = [1, 1, 1]; this.b = 0; this.l = 1; }
    /* remplit « s » avec les registres r ; chaque échantillon est la moyenne de huit instants, contre le repliement */
    remplit(s, r, debut = 0, fin = s.length) {
      const d = this.pas / 8, per = [0, 1, 2].map(k => Math.max(1, r[2 * k] | (r[2 * k + 1] & 15) << 8)), pb = Math.max(1, r[6] & 31) * 2, niv = [0, 1, 2].map(k => NIVEAU[r[8 + k] & 15]);
      for (let i = debut; i < fin; i++) {
        let x = 0;
        for (let j = 0; j < 8; j++) {
          this.b += d;
          while (this.b >= pb) { this.b -= pb; this.l = this.l >> 1 | ((this.l ^ this.l >> 3) & 1) << 16; }
          for (let k = 0; k < 3; k++) {
            this.c[k] += d;
            while (this.c[k] >= per[k]) { this.c[k] -= per[k]; this.o[k] ^= 1; }
            if ((this.o[k] | r[7] >> k & 1) & (this.l & 1 | r[7] >> (k + 3) & 1)) x += niv[k];
          }
        }
        s[i] = x / 24;
      }
    }
  }
  /* l'air entier, une fois la reprise jouée, en échantillons */
  function rend(air, taux = 44100, maxi = 600) {
    const j = new Joueur(), c = new Circuit(taux), n = Math.round(taux / 50), nb = Math.min(maxi * 50, air.pas.length * air.tempo), s = new Float32Array(n * nb);
    j.lance(air);
    for (let k = 0; k < nb; k++) c.remplit(s, j.battement(), k * n, (k + 1) * n);
    return s;
  }
  function rendEffet(e, taux = 44100) {
    const j = new Joueur(), c = new Circuit(taux), n = Math.round(taux / 50), s = new Float32Array(n * (e.b.length + 2));
    j.bruitage(e);
    for (let k = 0; k < e.b.length + 2; k++) c.remplit(s, j.battement(), k * n, (k + 1) * n);
    return s;
  }
  function wav(s, taux = 44100) {
    const b = new DataView(new ArrayBuffer(44 + s.length * 2)), t = (p, x) => [...x].forEach((c, i) => b.setUint8(p + i, c.charCodeAt(0)));
    let m = 0; for (const x of s) m += x; m /= s.length || 1;
    t(0, 'RIFF'); b.setUint32(4, 36 + s.length * 2, true); t(8, 'WAVEfmt '); b.setUint32(16, 16, true); b.setUint16(20, 1, true); b.setUint16(22, 1, true);
    b.setUint32(24, taux, true); b.setUint32(28, taux * 2, true); b.setUint16(32, 2, true); b.setUint16(34, 16, true); t(36, 'data'); b.setUint32(40, s.length * 2, true);
    s.forEach((x, i) => b.setInt16(44 + i * 2, Math.max(-1, Math.min(1, x - m)) * 32000, true));
    return b.buffer;
  }

  /* ---------- fichier MIDI : trois voix au plus, sur une grille de quatre pas par noire ---------- */
  function litMidi(tampon) {
    const o = new Uint8Array(tampon), l = (p, n) => { let v = 0; for (let i = 0; i < n; i++) v = v * 256 + o[p + i]; return v; };
    const mot = p => String.fromCharCode(...o.subarray(p, p + 4));
    if (mot(0) !== 'MThd' || l(12, 2) & 0x8000) throw new Error('fichier MIDI incompris');
    const noire = l(12, 2), jouees = [];
    let tempo = 0, p = 8 + l(4, 4);
    while (p + 8 <= o.length) {
      const fin = Math.min(o.length, p + 8 + l(p + 4, 4)), piste = mot(p) === 'MTrk';
      let q = p + 8, t = 0, etat = 0;
      const ouvertes = new Map(), varie = () => { let v = 0, c; do { if (q >= fin) throw new Error('fichier MIDI coupé'); c = o[q++]; v = v << 7 | c & 127; } while (c & 128); return v; };
      while (piste && q < fin) {
        t += varie();
        if (o[q] & 128) etat = o[q++];
        if (etat === 0xFF) { const g = o[q++], n = varie(); if (g === 0x51 && !tempo) tempo = l(q, 3); q += n; continue; }
        if (etat === 0xF0 || etat === 0xF7) { q += varie(); continue; }
        const g = etat >> 4, a = o[q++], b = g === 12 || g === 13 ? 0 : o[q++], cle = (etat & 15) << 8 | a;
        if (g < 8) throw new Error('fichier MIDI incompris');
        if (g === 8 || g === 9) {
          const x = ouvertes.get(cle);
          if (x) { x.f = t; ouvertes.delete(cle); }
          if (g === 9 && b) { const y = { d: t, f: t + noire, n: a - 24, canal: etat & 15 }; ouvertes.set(cle, y); jouees.push(y); }
        }
      }
      p = fin;
    }
    if (!jouees.length) throw new Error('aucune note dans ce fichier');
    const pas = x => Math.round(x * 4 / noire), debut = pas(Math.min(...jouees.map(x => x.d)));
    for (const x of jouees) { x.d = pas(x.d) - debut; x.f = Math.max(x.d + 1, pas(x.f) - debut); while (x.n < 0) x.n += 12; while (x.n >= NOTES) x.n -= 12; }
    const long = Math.min(MAXPAS, Math.max(...jouees.map(x => x.f))), r = Array.from({ length: long }, () => [null, null, null]);
    /* à chaque instant : la plus aiguë en voie 1, la plus grave en voie 2, une autre en voie 3 ; batterie (canal 10) en voie 3 */
    const parPas = new Map();
    for (const x of jouees) if (x.d < long) (parPas.get(x.d) || parPas.set(x.d, []).get(x.d)).push(x);
    const libre = [0, 0, 0];
    let perdues = 0;
    for (const k of [...parPas.keys()].sort((a, b) => a - b)) {
      const frappes = parPas.get(k).filter(x => x.canal === 9), chant = parPas.get(k).filter(x => x.canal !== 9).sort((a, b) => b.n - a.n).filter((x, i, l) => !i || l[i - 1].n !== x.n), choix = [null, null, null];
      if (chant.length === 1) choix[chant[0].n < 36 || (libre[0] > k && libre[1] <= k) ? 1 : 0] = chant[0];
      else if (chant.length) { choix[0] = chant[0]; choix[1] = chant[chant.length - 1]; if (chant.length > 2) choix[2] = chant[1]; }
      if (frappes.length) { if (choix[2]) perdues++; choix[2] = { ...frappes[0], n: 24, f: k + 1, t: true }; }
      perdues += Math.max(0, chant.length - 3) + Math.max(0, frappes.length - 1);
      choix.forEach((x, v) => { if (x) { ajouteNote(r, v, { d: k, f: Math.min(long, x.f), n: x.n, i: x.t ? 'T' : v === 1 ? 'B' : 'P' }); libre[v] = x.f; } });
    }
    return { pas: r, tempo: Math.max(1, Math.min(255, Math.round((tempo || 500000) * 50 / 4e6))), perdues };
  }
  const INSTRUMENTS = [{ signe: 'P', nom: 'piano', volumes: [14, 13, 12, 11, 11, 10, 10, 9, 9, 8, 8, 7, 7, 6, 6, 5], bruit: 0, seul: false, arpege: [0] },
    { signe: 'B', nom: 'basse', volumes: [13, 12, 11, 10, 9, 9, 8, 8, 7], bruit: 0, seul: false, arpege: [0] },
    { signe: 'T', nom: 'caisse', volumes: [13, 10, 7, 4, 2, 0], bruit: 9, seul: true, arpege: [0] }];
  /* bruitages de départ ; h : tirage de 0 à 1 */
  const suite = (n, f) => Array.from({ length: n }, (_, k) => { const [p, v, b] = f(k, k / Math.max(1, n - 1)); return [Math.round(Math.max(0, Math.min(4095, p))), Math.round(Math.max(0, Math.min(15, v))), Math.round(Math.max(0, Math.min(31, b || 0)))]; });
  const MODELES = {
    saut: h => { const a = 300 + 300 * h(); return suite(10 + 6 * h() | 0, (k, x) => [a * (1 - .7 * x), 13 - 8 * x]); },
    tir: h => { const a = 40 + 60 * h(); return suite(8 + 8 * h() | 0, (k, x) => [a * (1 + 7 * x), 14 - 11 * x]); },
    explosion: h => { const a = 6 + 8 * h(); return suite(22 + 20 * h() | 0, (k, x) => [0, 15 * (1 - x) ** .8, a + 20 * x]); },
    pièce: h => { const a = 90 + 50 * h(); return suite(14, (k, x) => [k < 4 ? a : a * .75, k < 4 ? 12 : 13 - 12 * x]); },
    choc: h => { const a = 700 + 900 * h(); return suite(6 + 4 * h() | 0, (k, x) => [a * (1 + x), 15 - 12 * x, 12 + 8 * h()]); },
    sirène: h => { const a = 150 + 150 * h(), t = 6 + 8 * h(); return suite(40, (k, x) => [a * (1 + .35 * Math.sin(k / t * 6.28)), 12 - 6 * x]); },
    hasard: h => { const a = 30 * 40 ** h(), c = 30 * 40 ** h(), b = h() < .35 ? 1 + 30 * h() : 0, s = h() < .3 ? .4 * h() : 0, u = 3 + 9 * h(); return suite(5 + 35 * h() | 0, (k, x) => [a * (c / a) ** x * (1 + s * Math.sin(k / u * 6.28)), 15 * (1 - x) ** (.4 + h() * .1), b && b * (1 - x * .5)]); }
  };
  function varie(b, h) {
    const a = .8 + .4 * h(), c = (h() - .5) * .5, n = Math.max(1, Math.min(255, Math.round(b.length * (.8 + .4 * h()))));
    return suite(n, (k, x) => { const [p, v, r] = b[Math.min(b.length - 1, Math.floor(k * b.length / n))]; return [p && Math.max(1, p * a * (1 + c * x)), v, r && Math.max(1, r + (h() - .5) * 3)]; });
  }
  return { NOMS, MAXPAS, NOTES, periode, nomNote, litMusique, ecritMusique, ecritCase, litEffets, ecritEffets, notes, metNotes, ajouteNote, Joueur, Circuit, rend, rendEffet, wav, litMidi, INSTRUMENTS, MODELES, varie };
})();
if (typeof module !== 'undefined') module.exports = Son;
if (typeof registerProcessor !== 'undefined') registerProcessor('squale', class extends AudioWorkletProcessor {
  constructor() {
    super();
    this.j = new Son.Joueur(); this.c = new Son.Circuit(sampleRate); this.reste = 0; this.etait = -2; this.moy = 0;
    this.port.onmessage = ({ data: d }) => {
      const j = this.j;
      if (d.lance) j.lance(d.lance, d.pas, d.fin, d.debut);
      if (d.air && j.place >= 0 && j.air) {                                   /* modifié pendant la lecture : même place ; les instruments des notes tenues suivent */
        j.air = d.air;
        for (const v of j.v) if (v.i) v.i = d.air.instruments.find(i => i.signe === v.i.signe) || v.i;
      }
      if (d.note) j.essaie(...d.note);
      if (d.relache !== undefined) j.relache(d.relache);
      if (d.effet) j.bruitage(d.effet);
      if (d.muet) j.muet = d.muet;
      if (d.arrete) j.arrete();
    };
  }
  process(_, [[s]]) {
    for (let i = 0; i < s.length;) {
      if (this.reste <= 0) { this.j.battement(); this.reste += sampleRate / 50; if (this.j.place !== this.etait) this.port.postMessage(this.etait = this.j.place); }
      const n = Math.min(s.length - i, Math.ceil(this.reste));
      this.c.remplit(s, this.j.r, i, i + n); i += n; this.reste -= n;
    }
    for (let i = 0; i < s.length; i++) { this.moy += (s[i] - this.moy) * .002; s[i] = (s[i] - this.moy) * .8; }   /* sans composante continue */
    return true;
  }
});
