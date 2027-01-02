; SPDX-License-Identifier: EUPL-1.2
; Tracé de segments de pente quelconque, pour les jeux vectoriels (fil de fer). INCLUDE "gfx.inc".
; Le circuit EF9365 trace un vecteur de Bresenham : on lui donne |Δx| (DELTAX), |Δy| (DELTAY) et,
; par la commande, l'octant (signes de Δx et Δy, axe majeur). dl_line calcule tout cela.
; À appeler après « prepare » (plume baissée, tracé en couleur), comme les autres tracés.
;
; dl_line : trace le segment (x0,y0)-(x1,y1), couleur dans A. X pointe 4 octets : x0, y0, x1, y1
;   (x de 0 à 255 ; y de 0 en bas à 255 en haut). A, B, X et U sont gardés ; modifie CC.
;   Les écarts sont calculés en non signé : un segment peut traverser tout l'écran.
dl_line PSHS A,B,X,U
        STA dl_col
        TFR X,U                 ; U -> x0, y0, x1, y1
        LDB 2,U                 ; axe x : comparer x1 à x0 (non signé)
        CMPB ,U
        BHI dlx_p
        BEQ dlx_z
        LDA ,U                  ; x1 < x0 : négatif, |Δx| = x0 - x1
        SUBA 2,U
        STA dl_dx
        CLRB                    ; signe x -> indice 0
        BRA dlx_d
dlx_z   CLR dl_dx               ; x1 = x0
        LDB #1                  ; indice 1
        BRA dlx_d
dlx_p   LDA 2,U                 ; x1 > x0 : positif, |Δx| = x1 - x0
        SUBA ,U
        STA dl_dx
        LDB #2                  ; indice 2
dlx_d   LDA #3
        MUL                     ; B = 3 * indice(x)
        STB dl_idx
        LDB 3,U                 ; axe y : comparer y1 à y0 (non signé)
        CMPB 1,U
        BHI dly_p
        BEQ dly_z
        LDA 1,U                 ; y1 < y0 : négatif, |Δy| = y0 - y1
        SUBA 3,U
        STA dl_dy
        CLRB
        BRA dly_d
dly_z   CLR dl_dy               ; y1 = y0
        LDB #1
        BRA dly_d
dly_p   LDA 3,U                 ; y1 > y0 : positif
        SUBA 1,U
        STA dl_dy
        LDB #2
dly_d   ADDB dl_idx             ; indice = 3*indice(x) + indice(y)
        LDX #dl_codes
        ABX
        LDB ,X                  ; octant 0..7
        ORB #$10                ; commande « vecteur » de l'EF9365
        STB dl_cmd
dl_att  LDA EF                  ; attendre que le circuit soit prêt
        BITA #4
        BEQ dl_att
        LDA dl_col
        STA REG1                ; couleur
        CLR XH
        CLR YH
        LDA ,U                  ; position de départ : x0, y0
        STA XL
        LDA 1,U
        STA YL
        LDA dl_dx
        STA DELTAX
        LDA dl_dy
        STA DELTAY
        LDA dl_cmd
        STA EF                  ; lance le tracé
        PULS A,B,X,U,PC

; octant de l'EF9365 pour chaque (signe de Δx, signe de Δy) ; indice = 3*sx + sy, signe : 0 si <, 1 si =, 2 si >.
; Concorde avec les tables sx/sy du circuit : 0 +x, 1 +x+y, 2 +y, 3 -x+y, 4 -y, 5 +x-y, 6 -x, 7 -x-y.
dl_codes FCB 7,6,3,4,0,2,5,0,1

dl_col  RMB 1
dl_dx   RMB 1
dl_dy   RMB 1
dl_idx  RMB 1
dl_cmd  RMB 1
