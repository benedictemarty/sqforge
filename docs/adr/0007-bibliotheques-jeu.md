# 0007 : bibliothèques de jeu (calcul, vecteurs)

Date : 2027-01-02. État : accepté. Livré : 8.1 multiplication (0.20.0) ; 8.3 sinus/cosinus `sin8`/`cos8` (0.21.0) ; 8.4 perspective `vp_k`/`persp1` (0.22.0) ; 8.2 division `div32s` (0.23.0) ; 8.6a tracé de segment `dl_line` (0.24.0) ; 8.6b liste d'affichage à slots (0.25.0) ; 8.7 rotation `rotation` (0.26.0) ; 8.6c correctif scintillement (0.27.0) ; 8.5 découpage `clip.inc` (0.28.0) ; 8.6d affinage anti-scintillement (0.29.0) ; 8.3b `sinx`/`cosx` interpolés (0.30.0) ; 8.8 accélération `rotation`/`persp1` (0.31.0). Épopée 8 close.

Accélération 0.31.0 (demande REBELWING, ~2 590 cycles/point, 3,9 images/s pour un objet de 54 points ; résultats identiques au bit près, vérifiés par les tests existants inchangés) :
- `rotation` est scindée en `rot_angle` (A = angle → `rot_cs`/`rot_sn` une fois) et `rot_point` (X → point, par point) ; `rotation` les enchaîne, API inchangée. Un objet de N points ne calcule plus cos/sin que 1 fois au lieu de N (`TestRotationSerie`).
- `persp1` : le produit v·kk se fait en deux MUL (16×8, kk tient sur 8 bits) au lieu de `mul16s` (quatre MUL + correction de signe), avec correction de signe pour v négatif ; et le décalage de 8 bits devient la relecture de `m_r+1` au lieu de la lecture de `m_r+2`, ne laissant que `ps` tours de boucle au lieu de 8 + `ps`.

`sinx`/`cosx` (trig.inc, après math.inc) : angle sur 16 bits (octet haut = pas entier, octet bas = fraction), 65536 pas par tour. Interpolation linéaire entre `sintab[idx]` et `sintab[idx+1]` (index rebouclé) : delta = s1 − s0, résultat = s0 + (delta·fraction) >> 8 via `mul16s`, le décalage de 8 étant une relecture de `m_r+1`. `sin8`/`cos8` restent autonomes (sans math.inc).

Affinage 0.29.0 (scintillement résiduel avec un décor fixe APRÈS les mobiles, mesuré par REBELWING) : la comparaison des slots, longue sur un gros décor, se faisait dans `dl_flush` après le retour du faisceau et décalait l'effacement/re-tracé. Deux corrections : (1) `dl_recopie` marque son slot « inchangé » d'office (`gf_rec`), évitant toute comparaison d'octets du décor ; (2) `dl_flush` se scinde en `dl_compare` (ferme la trame, marque les slots modifiés — à appeler AVANT `trame`) et `dl_trace` (efface puis re-trace d'affilée — APRÈS `trame`) ; `dl_flush` enchaîne les deux pour qui ne sépare pas. Le jeu met ainsi la comparaison hors de la fenêtre critique.

`clip.inc` : découpage Cohen-Sutherland à fenêtre réglable (`clip_xmin`/`xmax`/`ymin`/`ymax`, bornes incluses, `clip_init` pour 0..255). `clip_line` rend `clip_seg` (4 octets prêts pour `dl_line`) et `clip_vis`. Les points de coupe utilisent `mul16s` puis `div32s` (d'où la dépendance à `math.inc`) : fenêtre vraiment réglable, comme promis dans la critique, et non l'optimisation « octet de poids fort » valable seulement pour l'écran entier. Un piège trouvé et corrigé : `clip_code` accumulait le code dans B, que `LDD ccy` écrasait ; corrigé en accumulant dans une variable.

`rotation` (view.inc) tourne un point (x,y) de l'angle A en Q15 : x' = x·cos − y·sin, y' = x·sin + y·cos, via `mul16s`. Arrondi au plus proche (on ajoute 2^14 avant le décalage de 15, au lieu de tronquer) — REBELWING l'avait demandé pour éviter le biais que montre l'offset de `persp1` (décalage arithmétique vers −∞). Conséquence : `view.inc` dépend maintenant de `trig.inc` en plus de `math.inc` (mais `vp_k`/`persp1` seuls n'ont besoin que de `math.inc`). Choix assumé : `view.inc` est la boîte 3D, la trigo en fait naturellement partie.

Correctif 0.27.0 (scintillement de `dl_flush`, défaut mesuré au débogueur par REBELWING) : la version 0.25.0 comparait et effaçait les slots dans une même boucle, puis re-traçait — un mobile restait donc éteint pendant toute la comparaison (longue sur les slots vides), et le faisceau passait dans ce trou, d'où un clignotement une image sur deux. Correction, suivant la piste du pair : trois temps séparés — marquer les slots modifiés, PUIS effacer, PUIS re-tracer d'affilée, sans comparaison entre l'effacement et le re-tracé ; et ne parcourir que les slots employés (max des deux listes). Convention à respecter côté jeu, documentée : appeler `trame` juste avant `dl_flush`, et donner les premiers slots aux objets mobiles. La vérification fine (trame par trame) est du ressort du jeu ; le test `gfx_test.go` couvre l'état final (décor conservé, mobiles effacés puis re-tracés).

Liste d'affichage (gfx.inc, convention arrêtée avec REBELWING, façon TANKHUNTER) : une seule page (pas de double tampon : l'EF9365 trace sur la page affichée). Anti-scintillement par **slots** : chaque objet occupe un slot fixe d'une trame à l'autre. `dl_flush` compare slot par slot la liste neuve à la précédente, efface (re-trace en noir) les seuls slots modifiés, puis re-trace toute la liste — le décor immobile ne clignote pas, et tout trou laissé par un effacement est aussitôt réparé par le re-tracé complet. `dl_line` sert des deux façons : tracé immédiat hors liste, ajout au slot courant entre `dl_begin` et `dl_flush` (choix qui évite de casser l'usage immédiat déjà livré). Le fond est supposé noir. Deux listes de segments et deux tables d'offsets, réservées par l'assembleur (RMB) dans le programme, donc pas d'adresse à coordonner.

`dl_line` (gfx.inc) trace un segment de pente quelconque via la commande « vecteur » de l'EF9365 (Bresenham câblé dans le circuit) : octant déduit des signes de Δx et Δy, écarts calculés en non signé (un segment peut traverser tout l'écran). C'est la primitive qui manquait : la bibliothèque standard ne savait tracer que des traits horizontaux. La liste d'affichage à slots (tracer la nouvelle image, effacer l'ancienne, anti-scintillement) viendra par-dessus. `div32s` a été généralisé à partir de la version éprouvée de REBELWING (TANKHUNTER), mais sans son raccourci « 8 tours » non justifié par le raisonnement : 16 itérations maîtrisées, signe gardé sur la pile (aucune variable de travail en plus).

Convention de `persp1` (tranchée avec REBELWING) : **rend l'offset signé**, pas la coordonnée déjà centrée. Le centrage (x = 128 + offset, y = horizon − offset) reste à l'appelant, car la vue 3D et le HUD/radar n'ont ni le même centre ni la même échelle ; un offset composable sert les deux. Focale 256.

Besoin : un vrai jeu 3D vectoriel (portage REBELWING, Star Wars arcade → Squale, mené dans une session voisine) a besoin d'une « math box logicielle » (multiplication et division 16 bits signées, sinus/cosinus, réciproque pour la perspective) et d'un affichage vectoriel anti-scintillement (liste d'affichage à slots, découpage Cohen-Sutherland). Le partage de bibliothèques existe depuis l'épopée 3 (ADR 0005) : le mécanisme est là, le **contenu** manque. Ces briques, éprouvées dans le portage, remontent en bibliothèque SqForge.

## Décisions

- **Dans la bibliothèque standard embarquée `biblio/asm`**, pas en bibliothèque externe `bibliotheques/`. Un projet écrit simplement `INCLUDE "math.inc"` : aucune dépendance à déclarer, aucune copie à placer, et surtout le code est **embarqué dans l'exécutable sqforge et couvert par ses tests**. (Choix arrêté avec la session REBELWING, qui a adapté son projet en ce sens.)
- **Fichiers** : `math.inc` (multiplication, division), `trig.inc` (sinus/cosinus Q15), `view.inc` (perspective, réciproque), `clip.inc` (découpage Cohen-Sutherland), `gfx.inc` (liste d'affichage à slots sur l'EF9365).
- **Conventions** : gros-boutien (poids fort à l'adresse basse, comme `LDD`/`STD`) ; angles et sinus en Q15 ; résultat d'un produit sur 32 bits dans `m_r`.
- **Variables de travail en adressage étendu, dans un bloc fixe réservé** ($C200-$C20F pour `math.inc`), **pas en page zéro**. Une routine partagée doit être appelable à tout moment — y compris pendant un tracé, où la page directe vaut $F0 ; l'adressage étendu est indépendant de DP. C'est le point de généralisation par rapport au code d'origine du portage, qui optimisait en page zéro. Le projet réserve le bloc ; on documente son adresse.
- **Correction prouvée sur l'émulateur.** Chaque routine est vérifiée par un test qui l'assemble, l'exécute sur le cœur 6809 de Phosquale sur des jeux d'entrées, lit le résultat en mémoire et le compare à une référence calculée en Go (`calcul_test.go`). Aucune confiance aveugle dans l'assembleur écrit à la main.
- **Découpage à fenêtre réglable.** Le découpage Cohen-Sutherland sera généralisé avec un vrai `CMPD` sur `clip_xmin..clip_ymax`, et non l'optimisation « octet de poids fort » valable seulement quand la fenêtre est l'écran entier.

## Découpage (épopée 8, au plan agile)

- **8.1 Multiplication** : `mul16u`, `mul16s` (produit non signé + correction de signe). *Fait (0.20.0).*
- **8.2 Division** : `div32s` (32/16 signé, tronqué vers zéro, saturé ±32767).
- **8.3 Trigonométrie** : `sin8`/`cos8`, `sinx`/`cosx`, tables Q15 générées.
- **8.4 Perspective** : `persp1`, `vp_k`, table de réciproques `rcp8`.
- **8.5 Découpage** : `clip_line` Cohen-Sutherland, fenêtre réglable.
- **8.6 Liste d'affichage** : slots anti-scintillement sur l'EF9365 (effacement des seuls segments modifiés, échange de deux listes).

## Collaboration

REBELWING (projet `starwar09`) est le **premier consommateur** : il câble ces routines, remonte tout écart de convention ou manque d'API par message, et fournit des cas de test (projection, découpage, affichage au pixel) qui serviront de gabarit à la future commande `sqforge tester` (épopées 5 et 7). Frontières : SqForge ne touche pas à `starwar09`, REBELWING ne touche pas à sqforge ; chacun commite chez soi ; bmarty tranche les vraies décisions (priorité, nommage public, fidélité).

## Alternatives écartées

- **Bibliothèque externe `bibliotheques/calcul`** (façon ADR 0005) : ne serait ni embarquée ni testée dans sqforge, et imposerait une copie sur disque. Rejeté au profit de la bibliothèque standard.
- **Variables de travail en page zéro** : plus rapide, mais l'adressage direct dépend de DP, donc dangereux pour une routine appelable pendant un tracé. Rejeté pour la lib standard (un projet peut toujours se faire un raccourci page zéro localement).
- **Réécrire les routines de zéro plutôt que partir du code éprouvé du portage** : pour les routines délicates (division, découpage), on part de la version prouvée fournie par REBELWING et on la généralise, au lieu d'inventer.
