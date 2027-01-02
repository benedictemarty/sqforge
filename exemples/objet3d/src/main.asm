; SPDX-License-Identifier: EUPL-1.2
; Démonstration de objet3d.inc : une maison et une flèche en fil de fer tournent sur trois axes
; et traversent l'écran, à tour de rôle. Modèles : dessins/formes.fil, compilés par la forge.

        INCLUDE "depart.inc"

debut   jsr prepare
        jsr efface
        jsr gfx_lists
        jsr clip_init
        ldd #points_
        std o3_sortie

boucle  jsr dl_begin
        ldu #objet
        ldd modele
        std o3_modele
        lda #0
        jsr dl_slot
        lda teinte
        sta o3_teinte
        lda tangage
        jsr o3_matrice3
        jsr o3_dessine
        jsr dl_compare
        jsr trame
        jsr dl_trace
        bsr avance
        bra boucle

; fait avancer la pose : tourne un peu sur les trois axes, approche, puis rend la main à l'autre forme
avance  lda objet
        adda #3
        sta objet                       ; lacet
        inc objet+1                      ; roulis
        inc tangage
        inc tangage
        ldd objet+2                      ; distance : l'objet approche
        subd #24
        std objet+2
        cmpd #-300
        bgt .fin
        ldd #2400                        ; passée derrière nous : l'autre forme, une autre couleur, au loin
        std objet+2
        lda teinte
        eora #5
        sta teinte
        ldd modele
        cmpd #maison_d
        beq .fleche
        ldd #maison_d
        bra .pose
.fleche ldd #fleche_d
.pose   std modele
.fin    rts

objet   FCB 0,0                           ; lacet, roulis
        FDB 2400,60,-40                   ; distance, côté, hauteur
        RMB 12                            ; libre et centre à l'écran
tangage FCB 0
teinte  FCB JAUNE
modele  FDB maison_d

        INCLUDE "dessins.inc"
points_ RMB 4*O3_POINTS                  ; après les modèles, qui définissent O3_POINTS

        INCLUDE "objet3d.inc"
        INCLUDE "math.inc"
        INCLUDE "trig.inc"
        INCLUDE "view.inc"
        INCLUDE "clip.inc"
        INCLUDE "gfx.inc"
        INCLUDE "outils.inc"
