/* SPDX-License-Identifier: EUPL-1.2 */
/* Dessins de la forge : lecture et écriture des .spr et .img, opérations sur les points. Sans page : essayé aussi par node. */
'use strict';
const Dessin = (() => {
  const SIGNES = '0123456789ABCDE';
  const vide = (l, h) => Array.from({ length: h }, () => Array(l).fill('.'));
  const copie = p => p.map(x => x.slice());

  /* .spr : commentaires et fond en tête, puis les sprites */
  function litSprites(texte) {
    const r = { tete: [], sprites: [] };
    let s = null;
    for (const brut of texte.split(/\r?\n/)) {
      const x = brut.trim();
      const m = /^sprite (\S+) (\d+) (\d+)$/.exec(x);
      if (m) { s = { nom: m[1], l: +m[2], h: +m[3], glisse: [], p: [] }; r.sprites.push(s); continue; }
      if (!s) { if (x) r.tete.push(x); continue; }
      if (!x || x[0] === ';') continue;
      const g = /^glisse (-?\d+) (-?\d+)$/.exec(x);
      if (g) s.glisse.push([+g[1], +g[2]]);
      else if (/^[.0-9A-F]+$/.test(x) && x.length === s.l && s.p.length < s.h) s.p.push([...x]);
      else throw new Error(`ligne incomprise : ${x}`);
    }
    for (const t of r.sprites) if (t.p.length !== t.h) throw new Error(`${t.nom} : ${t.p.length} lignes sur ${t.h}`);
    return r;
  }
  const ecritSprites = r => [...r.tete, ...r.sprites.flatMap(s =>
    [`sprite ${s.nom} ${s.l} ${s.h}`, ...s.glisse.map(g => `glisse ${g[0]} ${g[1]}`), ...s.p.map(x => x.join(''))])].join('\n') + '\n';

  function litImage(texte) {
    const t = texte.split(/\r?\n/).map(x => x.trim()).filter(x => x && x[0] !== ';');
    const m = /^image (\S+) (\d+) (\d+)$/.exec(t[0] || '');
    if (!m || t.length - 1 !== +m[3] || t.slice(1).some(x => x.length !== +m[2] || !/^[.0-9A-E]+$/.test(x))) throw new Error('image incorrecte');
    return { nom: m[1], l: +m[2], h: +m[3], p: t.slice(1).map(x => [...x]) };
  }
  const ecritImage = i => [`image ${i.nom} ${i.l} ${i.h}`, ...i.p.map(x => x.join(''))].join('\n') + '\n';

  /* .til : « tuiles JEU COTE », puis « tuile SIGNE NOM GENRE » et ses lignes */
  function litTuiles(texte) {
    const t = texte.split(/\r?\n/).map(x => x.trim()).filter(x => x && x[0] !== ';'), m = /^tuiles (\S+) (8|16|32)$/.exec(t[0] || ''), r = { jeu: m && m[1], cote: m && +m[2], tuiles: [] };
    if (!m) throw new Error('« tuiles NOM COTE » attendu');
    for (let i = 1; i < t.length; i += r.cote + 1) {
      const e = /^tuile ([!-:<-~]) ([A-Za-z0-9_]{1,24})(?: (\d{1,3}))?$/.exec(t[i]), p = t.slice(i + 1, i + 1 + r.cote);
      if (!e || p.length !== r.cote || p.some(x => x.length !== r.cote || !/^[.0-9A-E]+$/.test(x))) throw new Error(`tuile incorrecte : ${t[i]}`);
      r.tuiles.push({ signe: e[1], nom: e[2], genre: +(e[3] || 0), l: r.cote, h: r.cote, p: p.map(x => [...x]) });
    }
    if (!r.tuiles.length) throw new Error('aucune tuile');
    return r;
  }
  const ecritTuiles = r => [`tuiles ${r.jeu} ${r.cote}`, ...r.tuiles.flatMap(t => [`tuile ${t.signe} ${t.nom} ${t.genre}`, ...t.p.map(x => x.join(''))])].join('\n') + '\n';
  /* premier signe libre pour une nouvelle tuile : tout l'ASCII visible, sauf « ; » */
  const signeLibre = l => [...'.#ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!"$%&\'()*+,-/:<=>?@[\\]^_`{|}~'].find(c => !l.some(t => t.signe === c));

  function litCarte(texte) {
    const t = texte.split(/\r?\n/).map(x => x.trim()).filter(x => x && x[0] !== ';'), m = /^carte (\S+) (\S+) (\d+) (\d+)$/.exec(t[0] || '');
    if (!m || t.length - 1 !== +m[4] || t.slice(1).some(x => x.length !== +m[3])) throw new Error('carte incorrecte');
    return { nom: m[1], jeu: m[2], l: +m[3], h: +m[4], p: t.slice(1).map(x => [...x]) };
  }
  const ecritCarte = c => [`carte ${c.nom} ${c.jeu} ${c.l} ${c.h}`, ...c.p.map(x => x.join(''))].join('\n') + '\n';

  const pose = (p, x, y, c) => { if (y >= 0 && y < p.length && x >= 0 && x < p[0].length) p[y][x] = c; };
  function ligne(p, x0, y0, x1, y1, c) {
    const dx = Math.abs(x1 - x0), dy = -Math.abs(y1 - y0), sx = x0 < x1 ? 1 : -1, sy = y0 < y1 ? 1 : -1;
    for (let e = dx + dy; ;) {
      pose(p, x0, y0, c);
      if (x0 === x1 && y0 === y1) return;
      const d = 2 * e;
      if (d >= dy) { e += dy; x0 += sx; }
      if (d <= dx) { e += dx; y0 += sy; }
    }
  }
  function rectangle(p, x0, y0, x1, y1, c, plein) {
    const [a, b] = [Math.min(x0, x1), Math.max(x0, x1)], [d, e] = [Math.min(y0, y1), Math.max(y0, y1)];
    for (let y = d; y <= e; y++) for (let x = a; x <= b; x++) if (plein || x === a || x === b || y === d || y === e) pose(p, x, y, c);
  }
  function disque(p, x0, y0, x1, y1, c) {
    const cx = (x0 + x1) / 2, cy = (y0 + y1) / 2, rx = Math.abs(x1 - x0) / 2 + .5, ry = Math.abs(y1 - y0) / 2 + .5;
    for (let y = Math.min(y0, y1); y <= Math.max(y0, y1); y++) for (let x = Math.min(x0, x1); x <= Math.max(x0, x1); x++)
      if (((x - cx) / rx) ** 2 + ((y - cy) / ry) ** 2 <= 1) pose(p, x, y, c);
  }
  function pot(p, x, y, c) {
    const a = p[y] && p[y][x];
    if (a === undefined || a === c) return;
    const pile = [[x, y]];
    while (pile.length) {
      const [u, v] = pile.pop();
      if (!p[v] || p[v][u] !== a) continue;
      p[v][u] = c;
      pile.push([u + 1, v], [u - 1, v], [u, v + 1], [u, v - 1]);
    }
  }
  const taille = (p, l, h, fond = '.') => vide(l, h).map((r, y) => r.map((_, x) => (p[y] && p[y][x]) || fond));
  const miroirh = p => p.map(x => x.slice().reverse());
  const miroirv = p => p.slice().reverse().map(x => x.slice());
  const tourne = p => p[0].map((_, x) => p.map(r => r[x]).reverse());          /* quart de tour à droite */
  const decale = (p, dx, dy) => p.map((r, y) => r.map((_, x) => p[(y - dy + p.length) % p.length][(x - dx + r.length) % r.length]));
  const proche = (couleurs, r, v, b) => {
    let m = 0, d = Infinity;
    for (let i = 0; i < 15; i++) { const [a, e, f] = couleurs[i], n = (a - r) ** 2 + (e - v) ** 2 + (f - b) ** 2; if (n < d) { d = n; m = i; } }
    return m === 7 ? '.' : SIGNES[m];
  };
  return { SIGNES, vide, copie, litSprites, ecritSprites, litImage, ecritImage, litTuiles, ecritTuiles, signeLibre, litCarte, ecritCarte, ligne, rectangle, disque, pot, taille, miroirh, miroirv, tourne, decale, proche };
})();
if (typeof module !== 'undefined') module.exports = Dessin;
