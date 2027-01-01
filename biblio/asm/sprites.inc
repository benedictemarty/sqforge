; SPDX-License-Identifier: EUPL-1.2
; Sprites, formes pleines et copie de zones. À inclure juste avant « outils.inc », après l'appel de « prepare ».
; Partout : A = x, B = y du haut, sauf indication ; A, B, X et U sont gardés. Les listes de traits viennent de internal/sprites, voir docs/MANUEL.md.

; bords des polygones, une case par ligne d'écran : 512 octets hors du programme
POLYG   EQU $E000
POLYD   EQU $E100

; sprite, son effacement ou son glissement : X = liste. La liste : couleur, puis des traits de quatre octets (x, y, longueur, commande)
; jusqu'à une commande nulle ; une couleur nulle termine. Une cinquantaine de cycles par trait.
sprite  PSHS D,X,U,DP
        STA spr_x+1             ; la place est écrite dans le programme lui-même : plus rapide
        STB spr_y+1
        TFR X,U
        LDA #$F0                ; les circuits passent en adressage court
        TFR A,DP
        SETDP $F0
spr_c   LDA EF                  ; fin du tracé précédent, avant de changer de couleur
        BITA #4
        BEQ spr_c
        LDA ,U+
        BEQ spr_f
        STA REG1
        CLR DELTAY
        CLR XH                  ; un pavé contre le bord droit y laisse 1 : l'outil finit la couleur après chaque pavé
spr_t   LDA EF
        BITA #4
        BEQ spr_t
        LDD ,U++
spr_x   ADDA #0
spr_y   ADDB #0
        STA XL
        STB YL
        LDD ,U++
        STA DELTAX              ; trait : longueur ; pavé : agrandissement
        STA CSIZE
        STB EF                  ; la commande nulle ne trace rien
        BNE spr_t
        BRA spr_c
spr_f   PULS D,X,U,DP,PC
        SETDP 0

; dessin de 8 points de large et « haut » lignes, en X, couleur dans « couleur » ; les points voisins se tracent ensemble
motif   PSHS D,X
        STA mot_g
        STB mot_y
        JSR attente
        LDA couleur
        STA REG1
        CLR DELTAY
        CLR XH
        LDA haut
        STA mot_n
mot_l   LDA ,X+
        BEQ mot_s               ; ligne vide
        LDB mot_g
mot_z   ASLA
        BCS mot_1
        INCB
        BRA mot_z
mot_1   STB mot_x               ; début d'une suite de points
        CLRB
mot_2   ASLA
        BCC mot_3
        INCB
        BRA mot_2
mot_3   PSHS A
        JSR attente
        LDA mot_x
        STA XL
        LDA mot_y
        STA YL
        STB DELTAX
        LDA #$18
        STA EF
        PULS A
        ADDB mot_x              ; après la suite et le blanc qui la ferme
        ADDB #2
        TSTA
        BNE mot_z
mot_s   DEC mot_y
        DEC mot_n
        BNE mot_l
        PULS D,X,PC

; disque plein : A, B = centre, rayon dans « rayon », 127 au plus, couleur dans « couleur »
disque  PSHS D,X
        STA dis_a
        STB dis_b
        JSR attente
        LDA couleur
        STA REG1
        CLR DELTAY
        CLR XH
        CLR dis_y
        LDB rayon
        STB dis_x
        CLRA
        STD dis_s
        LDD #0
        SUBD dis_s
        STD dis_s               ; écart au cercle : - rayon
dis_l   LDA dis_x               ; deux lignes larges, à y au-dessus et au-dessous du centre
        LDB dis_y
        BSR dis_t
        LDB dis_y               ; écart + 2y + 1
        CLRA
        ASLB
        ROLA
        ADDD #1
        ADDD dis_s
        STD dis_s
        BMI dis_n
        LDA dis_y               ; le bord recule : deux lignes en haut et en bas
        LDB dis_x
        CMPA dis_x
        BEQ dis_m
        BSR dis_t
dis_m   LDB dis_x               ; écart - 2x + 2
        CLRA
        ASLB
        ROLA
        STD dis_d
        LDD dis_s
        SUBD dis_d
        ADDD #2
        STD dis_s
        DEC dis_x
        BMI dis_f               ; rayon nul
dis_n   INC dis_y
        LDA dis_y
        CMPA dis_x
        BLS dis_l
dis_f   PULS D,X,PC
dis_t   STB dis_d               ; A = demi-largeur, B = distance au centre
        STA dis_g
        ADDB dis_b
        BSR dis_1
        LDB dis_d
        BEQ dis_r
        LDB dis_b
        SUBB dis_d
dis_1   JSR attente
        STB YL
        LDA dis_a
        SUBA dis_g
        STA XL
        LDA dis_g
        ASLA
        STA DELTAX
        LDA #$18
        STA EF
dis_r   RTS

; polygone plein sans creux : X = nombre de sommets, puis x et y de chacun, en tournant ; couleur dans « couleur »
polygon PSHS D,X,Y,U
        LDB ,X+
        STB pol_n
        STX pol_s
        LDA 1,X                 ; hauteurs extrêmes
        STA pol_b
        STA pol_h
        LEAX 2,X
        DECB
pol_e   LDA 1,X
        CMPA pol_b
        BHS pol_e1
        STA pol_b
pol_e1  CMPA pol_h
        BLS pol_e2
        STA pol_h
pol_e2  LEAX 2,X
        DECB
        BNE pol_e
        LDB pol_b               ; aucun bord connu
        LDX #POLYG
        ABX
        LDA pol_h
        SUBA pol_b
        STA pol_c
        INC pol_c
        LDA #255
pol_v   CLR 256,X
        STA ,X+
        DEC pol_c
        BNE pol_v
        LDX pol_s               ; suit chaque côté
        LDB pol_n
        DECB
        STB pol_c
        BEQ pol_d
pol_a   LDD ,X
        LDU 2,X
        BSR pol_cote
        LEAX 2,X
        DEC pol_c
        BNE pol_a
pol_d   LDD ,X                  ; et revient au premier sommet
        LDX pol_s
        LDU ,X
        BSR pol_cote
        JSR attente
        LDA couleur
        STA REG1
        CLR DELTAY
        CLR XH
        LDB pol_b
        LDX #POLYG
        ABX
pol_t   JSR attente             ; une ligne par hauteur
        STB YL
        LDA ,X
        STA XL
        LDA 256,X
        SUBA ,X+
        STA DELTAX
        LDA #$18
        STA EF
        INCB
        CMPB pol_h
        BLS pol_u
        PULS D,X,Y,U,PC
pol_u   TSTB
        BNE pol_t
        PULS D,X,Y,U,PC         ; après la ligne 255

; côté de D = x, y à U = x, y : agrandit les bords de chaque ligne traversée
pol_cote PSHS X
        STU pol_x1
        CMPB pol_y1             ; toujours en montant
        BLS cot_1
        EXG D,U
        STU pol_x1
cot_1   STD pol_x0
        LDB pol_y1
        SUBB pol_y0
        STB pol_dy
        LDA #$4C                ; INCA
        LDB pol_x1
        SUBB pol_x0
        BHS cot_2
        NEGB
        LDA #$4A                ; DECA
cot_2   STB pol_dx
        STA cot_p
        STA cot_q
        LDB pol_y0
        LDX #POLYG
        ABX
        CLRA
        LDB pol_dy
        CMPB pol_dx
        BLO cot_plat
        TFR D,Y                 ; côté raide : une ligne à chaque pas
        LSRB
        LDA pol_x0
cot_r   BSR cot_m
        SUBB pol_dx
        BCC cot_r1
        ADDB pol_dy
cot_p   INCA
cot_r1  LEAX 1,X
        LEAY -1,Y
        CMPY #-1
        BNE cot_r
        PULS X,PC
cot_plat LDB pol_dx             ; côté plat : une colonne à chaque pas
        TFR D,Y
        LSRB
        LDA pol_x0
cot_s   BSR cot_m
        SUBB pol_dy
        BCC cot_q
        ADDB pol_dx
        LEAX 1,X
cot_q   INCA
        LEAY -1,Y
        CMPY #-1
        BNE cot_s
        PULS X,PC
cot_m   CMPA ,X
        BHS cot_m1
        STA ,X
cot_m1  CMPA 256,X
        BLS cot_m2
        STA 256,X
cot_m2  RTS

; copie de l'écran vers la mémoire : X = où ranger, « zonel » = largeur en groupes de quatre points, « zoneh » = hauteur ; x est ramené à un multiple de 4.
; Deux octets par groupe, quatre bits par point.
prend   PSHS D,X,U
        ANDA #$FC
        STA pre_x+1
        TFR B,A
        PSHS A
        LDA zoneh
        STA pre_n
        LDU #EF
        JSR attente
        CLR XH
pre_l   JSR attente
        LDA ,S
        STA YL
        DEC ,S
        LDB zonel
        STB pre_c
pre_x   LDA #0
pre_g   STA XL
        LDB #$0F                ; lit quatre points
        STB ,U
pre_a   LDB ,U
        BITB #4
        BEQ pre_a
        LDB $F020
        STB ,X+
        LDB $F030
        STB ,X+
        ADDA #4
        DEC pre_c
        BNE pre_g
        DEC pre_n
        BNE pre_l
        PULS A
        PULS D,X,U,PC

; copie de la mémoire vers l'écran, à n'importe quelle place : même usage ; les points de couleur « vide » (0 à 15) ne sont pas tracés, 255 les trace tous
pose    PSHS D,X
        STA pos_g
        STB pos_y
        JSR attente
        CLR DELTAY
        CLR XH
        LDA zoneh
        STA pos_n
pos_l   LDA pos_g
        STA pos_x               ; début de la suite, et point courant
        STA pos_p
        LDA zonel
        ASLA
        STA pos_c
        LDA #$FF
        STA pos_v
pos_o   LDB ,X+
        PSHS B
        LSRB
        LSRB
        LSRB
        LSRB
        BSR pos_1
        PULS B
        ANDB #15
        BSR pos_1
        DEC pos_c
        BNE pos_o
        BSR pos_t               ; dernière suite de la ligne
        DEC pos_y
        DEC pos_n
        BNE pos_l
        PULS D,X,PC
pos_1   CMPB pos_v              ; point de couleur B
        BEQ pos_2
        PSHS B
        BSR pos_t
        PULS B
        STB pos_v
        LDA pos_p
        STA pos_x
pos_2   INC pos_p
        RTS
pos_t   LDB pos_v               ; trace la suite
        CMPB #$FF
        BEQ pos_r
        CMPB vide
        BEQ pos_r
        ORB #$40
        JSR attente
        STB REG1
        LDA pos_x
        STA XL
        LDB pos_y
        STB YL
        LDB pos_p
        DECB
        SUBB pos_x
        STB DELTAX
        LDB #$18
        STB EF
pos_r   RTS

; copie d'une zone de l'écran à une autre : coin en haut à gauche dans « zonex », « zoney », arrivée en A, B ; X = mémoire de passage
copie   PSHS D
        LDA zonex
        LDB zoney
        JSR prend
        PULS D
        JMP pose

; deux rectangles se touchent-ils ? X et U désignent chacun : x, y du haut, largeur, hauteur. BNE ensuite : oui ; BEQ : non
touche  PSHS A
        LDA ,U                  ; écart à droite plus petit que la largeur du premier...
        SUBA ,X
        BHS tou_1
        NEGA                    ; ... ou à gauche, que celle du second
        CMPA 2,U
        BRA tou_2
tou_1   CMPA 2,X
tou_2   BHS tou_n
        LDA 1,X
        SUBA 1,U
        BHS tou_3
        NEGA
        CMPA 3,U
        BRA tou_4
tou_3   CMPA 3,X
tou_4   BHS tou_n
        LDA #1
        PULS A,PC
tou_n   CLRA
        PULS A,PC

haut    RMB 1
rayon   RMB 1
zonel   RMB 1
zoneh   RMB 1
zonex   RMB 1
zoney   RMB 1
vide    RMB 1
mot_g   RMB 1
mot_x   RMB 1
mot_y   RMB 1
mot_n   RMB 1
dis_a   RMB 1
dis_b   RMB 1
dis_x   RMB 1
dis_y   RMB 1
dis_g   RMB 1
dis_s   RMB 2
dis_d   RMB 2
pol_n   RMB 1
pol_s   RMB 2
pol_b   RMB 1
pol_h   RMB 1
pol_c   RMB 1
pol_x0  RMB 1
pol_y0  RMB 1
pol_x1  RMB 1
pol_y1  RMB 1
pol_dx  RMB 1
pol_dy  RMB 1
pre_n   RMB 1
pre_c   RMB 1
pos_g   RMB 1
pos_x   RMB 1
pos_y   RMB 1
pos_p   RMB 1
pos_v   RMB 1
pos_c   RMB 1
pos_n   RMB 1
