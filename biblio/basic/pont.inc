; SPDX-License-Identifier: EUPL-1.2
; Programme BASIC embarqué : « crochet » tape le texte à la place du clavier, sans rien montrer, puis s'efface ; « pont » est la routine de USR.
; Le source complet, avec le texte et les dessins, est écrit par forge/chaine.py.
USRV    EQU $BC                 ; vecteur de USR dans SQLBasic
POSX    EQU $E5F0               ; paramètres des dessins
POSY    EQU $E5F1

; remplace « hkey » : touche dans A, Z = 0 ; B, X, Y, U gardés
crochet PSHS X
        LDX lu
        LDA ,X+
        STX lu
        CMPA #13
        BNE cro_f
        LDX lu
        CMPX #textef
        BNE cro_f
        LDA avant_k             ; dernière ligne, RUN : rend à SQLBasic son clavier et son écran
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
lu      FDB texte

; USR(n) : 0 à 99, sprite n en POSX, POSY ; 100 à 199, son effacement ; 200, attend l'image suivante ; 201, touches ; 300 et plus, image
pont    PSHS X,Y,U
        LDX CSIZE               ; la taille des caractères et le trait appartiennent au moniteur
        PSHS X
        LDX DELTAX
        PSHS X
        LDX DELTAX+2
        PSHS X
        CMPD #300
        BHS pon_i
        CMPB #200
        BEQ pon_t
        CMPB #201
        BEQ pon_c
        CMPD #200
        BHS pon_0
        LDX #T_SPR
        CMPB #100
        BLO pon_s
        SUBB #100
        LDX #T_EFF
pon_s   CMPB #NSPR
        BHS pon_0
        BSR pon_a
        JSR sprite
        BRA pon_0
pon_i   SUBD #300
        CMPD #NIMG
        BHS pon_0
        LDX #T_IMG
        BSR pon_a
        JSR image
        BRA pon_0
pon_t   JSR trame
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
