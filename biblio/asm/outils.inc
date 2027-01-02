; SPDX-License-Identifier: EUPL-1.2
; Sous-programmes prêts à l'emploi. À inclure à la toute fin : « fin » marque la fin du programme.

; prépare l'écran, le clavier et le son ; à appeler une fois, au début
prepare CLR CLAVAC
        LDA #$FF
        STA CLAVA
        LDA #4
        STA CLAVAC
        LDA #$30
        STA CLAVBC
        CLR CLAVB
        LDA #$34
        STA CLAVBC
        JSR silence
        JSR attente
        LDA #3
        STA CTRL1
        CLR CTRL2
        CLR XH
        CLR YH
; efface tout l'écran en noir
efface  JSR attente
        LDA #NOIR
        STA REG1
        LDA #$0C
        STA EF
; attend que le circuit d'écran ait fini son tracé ; garde tout
attente PSHS A
attent2 LDA EF
        BITA #4
        BEQ attent2
        PULS A,PC

; attend l'image suivante : 50 fois par seconde
trame   PSHS A
        LDA #2
trame1  BITA EF
        BNE trame1
trame2  BITA EF
        BEQ trame2
        PULS A,PC

; carré de 8 points de côté : A = x, B = y (coin bas gauche), couleur dans « couleur »
carre   PSHS A
        JSR attente
        CLR XH                  ; un pavé contre le bord droit y laisse 1
        LDA #$22
        STA CSIZE
        LDA couleur
        STA REG1
        PULS A
        STA XL
        STB YL
        PSHS A
        LDA #$0B
        STA EF
        PULS A,PC

; texte X, terminé par 0 : A = x, B = y, couleur dans « couleur »
ecris   JSR attente
        CLR XH
        STA XL
        STB YL
        LDA #$11
        STA CSIZE
        LDA couleur
        STA REG1
ecris1  LDA ,X+
        BEQ ecris2
        JSR attente
        STA EF
        BRA ecris1
ecris2  RTS

; dessin de 8 lignes de 8 points, en X ; A = x, B = y (coin haut gauche), couleur dans « couleur »
dessin  PSHS D
        LDA #8
        STA compteur
        JSR attente
        CLR XH
        LDA couleur
        STA REG1
        PULS D
dessin1 PSHS A
        STB YL
        LDB ,X+
dessin2 ASLB
        BCC dessin3
        JSR attente
        STA XL
        PSHS A
        LDA #$80                ; un point
        STA EF
        PULS A
        JSR attente
dessin3 INCA
        TSTB
        BNE dessin2
        LDB YL
        DECB
        PULS A
        DEC compteur
        BNE dessin1
        RTS

; touches enfoncées, dans A : additionne T_GAUCHE, T_DROITE, T_TIR, T_HAUT, T_BAS ; flèches et espace, ou manette 1
touches PSHS B
        CLR compteur
        LDA #$7F                ; ligne des flèches
        STA CLAVA
        LDB CLAVB
        COMB
        BITB #$20
        BEQ touch1
        LDA #T_GAUCHE
        JSR ajoute
touch1  BITB #$40
        BEQ touch2
        LDA #T_DROITE
        JSR ajoute
touch2  BITB #$01
        BEQ touch3
        LDA #T_HAUT
        JSR ajoute
touch3  BITB #$80
        BEQ touch4
        LDA #T_BAS
        JSR ajoute
touch4  LDA #$EF                ; ligne de l'espace
        STA CLAVA
        LDB CLAVB
        COMB
        BITB #$10
        BEQ touch5
        LDA #T_TIR
        JSR ajoute
touch5  LDA #14                 ; manette 1
        STA AYREG
        LDB AYVAL
        COMB
        BITB #2
        BEQ touch6
        LDA #T_GAUCHE
        JSR ajoute
touch6  BITB #1
        BEQ touch7
        LDA #T_DROITE
        JSR ajoute
touch7  BITB #8
        BEQ touch8
        LDA #T_HAUT
        JSR ajoute
touch8  BITB #4
        BEQ touch9
        LDA #T_BAS
        JSR ajoute
touch9  TSTB
        BPL touch10
        LDA #T_TIR
        JSR ajoute
touch10 LDA compteur
        PULS B,PC
ajoute  ORA compteur
        STA compteur
        RTS

; note sur la première voie : X = période (109375 / fréquence), B = volume, 0 à 15
note    PSHS D
        STX periode
        LDA #0
        LDB periode+1
        JSR son
        LDA #1
        LDB periode
        JSR son
        LDA #8
        LDB 1,S
        JSR son
        PULS D,PC
; coupe le son
silence LDA #8
        CLRB
        JSR son
        LDA #9
        JSR son
        LDA #10
        JSR son
        LDA #7
        LDB #$38                ; trois voies, sans bruit
; valeur B dans le registre A du circuit de son
son     STA AYREG
        STB AYVAL
        RTS

; --- msg_lance : X -> texte (terminé par 0), A = durée en tours ; remplace le message en cours ---
msg_lance STX msg
        STA msgt
        RTS
; --- msg_trame : une fois par tour, APRÈS le tracé. Réécrit le message (les traits le traversent),
;     et l'efface (couleur msg_fond) quand il change ou se termine. Place : msg_x, msg_y ; couleur msg_teinte ---
msg_trame LDX msg
        TST msgt
        BEQ mt_vide
        DEC msgt
        BRA mt_voulu
mt_vide LDX #0
mt_voulu CMPX vu_msg               ; le message voulu a-t-il changé ?
        BEQ mt_ecrire
        PSHS X
        LDX vu_msg
        BEQ mt_neuf
        LDA msg_fond               ; efface l'ancien dans la couleur du fond
        BSR mt_pose
mt_neuf PULS X
        STX vu_msg
mt_ecrire CMPX #0
        BEQ mt_rien
        LDA msg_teinte
mt_pose STA couleur
        LDA msg_x
        LDB msg_y
        JMP ecris
mt_rien RTS

couleur RMB 1
compteur RMB 1
periode RMB 2
msg     RMB 2                           ; message temporaire : texte voulu, texte affiché, tours restants
vu_msg  RMB 2
msgt    RMB 1
msg_x   RMB 1                           ; place et couleurs, réglées par le programme
msg_y   RMB 1
msg_teinte RMB 1
msg_fond RMB 1
fin
