; Les flèches ou la manette déplacent la balle.
        INCLUDE "depart.inc"

debut   JSR prepare             ; écran noir, clavier et son prêts
        LDA #JAUNE
        STA couleur
        LDX #titre
        LDA #80                 ; x
        LDB #240                ; y, 0 en bas
        JSR ecris
        LDA #124
        LDB #130
        LDX #balle
        JSR sprite

boucle  JSR trame               ; 50 fois par seconde
        JSR touches
        STA appui
        LDA bx
        LDB by
        LSR appui               ; T_GAUCHE
        BCC pasg
        CMPA #1
        BLO pasg
        DECA
        LDX #balle_g1
        JSR sprite
pasg    LSR appui               ; T_DROITE
        BCC pasd
        CMPA #247
        BHS pasd
        INCA
        LDX #balle_g0
        JSR sprite
pasd    LSR appui               ; T_TIR
        LSR appui               ; T_HAUT
        BCC pash
        CMPB #220
        BHS pash
        INCB
        LDX #balle_g2
        JSR sprite
pash    LSR appui               ; T_BAS
        BCC pasb
        CMPB #8
        BLO pasb
        DECB
        LDX #balle_g3
        JSR sprite
pasb    STA bx
        STB by
        BRA boucle

titre   FCC "MON PROGRAMME",0
bx      FCB 124
by      FCB 130
appui   FCB 0

        INCLUDE "dessins.inc"
        INCLUDE "sprites.inc"
        INCLUDE "outils.inc"    ; toujours en dernier
