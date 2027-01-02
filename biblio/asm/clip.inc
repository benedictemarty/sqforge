; SPDX-License-Identifier: EUPL-1.2
; Découpage de segments (Cohen-Sutherland) à fenêtre réglable, pour les jeux vectoriels. INCLUDE "clip.inc".
; À inclure APRÈS "math.inc" (utilise mul16s et div32s pour les points de coupe).
;
; Fenêtre : clip_xmin, clip_xmax, clip_ymin, clip_ymax (mots 16 bits signés, bornes INCLUSES). Appeler
;   clip_init une fois pour la fenêtre par défaut 0..255, ou écrire les quatre variables soi-même
;   (valeurs dans 0..255, puisque la sortie est en octets prêts pour dl_line).
; clip_line : X -> segment d'entrée, 4 mots 16 bits signés (x0, y0, x1, y1, gros-boutien).
;   Sortie : clip_seg (4 octets : x0, y0, x1, y1, découpés, prêts pour dl_line) et clip_vis
;   (1 si une partie du segment est visible, 0 sinon). Modifie le bloc de math ; X, Y, U gardés.

CL_LEFT EQU 1
CL_RIGHT EQU 2
CL_BOT  EQU 4
CL_TOP  EQU 8

clip_init LDD #0                ; fenêtre par défaut : 0..255
        STD clip_xmin
        STD clip_ymin
        LDD #255
        STD clip_xmax
        STD clip_ymax
        RTS

; clip_code : ccx, ccy (mots signés) -> A = code de Cohen-Sutherland.
; Le code s'accumule dans cc_acc, pas dans un registre : LDD ccx/ccy écraserait B.
clip_code CLR cc_acc
        LDD ccx
        CMPD clip_xmin
        BLT cc_l
        CMPD clip_xmax
        BLE cc_y
        LDA #CL_RIGHT
        STA cc_acc
        BRA cc_y
cc_l    LDA #CL_LEFT
        STA cc_acc
cc_y    LDD ccy
        CMPD clip_ymin
        BLT cc_b
        CMPD clip_ymax
        BLE cc_e
        LDA cc_acc
        ORA #CL_TOP
        STA cc_acc
        BRA cc_e
cc_b    LDA cc_acc
        ORA #CL_BOT
        STA cc_acc
cc_e    LDA cc_acc
        RTS

; clip_md : m_a, m_b, d_d posés -> D = (m_a * m_b) / d_d (signé). mul16s puis div32s.
clip_md JSR mul16s
        LDD m_r
        STD d_n
        LDD m_r+2
        STD d_n+2
        JSR div32s
        LDD d_q
        RTS

clip_line PSHS A,B,X,Y,U
        LDD ,X                  ; copie du segment d'entrée
        STD cx0
        LDD 2,X
        STD cy0
        LDD 4,X
        STD cx1
        LDD 6,X
        STD cy1
        LDA #8                  ; garde-fou : au plus 8 tours
        STA clip_n
        LDD cx0                 ; codes de départ
        STD ccx
        LDD cy0
        STD ccy
        JSR clip_code
        STA c0
        LDD cx1
        STD ccx
        LDD cy1
        STD ccy
        JSR clip_code
        STA c1
clip_lp LDA c0                  ; les deux dedans ? -> visible
        ORA c1
        LBEQ clip_ok
        LDA c0                  ; du même côté dehors ? -> rejeté
        ANDA c1
        LBNE clip_no
        DEC clip_n              ; garde-fou
        LBEQ clip_no
        LDA c0                  ; choisir le point dehors
        BNE clip_p0
        LDA c1
        STA ccc
        CLR clip_w              ; 0 : déplacer le point 1
        BRA clip_i
clip_p0 STA ccc
        LDA #1
        STA clip_w              ; 1 : déplacer le point 0
clip_i  LDD cx1                 ; dx = cx1 - cx0, dy = cy1 - cy0
        SUBD cx0
        STD cdx
        LDD cy1
        SUBD cy0
        STD cdy
        LDA ccc
        BITA #CL_TOP
        BNE clip_t
        BITA #CL_BOT
        BNE clip_b
        BITA #CL_RIGHT
        BNE clip_r
        LDD clip_xmin           ; LEFT : x = xmin, y = cy0 + dy*(xmin-cx0)/dx
        STD cnx
        LDD clip_xmin
        SUBD cx0
        STD m_b
        LDD cdy
        STD m_a
        LDD cdx
        STD d_d
        JSR clip_md
        ADDD cy0
        STD cny
        LBRA clip_as
clip_t  LDD clip_ymax           ; TOP : y = ymax, x = cx0 + dx*(ymax-cy0)/dy
        STD cny
        LDD clip_ymax
        SUBD cy0
        STD m_b
        LDD cdx
        STD m_a
        LDD cdy
        STD d_d
        JSR clip_md
        ADDD cx0
        STD cnx
        LBRA clip_as
clip_b  LDD clip_ymin           ; BOTTOM : y = ymin, x = cx0 + dx*(ymin-cy0)/dy
        STD cny
        LDD clip_ymin
        SUBD cy0
        STD m_b
        LDD cdx
        STD m_a
        LDD cdy
        STD d_d
        JSR clip_md
        ADDD cx0
        STD cnx
        LBRA clip_as
clip_r  LDD clip_xmax           ; RIGHT : x = xmax, y = cy0 + dy*(xmax-cx0)/dx
        STD cnx
        LDD clip_xmax
        SUBD cx0
        STD m_b
        LDD cdy
        STD m_a
        LDD cdx
        STD d_d
        JSR clip_md
        ADDD cy0
        STD cny
clip_as LDA clip_w              ; remplacer le point choisi, recalculer son code
        BEQ clip_a1
        LDD cnx
        STD cx0
        STD ccx
        LDD cny
        STD cy0
        STD ccy
        JSR clip_code
        STA c0
        LBRA clip_lp
clip_a1 LDD cnx
        STD cx1
        STD ccx
        LDD cny
        STD cy1
        STD ccy
        JSR clip_code
        STA c1
        LBRA clip_lp
clip_no CLR clip_vis            ; rien de visible
        PULS A,B,X,Y,U,PC
clip_ok LDA cx0+1               ; visible : octets bas prêts pour dl_line
        STA clip_seg
        LDA cy0+1
        STA clip_seg+1
        LDA cx1+1
        STA clip_seg+2
        LDA cy1+1
        STA clip_seg+3
        LDA #1
        STA clip_vis
        PULS A,B,X,Y,U,PC

clip_xmin RMB 2
clip_xmax RMB 2
clip_ymin RMB 2
clip_ymax RMB 2
cx0     RMB 2
cy0     RMB 2
cx1     RMB 2
cy1     RMB 2
cdx     RMB 2
cdy     RMB 2
cnx     RMB 2
cny     RMB 2
ccx     RMB 2
ccy     RMB 2
c0      RMB 1
c1      RMB 1
cc_acc  RMB 1
ccc     RMB 1
clip_w  RMB 1
clip_n  RMB 1
clip_vis RMB 1
clip_seg RMB 4
