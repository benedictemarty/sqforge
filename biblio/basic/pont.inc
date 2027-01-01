; SPDX-License-Identifier: EUPL-1.2
; Programme BASIC embarqué, déjà traduit : « crochet » le rend à SQLBasic, puis tape RUN ; « pont » est la routine de USR.
; Le source complet, avec les dessins, est écrit par internal/forge/chaine.go.
POSX    EQU $E5F0               ; paramètres des dessins
POSY    EQU $E5F1
POSL    EQU $E5F2               ; largeur, ou tuile
POSH    EQU $E5F3

; remplace « hkey » : touche dans A, Z = 0 ; B, X, Y, U gardés
crochet PSHS X
        LDX lu
        LDA ,X+
        STX lu
        CMPA #13
        BNE cro_f
        LDX etat                ; fin de RUN : pose le programme, comme le fait CLOAD
        STX PRGE
        LDX etat+2
        STX SYML
        LDX etat+4
        STX SYMH
        LDA etat+6              ; le démarrage a mis cet octet à zéro
        STA PROG
        LDA #1
        STA DIRTY
        LDA avant_k             ; rend à SQLBasic son clavier et son écran
        STA HKEY
        LDX avant_k+1
        STX HKEY+1
        LDA avant_p
        STA HPUTC
        LDX avant_p+1
        STX HPUTC+1
        LDX #pont
        STX USRV
        LDA #12                 ; écran vide
        JSR $F10F
cro_f   LDX lu
        LDA -1,X
        PULS X,PC               ; LDA a mis Z à 0
lu      FDB cro_r
cro_r   FCC "RUN",13
etat    FDB 0,0,0               ; fin du programme, bas et début des symboles,
        FCB 0                   ; premier octet du programme : remplis par chaine.go

; USR(n) : 0 à 99, sprite n en POSX, POSY ; 100 à 199, son effacement ; 200, attend l'image suivante ; 201, touches ;
; 202, genre de la tuile sous un point ; 203, son numéro ; 204, retrace le décor ; 205, déplace la vue ; 206, pose une tuile ;
; 207, arrête le son ; 208, cadence ; 209 et 210, fichiers ; 300 et plus, image ; 400, carte ; 500, musique ; 600, bruitage
pont    PSHS X,Y,U
        LDX CSIZE               ; la taille des caractères et le trait appartiennent au moniteur
        PSHS X
        LDX DELTAX
        PSHS X
        LDX DELTAX+2
        PSHS X
        CMPD #300
        LBHS pon_i
        CMPB #200
        LBEQ pon_t
        CMPB #201
        LBEQ pon_c
        CMPD #200
        BHS pon_d
        LDX #T_SPR
        CMPB #100
        BLO pon_s
        SUBB #100
        LDX #T_EFF
pon_s   CMPB #NSPR
        LBHS pon_0
        JSR pon_a
        JSR sprite
        LBRA pon_0
pon_d   STB pon_q               ; décor
        LDA POSL
        STA tuile
        STA large
        LDA POSH
        STA haute
        LDA POSX
        LDX #T_DEC
pon_e   LDB ,X+                 ; cherche le numéro, puis va à son sous-programme
        LBEQ pon_0
        CMPB pon_q
        BEQ pon_j
        LEAX 2,X
        BRA pon_e
pon_j   LDB POSY
        JSR [,X]
        TFR D,X                 ; réponse de tuile_en : numéro, genre
        LDB pon_q
        CMPB #209
        BHS pon_v
        CMPB #203
        LBHI pon_0
        BEQ pon_g
        TFR X,D                 ; 202 : le genre est déjà dans B
        BRA pon_h
pon_v   TFR X,D                 ; fichiers : l'erreur est dans B
        BRA pon_h
pon_g   TFR X,D
        TFR A,B
pon_h   CLRA
        LBRA pon_f
T_DEC   FCB 202
        FDB tuile_en
        FCB 203
        FDB tuile_en
        FCB 204
        FDB retrace
        FCB 205
        FDB vue_carte
        FCB 206
        FDB pose_tuile
        FCB 207
        FDB arrete
        FCB 208
        FDB pon_k
        FCB 209
        FDB pon_x
        FCB 210
        FDB pon_x
        FCB 0
pon_q   RMB 1
pon_k   STA cadence
        RTS
pon_i   CMPD #400
        BHS pon_m
        SUBD #300
        CMPD #NIMG
        LBHS pon_0
        LDX #T_IMG
        JSR pon_a
        JSR image
        LBRA pon_0
pon_m   CMPD #500
        BHS pon_u
        SUBD #400
        CMPD #NCAR
        LBHS pon_0
        LDX #T_CAR
        JSR pon_a
        JSR montre_carte
        LBRA pon_0
pon_u   CMPD #600
        BHS pon_b
        SUBD #500
        CMPD #NMUS
        LBHS pon_0
        LDX #T_MUS
        JSR pon_a
        JSR musique
        LBRA pon_0
pon_b   SUBD #600
        CMPD #NBRU
        LBHS pon_0
        LDX #T_BRU
        JSR pon_a
        JSR bruitage
        LBRA pon_0
pon_t   JSR trame
        JSR joue
        BRA pon_0
pon_c   LDA CLAVA
        PSHS A
        JSR touches
        PULS B
        STB CLAVA
        TFR A,B
        CLRA
        BRA pon_f
pon_0   LDD #0
pon_f   JSR attente
        PULS X
        STX DELTAX+2
        PULS X
        STX DELTAX
        PULS X
        STX CSIZE
        PULS X,Y,U,PC
pon_a   ASLB
        ABX
        LDX ,X
        LDA POSX
        LDB POSY
        RTS
