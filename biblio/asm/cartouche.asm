; SPDX-License-Identifier: EUPL-1.2
; Amorce de cartouche. Le moniteur charge ces 256 octets en $C100 et les lance ; chaque lecture de CARTE rend ensuite l'octet suivant.
; Suite de la cartouche : des morceaux (adresse, nombre d'octets, octets), puis une adresse de lancement et un nombre nul.
CARTE   EQU $F048
        ORG $C100
        ORCC #$50
        LDS #$C200              ; pile dans la page de l'amorce, hors de tout morceau
        CLRA
        TFR A,DP
morceau BSR mot
        TFR D,X
        BSR mot
        CMPD #0
        BEQ lance
        TFR D,Y
suivant LDA CARTE
        STA ,X+
        LEAY -1,Y
        BNE suivant
        BRA morceau
lance   JMP ,X
mot     LDA CARTE
        LDB CARTE
        RTS
