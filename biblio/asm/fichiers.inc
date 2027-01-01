; SPDX-License-Identifier: EUPL-1.2
; Fichiers de données sur la disquette du programme : dessins/*.dat. À inclure avant « outils.inc ».
; Un fichier garde la taille donnée à la construction : il est récrit sur place, le répertoire ne change pas.

; lit D octets du fichier X vers Y ; rend A = 0 si tout va bien, 1 disquette du programme absente, 2 secteur illisible, 4 D plus grand que le fichier ; Z suit A ; B, X et Y gardés
lis_fichier CLR fic_m
        BRA fic_0
; écrit D octets de Y au début du fichier X, et vérifie ; rend A comme lis_fichier, ou 3 si la disquette est protégée
garde_fichier PSHS A
        LDA #1
        STA fic_m
        PULS A
fic_0   PSHS B,X,Y,U
        CMPD 2,X
        BLS fic_1
        LDA #4
        PULS B,X,Y,U
        TSTA
        RTS
fic_1   STD fic_n
        STY fic_a
        LDD ,X
        STD fic_s
        LDA #8                  ; son coupé : la musique n'avance pas pendant la lecture
fic_2   CLRB
        JSR son
        INCA
        CMPA #11
        BNE fic_2
        LDA fic_u               ; la disquette est-elle celle du programme ? D'abord là où elle était
        JSR fic_dis
        LBEQ fic_3
        LDA fic_u
        EORA #1                 ; après un démarrage par cartouche, l'unité 0 est la cartouche
        JSR fic_dis
        LBEQ fic_3
        LDA #1
        LBRA fic_fin
fic_3   LDD #1
        STD fic_k

fic_sec LDD fic_n               ; un secteur : lien, numéro, 252 octets
        LBEQ fic_bon
        LDD fic_s
        LBEQ fic_mal
        LDX #fic_t
        SWI
        FCB $14
        BEQ fic_lu
        LDA fic_u               ; l'autre densité
        LDB #1
        SWI
        FCB $11
        LDD fic_s
        LDX #fic_t
        SWI
        FCB $14
        LBNE fic_mal
fic_lu  LDD fic_t+2
        CMPD fic_k
        LBNE fic_mal
        LDD fic_n
        SUBD #252
        BLO fic_4
        STD fic_n
        LDB #252
        BRA fic_5
fic_4   LDB fic_n+1
        CLR fic_n
        CLR fic_n+1
fic_5   LDX #fic_t+4
        LDY fic_a
        TST fic_m
        BNE fic_7
fic_6   LDA ,X+
        STA ,Y+
        DECB
        BNE fic_6
        STY fic_a
        BRA fic_9
fic_7   LDA ,Y+
        STA ,X+
        DECB
        BNE fic_7
        STY fic_a
        LDX #fic_t
        LDD fic_s
        SWI
        FCB $15
        BNE fic_8
        SWI                     ; relit ce qui vient d'être écrit
        FCB $16
        LBNE fic_mal
fic_9   LDD fic_t
        STD fic_s
        LDD fic_k
        ADDD #1
        STD fic_k
        LBRA fic_sec
fic_8   BITB #$40
        LBEQ fic_mal
        LDA #3
        LBRA fic_fin
fic_mal LDA #2
        LBRA fic_fin
fic_bon CLRA
fic_fin PULS B,X,Y,U
        TSTA
        RTS

; Z = 1 si l'unité A a la disquette du programme : nom et numéro de volume
fic_dis STA fic_u
        SWI
        FCB $12
        BNE fic_r
        LDX #fic_t
        LDD #3
        SWI
        FCB $14
        BNE fic_r
        LDX #fic_t+16
        LDY #fic_id
        LDB #13
fic_d   LDA ,X+
        CMPA ,Y+
        BNE fic_r
        DECB
        BNE fic_d
fic_r   RTS

fic_m   FCB 0                   ; 1 : écriture
fic_u   FCB 0                   ; unité
fic_n   RMB 2                   ; octets qui restent
fic_a   RMB 2                   ; leur adresse
fic_s   RMB 2                   ; piste, secteur
fic_k   RMB 2                   ; numéro attendu
fic_t   RMB 256
