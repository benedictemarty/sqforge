; SPDX-License-Identifier: EUPL-1.2
; objet3d.inc : tourne, place, projette et trace un objet en fil de fer (ADR 0007). Noms : o3_...
; À inclure avec math.inc, trig.inc, view.inc, clip.inc, gfx.inc ; fenêtre : clip_init, puis clip_ymin (0 à 127).
;
; Modèle : un fichier dessins/*.fil (voir le manuel), compilé par la forge, qui réserve aussi la table o3_prod. Coordonnées de -255 à 255.
; Objet (pointé par U) : 0 angle (lacet), 1 roulis, 2 distance, 4 côté, 6 hauteur (mots, unités du modèle),
;   8 à 13 libres, 14 et 16 centre à l'écran (tenus par o3_points et o3_glisse). Angles : 256 par tour.
; Écran : x = 128 + 256 × côté / distance ; de même pour la hauteur, vers le haut.
;
; Usage simple, tout objet, même très près ou derrière : o3_modele, o3_sortie et o3_teinte posés,
;   slot ouvert (dl_slot), U → objet :   jsr o3_matrice (ou o3_matrice3), puis jsr o3_dessine.
;   o3_sortie : tampon de 4 octets par point (O3_POINTS points au plus). U est gardé par ces trois-là.
;   o3_matrice   lacet puis roulis.       o3_matrice3  lacet, puis tangage A, puis roulis.
;   On peut aussi remplir o3_mat soi-même : 9 mots en Q15, une ligne par axe du modèle
;   (profondeur, côté, hauteur), de -32767 à 32767.
;   o3_dessine : distance signée, côté et hauteur de -16000 à 16000. Trop près (distance sous 256 + marge
;   du modèle), chaque trait est coupé au plan de profondeur 256 : plus lent, mais toujours juste.
;
; Usage rapide, pour plusieurs objets ; tout point à une profondeur d'au moins 256 :
;   o3_visible   U → objet ; Z = 1 si rien ne peut être à l'écran : sauter l'objet.
;   o3_produits  matrice × modèle → o3_prod (commune aux objets de même orientation et même groupe).
;   o3_points    U → objet ; points projetés dans o3_sortie ; o3_hors = 0 si tout tient dans l'écran.
;   o3_liste     trace le modèle en blanc ; o3_listec : dans la couleur o3_teinte.
;   o3_glisse    au lieu de matrice, produits et points : garde la forme du tour d'avant, suit le centre.
;   o3_decale    après o3_glisse, au lieu de o3_liste, si l'objet est entier dans l'écran aux deux tours.
;   o3_proche    au lieu de o3_points et o3_liste : trace avec coupe au plan proche.
;   o3_forme     trait plat (U → nb traits puis x0,y0,x1,y1 en octets signés) agrandi (A seizièmes) autour
;                de (o3_fx, o3_fy) : explosion, objet qui approche, titre qui grandit.
; Outils : o3_centre (U → objet ; D = x, X = y de son centre) ; o3_echelle (D = profondeur) puis o3_proj
;   (D = coordonnée → écran) ; o3_traceseg (segment o3_seg, 4 mots, découpé).
; Les autres noms sont internes.

O3_PRES EQU 256                         ; plan proche

; --- matrice : lacet puis roulis, en Q15 ; une ligne par axe du modèle :
;     (profondeur, côté, hauteur) = x·(c, s·cr, s·sr) + y·(-s, c·cr, c·sr) + z·(0, -sr, cr)
o3_matrice lda ,u                       ; U → objet (angle, roulis)
        jsr cos8
        bsr o3_borne
        std o3_mat
        lda ,u
        jsr sin8
        bsr o3_borne
        std o3_sl
        bsr o3_oppose
        std o3_mat+6
        lda 1,u
        jsr cos8
        bsr o3_borne
        std o3_mat+16
        lda 1,u
        jsr sin8
        bsr o3_borne
        std o3_sr
        bsr o3_oppose
        std o3_mat+14
        ldd #0
        std o3_mat+12
        ldd o3_sl                       ; s·cr, s·sr
        std m_a
        ldd o3_mat+16
        bsr o3_mulq
        std o3_mat+2
        ldd o3_sr
        bsr o3_mulq
        std o3_mat+4
        ldd o3_mat                      ; c·cr, c·sr
        std m_a
        ldd o3_mat+16
        bsr o3_mulq
        std o3_mat+8
        ldd o3_sr
        bsr o3_mulq
        std o3_mat+10
        rts

; -32768 n'a pas d'opposé : ramené à -32767
o3_borne   cmpd #$8000
        bne .ok
        incb
.ok     rts

o3_oppose  coma
        comb
        addd #1
        rts

; D = m_a × D en Q15
o3_mulq    std m_b
        jsr mul16s
        asl m_r+2
        ldd m_r
        rolb
        rola
        rts

; --- o3_matrice3 : A = tangage (positif : l'avant monte), entre le lacet et le roulis. U gardé ---
o3_matrice3
        pshs a,u
        jsr o3_matrice
        lda ,s
        jsr cos8
        lbsr o3_borne
        std o3_ct
        lda ,s
        jsr sin8
        lbsr o3_borne
        std o3_st
        ldy #o3_mat                     ; x et y du modèle : profondeur p → p·ct ; les deux autres
        bsr .ligne                      ;   gagnent p·st fois l'axe des hauteurs tourné
        leay 6,y
        bsr .ligne
        ldd o3_st                       ; z : (-st, ct·z1, ct·z2)
        lbsr o3_oppose
        std o3_mat+12
        ldd o3_ct
        std m_a
        ldd o3_mat+14
        lbsr o3_mulq
        std o3_mat+14
        ldd o3_mat+16
        lbsr o3_mulq
        std o3_mat+16
        puls a,u,pc
.ligne  ldd ,y
        std m_a
        ldd o3_st
        lbsr o3_mulq
        pshs d
        ldd o3_ct
        lbsr o3_mulq
        std ,y
        puls d
        std m_a
        ldd o3_mat+14
        lbsr o3_mulq
        addd 2,y
        bsr .sature
        std 2,y
        ldd o3_mat+16
        lbsr o3_mulq
        addd 4,y
        bsr .sature
        std 4,y
        rts
.sature bvc .ok                         ; l'arrondi peut dépasser 1 : ramené à ±32767
        bmi .plus
        ldd #-32767
        rts
.plus   ldd #32767
        rts
.ok     lbra o3_borne

; --- o3_dessine : choisit entre le chemin rapide et la coupe au plan proche. U gardé ---
o3_dessine
        pshs u
        ldx o3_modele
        ldd #O3_PRES
        addd 7,x
        cmpd 2,u
        bgt .pres
        jsr o3_visible
        beq .fin
        jsr o3_produits
        ldu ,s
        jsr o3_points
        jsr o3_listec
.fin    puls u,pc
.pres   ldd #O3_PRES                    ; tout l'objet derrière le plan proche ?
        subd 7,x
        cmpd 2,u
        bgt .fin
        jsr o3_produits
        ldu ,s
        bsr o3_proche
        puls u,pc

; --- o3_proche : U → objet, o3_produits déjà fait. Chaque trait va de o3_pa à o3_pb
;     (profondeur, côté, hauteur) ; coupé au plan proche par moitiés successives, puis projeté ---
o3_proche
        ldd 2,u
        std o3_dist
        ldd 4,u
        std o3_ocote
        ldd 6,u
        std o3_ohaut
        ldx o3_modele
        ldy 4,x
        leay 1,y
.suite  ldb ,y+
        bitb #2
        beq .point
        rts
.point  sty o3_suite
        stb o3_val
        andb #$FC                       ; point × 6
        pshs b
        lsrb
        clra
        addb ,s+
        rola
        ldx o3_modele
        addd 2,x
        tfr d,x
        ldu ,x
        ldy 2,x
        ldx 4,x
        ldd ,u
        addd ,x
        addd ,y
        addd o3_dist
        std o3_pb
        ldd 2,u
        addd 2,x
        addd 2,y
        addd o3_ocote
        std o3_pb+2
        ldd 4,u
        addd 4,x
        addd 4,y
        addd o3_ohaut
        std o3_pb+4
        ldb o3_val
        bitb #1
        bne .note
        bsr .trait
.note   ldd o3_pb
        std o3_pa
        ldd o3_pb+2
        std o3_pa+2
        ldd o3_pb+4
        std o3_pa+4
        ldy o3_suite
        bra .suite

.trait  ldx #o3_pa
        ldu #o3_seg
        ldd o3_pb
        cmpd #O3_PRES
        bge .b_ok
        ldd o3_pa
        cmpd #O3_PRES
        blt .rien                       ; tout le trait est derrière
        ldy #o3_pb
        bsr .coupe                      ; bout b derrière
        bsr .proj
        ldx #o3_pa
        bra .ecrit                      ; (le sens du trait est indifférent)
.b_ok   ldd o3_pa
        cmpd #O3_PRES
        bge .a_ok
        ldx #o3_pb
        ldy #o3_pa
        bsr .coupe                      ; bout a derrière
.a_ok   bsr .proj
        ldx #o3_pb
.ecrit  bsr .proj
        jmp o3_traceseg
.rien   rts
; X → point, U → place à l'écran, avancée de 4
.proj   ldd ,x
        pshs x
        jsr o3_echelle
        ldx ,s
        ldd 2,x
        jsr o3_proj
        std ,u++
        puls x
        ldd 4,x
        jsr o3_proj
        std ,u++
        rts

; X → bout devant, Y → bout derrière ; X → point du trait au plan proche (o3_pc)
.coupe  pshs u
        ldd ,x
        std o3_pc
        ldd 2,x
        std o3_pc+2
        ldd 4,x
        std o3_pc+4
        ldd ,y
        std o3_pd
        ldd 2,y
        std o3_pd+2
        ldd 4,y
        std o3_pd+4
        lda #12
        sta o3_reste
.moitie ldd o3_pc
        cmpd #O3_PRES
        beq .fait
        ldu #o3_pc
        ldx #o3_pm
        bsr .milieu
        bsr .milieu
        bsr .milieu
        ldx #o3_pc                      ; le milieu remplace le bout du même côté
        ldd o3_pm
        cmpd #O3_PRES
        bge .avant
        leax 6,x
.avant  std ,x
        ldd o3_pm+2
        std 2,x
        ldd o3_pm+4
        std 4,x
        dec o3_reste
        bne .moitie
.fait   ldx #o3_pc
        puls u,pc
.milieu ldd ,u                          ; moyenne signée, arrondie, sans débordement
        addd 6,u
        bvs .deb
        asra
        bra .bas
.deb    rora                            ; (C est alors le vrai signe)
.bas    rorb
        adcb #0
        adca #0
        std ,x++
        leau 2,u
        rts

; --- produits : table prod du modèle ; par valeur v : +v puis -v, 3 mots chacun ---
o3_produits
        ldd #0                          ; rang 0 : coordonnée nulle
        std o3_prod
        std o3_prod+2
        std o3_prod+4
        ldu [o3_modele]
        ldy #o3_prod+6
        ldx #o3_mat
        lda #3
        sta o3_axe
.axe    lda ,u+
        sta o3_reste
.val    ldb ,u+
        stb o3_val
        ldd ,x
        bsr o3_produit
        ldd 2,x
        bsr o3_produit
        ldd 4,x
        bsr o3_produit
        leay 6,y
        dec o3_reste
        bne .val
        leax 6,x
        dec o3_axe
        bne .axe
        rts

; D (Q15) × val, arrondi, rangé en ,Y++ ; l'opposé 6 octets plus loin
; (produit signé sans valeur absolue : m non signé, moins val × 65536 si m < 0)
o3_produit sta o3_haut
        lda o3_val
        mul
        sta o3_bas
        lda o3_haut
        ldb o3_val
        mul
        addb o3_bas
        adca #0
        tst o3_haut
        bpl .pos
        suba o3_val
.pos    addd #64
        aslb
        rola                            ; A = octet bas du résultat, C = signe
        tfr a,b
        lda #0
        sbca #0
        std ,y++
        coma
        comb
        addd #1
        std 4,y
        rts

; --- visible : U → objet ; Z = 1 si l'objet est entièrement hors de l'écran, à gauche, à droite,
;     en haut ou en bas : |position| > distance / 2 + marge du modèle ---
o3_visible ldd 2,u
        lsra
        rorb
        ldx o3_modele
        addd 7,x
        std o3_limite
        ldd 4,u
        bsr .axe
        beq .non
        ldd 6,u
.axe    tsta
        bpl .pos
        coma
        comb
        addd #1
.pos    cmpd o3_limite
        bhi .non
        lda #1                          ; Z = 0
        rts
.non    clra                            ; Z = 1
        rts

; --- points ---
o3_points  jsr o3_centre
        std 14,u
        stx 16,u
        ldd 2,u
        std o3_dist
        ldd 4,u
        std o3_ocote
        ldd 6,u
        std o3_ohaut
        clr o3_hors
        ldx o3_modele
        lda 6,x
        sta o3_reste
        ldu 2,x
        ldx o3_sortie
        stx o3_debpts
        stx o3_ecrit                    ; (o3_sortie ne bouge pas)
.pt     pulu d,x,y                      ; adresses des produits de x, y, z
        stu o3_suite
        tfr d,u
        ldd 2,u
        addd 2,x
        addd 2,y
        addd o3_ocote
        std o3_cote
        ldd 4,u
        addd 4,x
        addd 4,y
        addd o3_ohaut
        std o3_haute
        ldd ,u
        addd ,x
        addd ,y
        addd o3_dist
        bsr o3_echelle
        ldu o3_ecrit
        ldd o3_cote
        lbsr o3_proj
        std ,u++
        ldd o3_haute
        lbsr o3_proj
        std ,u++
        cmpb clip_ymin+1                ; sous la fenêtre (bas réglable, 0 à 127)
        bhs .haut
        inc o3_hors
.haut   stu o3_ecrit
        ldu o3_suite
        dec o3_reste
        bne .pt
        rts

; D = profondeur (256 à 65535) → inverse et saut, pour proj
o3_echelle ldx #o3_dec0                 ; profondeur ramenée dans 256..511 ;
        cmpa #2                         ; saut = entrée dans la suite de décalages
        blo .inv
        ldx #o3_dec1+2
.norm   lsra
        rorb
        leax -2,x
        cmpa #2
        bhs .norm
.inv    stx o3_saut
        ldx #rcp8
        abx
        lda ,x
        sta o3_inverse
        rts

; U → objet ; D = x, X = y de son centre à l'écran
o3_centre  ldd 2,u
        bsr o3_echelle
        ldd 6,u
        bsr o3_proj
        tfr d,x
        ldd 4,u
        bra o3_proj

; --- glisse ---
o3_glisse  bsr o3_centre
        pshs d
        subd 14,u
        std o3_cote
        puls d
        std 14,u
        tfr x,d
        subd 16,u
        std o3_haute
        stx 16,u
        clr o3_hors
        ldx o3_modele
        lda 6,x
        sta o3_reste
        ldx o3_sortie
        stx o3_debpts
.pt     ldd ,x
        addd o3_cote
        std ,x++
        tsta
        beq .y
        inc o3_hors
.y      ldd ,x
        addd o3_haute
        std ,x++
        tsta
        bne .bas
        cmpb clip_ymin+1
        bhs .ok
.bas    inc o3_hors
.ok     dec o3_reste
        bne .pt
        rts

; D = coordonnée signée → D = 128 + D × inverse / 2^(8+décalage), arrondi, signé.
; Produit 16 × 8 sans valeur absolue ; l'octet haut vaut le plus souvent 0 ou -1.
o3_proj    sta o3_haut
        lda o3_inverse
        mul
        addd #128
        sta o3_bas
        lda o3_haut
        beq .nul
        inca
        beq .moins
        lda o3_haut
        ldb o3_inverse
        mul
        addb o3_bas
        adca #0
        tst o3_haut
        bpl .saut
        suba o3_inverse
.saut   jmp [o3_saut]
.nul    ldb o3_bas
        jmp [o3_saut]
.moins  ldb o3_bas
        subb o3_inverse
        sbca #0
        jmp [o3_saut]
        asra                            ; 7 décalages au plus : profondeur < 65536
        rorb
        asra
        rorb
        asra
        rorb
        asra
        rorb
        asra
        rorb
        asra
        rorb
o3_dec1    asra
        rorb
        adcb #0                         ; arrondi par le dernier bit sorti
        adca #0
o3_dec0    addd #128
        tsta
        beq o3_projok
        inc o3_hors
o3_projok  rts

; --- decale : juste après glisse, slot courant ouvert. Recopie les traits du tour d'avant, déplacés
;     comme l'objet (dl_decale, SqForge 0.33.0). Conditions : même slot au tour d'avant, objet
;     entièrement dans l'écran aux deux tours.
o3_decale  lda o3_cote+1
        ldb o3_haute+1
        jmp dl_decale

; --- liste : lit la liste de tracé ; découpe seulement les traits dont un bout sort de l'écran ---
;     « bout » garde les bouts en octets, « pprec » le point précédent, « pdehors » s'il est dehors.
o3_liste   lda #BLANC
        sta o3_teinte
o3_listec  ldx o3_modele                ; même chose, dans la couleur teinte
        ldy 4,x
        leay 1,y
.suite  ldb ,y+
        bitb #2
        bne .fin
        bitb #1
        bne .saut                       ; déplacement sans tracer
        andb #$FC                       ; point × 4
        ldx o3_debpts
        abx
        lda ,x                          ; octets hauts tous nuls : point dans l'écran
        ora 2,x
        bne .coupe
        tst o3_pdehors
        bne .coupe
        lda 3,x
        cmpa clip_ymin+1
        blo .coupe
        stx o3_pprec
        lda 1,x
        ldb 3,x
        std o3_bout+2
        ldx #o3_bout
        lda o3_teinte
        jsr dl_line
        ldd o3_bout+2
        std o3_bout
        bra .suite
.fin    rts
.saut   andb #$FC
        ldx o3_debpts
        abx
.note   stx o3_pprec
        lda ,x
        ora 2,x
        sta o3_pdehors
        lda 3,x
        cmpa clip_ymin+1
        bhs .dedans
        lda #1                          ; pas inc : 255 repasserait à 0
        sta o3_pdehors
.dedans tst o3_pdehors
        bne .suite
        lda 1,x
        ldb 3,x
        std o3_bout
        bra .suite
.coupe  ldu o3_pprec
        ldd ,u
        std o3_seg
        ldd 2,u
        std o3_seg+2
        ldd ,x
        std o3_seg+4
        ldd 2,x
        std o3_seg+6
        lda o3_seg                      ; deux bouts dehors, du même côté : rien à tracer
        beq .triy
        ldb o3_seg+4
        beq .triy
        eora o3_seg+4
        bpl .note
.triy   lda o3_seg+2
        beq .clip
        ldb o3_seg+6
        beq .clip
        eora o3_seg+6
        bpl .note
.clip   pshs x
        ldx #o3_seg
        jsr clip_line
        tst clip_vis
        beq .vide
        lda o3_teinte
        ldx #clip_seg
        jsr dl_line
.vide   puls x
        bra .note

; --- forme : un trait plat donné autour de (0, 0), agrandi et posé autour d'un centre, ajouté au slot ---
; U -> nombre de traits (octet), puis x0, y0, x1, y1 par trait (octets signés, autour de 0, 0).
; A = taille en seizièmes (16 : taille d'origine). Couleur o3_teinte. Centre : o3_fx, o3_fy (mots).
; U est avancé jusqu'après la forme ; chaque trait est découpé à la fenêtre, comme o3_traceseg.
; Explosion, objet qui approche, titre qui grandit : la croissance et la durée restent au programme.
o3_forme
        sta o3_taille
        lda ,u+
        sta o3_nbr
of_un   ldy #o3_seg
        lda #4
        sta o3_nbf
of_val  ldx #o3_fx                      ; valeur paire (x0, x1) : centre x ; impaire (y0, y1) : centre y
        lda o3_nbf
        bita #1
        beq of_c
        ldx #o3_fy
of_c    stx o3_ptr
        lda ,u+                         ; une valeur signée autour de 0
        pshs a
        bpl of_pos
        nega
of_pos  ldb o3_taille
        mul                             ; D = |valeur| * taille
        lsra
        rorb
        lsra
        rorb
        lsra
        rorb
        lsra
        rorb                            ; D = D / 16
        tst ,s+
        bpl of_plus
        coma
        comb
        addd #1                         ; valeur négative : -(D)
of_plus ldx o3_ptr
        addd ,x                         ; + centre
        std ,y++
        dec o3_nbf
        bne of_val
        pshs u
        jsr o3_traceseg
        puls u
        dec o3_nbr
        bne of_un
        rts

; --- traceseg : ajoute au slot courant le segment « seg » (x0, y0, x1, y1 : mots signés), couleur teinte ---
o3_traceseg
        lda o3_seg
        ora o3_seg+2
        ora o3_seg+4
        ora o3_seg+6
        bne .coupe
        lda o3_seg+3
        cmpa clip_ymin+1
        blo .coupe
        lda o3_seg+7
        cmpa clip_ymin+1
        blo .coupe
        lda o3_seg+1
        sta clip_seg
        lda o3_seg+3
        sta clip_seg+1
        lda o3_seg+5
        sta clip_seg+2
        lda o3_seg+7
        sta clip_seg+3
        bra .trace
.coupe  ldx #o3_seg
        jsr clip_line
        tst clip_vis
        beq .fin
.trace  lda o3_teinte
        ldx #clip_seg
        jsr dl_line
.fin    rts

o3_teinte  RMB 1
o3_modele  RMB 2
o3_sortie  RMB 2
o3_debpts  RMB 2
o3_dist    RMB 2
o3_ocote   RMB 2
o3_ohaut   RMB 2
o3_hors    RMB 1
o3_mat     RMB 18
o3_sl      RMB 2
o3_sr      RMB 2
o3_axe     RMB 1
o3_val     RMB 1
o3_reste   RMB 1
o3_haut    RMB 1
o3_bas     RMB 1
o3_cote    RMB 2
o3_haute   RMB 2
o3_inverse RMB 1
o3_saut    RMB 2
o3_limite  RMB 2
o3_suite   RMB 2
o3_seg     RMB 8
o3_bout    RMB 4
o3_pprec   RMB 2
o3_pdehors RMB 1
o3_ct   RMB 2
o3_st   RMB 2
o3_pa   RMB 6
o3_pb   RMB 6
o3_pc   RMB 6                           ; (o3_pd doit suivre)
o3_pd   RMB 6
o3_pm   RMB 6
o3_ecrit RMB 2
o3_taille RMB 1                         ; o3_forme : taille en seizièmes, compteurs, centre
o3_nbr  RMB 1
o3_nbf  RMB 1
o3_ptr  RMB 2
o3_fx   RMB 2
o3_fy   RMB 2
