/* SPDX-License-Identifier: EUPL-1.2 */
/* Éditeur de code : CodeMirror, plus ce que la forge sait du projet (Fiche), ses fautes et ses définitions. */
'use strict';
const Code = (() => {
  const $ = id => document.getElementById(id), T = CM.tags;
  const S = { fichier: '', genre: '', vue: null, fiche: { mots: [], ressources: [] }, noms: new Map(), etats: new Map(), autres: {}, pret: false };
  let hote, essai = Promise.resolve(), numero = 0;

  const COULEURS = CM.HighlightStyle.define([
    { tag: [T.keyword, T.controlKeyword, T.definitionKeyword, T.modifier, T.operatorKeyword], color: '#8ab4ff' }, { tag: [T.typeName, T.standard(T.typeName)], color: '#7fd6c2' },
    { tag: [T.string, T.character], color: '#b5d98a' }, { tag: [T.number, T.bool, T.null], color: '#f5b971' }, { tag: [T.comment, T.lineComment, T.blockComment], color: '#8593a6', fontStyle: 'italic' },
    { tag: [T.macroName, T.processingInstruction], color: '#ff9fce' }, { tag: T.labelName, color: '#ffd43b' }, { tag: T.atom, color: '#c9a6ff' },
    { tag: [T.function(T.variableName), T.function(T.definition(T.variableName))], color: '#ffe08a' }, { tag: T.invalid, color: '#ff9b9b' }]);
  const THEME = CM.EditorView.theme({
    '&': { height: '100%', backgroundColor: 'var(--fond)', color: 'var(--encre)', fontSize: '13px' }, '.cm-scroller': { fontFamily: 'ui-monospace, monospace', lineHeight: '19px' },
    '.cm-content': { caretColor: '#fff' }, '.cm-cursor': { borderLeftColor: '#fff' }, '&.cm-focused': { outline: 'none' }, '.cm-gutters': { backgroundColor: 'var(--fond)', color: 'var(--pale)', border: 0 },
    '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: '#ffffff0a' }, '.cm-selectionBackground, &.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground': { backgroundColor: '#35507a' },
    '.cm-selectionMatch': { backgroundColor: '#ffd43b30' }, '.cm-searchMatch': { backgroundColor: '#ffd43b50' }, '.cm-searchMatch-selected': { backgroundColor: '#ff9f1c90' },
    '.cm-tooltip': { backgroundColor: 'var(--bloc)', border: '1px solid var(--trait)', maxWidth: '520px' }, '.cm-tooltip-autocomplete ul li[aria-selected]': { backgroundColor: '#35507a', color: '#fff' },
    '.cm-panels': { backgroundColor: 'var(--bloc)', color: 'var(--encre)' }, '.cm-button': { backgroundImage: 'none', backgroundColor: '#273040' }, '.cm-textfield': { backgroundColor: '#14181f' }, '.bulle': { padding: '6px 9px', whiteSpace: 'pre-wrap' }
  }, { dark: true });
  const PHRASES = { Find: 'Chercher', Replace: 'Remplacer par', next: 'suivant', previous: 'précédent', all: 'tous', 'match case': 'casse', 'by word': 'mot entier', regexp: 'expression', replace: 'remplacer', 'replace all': 'tout remplacer', close: 'fermer',
    'current match': 'trouvé', 'on line': 'ligne', 'replaced $ matches': '$ remplacés', 'replaced match on line $': 'remplacé ligne $', 'Go to line': 'Aller à la ligne', go: 'aller', 'Folded lines': 'Lignes repliées', 'Unfolded lines': 'Lignes dépliées',
    'Fold line': 'Replier', 'Unfold line': 'Déplier', Completions: 'Propositions', Diagnostics: 'Fautes', 'No diagnostics': 'Aucune faute', 'Selection deleted': 'Sélection effacée' };

  /* ---------- ce qu'on sait d'un nom ---------- */
  const cle = m => S.genre === 'basic' || S.noms.has(m.toUpperCase()) && S.noms.get(m.toUpperCase()).s === 'instruction' ? m.toUpperCase() : m;
  const connu = m => S.noms.get(m) || S.noms.get(cle(m));
  function apprend(fiche) {
    S.fiche = fiche; S.noms = new Map(fiche.mots.map(m => [m.n, m]));
    for (const r of fiche.ressources) for (const n of [r.n, ...r.x]) S.noms.set(n, { n, b: r.n, s: r.s, f: r.f, l: r.l, d: r.d + (n.endsWith('_e') && n !== r.n ? ' ; effacement' : /_g\d+$/.test(n) ? ' ; glissement' : '') });
  }
  const explique = m => `${m.g || m.n}${m.f ? `   ${m.s}, ${m.f}` : ''}${m.d ? '\n' + m.d : ''}`;
  function nombre(m) {
    const v = /^\$[0-9a-f]+$/i.test(m) ? parseInt(m.slice(1), 16) : /^0x[0-9a-f]+$/i.test(m) ? parseInt(m, 16) : /^%[01]+$/.test(m) ? parseInt(m.slice(1), 2) : /^\d+$/.test(m) ? +m : NaN;
    return v >= 0 && v < 65536 ? `${v} = $${v.toString(16).toUpperCase().padStart(v > 255 ? 4 : 2, '0')} = %${v.toString(2).padStart(8, '0')}` : '';
  }
  function motA(etat, pos) {
    const l = etat.doc.lineAt(pos), t = l.text;
    for (const m of t.matchAll(/#?[A-Za-z_][\w]*\$?|\$[0-9A-Fa-f]+|%[01]+|0x[0-9A-Fa-f]+|\d+/g)) if (l.from + m.index <= pos && pos <= l.from + m.index + m[0].length) return { mot: m[0], from: l.from + m.index, to: l.from + m.index + m[0].length };
    return null;
  }
  const bulle = CM.hoverTooltip(async (v, pos) => {
    const m = motA(v.state, pos);
    if (!m) return null;
    let t = (v.state.doc.length && hote.valeur(m.mot)) || '';        /* valeur au débogueur d'abord */
    if (!t) t = await demandeSurvol(v, m.from);                       /* puis le serveur de langage */
    if (!t) {                                                         /* repli local : nombres, étiquettes de ligne */
      const c = connu(m.mot), l = !c && Langues.definition(v.state.doc.toString(), S.genre, m.mot);
      t = c ? explique(c) : /^[$%\d]/.test(m.mot) && !(S.genre === 'basic' && l) ? nombre(m.mot) : l ? `ligne ${l} : ${v.state.doc.line(l).text.trim()}` : '';
    }
    return t ? { pos: m.from, end: m.to, above: true, create() { const d = document.createElement('div'); d.className = 'bulle'; d.textContent = t; return { dom: d }; } } : null;
  });
  /* demande le survol au serveur de langage : pousse le texte courant (didChange) puis textDocument/hover */
  async function demandeSurvol(vue, tete) {
    if (!hote.lspDemande || !hote.lspURI(S.fichier)) return '';
    const uri = hote.lspURI(S.fichier), L = vue.state.doc.lineAt(tete);
    try {
      await hote.lsp('textDocument/didChange', { textDocument: { uri }, contentChanges: [{ text: vue.state.doc.toString() }] });
      const rep = await hote.lspDemande('textDocument/hover', { textDocument: { uri }, position: { line: L.number - 1, character: tete - L.from } });
      const c = rep && rep.result && rep.result.contents;
      return c && c.value ? c.value.replace(/\*\*/g, '') : '';         /* le serveur répond en markdown ; la bulle affiche du texte */
    } catch { return ''; }
  }

  /* ---------- points d'arrêt et ligne où la machine s'est arrêtée ---------- */
  const poseArrets = CM.StateEffect.define(), poseIci = CM.StateEffect.define();
  const PASTILLE = new (class extends CM.GutterMarker { toDOM() { const s = document.createElement('span'); s.textContent = '●'; s.className = 'arret'; return s; } })();
  const ICI = CM.Decoration.line({ class: 'cm-ici' });
  const debuts = (doc, l) => [...new Set(l)].filter(n => n >= 1 && n <= doc.lines).sort((x, y) => x - y).map(n => doc.line(n).from);
  const arrets = CM.StateField.define({ create: () => CM.RangeSet.empty, update(v, t) {
    v = v.map(t.changes);
    for (const e of t.effects) if (e.is(poseArrets)) v = CM.RangeSet.of(debuts(t.state.doc, e.value).map(p => PASTILLE.range(p)));
    return v;
  } });
  const ici = CM.StateField.define({ create: () => CM.Decoration.none, update(v, t) {
    v = v.map(t.changes);
    for (const e of t.effects) if (e.is(poseIci)) v = CM.Decoration.set(debuts(t.state.doc, [e.value]).map(p => ICI.range(p)));
    return v;
  }, provide: f => CM.EditorView.decorations.from(f) });
  function lignesArrets(s) { const l = new Set(); for (const c = s.field(arrets).iter(); c.value; c.next()) l.add(s.doc.lineAt(c.from).number); return [...l]; }
  function bascule(v, pos) { if (!hote.debogable(S.fichier)) return false; const n = v.state.doc.lineAt(pos).number, l = lignesArrets(v.state); hote.arrets(S.fichier, l.includes(n) ? l.filter(x => x !== n) : [...l, n]); marqueArrets(); return true; }
  const GOUTTIERE = [arrets, ici, CM.gutter({ class: 'cm-arrets', markers: v => v.state.field(arrets), initialSpacer: () => PASTILLE, domEventHandlers: { mousedown(v, b, e) { if (e.button) return false; e.preventDefault(); return bascule(v, b.from); } } })];
  function marqueArrets() { if (S.vue && hote.debogable(S.fichier)) S.vue.dispatch({ effects: [poseArrets.of(hote.lisArrets(S.fichier)), poseIci.of(hote.ici(S.fichier))] }); }
  function montreIci() { marqueArrets(); const l = hote.ici(S.fichier), d = S.vue && S.vue.state.doc; if (l && l <= d.lines) S.vue.dispatch({ effects: CM.EditorView.scrollIntoView(d.line(l).from, { y: 'nearest', yMargin: 60 }) }); }

  /* ---------- propositions ---------- */
  const TYPES = { routine: 'function', constante: 'constant', variable: 'variable', type: 'type', instruction: 'keyword', fonction: 'function' };
  function propose(m, apply) {
    const o = { label: m.n, type: TYPES[m.s] || 'property', detail: m.f ? m.s : S.genre === 'asm' && m.g && /\.inc$/.test(m.g) ? m.g : '', info: m.d || m.g ? () => { const d = document.createElement('div'); d.textContent = explique(m); return d; } : undefined, boost: m.f ? 2 : m.s === 'routine' ? 1 : 0 };
    if (apply && m.a) return CM.snippetCompletion(S.genre === 'c' ? `${m.n}(${m.a.map(a => '${' + a + '}').join(', ')})` : `${m.n}${m.a.length ? ' ' : ''}${m.a.map(a => '${' + a + '}').join(',')}`, o);
    return o;
  }
  const DE = { SPRITE: 'sprite', EFFACE: 'sprite', IMAGE: 'image', CARTE: 'carte', MUSIQUE: 'musique', BRUITAGE: 'bruitage', POSE: 'tuiles' };
  /* complétion : le serveur de langage décide des candidats selon le contexte ; le client garde le rendu CodeMirror (position, snippets, tri). Repli local si le serveur ne répond pas. */
  async function complete(c) {
    const l = c.state.doc.lineAt(c.pos), avant = l.text.slice(0, c.pos - l.from), m = c.matchBefore(/#?[A-Za-z_]\w*\$?/);
    if (!m && !c.explicit && !/#$/.test(avant)) return null;
    const noeud = S.genre === 'c' ? CM.syntaxTree(c.state).resolveInner(c.pos, -1).name : '';
    if (/Comment|String/.test(noeud) || (S.genre !== 'c' && (avant.match(/"/g) || []).length % 2) || (S.genre === 'asm' && /;/.test(avant))) return null;
    if (S.genre === 'asm' && /^\w*$/.test(avant) && !c.explicit) return null;    /* première colonne : une étiquette se définit, ne se complète pas */
    const from = m ? m.from : /#$/.test(avant) ? c.pos - 1 : c.pos;
    const items = await demandeCompletion(c);
    if (items) return { from, options: items.map(it => itemOption(it, c)).filter(Boolean), validFor: /^#?\w*\$?$/ };
    return completeLocal(c);
  }
  async function demandeCompletion(c) {
    if (!hote.lspDemande || !hote.lspURI(S.fichier)) return null;
    const uri = hote.lspURI(S.fichier), L = c.state.doc.lineAt(c.pos);
    try {
      await hote.lsp('textDocument/didChange', { textDocument: { uri }, contentChanges: [{ text: c.state.doc.toString() }] });
      const rep = await hote.lspDemande('textDocument/completion', { textDocument: { uri }, position: { line: L.number - 1, character: c.pos - L.from }, context: { triggerKind: c.explicit ? 1 : 2 } });
      const r = rep && rep.result;
      return r && Array.isArray(r.items) ? r.items : null;
    } catch { return null; }
  }
  function itemOption(it, c) {                                      /* un item du serveur (data brut) → une proposition CodeMirror, par le rendu habituel */
    const d = it.data || {}, suit = c.state.sliceDoc(c.pos, c.pos + 1);
    if (d.k === 'motcle') return { label: d.n, type: 'keyword' };
    if (d.k === 'local') return { label: d.n, type: /^fonction|^étiquette/.test(d.s) ? 'function' : 'variable', detail: it.detail || d.s, boost: 1 };
    const mot = S.noms.get(d.n) || { n: d.n, s: d.s, a: d.a, g: d.g, f: d.f, l: d.l, d: d.d };
    if (d.k === 'ressource') return propose(mot);
    const apply = S.genre === 'c' ? suit !== '(' : S.genre === 'basic' ? !/^[ \w]/.test(suit) : false;
    return propose(mot, apply);
  }
  function completeLocal(c) {
    const l = c.state.doc.lineAt(c.pos), avant = l.text.slice(0, c.pos - l.from), m = c.matchBefore(/#?[A-Za-z_]\w*\$?/);
    if (!m && !c.explicit && !/#$/.test(avant)) return null;
    const noeud = S.genre === 'c' ? CM.syntaxTree(c.state).resolveInner(c.pos, -1).name : '';
    if (/Comment|String/.test(noeud) || (S.genre !== 'c' && (avant.match(/"/g) || []).length % 2) || (S.genre === 'asm' && /;/.test(avant))) return null;
    const from = m ? m.from : /#$/.test(avant) ? c.pos - 1 : c.pos, tous = [...S.noms.values()];
    if (S.genre === 'basic') {
      const r = /#(SPRITE|EFFACE|IMAGE|CARTE|MUSIQUE|BRUITAGE|POSE)\s+\w*$/.exec(avant);
      if (r) return { from, options: S.fiche.ressources.filter(x => x.s === DE[r[1]]).flatMap(x => x.s === 'tuiles' ? x.x : [x.n]).map(n => propose(S.noms.get(n))), validFor: /^\w*$/ };
      if (/#(LIT|GARDE)\s+\w+[%$]?\s*,\s*\w*$/.test(avant)) return { from, options: S.fiche.ressources.filter(x => x.s === 'fichier').map(x => propose(S.noms.get(x.n))), validFor: /^\w*$/ };
      const vus = new Set(), labels = [];
      for (const t of [c.state.doc.toString(), ...Object.entries(S.autres).filter(([f]) => f !== S.fichier).map(([, t]) => t)])
        for (const x of t.matchAll(/^[ \t]*(?:\d+[ \t]*)?LABEL[ \t]+([A-Za-z]\w*)/gm)) if (!vus.has(x[1]) && vus.add(x[1])) labels.push(x[1]);
      return { from, options: [...tous.filter(x => !x.f).map(x => propose(x, !/^[ \w]/.test(c.state.sliceDoc(c.pos, c.pos + 1)))), ...labels.map(n => ({ label: n, type: 'function', detail: 'étiquette', boost: 1 }))], validFor: /^#?\w*\$?$/ };
    }
    const ici = Langues.symboles(c.state.doc.toString(), S.genre).filter(x => !S.noms.has(x.n));
    for (const [f, t] of Object.entries(S.autres)) if (f !== S.fichier) ici.push(...Langues.symboles(t, S.genre).filter(x => !S.noms.has(x.n)).map(x => ({ ...x, s: `${x.s}, ${f.slice(4)}` })));
    const vus = new Set(), siens = ici.filter(x => !vus.has(x.n) && vus.add(x.n)).map(x => ({ label: x.n, type: /^fonction|^étiquette/.test(x.s) ? 'function' : 'variable', detail: x.s, boost: 1 }));
    let noms = tous;
    if (S.genre === 'asm') {
      const op = /^[^\s;]*\s+\w*$/.test(avant);                     /* deuxième colonne : une instruction ; après : un nom */
      if (/^\w*$/.test(avant) && !c.explicit) return null;
      noms = tous.filter(x => (x.s === 'instruction') === op);
      return { from, options: [...noms.map(x => propose(x)), ...(op ? [] : siens)], validFor: /^\w*$/ };
    }
    return { from, options: [...noms.map(x => propose(x, c.state.sliceDoc(c.pos, c.pos + 1) !== '(')), ...siens, ...'if else for while do switch case default break continue return void char int unsigned signed const static struct enum typedef sizeof'.split(' ').map(x => ({ label: x, type: 'keyword' }))], validFor: /^\w*$/ };
  }

  /* ---------- fautes, pendant la frappe ---------- */
  async function controle(vue) {
    const f = S.fichier, moi = ++numero, texte = vue.state.doc.toString();
    if (!S.genre || !/^src\//.test(f)) { $('c-fautes').textContent = ''; return []; }
    $('c-fautes').textContent = 'vérification…';
    await essai.catch(() => {});                                  /* un essai à la fois ; un texte dépassé n'est pas essayé */
    if (moi !== numero || f !== S.fichier) return [];
    const r = await (essai = hote.verifie(f, texte)).catch(e => ({ taille: null, fautes: [{ f: '', l: 0, grave: true, m: e.message }] }));
    if (moi !== numero || f !== S.fichier) return [];
    const ici = r.fautes.filter(x => x.f === f), loin = r.fautes.filter(x => x.f !== f && x.grave), n = r.fautes.filter(x => x.grave).length, a = ici.length - ici.filter(x => x.grave).length;
    $('c-fautes').textContent = (n ? `${n} faute${n > 1 ? 's' : ''}` : r.taille !== null ? `sans faute, ${r.taille} octets` : '') + (a ? ` ; ${a} avertissement${a > 1 ? 's' : ''}` : '') + (loin.length ? ` ; ${loin[0].f ? loin[0].f + ':' + loin[0].l + ' : ' : ''}${loin[0].m}` : '');
    $('c-fautes').classList.toggle('faute', !!n);
    const d = vue.state.doc;
    return texte !== d.toString() ? [] : ici.map(x => { const l = d.line(Math.max(1, Math.min(d.lines, x.l))), b = l.text.length - l.text.trimStart().length; return { from: l.from + b, to: l.to, severity: x.grave ? 'error' : 'warning', message: x.m }; });
  }

  /* ---------- navigation ---------- */
  async function definition(vue) {
    const tete = vue.state.selection.main.head, m = motA(vue.state, tete);
    if (!m) return true;
    if (await demandeDefinition(vue, tete, m.mot)) return true;           /* le serveur de langage tranche ; sinon repli local */
    const l = Langues.definition(vue.state.doc.toString(), S.genre, m.mot), c = connu(m.mot);
    if (l) { va(l); return true; }
    if (c && c.f) { await hote.ouvre(c.f, c.b); return true; }
    for (const [f, t] of Object.entries(S.autres)) { const k = f !== S.fichier && Langues.definition(t, S.genre, m.mot); if (k) { await hote.ouvre(f); va(k); return true; } }
    hote.journal(c ? explique(c) : `« ${m.mot} » : définition introuvable`, !c);
    return true;
  }
  /* interroge le serveur embarqué : pousse le texte courant (didChange) puis textDocument/definition */
  async function demandeDefinition(vue, tete, mot) {
    if (!hote.lspDemande || !hote.lspURI(S.fichier)) return false;
    const uri = hote.lspURI(S.fichier), L = vue.state.doc.lineAt(tete);
    try {
      await hote.lsp('textDocument/didChange', { textDocument: { uri }, contentChanges: [{ text: vue.state.doc.toString() }] });
      const rep = await hote.lspDemande('textDocument/definition', { textDocument: { uri }, position: { line: L.number - 1, character: tete - L.from } });
      const lieu = rep && rep.result && (Array.isArray(rep.result) ? rep.result[0] : rep.result);
      if (!lieu) return false;
      const f = hote.lspFichier(lieu.uri);
      if (!f) return false;
      if (/^src\//.test(f)) { if (f !== S.fichier) await hote.ouvre(f); va(lieu.range.start.line + 1); }
      else await hote.ouvre(f, mot);                                      /* ressource : son éditeur s'ouvre sur l'élément nommé */
      return true;
    } catch { return false; }
  }
  function va(ligne) {
    const v = S.vue, l = v.state.doc.line(Math.max(1, Math.min(v.state.doc.lines, ligne)));
    v.dispatch({ selection: { anchor: l.from, head: l.to }, effects: CM.EditorView.scrollIntoView(l.from, { y: 'center' }) }); v.focus();
  }
  function plan() {
    const l = S.genre ? Langues.symboles(S.vue.state.doc.toString(), S.genre) : [], n = JSON.stringify(l);
    if (plan.vu === n) return; plan.vu = n;
    $('c-plan').replaceChildren(new Option(l.length ? 'Aller à…' : 'Aucun symbole', ''), ...l.map(x => new Option(`${x.n}   (${x.s}, ${x.l})`, x.l))); $('c-plan').disabled = !l.length;
  }
  async function partout() {
    const q = $('c-cherche').value, l = $('c-resultats');
    l.replaceChildren(); l.hidden = !q;
    if (!q) return;
    await recharge();
    const t = { ...S.autres, [S.fichier]: S.vue.state.doc.toString() };
    let n = 0;
    for (const f of Object.keys(t).sort()) t[f].split('\n').forEach((x, k) => {
      if (!x.toLowerCase().includes(q.toLowerCase()) || ++n > 200) return;
      const b = document.createElement('button'); b.textContent = `${f.replace('src/', '')}:${k + 1}  ${x.trim().slice(0, 120)}`;
      b.onclick = hote.surete(async () => { if (f !== S.fichier) await hote.ouvre(f); va(k + 1); }); l.append(b);
    });
    if (!n) l.textContent = `« ${q} » : rien dans src/`; else if (n > 200) l.append(`et ${n - 200} autres`);
  }
  async function recharge() { S.autres = await hote.textes(); }
  /* usages (Maj-F12) : les emplois du symbole au curseur, demandés au serveur de langage (mot entier, sémantique) */
  async function usages(vue) {
    const tete = vue.state.selection.main.head, m = motA(vue.state, tete);
    if (!m) return true;
    const lieux = await demandeUsages(vue, tete);
    if (lieux) { await montreUsages(m.mot, lieux); return true; }   /* le serveur tranche ; sinon repli : recherche textuelle */
    $('c-cherche').value = m.mot; await partout();
    return true;
  }
  async function demandeUsages(vue, tete) {
    if (!hote.lspDemande || !hote.lspURI(S.fichier)) return null;
    const uri = hote.lspURI(S.fichier), L = vue.state.doc.lineAt(tete);
    try {
      await hote.lsp('textDocument/didChange', { textDocument: { uri }, contentChanges: [{ text: vue.state.doc.toString() }] });
      const rep = await hote.lspDemande('textDocument/references', { textDocument: { uri }, position: { line: L.number - 1, character: tete - L.from }, context: { includeDeclaration: true } });
      return rep && Array.isArray(rep.result) ? rep.result : null;
    } catch { return null; }
  }
  async function montreUsages(mot, lieux) {
    const l = $('c-resultats'); l.replaceChildren(); l.hidden = false;
    await recharge();
    const t = { ...S.autres, [S.fichier]: S.vue.state.doc.toString() };
    let n = 0;
    for (const lieu of lieux) {
      const f = hote.lspFichier(lieu.uri);
      if (!f || ++n > 200) continue;
      const k = lieu.range.start.line, texte = (t[f] || '').split('\n')[k] || '';
      const b = document.createElement('button');
      b.textContent = `${f.replace('src/', '')}:${k + 1}  ${texte.trim().slice(0, 120)}`;
      b.onclick = hote.surete(async () => { if (f !== S.fichier) await hote.ouvre(f); va(k + 1); });
      l.append(b);
    }
    if (!n) l.textContent = `« ${mot} » : aucun usage`; else if (lieux.length > 200) l.append(`et ${lieux.length - 200} autres`);
  }

  /* ---------- éditeur ---------- */
  function tabulation(v) {                                        /* assembleur et BASIC : jusqu'à la colonne suivante ; le BASIC ne veut pas de tabulation */
    if (CM.completionStatus(v.state) === 'active') return CM.acceptCompletion(v);
    if (S.genre === 'c' || v.state.selection.ranges.some(r => !r.empty)) return CM.indentMore(v);
    v.dispatch(v.state.changeByRange(r => { const a = r.from - v.state.doc.lineAt(r.from).from, n = 8 - a % 8; return { changes: { from: r.from, insert: ' '.repeat(n) }, range: CM.EditorSelection.cursor(r.from + n) }; }));
    return true;
  }
  function entree(v) {                                            /* assembleur : la ligne suivante commence en colonne 8 */
    if (S.genre !== 'asm') return false;
    const p = v.state.selection.main, l = v.state.doc.lineAt(p.from), t = /^\s*$/.test(l.text.slice(0, p.from - l.from)) || /^;/.test(l.text) ? '\n' : '\n        ';
    v.dispatch({ changes: { from: p.from, to: p.to, insert: t }, selection: { anchor: p.from + t.length }, scrollIntoView: true, userEvent: 'input' });
    return true;
  }
  function langue() {
    const par = s => new Set(S.fiche.mots.filter(m => m.s === s).map(m => m.n));
    return S.genre === 'c' ? CM.cpp() : S.genre === 'asm' ? CM.StreamLanguage.define(Langues.asm(par('instruction'))) : S.genre === 'basic' ? CM.StreamLanguage.define(Langues.basic(par('instruction'), par('fonction'))) : [];
  }
  function extensions() {
    const faux = f => v => { f(v).catch(e => hote.journal(e.message, true)); return true; };
    return [
      CM.EditorState.phrases.of(PHRASES), CM.EditorState.tabSize.of(8), CM.indentUnit.of(S.genre === 'asm' ? '        ' : '    '), CM.EditorState.allowMultipleSelections.of(true),
      CM.keymap.of([{ key: 'Tab', run: tabulation, shift: CM.indentLess }, { key: 'F12', run: faux(definition) }, { key: 'Shift-F12', run: faux(usages) }, { key: 'F9', run: v => bascule(v, v.state.selection.main.head) }, { key: 'Ctrl-Space', run: CM.startCompletion },
        ...CM.closeBracketsKeymap, ...CM.completionKeymap, { key: 'Enter', run: entree }, ...CM.defaultKeymap.filter(k => k.key !== 'Mod-Enter'), ...CM.searchKeymap, ...CM.historyKeymap, ...CM.foldKeymap, ...CM.lintKeymap]),
      CM.lineNumbers(), CM.highlightActiveLineGutter(), CM.highlightActiveLine(), CM.highlightSpecialChars(), CM.history(), CM.foldGutter(), CM.drawSelection(), CM.dropCursor(), CM.indentOnInput(), CM.bracketMatching(), CM.closeBrackets(),
      CM.rectangularSelection(), CM.crosshairCursor(), CM.highlightSelectionMatches(), CM.search({ top: true }), CM.syntaxHighlighting(COULEURS), THEME, langue(),
      hote.debogable(S.fichier) ? GOUTTIERE : [],
      S.genre ? [CM.autocompletion({ override: [complete] }), bulle, CM.lintGutter(), CM.linter(controle, { delay: 600 })] : [],
      CM.EditorView.contentAttributes.of({ 'aria-label': `Source ${S.fichier}`, spellcheck: 'false', autocapitalize: 'off' }),
      CM.EditorView.domEventHandlers({ mousedown(e, v) { if (!(e.ctrlKey || e.metaKey) || e.button) return false; const p = v.posAtCoords({ x: e.clientX, y: e.clientY }); if (p === null || !motA(v.state, p)) return false; e.preventDefault(); v.dispatch({ selection: { anchor: p } }); definition(v).catch(x => hote.journal(x.message, true)); return true; } }),
      CM.EditorView.updateListener.of(u => { if (u.docChanged) { hote.marque(); plan(); if (hote.debogable(S.fichier)) hote.arrets(S.fichier, lignesArrets(u.state), true); } if (u.docChanged || u.selectionSet) place(); })];
  }
  function place() { const s = S.vue.state, h = s.selection.main.head, l = s.doc.lineAt(h), n = s.selection.ranges.length; $('c-place').textContent = `Ligne ${l.number}, colonne ${h - l.from + 1}` + (n > 1 ? `, ${n} curseurs` : ''); }
  function quitte() { if (S.vue && S.fichier) S.etats.set(S.fichier, { etat: S.vue.state, haut: S.vue.scrollDOM.scrollTop }); S.fichier = ''; numero++; }
  function ouvre(f, texte, fiche) {
    quitte(); S.fichier = f; S.genre = Langues.genre(f); apprend(fiche);
    texte = texte.replace(/\r\n?/g, '\n');
    const g = S.etats.get(f), garde = g && g.etat.doc.toString() === texte;      /* on retrouve curseur et annulations */
    const etat = garde ? g.etat.update({ effects: CM.StateEffect.reconfigure.of(extensions()) }).state : CM.EditorState.create({ doc: texte, extensions: extensions() });
    if (!S.vue) S.vue = new CM.EditorView({ state: etat, parent: $('code') }); else S.vue.setState(etat);
    $('c-renum').hidden = S.genre !== 'basic'; $('c-resultats').hidden = true; $('c-fautes').textContent = ''; $('c-fautes').classList.remove('faute'); plan.vu = null; plan(); place(); marqueArrets();
    requestAnimationFrame(() => { if (S.fichier === f) S.vue.scrollDOM.scrollTop = garde ? g.haut : 0; });
    if (S.genre) { CM.forceLinting(S.vue); recharge().catch(() => {}); }
  }
  function branche(h) {
    hote = h;
    $('c-plan').onchange = () => { const l = +$('c-plan').value; $('c-plan').value = ''; if (l) va(l); };
    $('c-remplace').onclick = () => { CM.openSearchPanel(S.vue); };
    $('c-cherche').onkeydown = e => { if (e.key === 'Enter') { e.preventDefault(); h.surete(partout)(); } if (e.key === 'Escape') { $('c-cherche').value = ''; $('c-resultats').hidden = true; S.vue.focus(); } };
    $('c-renum').onclick = h.surete(async () => { const a = S.vue.state.doc.toString(), b = Langues.renumerote(a); if (a !== b) S.vue.dispatch({ changes: { from: 0, to: a.length, insert: b } }); S.vue.focus(); });
  }
  return { branche, ouvre, quitte, va, marqueArrets, montreIci, oublie: f => f ? S.etats.delete(f) : S.etats.clear(), texte: () => S.vue.state.doc.toString(), etat: S,
    ecris: t => S.vue.dispatch({ changes: { from: 0, to: S.vue.state.doc.length, insert: t } }) };
})();
