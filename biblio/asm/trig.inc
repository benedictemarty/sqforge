; SPDX-License-Identifier: EUPL-1.2
; Sinus et cosinus en Q15 pour les jeux (rotations, orientations). INCLUDE "trig.inc".
; Angle sur 8 bits : 256 pas font un tour. Q15 : 32767 vaut 1, -32768 vaut -1.
; sin8 : A = angle -> D = sinus. cos8 : A = angle -> D = cosinus (cos a = sin(a+64), 64 pas = 90 degres).
; A, B et X sont modifies ; le resultat est dans D. Table de 256 entrees, dans le programme.
;
; sinx / cosx : angle sur 16 bits dans D (octet haut A = pas entier 0..255, octet bas B = fraction
; 0..255) -> D = sinus/cosinus interpole en Q15. Soit 65536 pas par tour, pour des orientations plus
; fines que 256 pas. Interpolation lineaire entre sintab[idx] et sintab[idx+1] (l'index reboucle).
; A INCLURE APRES "math.inc" (utilise mul16s et le bloc de travail m_a/m_b/m_r) ; sin8/cos8 n'en
; dependent pas. A, B, X modifies ; resultat dans D.

cos8    adda #64
sin8    pshs a
        ldx #sintab
        ldb ,s+                 ; b = angle
        lda #0
        aslb                    ; D = angle * 2 (index en octets)
        rola
        leax d,x
        ldd ,x
        rts

cosx    adda #64                ; cos = sin decale de 64 pas (octet haut)
sinx    pshs a,b                ; ,s = idx, 1,s = fraction
        lda ,s                  ; s0 = sintab[idx]
        bsr sx_tab
        std sx_s0
        lda ,s                  ; s1 = sintab[(idx+1) mod 256]
        inca
        bsr sx_tab
        subd sx_s0              ; delta = s1 - s0 (signe)
        std m_a
        ldb 1,s                 ; fraction (0..255) en 16 bits
        clra
        std m_b
        jsr mul16s             ; m_r = delta * fraction (32 bits signe)
        ldd m_r+1              ; (delta * fraction) >> 8, arithmetique
        addd sx_s0             ; + s0
        leas 2,s               ; jeter l'angle sans toucher D
        rts

; sx_tab : A = index (0..255) -> D = sintab[A]. X modifie.
sx_tab  pshs a
        ldx #sintab
        ldb ,s+
        lda #0
        aslb
        rola
        leax d,x
        ldd ,x
        rts

sx_s0   RMB 2

sintab
        FDB $0000,$0324,$0648,$096A,$0C8C,$0FAB,$12C8,$15E2
        FDB $18F9,$1C0B,$1F1A,$2223,$2528,$2826,$2B1F,$2E11
        FDB $30FB,$33DF,$36BA,$398C,$3C56,$3F17,$41CE,$447A
        FDB $471C,$49B4,$4C3F,$4EBF,$5133,$539B,$55F5,$5842
        FDB $5A82,$5CB3,$5ED7,$60EB,$62F1,$64E8,$66CF,$68A6
        FDB $6A6D,$6C23,$6DC9,$6F5E,$70E2,$7254,$73B5,$7504
        FDB $7641,$776B,$7884,$7989,$7A7C,$7B5C,$7C29,$7CE3
        FDB $7D89,$7E1D,$7E9C,$7F09,$7F61,$7FA6,$7FD8,$7FF5
        FDB $7FFF,$7FF5,$7FD8,$7FA6,$7F61,$7F09,$7E9C,$7E1D
        FDB $7D89,$7CE3,$7C29,$7B5C,$7A7C,$7989,$7884,$776B
        FDB $7641,$7504,$73B5,$7254,$70E2,$6F5E,$6DC9,$6C23
        FDB $6A6D,$68A6,$66CF,$64E8,$62F1,$60EB,$5ED7,$5CB3
        FDB $5A82,$5842,$55F5,$539B,$5133,$4EBF,$4C3F,$49B4
        FDB $471C,$447A,$41CE,$3F17,$3C56,$398C,$36BA,$33DF
        FDB $30FB,$2E11,$2B1F,$2826,$2528,$2223,$1F1A,$1C0B
        FDB $18F9,$15E2,$12C8,$0FAB,$0C8C,$096A,$0648,$0324
        FDB $0000,$FCDC,$F9B8,$F696,$F374,$F055,$ED38,$EA1E
        FDB $E707,$E3F5,$E0E6,$DDDD,$DAD8,$D7DA,$D4E1,$D1EF
        FDB $CF05,$CC21,$C946,$C674,$C3AA,$C0E9,$BE32,$BB86
        FDB $B8E4,$B64C,$B3C1,$B141,$AECD,$AC65,$AA0B,$A7BE
        FDB $A57E,$A34D,$A129,$9F15,$9D0F,$9B18,$9931,$975A
        FDB $9593,$93DD,$9237,$90A2,$8F1E,$8DAC,$8C4B,$8AFC
        FDB $89BF,$8895,$877C,$8677,$8584,$84A4,$83D7,$831D
        FDB $8277,$81E3,$8164,$80F7,$809F,$805A,$8028,$800B
        FDB $8001,$800B,$8028,$805A,$809F,$80F7,$8164,$81E3
        FDB $8277,$831D,$83D7,$84A4,$8584,$8677,$877C,$8895
        FDB $89BF,$8AFC,$8C4B,$8DAC,$8F1E,$90A2,$9237,$93DD
        FDB $9593,$975A,$9931,$9B18,$9D0F,$9F15,$A129,$A34D
        FDB $A57E,$A7BE,$AA0B,$AC65,$AECD,$B141,$B3C1,$B64C
        FDB $B8E4,$BB86,$BE32,$C0E9,$C3AA,$C674,$C946,$CC21
        FDB $CF05,$D1EF,$D4E1,$D7DA,$DAD8,$DDDD,$E0E6,$E3F5
        FDB $E707,$EA1E,$ED38,$F055,$F374,$F696,$F9B8,$FCDC
