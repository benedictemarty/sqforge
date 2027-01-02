; SPDX-License-Identifier: EUPL-1.2
; Musique à trois voies et bruitages : dessins/*.mus et dessins/*.son. À inclure avant « outils.inc ». A, B, X, Y et U sont gardés.
; « joue » fait avancer la musique d'un battement, un cinquantième de seconde : l'appeler après chaque « trame ».
; « bruitage » prend la troisième voie et la rend ensuite ; « son_lance » lance un bruitage sur la voie de son choix avec une priorité
; (remplace si priorité supérieure ou égale ; la musique reprend la voie à la fin). Sans musique ni bruitage, « joue » ne touche pas au son.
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

; arrête la musique et tous les bruitages
arrete  PSHS D,X
        CLR mus_a
        LDX #ov_reste
        CLR ,X
        CLR 1,X
        CLR 2,X
        LDX #br_ferme
        CLR ,X
        CLR 1,X
        CLR 2,X
        JSR silence
        PULS D,X,PC

; lance un bruitage sur une voie avec une priorité : X = .son, B = voie (0=A,1=B,2=C), A = priorité (0 = la plus basse)
; remplace le bruitage en cours si la priorité est supérieure ou égale (à égalité, le nouveau l'emporte) ; la musique reprend la voie à la fin
son_lance PSHS D,X,U
        LDU #ov_reste
        TST B,U
        BEQ sl_ok               ; voie libre
        LDU #ov_prio
        CMPA B,U
        BLO sl_fin              ; priorité trop basse : ne rien faire
sl_ok   LDU #ov_reste
        CLR B,U                 ; compteur de la voie à 0 d'abord : inactif pendant l'écriture (pas de masquage, remarque 2)
        LDU #br_ferme
        CLR B,U
        LDU #ov_prio
        STA B,U                 ; priorité
        LDA ,X+                 ; longueur (battements), X -> premier battement
        LDU #ov_ptr
        PSHS B
        ASLB
        LEAU B,U
        PULS B
        STX ,U                  ; pointeur courant de la voie
        LDU #ov_reste
        STA B,U                 ; compteur en dernier : le bruitage devient actif
sl_fin  PULS D,X,U,PC

; arrête le bruitage d'une voie : B = voie ; la musique la reprend (ou la voie se tait)
son_stop PSHS D,X
        LDX #ov_reste
        CLR B,X
        LDX #br_ferme
        LDA #1
        STA B,X
        PULS D,X,PC

; compat : un bruitage sur la voie C (2), priorité 0 ; X = .son
bruitage PSHS D
        LDD #2                  ; A = 0 (priorité), B = 2 (voie C)
        JSR son_lance
        PULS D,PC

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
        ORA ov_reste
        ORA ov_reste+1
        ORA ov_reste+2
        ORA br_ferme
        ORA br_ferme+1
        ORA br_ferme+2
        LBEQ jou_r
        LDA #$38                ; trois voies, sans bruit
        STA mus_m
        CLR sb_seen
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
; bruitages : chaque voie prise joue son battement ; le bruit et le mélangeur vont à la voie active la plus prioritaire qui en demande
jou_b   CLR mus_n
sb_l    LDX #ov_reste
        LDA mus_n
        LDA A,X
        LBEQ sb_ferme           ; pas de bruitage en cours sur cette voie
        LDU #ov_ptr             ; U -> pointeur courant de la voie (un mot par voie)
        LDB mus_n
        ASLB
        LEAU B,U
        LDX ,U
        LDD ,X++
        STD mus_q
        LDB ,X+                 ; B = période du bruit
        STX ,U                  ; avance le pointeur
        LDX #ov_prio            ; priorité de la voie, pour l'arbitrage du bruit
        LDA mus_n
        LDA A,X
        STA sb_prio
        JSR voie_son            ; écrit ton, bruit et volume de la voie mus_n
        LDX #ov_reste
        LDB mus_n
        DEC B,X                 ; un battement de moins
        BNE sb_next
        LDX #br_ferme           ; bruitage fini : à refermer au battement suivant
        LDB mus_n
        LDA #1
        STA B,X
        BRA sb_next
sb_ferme LDX #br_ferme
        LDB mus_n
        LDA B,X
        BEQ sb_next
        CLR B,X
        LDA mus_a               ; la musique reprend la voie ; sinon on la coupe
        BNE sb_next
        LDA mus_n
        ADDA #8
        CLRB
        JSR son
sb_next INC mus_n
        LDA mus_n
        CMPA #3
        LBNE sb_l
jou_m   LDA #7
        LDB mus_m
        JMP son
jou_r   RTS

; écrit les registres de la voie mus_n pour un battement de bruitage : mus_q = volume (4 bits hauts) et période (12 bits), B = bruit
; le bruit (registre 6) ne va qu'à la voie la plus prioritaire qui en demande ; chaque voie active son propre bit de bruit dans le mélangeur
voie_son STB sb_bruit
        TSTB
        BEQ vs_nb
        LDX #sb_nb              ; active le bruit de la voie dans le mélangeur
        LDB mus_n
        LDA B,X
        ANDA mus_m
        STA mus_m
        TST sb_seen             ; période du bruit : seulement si priorité supérieure ou égale
        BEQ vs_w6
        LDA sb_prio
        CMPA sb_bprio
        BLO vs_nb
vs_w6   LDA #6
        LDB sb_bruit
        JSR son
        LDA sb_prio
        STA sb_bprio
        LDA #1
        STA sb_seen
vs_nb   LDD mus_q
        ANDA #15                ; période haute (volume masqué)
        STD mus_w
        BNE vs_ton
        LDX #sb_tb              ; période nulle : couper le ton de la voie
        LDB mus_n
        LDA B,X
        ORA mus_m
        STA mus_m
        BRA vs_vol
vs_ton  LDA mus_n
        ASLA                    ; registre 2k = période basse, 2k+1 = période haute
        LDB mus_w+1
        JSR son
        INCA
        LDB mus_w
        JSR son
vs_vol  LDA mus_n
        ADDA #8                 ; registre 8+k = volume
        LDB mus_q
        LSRB
        LSRB
        LSRB
        LSRB
        JMP son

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
voi_3   LDX #ov_reste           ; une voie prise par un bruitage n'est pas écrite par la musique
        LDA mus_n
        LDA A,X
        LBNE voi_r
        LDA mus_n
        ADDA #8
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
sb_tb   FCB 1,2,4               ; mélangeur : coupe le ton de la voie k (OU)
sb_nb   FCB $F7,$EF,$DF         ; mélangeur : active le bruit de la voie k (ET)
cadence FCB 1
mus_a   FCB 0                   ; musique en cours
ov_reste FCB 0,0,0              ; bruitage ponctuel par voie : battements restants (0 = aucun)
ov_prio FCB 0,0,0              ; priorité du bruitage de la voie
br_ferme FCB 0,0,0             ; voie dont le bruitage vient de finir (à couper une fois)
ov_ptr  RMB 6                   ; pointeur courant dans le .son, un mot par voie
sb_bruit RMB 1                  ; période du bruit du battement en cours
sb_prio RMB 1                   ; priorité de la voie en cours de traitement
sb_bprio RMB 1                  ; priorité de la voie qui a posé le bruit ce battement
sb_seen RMB 1                   ; un bruit a déjà été posé ce battement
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
