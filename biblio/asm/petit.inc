; SPDX-License-Identifier: EUPL-1.2
; Petites lettres de 3 x 5 points : 64 par ligne, quand « ecris » en met 42. À inclure avant « outils.inc ».

; texte X, terminé par 0 : A = x, B = y du bas, couleur dans « couleur » ; A, B, X et U sont gardés.
; Chaque lettre est une suite d'octets : $80 à $FF, un trait court pour la puce ; $40 à $7F, une place (y fois 4, plus x) ; 0, fin.
petit   PSHS D,X,U
        STA pet_x+1             ; la place est écrite dans le programme lui-même
        STB pet_y+1
        JSR attente
        CLR XH                  ; un pavé contre le bord droit y laisse 1
        LDA couleur
        STA REG1
pet_c   LDB ,X+
        BEQ pet_f
        CMPB #$60               ; minuscules : comme les capitales
        BLO pet_m
        SUBB #$20
pet_m   SUBB #$20
        BLO pet_c
        CMPB #64
        BHS pet_c
        ASLB
        PSHS X
        LDX #lettres
        ABX
        LDU ,X
pet_l   LDA ,U+
        BMI pet_v
        BEQ pet_n
        JSR attente             ; nouvelle place : la puce doit avoir fini
        TFR A,B
        ANDB #3
pet_x   ADDB #0
        STB XL
        LSRA
        LSRA
        ANDA #7
pet_y   ADDA #0
        STA YL
        BRA pet_l
pet_v   LDB EF
        BITB #4
        BEQ pet_v
        STA EF
        BRA pet_l
pet_n   PULS X
        LDB pet_x+1
        ADDB #4
        STB pet_x+1
        BRA pet_c
pet_f   PULS D,X,U,PC

        INCLUDE "lettres.inc"
