; SPDX-License-Identifier: EUPL-1.2
; Adresses des circuits, couleurs et touches.

; ---------- adresses utiles ----------
EF      EQU $F000               ; circuit d'écran EF9365 : état en lecture, commande en écriture
CTRL1   EQU $F001
CTRL2   EQU $F002
CSIZE   EQU $F003               ; taille des caractères et des pavés : largeur, hauteur
DELTAX  EQU $F005               ; longueur d'un trait
DELTAY  EQU $F007
XH      EQU $F008
XL      EQU $F009               ; position : x de 0 à 255
YH      EQU $F00A
YL      EQU $F00B               ; y de 0 (en bas) à 255 (en haut)
REG1    EQU $F010               ; couleur
CLAVA   EQU $F044               ; clavier
CLAVAC  EQU $F045
CLAVB   EQU $F046
CLAVBC  EQU $F047
CARTE   EQU $F048               ; cartouche : octet suivant
CARTEC  EQU $F049
AYREG   EQU $F060               ; circuit de son : numéro du registre, puis sa valeur
AYVAL   EQU $F061

; ---------- couleurs ----------
BLANC   EQU $40
JAUNE   EQU $41
ROSE    EQU $42
ROUGE   EQU $43
CYAN    EQU $44
VERT    EQU $45
BLEU    EQU $46
NOIR    EQU $47

; ---------- touches rendues par « touches » ----------
T_GAUCHE EQU 1
T_DROITE EQU 2
T_TIR   EQU 4
T_HAUT  EQU 8
T_BAS   EQU 16
