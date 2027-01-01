; SPDX-License-Identifier: EUPL-1.2
; USR(209) lit le fichier POSX dans le tableau POSY, USR(210) le garde ; B = 0 ou une erreur, 5 : tableau pas encore dimensionné
pon_x   LDB POSY
        LDX #T_TAB
        ASLB
        ABX
        LDY ,X                  ; type, longueur, nom
        LDX SYMH
pox_1   BEQ pox_non
        LDD ,Y                  ; symbole : lien, type, valeur (5 octets), longueur, nom
        CMPA 2,X
        BNE pox_3
        CMPB 8,X
        BNE pox_3
        PSHS X,Y
        LEAX 9,X
        LEAY 2,Y
pox_2   LDA ,X+
        CMPA ,Y+
        BNE pox_4
        DECB
        BNE pox_2
        PULS X,Y
        BRA pox_5
pox_4   PULS X,Y
pox_3   LDX ,X
        BRA pox_1
pox_non LDB #5
        RTS
pox_5   LDX 3,X                 ; nombre de dimensions, taille de chacune, éléments
        BEQ pox_non
        LDB #2
        LDA ,Y
        CMPA #4
        BEQ pox_6
        LDB #5                  ; octets d'un élément
pox_6   CLRA
        STD pox_p
        LDB ,X+
        STB pox_d
pox_7   LDA pox_p+1             ; taille x dimension
        LDB 1,X
        MUL
        STD pox_q
        LDA pox_p
        LDB 1,X
        MUL
        ADDB pox_q
        STB pox_q
        LDA pox_p+1
        LDB ,X++
        MUL
        ADDB pox_q
        STB pox_q
        LDD pox_q
        STD pox_p
        DEC pox_d
        BNE pox_7
        TFR X,Y
        LDB POSX
        LDX #T_FIC
        ASLB
        ABX
        LDX ,X
        LDD pox_p               ; le plus petit des deux
        CMPD 2,X
        BLS pox_8
        LDD 2,X
pox_8   PSHS A
        LDA pon_q
        CMPA #209
        PULS A
        BNE pox_9
        JSR lis_fichier
        BRA pox_r
pox_9   JSR garde_fichier
pox_r   TFR A,B
        RTS
pox_p   RMB 2
pox_q   RMB 2
pox_d   RMB 1
