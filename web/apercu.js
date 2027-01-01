/* SPDX-License-Identifier: EUPL-1.2 */
/* Second panneau : aperçu en lecture seule d'une ressource, à côté de l'éditeur. Ne touche ni à l'état E ni aux éditeurs ; il relit le fichier et le redessine. */
'use strict';
const Apercu = (() => {
  const S = { projet: '', f: '', largeur: 340 };
  const centre = document.getElementById('centre'), pan = document.getElementById('apercu2'), coupe = document.getElementById('coupe2');
  const titre = document.getElementById('a-titre'), vue = document.getElementById('a-vue');
  let hote;
  const cle = () => 'apercu:' + S.projet, nom = f => f.split('/').pop();

  const couleur = c => c === '.' ? null : `rgb(${hote.couleurs()[Math.min(14, parseInt(c, 16))]})`;
  function peint(cv, p, z) {                                      /* points -> canvas ; fond en damier pour le transparent */
    const l = p[0].length, h = p.length, g = cv.getContext('2d');
    cv.width = l * z; cv.height = h * z;
    for (let y = 0; y < h; y++) for (let x = 0; x < l; x++) {
      const c = couleur(p[y][x]);
      g.fillStyle = c || ((x + y) & 1 ? '#1a1f28' : '#10141a');
      g.fillRect(x * z, y * z, z, z);
    }
  }
  function peintCarte(cv, carte, jeu, z) {
    const k = jeu.cote, vig = {}, g = cv.getContext('2d');
    for (const t of jeu.tuiles) { const c = document.createElement('canvas'); peint(c, t.p, 1); vig[t.signe] = c; }
    const p = carte.p, l = p[0].length, h = p.length;
    cv.width = l * k * z; cv.height = h * k * z; g.imageSmoothingEnabled = false;
    g.fillStyle = '#000'; g.fillRect(0, 0, cv.width, cv.height);
    for (let y = 0; y < h; y++) for (let x = 0; x < l; x++) { const v = vig[p[y][x]]; if (v) g.drawImage(v, x * k * z, y * k * z, k * z, k * z); }
  }
  const dispo = () => Math.max(120, vue.clientWidth - 20);
  function galerie(dessins, zfixe) {                             /* plusieurs dessins (sprites, tuiles) côte à côte */
    vue.replaceChildren(...dessins.map(d => {
      const fig = document.createElement('figure'), cv = document.createElement('canvas'), cap = document.createElement('figcaption');
      peint(cv, d.p, zfixe); cap.textContent = d.signe ? `${d.signe} ${d.nom}` : d.nom;
      fig.append(cv, cap); return fig;
    }));
  }
  function texte(t) { const pre = document.createElement('pre'); pre.className = 'a-code'; pre.textContent = t; vue.replaceChildren(pre); }
  function seul(cv) { vue.replaceChildren(cv); }

  async function rend() {                                         /* relit S.f et le redessine selon son genre */
    const f = S.f;
    let t;
    try { t = await hote.lisContenu(f); } catch (e) { if (e.code === 404) return ferme(); texte(`${f} : ${e.message}`); return; }
    if (f !== S.f) return;
    try {
      if (f.endsWith('.spr')) galerie(Dessin.litSprites(t).sprites, 6);
      else if (f.endsWith('.til')) galerie(Dessin.litTuiles(t).tuiles, 6);
      else if (f.endsWith('.img')) { const im = Dessin.litImage(t), cv = document.createElement('canvas'); peint(cv, im.p, Math.max(1, Math.floor(dispo() / im.p[0].length))); seul(cv); }
      else if (f.endsWith('.map')) {
        const c = Dessin.litCarte(t), jeux = await hote.jeux(), jeu = jeux[c.jeu];
        if (f !== S.f) return;
        if (!jeu) return texte(`${f} : tuiles « ${c.jeu} » absentes`);
        const cv = document.createElement('canvas'); peintCarte(cv, c, jeu, Math.max(1, Math.floor(dispo() / (c.p[0].length * jeu.cote)))); seul(cv);
      }
      else texte(t);                                             /* code et autres : texte brut */
    } catch (e) { texte(`${f} : ${e.message}\n\n${t}`); }
  }

  function largeur(px) {
    S.largeur = Math.max(200, Math.min(px, Math.round(centre.clientWidth * 0.7)));
    centre.style.setProperty('--largeur-apercu', S.largeur + 'px');
    if (S.projet) localStorage.setItem(cle(), JSON.stringify({ f: S.f, largeur: S.largeur }));
  }
  function ouvrePan(v) { centre.classList.toggle('scinde', v); pan.hidden = coupe.hidden = !v; if (v) centre.style.setProperty('--largeur-apercu', S.largeur + 'px'); }

  function montre(f) {                                            /* affiche f à côté ; la fiche n'est pas affichable */
    if (!f || f.startsWith(':')) return;
    S.f = f; titre.replaceChildren(hote.icone(f) + ' ' + nom(f)); titre.title = f;
    ouvrePan(true); if (S.projet) localStorage.setItem(cle(), JSON.stringify({ f: S.f, largeur: S.largeur }));
    rend();
  }
  function ferme() { S.f = ''; ouvrePan(false); vue.replaceChildren(); if (S.projet) localStorage.removeItem(cle()); }
  function rafraichit(f) { if (S.f && (f === S.f || (S.f.endsWith('.map') && f.endsWith('.til')))) rend(); }
  function elague(fichiers) { if (S.f && !fichiers.includes(S.f)) ferme(); }
  function charge(projet, fichiers) {                             /* retrouve l'aperçu retenu du projet */
    S.projet = projet; S.f = '';
    let r = {}; try { r = JSON.parse(localStorage.getItem(cle())) || {}; } catch { /* rien */ }
    S.largeur = r.largeur || 340;
    if (r.f && fichiers.includes(r.f)) montre(r.f); else ferme();
  }

  function branche(h) {
    hote = h;
    document.getElementById('a-ferme').onclick = ferme;
    pan.addEventListener('dragover', e => { if (e.dataTransfer.types.includes('application/x-sqforge-onglet')) { e.preventDefault(); e.dataTransfer.dropEffect = 'copy'; } });
    pan.addEventListener('drop', e => { const f = e.dataTransfer.getData('application/x-sqforge-onglet'); if (f) { e.preventDefault(); montre(f); } });
    let bord = 0;
    coupe.addEventListener('pointerdown', e => { bord = pan.getBoundingClientRect().right; try { coupe.setPointerCapture(e.pointerId); } catch { /* pointeur simulé */ } e.preventDefault(); });
    addEventListener('pointermove', e => { if (bord) largeur(bord - e.clientX); });
    addEventListener('pointerup', () => { bord = 0; });
    coupe.addEventListener('keydown', e => { const d = { ArrowLeft: 16, ArrowRight: -16 }[e.key]; if (d) { e.preventDefault(); largeur(S.largeur + d); } });
    addEventListener('resize', () => { if (!pan.hidden) rend(); });
  }
  return { branche, montre, ferme, rafraichit, elague, charge, affiche: f => S.f === f };
})();
