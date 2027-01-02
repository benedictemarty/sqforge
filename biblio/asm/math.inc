; SPDX-License-Identifier: EUPL-1.2
; Calculs entiers 16 bits pour les jeux (multiplication, division). À inclure au besoin : INCLUDE "math.inc".
; Convention : gros-boutien (poids fort à l'adresse basse), comme LDD/STD. Le résultat d'un produit est dans m_r (32 bits).
; Les variables de travail sont en $C200-$C20F, adressées en étendu : sûres quelle que soit la page directe (DP),
; donc la routine est appelable à tout moment, même pendant un tracé (où DP vaut $F0). Réservez ce bloc dans votre projet.

m_a     EQU $C200               ; premier facteur, ou dividende court (16 bits)
m_b     EQU $C202               ; second facteur, ou diviseur (16 bits)
m_r     EQU $C204               ; résultat d'un produit (32 bits)
d_n     EQU $C208               ; dividende (32 bits), pour div32s
d_d     EQU $C20C               ; diviseur (16 bits), pour div32s
d_q     EQU $C20E               ; quotient (16 bits), pour div32s

; mul16u : m_r(32) = m_a * m_b, non signés. Quatre MUL 8x8. Modifie D et CC ; m_a et m_b gardés.
mul16u  LDA m_a+1
        LDB m_b+1
        MUL                     ; al * bl
        STD m_r+2
        LDA m_a
        LDB m_b
        MUL                     ; ah * bh
        STD m_r
        LDA m_a+1
        LDB m_b
        MUL                     ; al * bh, de poids 2^8
        ADDD m_r+1
        STD m_r+1
        BCC mulu1
        INC m_r
mulu1   LDA m_a
        LDB m_b+1
        MUL                     ; ah * bl, de poids 2^8
        ADDD m_r+1
        STD m_r+1
        BCC mulu2
        INC m_r
mulu2   RTS

; mul16s : m_r(32) = m_a * m_b, SIGNÉS. Produit non signé, puis correction de signe (sans valeur absolue
; ni négation 32 bits) : si a < 0 on retranche b décalé de 16 bits, si b < 0 on retranche a décalé de 16 bits.
; Modifie D et CC ; m_a et m_b gardés.
mul16s  BSR mul16u
        LDA m_a
        BPL muls1
        LDD m_r
        SUBD m_b
        STD m_r
muls1   LDA m_b
        BPL muls2
        LDD m_r
        SUBD m_a
        STD m_r
muls2   RTS

; div32s : d_q(16) = d_n(32) / d_d(16), SIGNÉS. Troncature vers zéro, saturation à ±32767
; (débordement comme division par zéro). Méthode : valeurs absolues, division restituante 16 bits,
; puis correction de signe. Le signe du quotient est gardé sur la pile (aucune variable de travail
; supplémentaire). Modifie D, X, CC ; d_n et d_d sont écrasés (valeurs absolues).
div32s  LDA d_n                 ; signe du quotient = signe(n) XOR signe(d), bit 7
        EORA d_d
        PSHS A                  ; gardé sur la pile jusqu'à la correction finale
        LDA d_n                 ; |n| (négation 32 bits) si n < 0
        BPL divs_np
        LDA #0
        SUBA d_n+3
        STA d_n+3
        LDA #0
        SBCA d_n+2
        STA d_n+2
        LDA #0
        SBCA d_n+1
        STA d_n+1
        LDA #0
        SBCA d_n
        STA d_n
divs_np LDA d_d                 ; |d| si d < 0
        BPL divs_dp
        LDD #0
        SUBD d_d
        STD d_d
divs_dp LDD d_d                 ; diviseur nul -> saturation
        BEQ divs_sat
        LDD d_n                 ; si les 16 bits de poids fort >= |d|, quotient >= 2^16 -> saturation
        CMPD d_d
        BLO divs_div
divs_sat LDD #32767
        STD d_q
        BRA divs_sign
divs_div LDX #16                ; division restituante : 16 tours
        LDD d_n                 ; reste = 16 bits de poids fort de |n| (< |d|)
divs_lp ASL d_n+3               ; décale {reste:quotient} (32 bits) à gauche, bit de quotient en bas
        ROL d_n+2
        ROLB
        ROLA
        BCS divs_sub            ; reste déborde sur 17 bits -> soustraire à coup sûr
        CMPD d_d
        BLO divs_nx
divs_sub SUBD d_d
        INC d_n+3               ; bit de quotient = 1
divs_nx LEAX -1,X
        BNE divs_lp
        LDD d_n+2               ; quotient dans les 16 bits de poids faible
        BMI divs_sat2           ; >= 32768 -> saturation (résultat signé)
        STD d_q
        BRA divs_sign
divs_sat2 LDD #32767
        STD d_q
divs_sign PULS A                ; signe gardé
        TSTA
        BPL divs_done
        LDD #0                  ; quotient négatif
        SUBD d_q
        STD d_q
divs_done RTS
