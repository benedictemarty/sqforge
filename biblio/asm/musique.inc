; SPDX-License-Identifier: EUPL-1.2
; Musique à trois voies et bruitages : dessins/*.mus et dessins/*.son. À inclure avant « outils.inc ». A, B, X, Y et U sont gardés.
; « joue » fait avancer la musique d'un battement, un cinquantième de seconde : l'appeler après chaque « trame ».
; Un bruitage prend la troisième voie, et la rend ensuite. Sans musique ni bruitage, « joue » ne touche pas au circuit de son.
; Musique : battements par pas, adresse des instruments, adresse de la reprise ou 0, puis les pas. Un pas : trois cases, une par voie ; 0 rien,
; 1 coupure, 2 et plus une note (2 : do 1), suivie du numéro d'instrument. $80 et plus : pas vides, moins un ; $FF : fin.
; Instrument : bruit (période, bit 7 : bruit seul), nombre et demi-tons de l'arpège, nombre et valeurs des volumes, un par battement ; le dernier reste.
; Bruitage : nombre de battements, puis pour chacun volume (4 bits), période (12 bits, 0 : pas de note), période du bruit (0 : aucun).

; lance la musique X
musique PSHS D,X
        LDA ,X+
        STA mus_e
        LDD ,X++
        STD mus_i
        LDD ,X++
        STD mus_r
        STX mus_p
        CLR mus_v
        CLR mus_1
        CLR mus_1+5
        CLR mus_1+10
        LDA #1
        STA mus_t
        STA mus_a
        PULS D,X,PC

; arrête musique et bruitage
arrete  PSHS D
        CLR mus_a
        CLR bru_n
        CLR bru_f
        JSR silence
        PULS D,PC

; lance le bruitage X
bruitage PSHS D,X
        LDA ,X+
        STA bru_n
        STX bru_p
        PULS D,X,PC

; avance de « cadence » battements : 1 au départ ; 2 pour un programme qui met deux images par tour de boucle...
joue    PSHS D,X,Y,U
        LDA cadence
        STA mus_c
jou_1   LDA mus_c
        BEQ jou_2
        DEC mus_c
        BSR jou_t
        BRA jou_1
jou_2   PULS D,X,Y,U,PC

jou_t   LDA mus_a
        ORA bru_n
        ORA bru_f
        LBEQ jou_r
        LDA #$38                ; trois voies, sans bruit
        STA mus_m
        LDA mus_a
        BEQ jou_b
        DEC mus_t
        BNE jou_v
        LDA mus_e
        STA mus_t
        JSR mus_pas
        LDA mus_a
        BEQ jou_b
jou_v   LDY #mus_1
        CLR mus_n
jou_w   JSR mus_voix
        LEAY 5,Y
        INC mus_n
        LDA mus_n
        CMPA #3
        BNE jou_w
jou_b   LDA bru_n
        BEQ jou_f
        LDX bru_p
        LDD ,X++
        STD mus_q
        LDB ,X+
        STX bru_p
        TSTB
        BEQ jou_n
        LDA #6
        JSR son
        LDA mus_m
        ANDA #$DF
        STA mus_m
jou_n   LDD mus_q
        ANDA #15
        STD mus_w
        BNE jou_p
        LDA mus_m
        ORA #4
        STA mus_m
        BRA jou_q
jou_p   LDA #4
        LDB mus_w+1
        JSR son
        INCA
        LDB mus_w
        JSR son
jou_q   LDB mus_q
        LSRB
        LSRB
        LSRB
        LSRB
        LDA #10
        JSR son
        DEC bru_n
        LDA #1
        STA bru_f
        BRA jou_m
jou_f   LDA bru_f               ; le bruitage vient de finir
        BEQ jou_m
        CLR bru_f
        LDA mus_a
        BNE jou_m
        LDA #10
        CLRB
        JSR son
jou_m   LDA #7
        LDB mus_m
        JMP son
jou_r   RTS

; lit un pas
mus_pas LDA mus_v
        BEQ pas_1
        DEC mus_v
        RTS
pas_1   LDX mus_p
pas_2   LDA ,X
        BPL pas_3
        CMPA #$FF
        BEQ pas_f
        ANDA #$7F
        STA mus_v
        LEAX 1,X
        STX mus_p
        RTS
pas_3   LDY #mus_1
        LDB #3
pas_4   LDA ,X+
        BEQ pas_6
        DECA
        BEQ pas_5
        STA ,Y
        PSHS B
        LDB ,X+
        ASLB
        LDU mus_i
        LDD B,U
        STD 1,Y
        CLR 3,Y
        CLR 4,Y
        PULS B
        BRA pas_6
pas_5   CLR ,Y
pas_6   LEAY 5,Y
        DECB
        BNE pas_4
        STX mus_p
        RTS
pas_f   LDX mus_r
        BNE pas_2
        CLR mus_a               ; fin : trois voies muettes
        CLRB
        LDA #8
        JSR son
        INCA
        JSR son
        INCA
        JMP son

; un battement de la voie mus_n, en Y : note + 1 ou 0, instrument, âge, place dans l'arpège
mus_voix CLRB
        LDA ,Y
        BEQ voi_3
        LDX 1,Y
        LDB ,X+
        STB mus_b
        LDB ,X+
        STB mus_q
        LDB 4,Y
        LDA B,X
        ADDA ,Y
        DECA
        STA mus_o
        INCB
        CMPB mus_q
        BLO voi_1
        CLRB
voi_1   STB 4,Y
        LDB mus_q
        ABX
        LDB 3,Y
        CMPB ,X
        BLO voi_2
        LDB ,X
        DECB
        BRA voi_4
voi_2   INC 3,Y
voi_4   ABX
        LDB 1,X
voi_3   LDA mus_n               ; la troisième voie se tait pendant un bruitage
        CMPA #2
        BNE voi_5
        TST bru_n
        BNE voi_r
voi_5   ADDA #8
        JSR son
        LDA ,Y
        BEQ voi_r
        LDX #mus_z
        LDB mus_n
        ABX
        LDB mus_b
        BEQ voi_t
        ANDB #31
        LDA #6
        JSR son
        LDA 3,X                 ; ouvre le bruit
        ANDA mus_m
        STA mus_m
        TST mus_b
        BPL voi_t
        LDA ,X                  ; ferme la note
        ORA mus_m
        STA mus_m
        RTS
voi_t   LDB mus_o               ; période : celle de la première octave, divisée par deux à chaque octave
        CLR mus_q
voi_6   SUBB #12
        BCS voi_7
        INC mus_q
        BRA voi_6
voi_7   ADDB #12
        ASLB
        LDX #mus_y
        ABX
        LDD ,X
        TST mus_q
        BEQ voi_9
voi_8   LSRA
        RORB
        DEC mus_q
        BNE voi_8
        ADCB #0
        ADCA #0
voi_9   STD mus_w
        LDA mus_n
        ASLA
        LDB mus_w+1
        JSR son
        INCA
        LDB mus_w
        JSR son
voi_r   RTS

mus_y
        FDB 3344,3157,2980,2812,2655,2506,2365,2232,2107,1989,1877,1772
mus_z   FCB 1,2,4,$F7,$EF,$DF
cadence FCB 1
mus_a   FCB 0                   ; musique en cours
bru_n   FCB 0                   ; battements de bruitage qui restent
bru_f   FCB 0                   ; un bruitage est à refermer
bru_p   RMB 2
mus_e   RMB 1
mus_i   RMB 2
mus_r   RMB 2
mus_p   RMB 2
mus_t   RMB 1
mus_v   RMB 1
mus_1   RMB 15
mus_c   RMB 1
mus_m   RMB 1
mus_n   RMB 1
mus_q   RMB 2
mus_w   RMB 2
mus_b   RMB 1
mus_o   RMB 1
