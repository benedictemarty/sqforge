; SPDX-License-Identifier: EUPL-1.2
; Début de tout programme en assembleur, à inclure en premier : range les registres, puis va à « debut ».
; Mémoire : programme de $1000 à $BDFF ; $C000 à $DEFF libre, pile sous $DF00 ; $E000 à $E1FF pour « polygon » ; le moniteur au-dessus de $E600.
        INCLUDE "adresses.inc"

        ORG $1000
depart  ORCC #$50               ; pas d'interruptions
        CLRA
        TFR A,DP
        LDS #$DF00              ; pile
        JMP debut
