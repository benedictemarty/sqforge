; SPDX-License-Identifier: EUPL-1.2
; Grandes images, faites avec l'atelier ou « sqforge importer ». À inclure avant « outils.inc ».

; image en X, coin haut gauche en A = x, B = y ; A, B, X et U sont gardés.
; Données : nombre de lignes (0 : 256), largeur - 1, puis des suites de points, de haut en bas : couleur dans les quatre bits forts
; (15 : transparent), longueur - 1 dans les faibles ; 15 : la longueur - 1 est l'octet suivant.
image   PSHS D,X
        STA img_x
        STB img_y
        JSR attente
        CLR DELTAY
        CLR XH
        LDD ,X++
        STA img_n
        STB img_l
img_1   LDA img_x               ; une ligne
        STA img_p
        LDA img_l
        STA img_r
img_2   LDB ,X+                 ; une suite
        PSHS B
        ANDB #15
        CMPB #15
        BNE img_3
        LDB ,X+
img_3   STB img_t
        PULS A
        LSRA
        LSRA
        LSRA
        LSRA
        CMPA #15
        BEQ img_4
        ORA #$40
        JSR attente             ; le trait d'avant garde sa couleur
        STA REG1
        LDA img_p
        STA XL
        LDA img_y
        STA YL
        STB DELTAX
        LDA #$18
        STA EF
img_4   LDA img_r
        SUBA img_t
        BEQ img_5               ; la suite atteint le bord
        DECA
        STA img_r
        LDA img_p
        ADDA img_t
        INCA
        STA img_p
        BRA img_2
img_5   DEC img_y
        DEC img_n
        BNE img_1
        PULS D,X,PC

img_x   RMB 1
img_y   RMB 1
img_n   RMB 1
img_l   RMB 1
img_p   RMB 1
img_r   RMB 1
img_t   RMB 1
