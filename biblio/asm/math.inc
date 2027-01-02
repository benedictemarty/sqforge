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
