; Vitrine de la bibliothèque : image, formes, petites lettres, sprite qui rebondit, son.
        INCLUDE "depart.inc"

debut   JSR prepare
        LDA #BLANC
        STA couleur
        LDX #titre
        LDA #101
        LDB #240
        JSR ecris
        LDX #mer                ; dessins/mer.img
        LDA #64
        LDB #230
        JSR image
        LDA #ROSE
        STA couleur
        LDA #24
        STA rayon
        LDA #50                 ; centre
        LDB #110
        JSR disque
        LDA #VERT
        STA couleur
        LDX #losange
        JSR polygon
        LDA #JAUNE
        STA couleur
        LDX #pied
        LDA #40
        LDB #10
        JSR petit
        LDA px
        LDB py
        LDX #soucoupe
        JSR sprite

boucle  JSR trame
        LDA px                  ; une diagonale à chaque image, d'après le sens : glissement 0 à 3
        LDB py
        ADDA dx
        ADDB dy
        STA px
        STB py
        LDX #sens0
        TST dx
        BPL .droite
        LEAX 2,X
.droite TST dy
        BPL .haut
        LEAX 4,X
.haut   LDX ,X
        JSR sprite
        CLR choc
        LDA px
        CMPA #1
        BLS .cote
        CMPA #239
        BLO .vert
.cote   NEG dx
        INC choc
.vert   LDB py
        CMPB #31
        BLS .bord
        CMPB #75
        BLO .son
.bord   NEG dy
        INC choc
.son    LDB #0                  ; un son bref à chaque rebond
        TST choc
        BEQ .note
        LDB #12
.note   LDX #200
        JSR note
        BRA boucle

titre   FCC "SQFORGE",0
pied    FCC "IMAGE, DISQUE, POLYGONE, SPRITE ET SON",0
losange FCB 4,200,134,226,110,200,86,174,110
sens0   FDB soucoupe_g0,soucoupe_g1,soucoupe_g2,soucoupe_g3
px      FCB 20
py      FCB 50
dx      FCB 1
dy      FCB 1
choc    FCB 0

        INCLUDE "dessins.inc"
        INCLUDE "petit.inc"
        INCLUDE "image.inc"
        INCLUDE "sprites.inc"
        INCLUDE "outils.inc"
