; SPDX-License-Identifier: EUPL-1.2
; Décors en tuiles, faits avec l'atelier : dessins/*.til et dessins/*.map. À inclure avant « sprites.inc ».
; La carte peut dépasser l'écran : la vue en montre une partie, et vue_carte la déplace. A, B, X et U sont gardés, sauf réponse dans A et B.
; Carte : largeur et hauteur en tuiles, adresse du jeu de tuiles, puis un octet par case, de gauche à droite et de haut en bas.
; Jeu de tuiles : 3, 4 ou 5 (8, 16 ou 32 points de côté), nombre, adresse des genres, puis pour chaque tuile son dessin et son effacement.

; carte en X, coin haut gauche en A = x, B = y ; l'écran doit y être vide. Montre ce qui tient jusqu'aux bords droit et bas.
montre_carte PSHS D,X,U
        STX car_a
        STA car_x
        STB car_y
        CLR car_c
        CLR car_i
        LDU 2,X
        STU car_j
        LDA ,U
        STA car_d
        LDD #256                ; tuiles entières à droite de x
        SUBB car_x
        SBCA #0
        BSR car_div
        CMPB ,X
        BLS mon_1
        LDB ,X
mon_1   STB car_w
        CLRA                    ; et sous y compris
        LDB car_y
        ADDD #1
        BSR car_div
        CMPB 1,X
        BLS mon_2
        LDB 1,X
mon_2   STB car_v
        CLR car_m
mon_l   LDA car_m
        CMPA car_v
        BHS mon_f
        CLR car_k
mon_c   LDA car_k
        CMPA car_w
        BHS mon_s
        JSR car_trace
        INC car_k
        BRA mon_c
mon_s   INC car_m
        BRA mon_l
mon_f   PULS D,X,U,PC

; D divisé par le côté d'une tuile, dans B ; 32 au plus
car_div PSHS A
        LDA car_d
        STA car_t
        PULS A
div_1   LSRA
        RORB
        DEC car_t
        BNE div_1
        RTS

; adresse, dans X, de la case de la colonne A et de la ligne B de la carte
car_case PSHS D
        LDX car_a
        LDA ,X
        MUL
        ADDD #4
        LEAX D,X
        LDB ,S
        ABX
        PULS D,PC

; entrée, dans X, de la tuile B du jeu : dessin, puis effacement
car_til LDX car_j
        LEAX 4,X
        ABX
        ABX
        ABX
        ABX
        RTS

; place à l'écran, dans A et B, de la case car_k, car_m de la vue
car_ici LDA car_m
        LDB car_d
ici_1   ASLA
        DECB
        BNE ici_1
        PSHS A
        LDA car_y
        SUBA ,S+
        PSHS A
        LDA car_k
        LDB car_d
ici_2   ASLA
        DECB
        BNE ici_2
        ADDA car_x
        PULS B,PC

; trace la case car_k, car_m de la vue
car_trace LDA car_k
        ADDA car_c
        LDB car_m
        ADDB car_i
        BSR car_case
        LDB ,X
        BSR car_til
        LDX ,X
        BSR car_ici
        JMP sprite

; remplace à l'écran, en car_k, car_m, la tuile car_o par la tuile car_n
car_change LDB car_o
        BSR car_til
        LDX 2,X
        BSR car_ici
        JSR sprite
        LDB car_n
        BSR car_til
        LDX ,X
        BSR car_ici
        JMP sprite

; déplace la vue : colonne A et ligne B de la carte en haut à gauche, ramenées dans la carte. Seules les cases différentes sont retracées.
vue_carte PSHS D,X,U
        LDX car_a
        LDB ,X
        SUBB car_w
        CMPB ,S
        BHS vue_1
        STB ,S
vue_1   LDB 1,X
        SUBB car_v
        CMPB 1,S
        BHS vue_2
        STB 1,S
vue_2   CLR car_m
vue_l   LDA car_m
        CMPA car_v
        BHS vue_f
        CLR car_k
vue_c   LDA car_k
        CMPA car_w
        BHS vue_s
        ADDA car_c
        LDB car_m
        ADDB car_i
        JSR car_case
        LDA ,X
        STA car_o
        LDA car_k
        ADDA ,S
        LDB car_m
        ADDB 1,S
        JSR car_case
        LDA ,X
        STA car_n
        CMPA car_o
        BEQ vue_n
        BSR car_change
vue_n   INC car_k
        BRA vue_c
vue_s   INC car_m
        BRA vue_l
vue_f   LDD ,S
        STA car_c
        STB car_i
        PULS D,X,U,PC

; tuile sous le point A = x, B = y de l'écran : son numéro dans A, son genre dans B ; 255 et 255 hors de la vue
tuile_en PSHS X
        PSHS B
        SUBA car_x
        BLO tui_0
        LDB car_d
tui_1   LSRA
        DECB
        BNE tui_1
        CMPA car_w
        BHS tui_0
        ADDA car_c
        STA car_t
        LDA car_y
        SUBA ,S
        BLO tui_0
        LDB car_d
tui_2   LSRA
        DECB
        BNE tui_2
        CMPA car_v
        BHS tui_0
        ADDA car_i
        TFR A,B
        LDA car_t
        JSR car_case
        LEAS 1,S
        LDB ,X
        TFR B,A
        LDX car_j
        LDX 2,X
        ABX
        LDB ,X
        PULS X,PC
tui_0   LEAS 1,S
        LDD #$FFFF
        PULS X,PC

; met la tuile « tuile » en colonne A, ligne B de la carte, et à l'écran si la vue la montre
pose_tuile PSHS D,X,U
        LDX car_a
        CMPA ,X
        BHS pot_f
        CMPB 1,X
        BHS pot_f
        LDU car_j
        LDA tuile
        CMPA 1,U
        BHS pot_f
        STA car_n
        LDA ,S
        JSR car_case
        LDA ,X
        STA car_o
        LDB car_n
        STB ,X
        CMPA car_n
        BEQ pot_f
        LDA ,S
        SUBA car_c
        BLO pot_f
        CMPA car_w
        BHS pot_f
        STA car_k
        LDB 1,S
        SUBB car_i
        BLO pot_f
        CMPB car_v
        BHS pot_f
        STB car_m
        JSR car_change
pot_f   PULS D,X,U,PC

; retrace les tuiles que touche un rectangle, après l'effacement d'un sprite : A = x, B = y du haut, « large » et « haute », en points
retrace PSHS D,X,U
        TST car_w               ; vue vide
        LBEQ ret_f
        TST car_v
        LBEQ ret_f
        ADDA large              ; bord droit, ramené dans l'écran
        BCS ret_1
        BNE ret_2
ret_1   CLRA
ret_2   DECA
        SUBA car_x
        BLO ret_f
        BSR ret_div
        CMPA car_w
        BLO ret_3
        LDA car_w
        DECA
ret_3   STA ret_k
        LDA ,S
        SUBA car_x
        BHS ret_4
        CLRA
ret_4   BSR ret_div
        STA ret_g
        LDB 1,S                 ; bord bas
        INCB
        BEQ ret_5
        SUBB haute
        BHS ret_6
        CLRB
        BRA ret_6
ret_5   SUBB haute              ; y = 255 : 256 moins la hauteur
ret_6   PSHS B
        LDA car_y
        SUBA ,S+
        BLO ret_f
        BSR ret_div
        CMPA car_v
        BLO ret_7
        LDA car_v
        DECA
ret_7   STA ret_b
        LDA car_y
        SUBA 1,S
        BHS ret_8
        CLRA
ret_8   BSR ret_div
        STA car_m
ret_l   LDA car_m
        CMPA ret_b
        BHI ret_f
        LDA ret_g
        STA car_k
ret_c   LDA car_k
        CMPA ret_k
        BHI ret_s
        JSR car_trace
        INC car_k
        BRA ret_c
ret_s   INC car_m
        BRA ret_l
ret_f   PULS D,X,U,PC
ret_div LDB car_d
ret_d   LSRA
        DECB
        BNE ret_d
        RTS

tuile   RMB 1
large   RMB 1
haute   RMB 1
car_a   RMB 2
car_j   RMB 2
car_d   RMB 1
car_x   RMB 1
car_y   RMB 1
car_c   RMB 1
car_i   RMB 1
car_w   RMB 1
car_v   RMB 1
car_k   RMB 1
car_m   RMB 1
car_o   RMB 1
car_n   RMB 1
car_t   RMB 1
ret_k   RMB 1
ret_g   RMB 1
ret_b   RMB 1
