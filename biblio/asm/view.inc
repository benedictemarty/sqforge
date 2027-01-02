; SPDX-License-Identifier: EUPL-1.2
; Perspective et rotation pour les jeux 3D. À inclure APRÈS "math.inc" ET "trig.inc" (rotation utilise
; mul16s, sin8 et cos8 ; vp_k/persp1 n'ont besoin que de math.inc). INCLUDE "view.inc".
; vp_k  : D = profondeur (>= 256) -> prépare le facteur de perspective (1/profondeur en 8 bits + décalage).
; persp1: D = coordonnée vue signée -> D = OFFSET écran signé = (256 * v) / profondeur.
;         L'appelant centre ensuite (x = 128 + offset_x ; y = horizon ± offset_y, le signe selon son axe —
;         y va de bas en haut à l'écran) : la vue 3D et le HUD n'ont pas le même centre, un offset
;         composable sert les deux. Focale 256, repère écran 256.
; Appeler vp_k une fois par profondeur, puis persp1 pour chaque coordonnée à cette profondeur.
; Variables de travail : kk et ps en $C210-$C211, juste après le bloc de math.inc.

kk      EQU $C210               ; facteur réciproque (8 bits)
ps      EQU $C211               ; décalage de normalisation

vp_k    clr ps
vpk_l   cmpd #512               ; ramener la profondeur dans [256,511]
        blo vpk_ok
        lsra
        rorb
        inc ps
        bra vpk_l
vpk_ok  clra                    ; D = profondeur normalisée - 256 = index dans rcp8 (0..255)
        ldx #rcp8
        leax d,x
        lda ,x
        sta kk
        rts

persp1  std m_a                 ; v signé
        ldb m_a+1               ; m_r = v * K : produit 16x8 en deux MUL (K = kk tient sur 8 bits),
        lda kk                  ;   plus rapide que mul16s et identique au bit près
        mul                     ; D = vl * K
        std m_r+2               ; partiel de poids 1 (octets 2,3)
        clr m_r
        clr m_r+1
        ldb m_a                 ; vh (octet haut, non signé pour l'instant)
        lda kk
        mul                     ; D = vhu * K (poids 256)
        addd m_r+1
        std m_r+1
        bcc pp_nc
        inc m_r                 ; retenue vers l'octet de poids fort
pp_nc   tst m_a                 ; v négatif ? corriger : v_signé·K = v_nonsigné·K − 65536·K
        bpl pp_sh
        lda m_r+1
        suba kk
        sta m_r+1
        lda m_r
        sbca #0
        sta m_r
pp_sh   lda ps                  ; décaler de ps bits seulement (le décalage de 8 est la relecture de m_r+1)
        beq pp_rd
psr_l   asr m_r                 ; décalage arithmétique du résultat 32 bits, un bit à la fois
        ror m_r+1
        ror m_r+2
        ror m_r+3
        deca
        bne psr_l
pp_rd   ldd m_r+1               ; offset = (v·K) >> 8 décalé de ps, dans les 16 bits lus ici
        rts

; rotation : tourne le point (x,y) de l'angle A (256 pas par tour), dans le plan de la vue.
;   x' = x·cos − y·sin, y' = x·sin + y·cos, en Q15, ARRONDI au plus proche (on ajoute le demi avant
;   le décalage de 15, pas de troncature — corrige le biais que l'offset de persp1 montre). Résultat
;   dans rot_x et rot_y (mots 16 bits signés). A = angle ; X -> x puis y (deux mots signés, gros-boutien).
;   Nécessite "math.inc" ET "trig.inc". Modifie A, B, D, CC et le bloc de math ; X et U gardés.
;   Pour une série de points de même angle (un objet entier), appeler rot_angle UNE fois puis rot_point
;   par point : cos et sin ne sont alors calculés qu'une fois. rotation enchaîne les deux (API inchangée).
rotation PSHS X                 ; garder le point pendant le calcul de l'angle
        JSR rot_angle           ; A = angle -> rot_cs, rot_sn
        PULS X                  ; récupérer le point
        JMP rot_point           ; X -> point -> rot_x, rot_y (et RTS de rot_point)

; rot_angle : A = angle -> calcule cos (rot_cs) et sin (rot_sn) une fois. X et U gardés.
rot_angle PSHS A,X
        JSR cos8                ; D = cos(angle) en Q15
        STD rot_cs
        LDA ,S                  ; angle de nouveau (cos8 écrase A)
        JSR sin8                ; D = sin(angle) en Q15
        STD rot_sn
        PULS A,X,PC

; rot_point : X -> x, y (deux mots signés) -> rot_x, rot_y, pour l'angle préparé par rot_angle.
;   Modifie A, B, D, CC et le bloc de math ; X et U gardés.
rot_point PSHS A,B,X,U
        TFR X,U                 ; U -> x, y
        LDD ,U                  ; x' = x·cos − y·sin
        STD m_a
        LDD rot_cs
        STD m_b
        JSR mul16s
        LBSR rot_cop             ; rot_t = x·cos
        LDD 2,U
        STD m_a
        LDD rot_sn
        STD m_b
        JSR mul16s
        LBSR rot_moins           ; rot_t -= y·sin
        LBSR rot_arr             ; D = arrondi(rot_t / 2^15)
        STD rot_x
        LDD ,U                  ; y' = x·sin + y·cos
        STD m_a
        LDD rot_sn
        STD m_b
        JSR mul16s
        LBSR rot_cop             ; rot_t = x·sin
        LDD 2,U
        STD m_a
        LDD rot_cs
        STD m_b
        JSR mul16s
        LBSR rot_plus            ; rot_t += y·cos
        LBSR rot_arr
        STD rot_y
        PULS A,B,X,U,PC

rot_cop LDD m_r                 ; rot_t = m_r (32 bits)
        STD rot_t
        LDD m_r+2
        STD rot_t+2
        RTS
rot_moins LDA rot_t+3           ; rot_t -= m_r (32 bits)
        SUBA m_r+3
        STA rot_t+3
        LDA rot_t+2
        SBCA m_r+2
        STA rot_t+2
        LDA rot_t+1
        SBCA m_r+1
        STA rot_t+1
        LDA rot_t
        SBCA m_r
        STA rot_t
        RTS
rot_plus LDA rot_t+3            ; rot_t += m_r (32 bits)
        ADDA m_r+3
        STA rot_t+3
        LDA rot_t+2
        ADCA m_r+2
        STA rot_t+2
        LDA rot_t+1
        ADCA m_r+1
        STA rot_t+1
        LDA rot_t
        ADCA m_r
        STA rot_t
        RTS
rot_arr LDA rot_t+2             ; + 0x4000 (demi), puis << 1, puis mot de poids fort : (rot_t + 2^14) >> 15
        ADDA #$40
        STA rot_t+2
        LDA rot_t+1
        ADCA #0
        STA rot_t+1
        LDA rot_t
        ADCA #0
        STA rot_t
        ASL rot_t+3
        ROL rot_t+2
        ROL rot_t+1
        ROL rot_t
        LDD rot_t
        RTS

rot_cs  RMB 2
rot_sn  RMB 2
rot_t   RMB 4
rot_x   RMB 2
rot_y   RMB 2

rcp8
        FCB $FF,$FF,$FE,$FD,$FC,$FB,$FA,$F9
        FCB $F8,$F7,$F6,$F5,$F5,$F4,$F3,$F2
        FCB $F1,$F0,$EF,$EE,$ED,$ED,$EC,$EB
        FCB $EA,$E9,$E8,$E8,$E7,$E6,$E5,$E4
        FCB $E4,$E3,$E2,$E1,$E0,$E0,$DF,$DE
        FCB $DD,$DD,$DC,$DB,$DA,$DA,$D9,$D8
        FCB $D8,$D7,$D6,$D5,$D5,$D4,$D3,$D3
        FCB $D2,$D1,$D1,$D0,$CF,$CF,$CE,$CD
        FCB $CD,$CC,$CC,$CB,$CA,$CA,$C9,$C8
        FCB $C8,$C7,$C7,$C6,$C5,$C5,$C4,$C4
        FCB $C3,$C2,$C2,$C1,$C1,$C0,$C0,$BF
        FCB $BF,$BE,$BD,$BD,$BC,$BC,$BB,$BB
        FCB $BA,$BA,$B9,$B9,$B8,$B8,$B7,$B7
        FCB $B6,$B6,$B5,$B5,$B4,$B4,$B3,$B3
        FCB $B2,$B2,$B1,$B1,$B0,$B0,$AF,$AF
        FCB $AE,$AE,$AD,$AD,$AC,$AC,$AC,$AB
        FCB $AB,$AA,$AA,$A9,$A9,$A8,$A8,$A8
        FCB $A7,$A7,$A6,$A6,$A5,$A5,$A5,$A4
        FCB $A4,$A3,$A3,$A3,$A2,$A2,$A1,$A1
        FCB $A1,$A0,$A0,$9F,$9F,$9F,$9E,$9E
        FCB $9E,$9D,$9D,$9C,$9C,$9C,$9B,$9B
        FCB $9B,$9A,$9A,$99,$99,$99,$98,$98
        FCB $98,$97,$97,$97,$96,$96,$96,$95
        FCB $95,$95,$94,$94,$94,$93,$93,$93
        FCB $92,$92,$92,$91,$91,$91,$90,$90
        FCB $90,$8F,$8F,$8F,$8E,$8E,$8E,$8E
        FCB $8D,$8D,$8D,$8C,$8C,$8C,$8B,$8B
        FCB $8B,$8B,$8A,$8A,$8A,$89,$89,$89
        FCB $89,$88,$88,$88,$87,$87,$87,$87
        FCB $86,$86,$86,$85,$85,$85,$85,$84
        FCB $84,$84,$84,$83,$83,$83,$83,$82
        FCB $82,$82,$82,$81,$81,$81,$81,$80
