; SPDX-License-Identifier: EUPL-1.2
; Tracé de segments et liste d'affichage anti-scintillement, pour les jeux vectoriels (fil de fer). INCLUDE "gfx.inc".
; À appeler après « prepare » (plume baissée, tracé en couleur). Le fond est supposé NOIR (l'effacement trace en noir).
;
; Deux usages de dl_line :
;  - hors liste (aucun dl_begin en cours) : trace le segment tout de suite.
;  - entre dl_begin et dl_flush : ajoute le segment au slot courant ; dl_flush trace.
;
; dl_line : couleur dans A, X -> 4 octets x0, y0, x1, y1 (x 0..255 ; y 0 en bas, 255 en haut). A, B, X, U gardés.
;
; Liste d'affichage (anti-scintillement par slots) :
;  gfx_lists  : à l'initialisation, une fois. Remet les deux listes à vide.
;  dl_begin   : début d'une trame ; slot courant = 0.
;  dl_slot    : A = numéro de slot (croissant). Un slot = un objet fixe d'une trame à l'autre.
;  dl_line    : ajoute le segment courant au slot (voir ci-dessus).
;  dl_recopie : reprend tel quel le slot de la trame précédente (décor immobile, pas de scintillement).
;  dl_decale  : reprend le slot précédent en le déplaçant (A = dx, B = dy signés) sans recalcul (objet qui glisse).
;  dl_flush   : efface (re-trace en noir) les seuls slots modifiés, re-trace toute la liste, échange les deux listes.
; Boucle par trame : dl_begin ; pour chaque objet : dl_slot n ; (dl_line... ou dl_recopie) ; puis dl_flush.
;
; Chaque segment rangé dans une liste occupe GFX_REC octets : couleur, x0, y0, commande EF9365 (octant),
; |Δx|, |Δy|. dl_line pré-calcule l'octant et les écarts UNE fois ; le tracé et l'effacement ne font plus
; qu'écrire les registres (dl_trace raccourci d'autant). Capacité d'une liste : GFX_SEGMAX segments. Un
; segment qui dépasse est abandonné sans bruit et gf_over passe à 1 (remis à 0 par dl_begin) : le jeu peut
; le lire après avoir bâti sa trame. Le projet peut régler la capacité en définissant GFX_SEGMAX avant
; l'INCLUDE (p. ex. « GFX_SEGMAX EQU 500 ») ; sinon le défaut ci-dessous s'applique.

GFX_SLOTS EQU 16                ; slots au plus
GFX_REC EQU 6                   ; octets par segment : couleur, x0, y0, commande (octant), |Δx|, |Δy|
        IFNDEF GFX_SEGMAX
GFX_SEGMAX EQU 320              ; segments au plus par liste (>= 120 garantis ; couvre plusieurs objets)
        ENDC
GFX_BUF EQU GFX_SEGMAX*GFX_REC  ; octets de segments par liste

; ---------- aiguillage dl_line ----------
dl_line TST gf_open
        BNE dll_b
        JMP gfx_seg             ; aucune liste ouverte : tracé immédiat
dll_b   STA gf_col2
        PSHS A,B,X,U
        LDD gf_new              ; reste-t-il la place d'un enregistrement ?
        SUBD gf_nseg
        CMPD #GFX_BUF-GFX_REC
        BLS dll_ok
        LDA #1                  ; dépassement : marquer et abandonner sans bruit
        STA gf_over
        BRA dll_e
dll_ok  JSR gfx_calc            ; X -> x0,y0,x1,y1 -> dl_cmd, dl_dx, dl_dy (octant et écarts, une fois)
        LDU gf_new
        LDA gf_col2
        STA ,U+                 ; couleur
        LDA ,X                  ; x0
        STA ,U+
        LDA 1,X                 ; y0
        STA ,U+
        LDA dl_cmd              ; commande EF9365 (octant)
        STA ,U+
        LDA dl_dx               ; |Δx|
        STA ,U+
        LDA dl_dy               ; |Δy|
        STA ,U+
        STU gf_new
dll_e   PULS A,B,X,U,PC

; ---------- tracé d'un segment (EF9365) ----------
; gfx_calc : X -> x0, y0, x1, y1 -> dl_cmd (commande « vecteur » de l'EF9365), dl_dx (|Δx|), dl_dy (|Δy|).
; L'octant est déduit des seuls BITS DE SIGNE de Δx et Δy : commande de base $11 (octant impair « +x +y »),
; +2 si x diminue (x1 < x0), +4 si y diminue (y1 < y0). Le Bresenham du circuit ordonne |Δx| et |Δy| lui-même
; à partir des deux écarts, si bien qu'un octant diagonal couvre aussi les segments horizontaux ou verticaux
; (écart nul). Plus de table ni de multiplication. Écarts NON signés (plein écran). X et U gardés. Le calcul
; est séparé du tracé pour que dl_line le fasse UNE fois et range le résultat.
gfx_calc PSHS A,B,X,U
        TFR X,U                 ; U -> x0, y0, x1, y1
        LDA #$11                ; commande « vecteur », octant « +x +y »
        LDB ,U                  ; axe x : x0 - x1 (non signé)
        SUBB 2,U
        BLS dlx_c               ; x0 <= x1 : x croît (ou écart nul)
        ADDA #2                 ; x diminue
        STB dl_dx               ; |Δx| = x0 - x1 (déjà dans B)
        BRA dlx_d
dlx_c   LDB 2,U                 ; |Δx| = x1 - x0
        SUBB ,U
        STB dl_dx
dlx_d   LDB 1,U                 ; axe y : y0 - y1
        SUBB 3,U
        BLS dly_c               ; y0 <= y1 : y croît (ou écart nul)
        ADDA #4                 ; y diminue
        STB dl_dy               ; |Δy| = y0 - y1
        BRA dly_d
dly_c   LDB 3,U                 ; |Δy| = y1 - y0
        SUBB 1,U
        STB dl_dy
dly_d   STA dl_cmd
        PULS A,B,X,U,PC

; gfx_draw : A = couleur, X -> x0, y0, cmd, |Δx|, |Δy| (5 octets prêts). Écrit les registres de l'EF9365.
gfx_draw PSHS A,B,X,U
        STA dl_col
dl_att  LDA EF                  ; attendre le circuit
        BITA #4
        BEQ dl_att
        LDA dl_col
        STA REG1
        CLR XH
        CLR YH
        LDA ,X                  ; départ x0
        STA XL
        LDA 1,X                 ; y0
        STA YL
        LDA 3,X                 ; |Δx|
        STA DELTAX
        LDA 4,X                 ; |Δy|
        STA DELTAY
        LDA 2,X                 ; commande (octant)
        STA EF
        PULS A,B,X,U,PC

; gfx_seg : couleur dans A, X -> x0, y0, x1, y1. Tracé immédiat (calcul puis écriture).
gfx_seg PSHS A,B,X,U
        JSR gfx_calc            ; -> dl_cmd, dl_dx, dl_dy
        LDU #dl_rec             ; bâtir x0, y0, cmd, |Δx|, |Δy|
        LDA ,X
        STA ,U                  ; x0
        LDA 1,X
        STA 1,U                 ; y0
        LDA dl_cmd
        STA 2,U
        LDA dl_dx
        STA 3,U
        LDA dl_dy
        STA 4,U
        LDA ,S                  ; couleur d'origine (poussée par PSHS)
        LDX #dl_rec
        JSR gfx_draw
        PULS A,B,X,U,PC

; ---------- liste d'affichage ----------
; gfx_lists : à l'init. Range les deux tampons, vide la liste « ancienne » (aucun effacement à la première trame).
gfx_lists PSHS A,B,X
        LDX #gf_buf1
        STX gf_nseg
        LDX #gf_buf2
        STX gf_oseg
        LDX #gf_off1
        STX gf_noff
        LDX #gf_off2
        STX gf_ooff
        LDX gf_ooff             ; offsets anciens à zéro : ancienne liste vide
        LDB #(GFX_SLOTS+1)*2
gfl_z   CLR ,X+
        DECB
        BNE gfl_z
        CLR gf_open
        CLR gf_ons
        CLR gf_over
        PULS A,B,X,PC

; dl_begin : début de trame.
dl_begin PSHS A,B,X
        LDX gf_nseg
        STX gf_new              ; écriture au début du tampon
        CLR gf_ns               ; slot courant 0
        CLR gf_over             ; dépassement remis à zéro pour la trame
        LDA #1
        STA gf_open
        LDX gf_noff             ; noff[0] = 0
        CLR ,X
        CLR 1,X
        LDX #gf_rec             ; aucun slot recopié au départ
        LDB #GFX_SLOTS
dlb_z   CLR ,X+
        DECB
        BNE dlb_z
        PULS A,B,X,PC

; dl_slot : A = numéro de slot (croissant). Marque le début du slot à la position d'écriture courante.
dl_slot PSHS A,B,X
        STA gf_tgt
        LDD gf_new              ; offset courant = gf_new - gf_nseg
        SUBD gf_nseg
        STD gf_off
        LDA gf_ns
dls_l   INCA
        CMPA gf_tgt
        BHI dls_e
        PSHS A
        TFR A,B
        ASLB
        LDX gf_noff
        ABX                     ; noff + 2*s
        LDD gf_off
        STD ,X
        PULS A
        BRA dls_l
dls_e   LDA gf_tgt
        STA gf_ns
        PULS A,B,X,PC

; dl_recopie : copie le slot courant de l'ancienne liste dans la neuve (décor immobile).
dl_recopie PSHS A,B,X,Y,U
        LDB gf_ns               ; marquer ce slot « inchangé » d'office (copie de l'ancien)
        LDX #gf_rec
        ABX
        LDA #1
        STA ,X
        LDB gf_ns
        ASLB
        LDX gf_ooff
        ABX                     ; &ooff[gf_ns]
        LDD ,X
        ADDD gf_oseg
        TFR D,Y                 ; source début
        LDD 2,X
        ADDD gf_oseg
        STD gf_off              ; source fin
        LDU gf_new
        CMPY gf_off
        BHS dlr_e               ; slot vide : rien à copier
dlr_l   LDD ,Y                  ; un enregistrement (GFX_REC octets) par mots
        STD ,U
        LDD 2,Y
        STD 2,U
        LDD 4,Y
        STD 4,U
        LEAY GFX_REC,Y
        LEAU GFX_REC,U
        CMPY gf_off
        BLO dlr_l
dlr_e   STU gf_new
        PULS A,B,X,Y,U,PC

; dl_decale : A = dx signé, B = dy signé. Comme dl_recopie, mais DÉPLACE le slot : chaque enregistrement
;   de l'ancienne liste est recopié avec x0+dx, y0+dy ; commande, |Δx|, |Δy| inchangés (aucun recalcul
;   d'octant ni d'écarts). Pour un objet qui glisse sans tourner. NE marque PAS le slot « inchangé » : il a bougé, donc
;   dl_flush l'efface (gf_diff conclut ; si dx=dy=0 il le trouve identique). Si le slot ne tient pas dans
;   la place restante, il est abandonné EN ENTIER et gf_over passe à 1 (contrôle fait une fois, avant la
;   copie). Copie par mots. Conditions à la charge de l'appelant : le MÊME objet occupait déjà ce slot à
;   la trame précédente (sinon on déplace les traits d'un autre), et il tient entièrement à l'écran aux
;   deux trames (sinon x0/y0 reboucle, ou une coupe reste figée).
dl_decale PSHS A,B,X,Y,U
        STA gf_dx
        STB gf_dy
        LDB gf_ns
        ASLB
        LDX gf_ooff
        ABX                     ; &ooff[gf_ns]
        LDD ,X
        ADDD gf_oseg
        TFR D,Y                 ; source début
        STY gf_beg
        LDD 2,X
        ADDD gf_oseg
        STD gf_off              ; source fin
        SUBD gf_beg             ; longueur du slot
        ADDD gf_new             ; emploi après copie = gf_new + longueur - gf_nseg
        SUBD gf_nseg
        CMPD #GFX_BUF
        BHI dld_over            ; ne tient pas : abandon total
        LDU gf_new
dld_l   CMPY gf_off
        BHS dld_e
        LDD ,Y                  ; couleur, x0
        ADDB gf_dx              ; x0 + dx
        STD ,U
        LDD 2,Y                 ; y0, commande
        ADDA gf_dy              ; y0 + dy
        STD 2,U
        LDD 4,Y                 ; |Δx|, |Δy| (inchangés)
        STD 4,U
        LEAY GFX_REC,Y
        LEAU GFX_REC,U
        BRA dld_l
dld_e   STU gf_new
        PULS A,B,X,Y,U,PC
dld_over LDA #1
        STA gf_over
        PULS A,B,X,Y,U,PC

; La trame se termine en DEUX temps, pour que la comparaison (longue sur un gros décor) se fasse hors
; de la fenêtre d'effacement/re-tracé — sinon un mobile reste éteint pendant que le faisceau passe, et
; scintille une image sur deux :
;  dl_compare : ferme la trame et marque les slots modifiés. À appeler AVANT « trame ».
;  dl_trace   : efface les slots modifiés puis re-trace toute la liste, d'affilée. À appeler APRÈS « trame ».
;  dl_flush   : enchaîne les deux (pour qui ne sépare pas autour de « trame »).
; Donner les premiers slots aux objets mobiles ; un slot rempli par dl_recopie est « inchangé » d'office.
dl_compare PSHS A,B,X
        LDD gf_new              ; offset de fin
        SUBD gf_nseg
        STD gf_off
        LDA gf_ns               ; noff[gf_ns+1 .. GFX_SLOTS] = fin
dlc_f   INCA
        CMPA #GFX_SLOTS
        BHI dlc_mx
        PSHS A
        TFR A,B
        ASLB
        LDX gf_noff
        ABX
        LDD gf_off
        STD ,X
        PULS A
        BRA dlc_f
dlc_mx  LDA gf_ns               ; gf_max = max(gf_ns, gf_ons) + 1 : on ne parcourt que les slots employés
        CMPA gf_ons
        BHS dlc_mx1
        LDA gf_ons
dlc_mx1 INCA
        STA gf_max
        CLRA                    ; marquer les slots modifiés (AVANT tout effacement)
dlc_p1  CMPA gf_max
        BHS dlc_e
        LDX #gf_rec             ; slot recopié -> inchangé d'office, aucune comparaison
        TFR A,B
        ABX
        TST ,X
        BNE dlc_unch
        PSHS A
        JSR gf_diff             ; A = slot -> A = 0 identique / 1 modifié
        LDX #gf_chg
        LDB ,S
        ABX
        STA ,X                  ; gf_chg[slot]
        PULS A
        BRA dlc_nx
dlc_unch LDX #gf_chg
        TFR A,B
        ABX
        CLR ,X                  ; inchangé
dlc_nx  INCA
        BRA dlc_p1
dlc_e   PULS A,B,X,PC

dl_trace PSHS A,B,X,Y,U
        CLRA                    ; effacer en noir les slots modifiés
dlt_e   CMPA gf_max
        BHS dlt_d
        LDX #gf_chg
        TFR A,B
        ABX
        TST ,X
        BEQ dlt_en
        JSR gf_erase            ; A = slot
dlt_en  INCA
        BRA dlt_e
dlt_d   LDY gf_nseg             ; re-tracer toute la nouvelle liste, juste après les effacements
dltp    LDA EF                  ; attendre une fois que le circuit soit au repos
        BITA #4
        BEQ dltp
        CLR XH                  ; points 0..255 : poids forts de X et Y nuls, posés une seule fois
        CLR YH
dltl    CMPY gf_new
        BHS dlt_sw
dlta    LDA EF                  ; attendre le circuit avant chaque segment
        BITA #4
        BEQ dlta
        LDA ,Y                  ; couleur
        STA REG1
        LDD 1,Y                 ; x0, y0
        STA XL
        STB YL
        LDD 4,Y                 ; |Δx|, |Δy|
        STA DELTAX
        STB DELTAY
        LDA 3,Y                 ; commande (octant) : lance le tracé
        STA EF
        LEAY GFX_REC,Y
        BRA dltl
dlt_sw  LDX gf_nseg             ; échanger neuf <-> ancien
        LDU gf_oseg
        STU gf_nseg
        STX gf_oseg
        LDX gf_noff
        LDU gf_ooff
        STU gf_noff
        STX gf_ooff
        LDA gf_ns               ; l'ancienne liste a gf_ns slots employés
        STA gf_ons
        CLR gf_open
        PULS A,B,X,Y,U,PC

dl_flush JSR dl_compare
        JSR dl_trace
        RTS

; gf_diff : A = slot -> A = 0 si le slot est identique dans les deux listes, 1 s'il a changé.
gf_diff STA gf_s
        PSHS B,X,Y,U
        LDB gf_s
        ASLB
        LDX gf_noff
        ABX                     ; &noff[s]
        LDD ,X
        STD gf_ns0
        LDD 2,X
        SUBD gf_ns0             ; longueur neuve
        STD gf_nlen
        LDB gf_s
        ASLB
        LDX gf_ooff
        ABX
        LDD ,X
        STD gf_os0
        LDD 2,X
        SUBD gf_os0             ; longueur ancienne
        STD gf_olen
        LDD gf_nlen
        CMPD gf_olen
        BNE gfd_d               ; longueurs différentes -> modifié
        LDD gf_nseg
        ADDD gf_ns0
        TFR D,X                 ; X -> segments neufs
        LDD gf_oseg
        ADDD gf_os0
        TFR D,Y                 ; Y -> segments anciens
        LDD gf_nlen
        BEQ gfd_same            ; longueur nulle : identique
        LEAU D,X                ; U -> fin des segments neufs ; gf_nlen resert de borne de fin
        STU gf_nlen
gfd_l   LDD ,X                  ; un enregistrement (GFX_REC octets) par mots
        CMPD ,Y
        BNE gfd_d
        LDD 2,X
        CMPD 2,Y
        BNE gfd_d
        LDD 4,X
        CMPD 4,Y
        BNE gfd_d
        LEAY GFX_REC,Y
        LEAX GFX_REC,X
        CMPX gf_nlen
        BLO gfd_l
gfd_same PULS B,X,Y,U
        CLRA
        RTS
gfd_d   PULS B,X,Y,U
        LDA #1
        RTS

; gf_erase : A = slot. Re-trace en NOIR les segments de ce slot dans l'ancienne liste (efface).
gf_erase STA gf_s
        PSHS A,B,X,Y,U
        LDB gf_s
        ASLB
        LDX gf_ooff
        ABX                     ; &ooff[s]
        LDD ,X
        ADDD gf_oseg
        TFR D,Y                 ; début
        LDD 2,X
        ADDD gf_oseg
        STD gf_off              ; fin
gfep    LDA EF                  ; attendre une fois que le circuit soit au repos
        BITA #4
        BEQ gfep
        CLR XH                  ; poids forts nuls, posés une seule fois
        CLR YH
        LDA #NOIR               ; effacement : couleur constante, posée une seule fois
        STA REG1
gfe_l   CMPY gf_off
        BHS gfe_e
gfea    LDA EF                  ; attendre le circuit avant chaque segment
        BITA #4
        BEQ gfea
        LDD 1,Y                 ; x0, y0
        STA XL
        STB YL
        LDD 4,Y                 ; |Δx|, |Δy|
        STA DELTAX
        STB DELTAY
        LDA 3,Y                 ; commande (octant) : lance l'effacement
        STA EF
        LEAY GFX_REC,Y
        BRA gfe_l
gfe_e   PULS A,B,X,Y,U,PC

; ---------- variables et tampons ----------
dl_col  RMB 1
dl_dx   RMB 1
dl_dy   RMB 1
dl_cmd  RMB 1
dl_rec  RMB 5                   ; x0, y0, cmd, |Δx|, |Δy| : enregistrement du tracé immédiat
gf_over RMB 1                   ; 1 si un segment a été abandonné (liste pleine) ; remis à 0 par dl_begin
gf_open RMB 1
gf_col2 RMB 1
gf_ns   RMB 1
gf_ons  RMB 1
gf_max  RMB 1
gf_tgt  RMB 1
gf_s    RMB 1
gf_dx   RMB 1
gf_dy   RMB 1
gf_beg  RMB 2
gf_chg  RMB GFX_SLOTS
gf_rec  RMB GFX_SLOTS
gf_new  RMB 2
gf_nseg RMB 2
gf_noff RMB 2
gf_oseg RMB 2
gf_ooff RMB 2
gf_off  RMB 2
gf_ns0  RMB 2
gf_nlen RMB 2
gf_os0  RMB 2
gf_olen RMB 2
gf_off1 RMB (GFX_SLOTS+1)*2
gf_off2 RMB (GFX_SLOTS+1)*2
gf_buf1 RMB GFX_BUF
gf_buf2 RMB GFX_BUF
