# Plan agile

Une histoire est finie quand elle a ses essais automatiques, sa documentation et son entrée au journal.

## Itération 1, version 0.1.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 1.1 Je crée un projet en assembleur, en C ou en BASIC | `unites_test.go`, `test_atelier.js` |
| 1.2 J'en fais une cartouche, une cassette et une disquette qui démarrent | `chaine_test.go` : 3 langages x 3 supports x 2 moniteurs |
| 1.3 J'emploie sprites, images, formes, texte et son depuis les trois langages | `biblio_test.go` ; en BASIC, formes et son sont ceux du langage |
| 1.4 Je dessine sprites et images, j'importe une image | `test_dessin.js`, `test_atelier.js` |
| 1.5 Une erreur me mène à sa ligne | `chaine_test.go`, `test_atelier.js` |
| 1.6 Je lance mon programme sans quitter l'atelier | `test_atelier.js` |

## Itération 2, version 0.2.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.1a Je montre une carte de tuiles, plus grande que l'écran, et je la modifie en marche | `decor_test.go` : cartes au hasard comparées à un modèle, trois langages |
| 2.1b Je dessine tuiles et cartes dans l'atelier | `test_dessin.js`, `test_atelier.js` |
| 2.1c J'ai un exemple complet à imiter | `exemples/mine`, `decor_test.go` |

## Itération 3, version 0.3.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.2a Mon jeu a une musique à trois voies et des bruitages, dans les trois langages | `musique_test.go` |
| 2.2b Je compose au piano ou à la grille, et j'entends ce que jouera le Squale | `test_son.js`, `test_atelier.js`, `musique_test.go` |
| 2.2c J'importe un MIDI, j'exporte un WAV | `test_son.js`, `test_atelier.js` |

## Itération 4, version 0.4.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.7 J'écris mon code avec couleurs, propositions, explications et fautes pendant la frappe | `test_code.js`, `test_langues.js`, `projet_test.go` |
| 2.8 Mon projet réunit toutes ses ressources, et s'échange en un fichier | `projet_test.go`, `test_code.js` |

## Itération 5, version 0.5.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.9 La forge tient en un exécutable, pour Linux, Windows et macOS, et fait les mêmes fichiers qu'avant | comparaison avec la 0.4.0, [décision 0002](adr/0002-go.md) ; `make tests` ; Windows essayé sous Wine, macOS non essayé |

## Itération 6, version 0.6.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.3 Mon programme BASIC est embarqué déjà traduit : il démarre aussitôt et son texte ne prend plus de mémoire | `biblio_test.go` (programme traduit, démarrage), `chaine_test.go` |

## Itération 7, version 0.7.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.10 Chaque ressource ouverte a son onglet, et je la retrouve comme je l'ai laissée | `test_onglets.js` |

## Itération 8, version 0.8.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.5 Je débogue depuis l'atelier : points d'arrêt, pas à pas, variables et mémoire, dans les trois langages | `test_debogue.js`, `test_valeurs.js`, `reperes_test.go` |
| 2.12 L'atelier lance les programmes sans Phosquale installé | `test_atelier.js` |

## Itération 9, version 0.9.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.4 Mon programme garde des scores et lit des niveaux sur sa disquette, dans les trois langages | `fichier_test.go`, avec le moniteur libre et celui d'origine ; `test_debogue.js basic` |

## Itération 10, version 0.10.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.11 J'affiche une ressource à côté de l'éditeur, en lecture seule, pour voir la carte ou les sprites en écrivant le code | `test_apercu.js` |

## Itération 11, version 0.11.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 2.13 Le panneau de la machine s'escamote quand elle est éteinte, pour laisser la place à l'éditeur ; je le montre ou le cache, et je règle sa largeur | `test_atelier.js` |

## Itération 12, version 0.12.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.1 Je partage des ressources (sprites, sons, cartes…) entre projets par une bibliothèque commune, employées par leur nom et proposées à l'autocomplétion | `biblio_partage_test.go` |

Épopée « Bibliothèques réutilisables » (conception : `docs/adr/0005-bibliotheques.md`).

## Itération 13, version 0.13.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.2 Je partage du code entre projets : routines en assembleur (`INCLUDE`), fonctions en C (`-I` + `.c` liés), avec autocomplétion des symboles | `biblio_partage_test.go` |

## Itération 14, version 0.14.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.3 J'écris du BASIC sans numéros : `GOTO`/`GOSUB`/`ON…GOTO`/`THEN` visent des étiquettes `LABEL`, la forge les résout en numéros et refuse les étiquettes manquantes | `basic_labels_test.go` |

## Itération 15, version 0.15.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.4 Je réutilise du code BASIC : `#import nom` insère le BASIC d'une bibliothèque, ses étiquettes préfixées pour éviter les collisions | `basic_labels_test.go` |

## Itération 16, version 0.16.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 3.5 L'éditeur propose les noms d'étiquettes (`LABEL`) du document et des onglets ouverts en BASIC | `test_code.js` |

Épopée « Bibliothèques réutilisables » entièrement livrée (A–E).

## Itération 17, version 0.18.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 4.1 J'édite un projet hors de l'atelier : `sqforge lsp` sert propositions, survol et fautes à un éditeur (VS Code…) par le protocole LSP | `lsp_test.go` |

Première étape de l'épopée « Éditeur ouvert » (`docs/adr/0006-editeur-ouvert.md`).

## Itération 18, version 0.19.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 4.2 J'atteins la définition d'un symbole et je liste ses usages à travers les fichiers et les bibliothèques (`textDocument/definition`, `references`) | `lsp_test.go` |

## Itération 19, version 0.20.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.1 `biblio/asm/math.inc` : multiplication 16 bits `mul16u` et `mul16s` (signée), pour les jeux | `calcul_test.go` (exécution émulée comparée à une référence) |

Première étape de l'épopée « Bibliothèques de jeu » (`docs/adr/0007-bibliotheques-jeu.md`), issue du portage REBELWING.

## Itération 20, version 0.21.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.3 `biblio/asm/trig.inc` : `sin8`/`cos8` — A = angle (256 pas/tour) → D = sinus/cosinus en Q15 (table de 256 entrées) | `calcul_test.go` (exécution émulée comparée à la référence) |

## Itération 21, version 0.22.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.4 `biblio/asm/view.inc` : perspective `vp_k`/`persp1` (offset écran = 256·v/profondeur, réciproque 8 bits) | `calcul_test.go` (exécution émulée comparée à la référence en virgule fixe) |

## Itération 22, version 0.23.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.2 `biblio/asm/math.inc` : `div32s` — division 32/16 signée, troncature vers zéro, saturation ±32767 | `calcul_test.go` (exécution émulée : signes, division par zéro, saturation) |

## Itération 23, version 0.24.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.6a `biblio/asm/gfx.inc` : `dl_line` — trace un segment de pente quelconque (vecteur EF9365) | `gfx_test.go` (8 octants tracés et relus sur l'écran émulé) |

## Itération 24, version 0.25.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.6b `biblio/asm/gfx.inc` : liste d'affichage à slots anti-scintillement (`gfx_lists`, `dl_begin`, `dl_slot`, `dl_recopie`, `dl_flush`) | `gfx_test.go` (décor recopié conservé, mobile effacé à l'ancienne position et tracé à la neuve) |

## Itération 25, version 0.26.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.7 `biblio/asm/view.inc` : `rotation` — tourne un point (x,y) de l'angle A (Q15, arrondi au plus proche) | `calcul_test.go` (exécution émulée, tous quadrants) |

## Itération 26, version 0.27.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.6c `gfx.inc` : correctif scintillement de `dl_flush` — marquer/effacer/re-tracer en trois temps, slots employés seulement (défaut mesuré par REBELWING) | `gfx_test.go` (décor + deux mobiles) |

## Itération 27, version 0.28.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.5 `biblio/asm/clip.inc` : découpage Cohen-Sutherland à fenêtre réglable (`clip_init`, `clip_line`) | `clip_test.go` (dedans, dehors, chaque bord, diagonales, fenêtre réduite) |

## Itération 28, version 0.29.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.6d `gfx.inc` : `dl_recopie` marque le slot « inchangé » d'office ; `dl_flush` scindé en `dl_compare` (avant `trame`) / `dl_trace` (après) | `gfx_test.go` (`TestGfxScinde` : API scindée, décor recopié conservé) |

## Itération 29, version 0.30.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.3b `trig.inc` : `sinx`/`cosx` interpolés (angle 16 bits, 65536 pas par tour) | `trig_test.go` (`TestSinx` : sin et cos, fraction, rebouclage) |

## Itération 30, version 0.31.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.8 `view.inc` : accélérer `rotation` (`rot_angle`/`rot_point`, cos/sin une fois) et `persp1` (produit 16×8, décalage de 8 par relecture) — identique au bit près | `TestRotationSerie`, `TestRotation` et `TestView` inchangés |

## Itération 31, version 0.32.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.6e `gfx.inc` : octant et écarts pré-calculés dès `dl_line` et rangés dans la liste (6 octets/segment) ; `gfx_calc`/`gfx_draw` ; `GFX_SEGMAX` réglable, indicateur `gf_over` | `gfx_test.go` (`TestGfx`/`TestGfxListe`/`TestGfxScinde` inchangés + `TestGfxOver`) |

## Itérations 32–33, versions 0.33.0 et 0.34.0 : terminées

| Histoire | Vérifiée par |
|---|---|
| 8.11 `gfx.inc` : `dl_decale` — reprend un slot en le déplaçant (A=dx, B=dy), sans recalcul d'octant/écarts ; contrôle de place + `gf_over` ; pas de marquage « inchangé » (0.33.0), puis optimisée — contrôle de place unique, copie par mots (0.34.0) | `gfx_test.go` (`TestGfxDecale` : objet déplacé tracé, ancienne position effacée) |

## Itération 34, version 0.35.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| Assemblage conditionnel `IFDEF`/`IFNDEF`/`ELSE`/`ENDC` dans `internal/asm`, pour régler un paramètre de bibliothèque avant l'`INCLUDE` ; `gfx.inc` enveloppe `GFX_SEGMAX` dans `IFNDEF` | `asm_test.go` (`TestConditionnel`, `TestConditionnelInclude`, `TestConditionnelFautes`), `gfx_test.go` (`TestGfxSegmax`) |

## Itération 35, version 0.36.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 7.5 Couverture Playwright des parcours projet : ouvrir un projet existant par le sélecteur, état gardé au rechargement (projet rouvert, point d'arrêt conservé), ajout puis retrait d'un fichier (corbeille `build/corbeille`), export d'archive `.zip` puis réimport (nom pris → suffixe). Construire, lancer, poser un point d'arrêt et lire une variable étaient déjà couverts par `test_atelier.js` et `test_debogue.js` ; ce test comble les parcours manquants sans les redoubler | `test_projet.js` |

## Itération 36, version 0.37.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 4.3 Renommage d'un symbole dans tout le projet (`textDocument/rename` dans le serveur de langage), à partir de l'index des usages (4.2). Réécrit toutes les occurrences du jeton dans les sources du projet ; ne touche pas les bibliothèques partagées, et refuse de renommer un symbole qui y est défini. Nom cible validé | `lsp_test.go` (`TestServeurLangageRenommage` : WorkspaceEdit limité au projet, définition + appels, nom invalide refusé) |

## Itération 37, version 0.38.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.6f `gfx.inc` : tracé et effacement en boucle directe — `dl_trace` et `gf_erase` écrivent les registres de l'EF9365 sans appeler `gfx_draw` par segment ; les poids forts `XH`/`YH` et (à l'effacement) la couleur `NOIR` sont posés une seule fois avant la boucle, après une attente du circuit. Interface inchangée | `gfx_test.go` (`TestGfx`/`TestGfxListe`/`TestGfxScinde`/`TestGfxDecale` inchangés) |
| 8.6g `gfx.inc` : octant calculé par les seuls bits de signe de Δx et Δy (commande $11, +2 si x diminue, +4 si y diminue), écrit directement par `gfx_calc` — plus de table `dl_codes` ni de multiplication. Le Bresenham du circuit ordonne les écarts, donc un octant diagonal couvre aussi les segments horizontaux et verticaux. Pour les segments diagonaux l'octant est identique à l'ancien ; il ne change que pour un écart nul (segment droit ou point) | `gfx_test.go` (les 8 octants de `TestGfx`, dont les quatre horizontaux/verticaux, tracés correctement) |

## Itération 55, version 0.56.0 : message temporaire sur une scène animée (8.14)

| Histoire | Vérifiée par |
|---|---|
| 8.14 `outils.inc` : `msg_lance`/`msg_trame` — message réécrit chaque tour (les traits le traversent), effacé à la fin ; place/couleurs/durée au programme (`msg_x`/`msg_y`/`msg_teinte`/`msg_fond`). Proposé par REBELWING, porté en généralisant | `outils_test.go` `TestMessageTemporaire` |

## Itération 54, version 0.55.0 : o3_forme — trait plat agrandi depuis un centre (8.13)

| Histoire | Vérifiée par |
|---|---|
| 8.13 `objet3d.inc` : `o3_forme` — trait plat (octets signés autour de 0,0) agrandi (taille en seizièmes) autour d'un centre `o3_fx`/`o3_fy`, ajouté au tracé, découpé à la fenêtre. Proposé par REBELWING, porté en généralisant le centre | `objet3d_test.go` `TestObjet3dForme` |

## Itération 53, version 0.54.0 : clip — rejet trivial couvert sur les quatre côtés (8.10)

| Histoire | Vérifiée par |
|---|---|
| 8.10 : la sortie rapide de `clip_line` (acceptation/rejet triviaux sans `div32s`, toute fenêtre) existait depuis le port ; couverture rendue explicite — rejet trivial à droite, en haut, en bas, et fenêtre réduite | `clip_test.go` `TestClip` (contre une référence entière exacte) |

## Itération 52, version 0.53.0 : complétion de l'atelier basculée — épopée 4.5 close

| Histoire | Vérifiée par |
|---|---|
| 4.5 étape 2 : `code.js` `complete` demande `textDocument/completion` au serveur et rend les candidats par sa mécanique CodeMirror (position, snippets, tri) ; repli local. Fin de la bascule : propositions, survol, définition, usages passent par le serveur | `tests/test_code.js` (proposition `rectangle` + snippet) ; `lsp_test.go` (serveur) |
| Correctif : `tests/test_dessin.js` ignore les `dessins/*.fil` (texte compilé par la forge), comme `.dat` | `tests/test_dessin.js` (4/4) |

## Itération 51, version 0.52.0 : complétion du serveur rendue contextuelle (4.5, étape 1)

| Histoire | Vérifiée par |
|---|---|
| 4.5 étape 1 : `lsp.go` `completion()` contextuel (langage, colonne asm, directives BASIC → ressources, commentaires/chaînes, mots-clés C, symboles locaux via `symbolesSource`, snippets à arguments) ; les éditeurs externes en profitent, l'atelier reste inchangé | `lsp_test.go` : `TestCompletionContexte`, cas contextuels de `TestServeurLangage`/`TestLangageEmbarque` |

## Itération 50, version 0.51.0 : décision — les fautes de l'atelier ne basculent pas (4.5)

| Histoire | Vérifiée par |
|---|---|
| 4.5 : décider du sort des fautes. Le linter `controle` passe déjà par le vrai compilateur (`verifier`/`essaie`), pas de regex à supprimer, et son affichage est plus riche qu'un diagnostic brut → pas de bascule ; `publishDiagnostics` reste pour les éditeurs externes (ADR 0006) | décision consignée ; tests inchangés (aucun code touché) |

## Itération 49, version 0.50.0 : usages dans l'atelier via le serveur de langage (4.5)

| Histoire | Vérifiée par |
|---|---|
| 4.5 `code.js` : action Maj+F12 « usages du symbole au curseur » via `textDocument/references` (mot entier), résultats cliquables ; repli sur la recherche textuelle | `tests/test_code.js` (Maj+F12 donne des résultats et navigue) ; `lsp_test.go` (usages serveur) |

## Itération 48, version 0.49.0 : le survol de l'atelier passe par le serveur de langage (4.5)

| Histoire | Vérifiée par |
|---|---|
| 4.5 `code.js` : le survol (bulle) demande `textDocument/hover` au serveur embarqué — valeur du débogueur d'abord, puis serveur, puis repli local (nombres, étiquettes de ligne) | `tests/test_code.js` (survols ressource/constante/routine) ; `lsp_test.go` (survol serveur) |

## Itération 47, version 0.48.0 : démonstration objet3d et reconnaissance des modèles par l'éditeur

| Histoire | Vérifiée par |
|---|---|
| Exemple `objet3d` : maison et flèche en fil de fer qui tournent et traversent l'écran (liste d'affichage anti-scintillement) ; modèles `dessins/formes.fil` ; parti de `essais/objet` du portage (EUPL-1.2) | `TestObjet3dDemo` (construit et trace à l'écran) |
| `aide.go` : l'éditeur reconnaît les modèles `dessins/*.fil` (`objet NOM` → `NOM_d`) | `TestNomsDesRessources` (exemple `objet3d`) |

## Itération 46, version 0.47.0 : objets 3D en fil de fer (8.9)

| Histoire | Vérifiée par |
|---|---|
| 8.9 `objet3d.inc` : tourne, place, projette et trace un objet en fil de fer (remontée du portage REBELWING, interface stabilisée). `o3_matrice`/`o3_matrice3` + `o3_dessine` (avec coupe au plan proche) ; chemin rapide `o3_visible`/`o3_produits`/`o3_points`/`o3_liste` et `o3_glisse`/`o3_decale`. Réutilise trig, math, view (`rcp8`), clip, gfx | `TestObjet3dProjection` (≤ ~1 point vs calcul exact, 36 poses), `TestObjet3dEcran` (rendu bout en bout) |
| 8.9 modèles `dessins/*.fil` : compilateur de modèles en Go (`internal/forge/objet3d.go`), format texte `objet`/`point`/`trait`, émet les tables et réserve `o3_prod`/`O3_POINTS` ; la forge reste autonome (plus d'outil Python externe) | `TestModeleFil` (tables justes, fautes refusées) |

## Itération 45, version 0.46.0 : allègement du chemin du fond (8.12d)

| Histoire | Vérifiée par |
|---|---|
| 8.12d `musique.inc` : drapeau `fo_calme` — `joue` sort sans rien réécrire quand seuls des fonds d'un battement (ou rien) jouent, relancé par tout événement (`musique`, `arrete`, `son_lance`, `son_stop`, `son_fond`, `son_fond_v` si le volume change). Gains REBELWING : combat 82 968 → 79 208, tranchée 78 095 → 75 336 cycles/tour. Contrainte documentée (une écriture AY à la main n'est plus recorrigée). Épopée 8.12 close | `TestSonCalme` (`stop`, `musique`) ; non-régression `TestSonFond`, `TestSonArrete`, `TestMusiqueAsmEtBasic`, `TestRegistres` |

## Itération 44, version 0.45.0 : avance sous l'interruption de trame (8.12c) + correctif arrete

| Histoire | Vérifiée par |
|---|---|
| 8.12c `musique.inc` : `son_trame` installe l'avance du son sous l'interruption de trame EF9365 ($EFFA, bit 5 de CTRL1, après `prepare`) ; la routine acquitte (lit EF), appelle `joue`, remet AYREG à 14 (protège `touches`) ; chaînage documenté ; `cadence` reste à 1, plus d'appel manuel à `joue`. Épopée 8.12 complète | `TestSonTrame` (le son avance seul, boucle `BRA ici`, sans appel à `joue`) |
| Correctif `musique.inc` : `arrete` coupe aussi les fonds (`fo_on` remis à 0) — défaut de 0.44.0 repéré par REBELWING | `TestSonArrete` |

## Itération 43, version 0.44.0 : bruitage de fond en boucle (8.12b)

| Histoire | Vérifiée par |
|---|---|
| 8.12b `musique.inc` : `son_fond` (X=.son, B=voie, A=volume) installe un bruitage de fond en boucle, priorité la plus basse, volume à l'échelle (`vol×(r+1)/16`) ; un `son_lance` par-dessus le couvre et le fond reprend seul à la fin (état de voie à deux niveaux). `son_fond_v` règle le volume en marche ; `son_stop` arrête aussi le fond. Préfixes `son_`/`fo_` (collisions « cadence » signalées par REBELWING). Reste : `son_trame` (interruption) | `TestSonFond` (« boucle » : échelle de volume et boucle ; « reprise » : fond revenu après un bruitage par-dessus) |

## Itération 42, version 0.43.0 : moteur de bruitages multi-voies à priorités (8.12a)

| Histoire | Vérifiée par |
|---|---|
| 8.12a `musique.inc` : `son_lance` (X=.son, B=voie, A=priorité) lance un bruitage sur n'importe quelle voie ; remplace si priorité ≥ (à égalité le nouveau l'emporte), ne coupe pas un plus prioritaire, la musique reprend la voie à la fin ; écriture sans masquage. `son_stop` (B=voie). Bruit et mélangeur à la voie active la plus prioritaire. `bruitage` conservé en compat (voie C, priorité 0). Demande REBELWING, brique agnostique. Reste : fond en boucle, avance sous interruption de trame | `TestSonMultiVoies` (voies A et B simultanées), `TestSonPriorite` (refus du moins prioritaire, remplacement à égalité) ; non-régression voie C par `TestRegistres`/`TestMusiqueAsmEtBasic` |

## Itération 41, version 0.42.0 : 4.5b — la définition passe par le serveur

| Histoire | Vérifiée par |
|---|---|
| 4.5b (définition) L'atelier délègue la définition (F12) au serveur embarqué : mini-client LSP dans `atelier.js` (POST `/api/langage`, décodage des cadres, URI `file://` bâtie sur `E.dossier`), et `code.js` pousse le texte courant (`didChange`) puis demande `textDocument/definition` (source → ligne, ressource → son éditeur). Repli sur l'ancienne logique locale si le serveur ne tranche pas. F12 devient asynchrone. En mode embarqué, `didOpen`/`didChange` ne construisent plus les fautes (elles restent sur `/verifier`). Reste à basculer : complétion, survol, usages, fautes | `tests/test_code.js` (F12 vers fonction et vers ressource, via la route) |

## Itération 40, version 0.41.0 : socle de 4.5

| Histoire | Vérifiée par |
|---|---|
| 4.5a (socle) L'atelier embarque le serveur de langage en procédure (`NouveauLangage` : même logique que `sqforge lsp`, fautes calculées tout de suite, un appel à la fois) et l'expose sur `POST /api/langage` (transport HTTP, déjà en place ; pas de WebSocket ni de dépendance). Additif : `code.js` n'est pas encore touché. La bascule de `code.js` (complétion, puis définition/usages/renommage/survol, puis fautes) du regex vers cette route viendra aux étapes suivantes de 4.5 | `lsp_test.go` (`TestLangageEmbarque`), `serveur_test.go` (`TestLangageRoute`) |

## Itération 39, version 0.40.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 8.6h `gfx.inc` : `dl_recopie` et `gf_diff` avancent par enregistrement de `GFX_REC` octets, en mots (`LDD`/`STD`, `LDD`/`CMPD`), au lieu d'octet par octet (comme `dl_decale` en 0.34.0). Interface, registres gardés et variables inchangés ; `gf_nlen` sert de borne de fin dans `gf_diff`. Suppose la longueur d'un slot multiple de `GFX_REC` (vrai par construction) et `GFX_REC`=6 | `gfx_test.go` (`TestGfxListe`/`TestGfxScinde` inchangés : décor recopié conservé, mobile déplacé effacé puis re-tracé) |

## Itération 38, version 0.39.0 : terminée

| Histoire | Vérifiée par |
|---|---|
| 4.4 Extension VS Code minimale (`editeur-vscode/` : manifeste + `extension.js`) qui lance `sqforge lsp` via `vscode-languageclient` et le branche sur les fichiers `.asm`/`.inc`/`.c`/`.h`/`.bas` d'un projet (activation sur présence de `sqforge.toml`). Aucune logique métier dans l'extension : tout vient du serveur. Réglage `sqforge.chemin` pour l'exécutable | `tests/test_vscode.js` (manifeste ; `activate()` simulant `vscode`/`vscode-languageclient` branche bien `sqforge lsp` sur les cinq extensions ; smoke test du handshake `initialize` du binaire) |

## À venir, à ordonner avec l'utilisateur

Backlog issu de la critique « sqforge vs l'état de l'art » (2027-01-02). Ordonné par priorité. Chaque épopée mérite une conception (ADR) avant d'être entamée, comme l'épopée 3 (`docs/adr/0005-bibliotheques.md`).

### Épopée 4 — Éditeur ouvert (serveur de langage)

But : remplacer l'outillage à base d'expressions régulières par du sémantique, et le rendre réutilisable hors de l'atelier (VS Code et autres). C'est le plus gros levier identifié. Conception : `docs/adr/0006-editeur-ouvert.md`.

| Histoire | Intérêt |
|---|---|
| 4.5 L'atelier consomme le même serveur que VS Code, sans double implémentation (socle livré en 0.41.0 ; définition basculée en 0.42.0 ; reste complétion, survol, usages et fautes de `code.js` à porter sur `/api/langage`) | une seule source de vérité pour l'outillage |

### Épopée 5 — Automatisation de bout en bout (pilotage headless)

But : piloter un programme émulé sans l'atelier, pour la CI, les démos et les tests de jeu. La brique existe déjà côté tests (`tests/pilote.c` sait injecter touches et manette) mais n'est pas exposée par la CLI.

| Histoire | Intérêt |
|---|---|
| 5.1 `sqforge` rejoue un scénario d'entrées (touches/manette, image par image) en headless | tester une boucle de jeu, pas seulement un écran figé |
| 5.2 J'enregistre un GIF/APNG reproductible d'une exécution scriptée | démos et documentation vivantes |
| 5.3 Un test vérifie l'état après un scénario d'entrées rejoué | couverture du gameplay en CI |
| 5.4 Je joue une séquence d'entrées horodatées et j'asserte l'état **affiché** (texte, segments, page courante : titre, HUD, pause, boucle d'attraction) | tester l'IHM du jeu, pas que la logique (demandé par bmarty via REBELWING) |
| 5.5 `sqforge tester` : compiler un `tests/` C du projet contre le cœur d'émulation, avec accès au `.bin`, au `.sym` (résolution de symboles), à la mémoire et à l'état machine | cadre de test de fidélité par projet (gabarit TANKHUNTER) |

### Épopée 6 — Débogueur avancé

But : compléter le débogueur (déjà riche : points d'arrêt, pas à pas, registres, mémoire, variables — histoire 2.5, 0.8.0) vers le niveau des moniteurs VICE/MAME.

| Histoire | Intérêt |
|---|---|
| 6.1 J'écris dans la mémoire et les registres depuis le débogueur (poke) pour tester une hypothèse sans recompiler | le débogueur est aujourd'hui en lecture seule |
| 6.2 Je pose des points d'arrêt conditionnels (sur une expression ou une valeur d'adresse) | arrêts ciblés, pas seulement « quand ça change » |
| 6.3 Je reviens en arrière dans l'exécution (rembobinage par instantanés d'état) | diagnostic des bugs fugaces |

### Épopée 7 — Qualité de la chaîne et écosystème

| Histoire | Intérêt |
|---|---|
| 7.1 Mes tests vérifient l'état par nom de variable (via les repères), au lieu d'adresses en dur (`0xC300`…) | tests robustes aux changements de mapping |
| 7.2 Je réduis la taille du code C : CMOC optimise déjà par défaut (peephole), mais le surcoût de promotion entière sur les comparaisons d'octets reste ; mesurer, et documenter les patrons C économes | perf du C sans réécrire en asm |
| 7.3 Je publie une bibliothèque et je la retrouve par un registre versionné, avec dépendances déclarées | le partage est local, sans versions ni dépendances (écarté par l'ADR 0005) |
| 7.4 L'atelier montre le budget cycles (cycles par trame, trames en retard) | indispensable à 0,875 MHz ; faisable, le cœur compte les cycles par instruction |

### Épopée 8 — Bibliothèques de jeu (calcul, vecteurs)

But : fournir, dans la bibliothèque standard `biblio/asm`, la « math box » et l'affichage vectoriel dont tout jeu 3D a besoin, éprouvés sur le portage REBELWING. Conception : `docs/adr/0007-bibliotheques-jeu.md`.

Bibliothèques livrées (0.20.0 à 0.33.0) : `math.inc`, `trig.inc` (`sin8`/`cos8`/`sinx`/`cosx`), `view.inc` (`vp_k`/`persp1`/`rotation`/`rot_angle`/`rot_point`), `gfx.inc` (tracé + liste d'affichage anti-scintillement, segments pré-calculés), `clip.inc`. Restent des optimisations et briques candidates ci-dessous, issues des mesures du portage.

Gains mesurés par REBELWING : après 0.31.0, le calcul d'un TIE (54 points) passe de 139 678 à 103 419 cycles (−26 %). Après 0.32.0, pour trois objets de 30 segments, `dl_trace` tombe de 36 568 à 22 006 cycles (−40 %) tandis que la construction de liste monte de 41 093 à 50 915 (le pré-calcul s'y déplace) ; bilan du tour 112 099 → 106 627 (7,8 → 8,2 images/s), et les images aux objets incomplets passent de 23 % à 15 %. Tests du portage inchangés dans les deux cas. Après 0.33.0, `dl_decale` coûte ~2 217 cycles pour un objet de 30 segments (contre ~17 458 pour refaire la liste) : trois objets 106 627 → 98 058 cycles/tour (8,2 → 8,9 images/s) quand ils ne touchent pas les bords. Après 0.38.0 (boucle directe de tracé/effacement, proposée et mesurée par REBELWING), l'effacement plus le re-tracé de trois objets passent de 21 511 à 11 558 cycles (10,0 → 11,0 images/s), et les images aux objets incomplets de 19 % à 9 %. L'octant par bits de signe (0.38.0) vise ~125 cycles au lieu de ~315 par segment dans `dl_line`, d'après le compte d'instructions du portage. Ces chiffres sont des mesures du portage ; de notre côté, les tests `gfx_test.go` confirment que le rendu reste exact (aucune image fausse). La boucle directe suppose que les poids forts `XH`/`YH` de l'EF9365 restent nuls d'un trait à l'autre, ce qui est vrai pour des points 0..255 sur l'émulateur, non vérifié sur un circuit réel. Après 0.40.0 (recopie et comparaison par mots, proposées et mesurées par REBELWING) : `dl_recopie` d'un slot fixe de 25 segments 4 183 → 1 658 cycles, `dl_compare` d'une scène chargée 15 904 → 8 158, tour complet de cette scène 162 344 → 148 330, jeu normal 79 605 → 78 037, tirs serrés 88 520 → 84 357 (une attente de trame dans la boucle absorbe une partie du gain). Tests du portage inchangés ; nos `gfx_test.go` confirment décor conservé et changements détectés.

Candidats issus du portage (à ordonner par l'utilisateur, non bloquants) :

| Histoire | Intérêt |
|---|---|
| 8.9 `objet3d.inc` : objets 3D fil de fer (rotation en espace modèle, projection, coupe au plan proche, glisse/décale) + modèles `dessins/*.fil` compilés par la forge — **livré 0.47.0** | livré ; interface éprouvée par REBELWING dans son jeu (leur ADR 0009) |
| 8.10 `clip.inc` : sortie rapide pour un trait entièrement dedans ou entièrement d'un même côté dehors, valable pour toute fenêtre (sans `div32s`) — **déjà fourni par le port** (`clip_line` : acceptation triviale `ORA c1`, rejet trivial `ANDA c1`, avant tout `div32s`), **couverture rendue explicite pour les quatre côtés en 0.54.0** | REBELWING : tri manuel (fenêtre 0..255 seulement) faisait passer « découpage + liste » de 67 298 à 40 435 cycles / 94 segments ; la bibliothèque offre la version générale |
| 8.12 `musique.inc` : moteur de bruitages multi-voies à priorités (demande REBELWING) — **complet**. 8.12a son_lance/son_stop, priorités, mélangeur arbitré (0.43.0) ; 8.12b son_fond/son_fond_v, fond en boucle qui reprend après un bruitage (0.44.0) ; 8.12c son_trame, avance sous l'interruption de trame (0.45.0) + correctif arrete | livré, validé par REBELWING sur son jeu (effets, priorités, volume du fond, interruption, coûts mesurés) |
| 8.13 `objet3d.inc` : `o3_forme`, trait plat agrandi depuis un centre (explosion, objet qui approche, titre) — **livré 0.55.0** ; proposé par REBELWING (`gonfle`/`gonfle_c`), porté en généralisant le centre | livré ; REBELWING remplacera ses copies et dira si ses huit tests et ses cadences sont inchangés |
| 8.14 `outils.inc` : message temporaire par-dessus une scène animée (`msg_lance`, `msg_trame`, `msg_x`/`y`/`teinte`/`fond`) — **livré 0.56.0** ; proposé par REBELWING (`annonce`/`messages`), porté en généralisant place, couleurs et durée ; réécrit le texte chaque tour car les traits le traversent | livré ; REBELWING remplacera ses copies et dira si ses huit tests et ses cadences sont inchangés |
| 8.12d `musique.inc` : alléger le chemin du fond (drapeau `fo_calme`, `joue` saute les trames stables) — **livré 0.46.0**, gains mesurés par REBELWING (combat 82 968 → 79 208, tranchée 78 095 → 75 336) | livré ; l'API n'a pas changé |

### Divers

| Histoire | Intérêt |
|---|---|
| 2.6 Essai sur un vrai Squale ou sur FPGA | rien n'y a été essayé |
| I/O Importer une source 6809 externe (désassemblage AS09/S19) vers la syntaxe de la forge | reprendre du code existant |
| Nom Champ d'affichage `titre` distinct du `nom` (≤ 8 car., aussi nom de fichier FLEX) | projets dont le nom public dépasse 8 caractères (signalé par REBELWING) |
