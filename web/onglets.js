/* SPDX-License-Identifier: EUPL-1.2 */
/* Barre d'onglets : un par fichier ouvert, plus la fiche du projet. La liste est retenue par projet ; le contenu appartient à atelier.js. */
'use strict';
const Onglets = (() => {
  const S = { projet: '', l: [], actif: '', neuf: false }, FICHE = ':fiche', barre = document.getElementById('onglets');
  let hote, tire = '';
  const cle = () => 'onglets:' + S.projet, nom = f => f === FICHE ? 'Fiche du projet' : f.split('/').pop();
  function retenu() { try { const r = JSON.parse(localStorage.getItem(cle())); return Array.isArray(r.l) ? r : { l: [] }; } catch { return { l: [] }; } }
  function change() { if (S.projet) localStorage.setItem(cle(), JSON.stringify({ l: S.l, actif: S.actif })); dessine(); }

  function dessine() {
    const vise = barre.contains(document.activeElement) ? document.activeElement.closest('[data-onglet]')?.dataset.onglet : '';
    barre.hidden = !S.l.length;
    barre.replaceChildren(...S.l.map(f => {
      const d = document.createElement('div'), b = document.createElement('button'), i = document.createElement('span'), x = document.createElement('button'), actif = f === S.actif;
      d.className = 'onglet'; d.dataset.onglet = f; d.draggable = true; d.setAttribute('role', 'presentation'); d.title = f === FICHE ? nom(f) : f;
      i.textContent = hote.icone(f); i.setAttribute('aria-hidden', true); i.className = 'icone';
      b.setAttribute('role', 'tab'); b.setAttribute('aria-selected', actif); b.tabIndex = actif ? 0 : -1; b.append(i, nom(f) + (actif && S.neuf ? ' •' : ''));
      b.onclick = () => { if (f !== S.actif) hote.va(f); };
      x.textContent = '×'; x.tabIndex = -1; x.className = 'croix'; x.title = `Fermer l'onglet ${nom(f)}`; x.setAttribute('aria-label', x.title); x.onclick = () => hote.ferme(f);
      d.append(b);
      if (f !== FICHE) { const s = document.createElement('button'); s.textContent = '▥'; s.tabIndex = -1; s.className = 'cote'; s.title = `Afficher ${nom(f)} à côté`; s.setAttribute('aria-label', s.title); s.onclick = () => hote.cote(f); d.append(s); }
      d.append(x); return d;
    }));
    const a = barre.querySelector('[aria-selected=true]');
    if (a) a.parentNode.scrollIntoView({ block: 'nearest', inline: 'nearest' });
    if (vise) onglet(S.l.includes(vise) ? vise : S.actif)?.focus();
  }
  const onglet = f => [...barre.children].find(d => d.dataset.onglet === f)?.firstChild;
  const ote = f => { S.l = S.l.filter(x => x !== f); if (S.actif === f) S.actif = ''; };
  /* onglets retenus de ce projet, sans les fichiers disparus ; rend celui qui était montré */
  function charge(projet, fichiers) {
    S.projet = projet;
    const r = retenu(); S.l = [...new Set(r.l)].filter(f => f === FICHE || fichiers.includes(f)); S.actif = '';
    dessine();
    return S.l.includes(r.actif) ? r.actif : S.l[0];
  }
  function elague(projet, fichiers) { if (projet !== S.projet) return; for (const f of S.l) if (f !== FICHE && !fichiers.includes(f)) ote(f); change(); }
  function montre(f) { if (!S.l.includes(f)) S.l.splice(S.l.indexOf(S.actif) + 1 || S.l.length, 0, f); S.actif = f; change(); }
  function retire(f) { ote(f); change(); }
  const voisin = f => { const k = S.l.indexOf(f); return S.l[k + 1] || S.l[k - 1]; };
  function deplace(f, k) { S.l = S.l.filter(x => x !== f); S.l.splice(k, 0, f); change(); }
  function neuf(v) { if (v !== S.neuf) { S.neuf = v; dessine(); } }

  function clavier(e) {                                           /* partout : Alt et page suivante, précédente, W */
    if (!e.altKey || e.ctrlKey || e.metaKey || document.querySelector('dialog[open]') || !S.l.length) return;
    const sens = { PageDown: 1, PageUp: -1 }[e.key], k = S.l.indexOf(S.actif), n = S.l.length;
    if (!sens && (e.key.toLowerCase() !== 'w' || e.shiftKey || !S.actif)) return;
    e.preventDefault(); e.stopImmediatePropagation();
    if (!sens) hote.ferme(S.actif);
    else if (!e.shiftKey) { if (S.l[(k + sens + n) % n] !== S.actif) hote.va(S.l[(k + sens + n) % n]); }
    else if (S.actif) deplace(S.actif, Math.max(0, Math.min(n - 1, k + sens)));
  }
  function branche(h) {
    hote = h;
    const de = e => e.target.closest('[data-onglet]');
    addEventListener('keydown', clavier, true);
    barre.addEventListener('keydown', e => {                      /* sur la barre : flèches, puis Entrée ; Suppr ferme */
      const d = de(e), k = d ? S.l.indexOf(d.dataset.onglet) : -1, n = S.l.length, v = { ArrowRight: (k + 1) % n, ArrowLeft: (k - 1 + n) % n, Home: 0, End: n - 1 }[e.key];
      if (k < 0 || e.altKey || e.ctrlKey || e.metaKey) return;
      if (v !== undefined) { e.preventDefault(); onglet(S.l[v]).focus(); } else if (e.key === 'Delete') { e.preventDefault(); h.ferme(S.l[k]); }
    });
    barre.addEventListener('mousedown', e => { if (e.button === 1) e.preventDefault(); });
    barre.addEventListener('auxclick', e => { if (e.button === 1 && de(e)) { e.preventDefault(); h.ferme(de(e).dataset.onglet); } });
    barre.addEventListener('dragstart', e => { tire = de(e)?.dataset.onglet || ''; e.dataTransfer.effectAllowed = 'copyMove'; e.dataTransfer.setData('text/plain', nom(tire)); if (tire && tire !== FICHE) e.dataTransfer.setData('application/x-sqforge-onglet', tire); });
    barre.addEventListener('dragover', e => { if (tire) { e.preventDefault(); e.dataTransfer.dropEffect = 'move'; } });
    barre.addEventListener('drop', e => {                         /* avant ou après l'onglet visé, selon sa moitié */
      if (!tire) return;
      e.preventDefault();
      const d = de(e), l = S.l.filter(x => x !== tire), r = d?.getBoundingClientRect();
      if (d?.dataset.onglet !== tire) deplace(tire, d ? l.indexOf(d.dataset.onglet) + (e.clientX > r.left + r.width / 2 ? 1 : 0) : l.length);
    });
    barre.addEventListener('dragend', () => { tire = ''; });
  }
  return { FICHE, branche, charge, elague, montre, retire, voisin, neuf, etat: S };
})();
