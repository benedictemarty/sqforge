' Les fleches ou la manette deplacent la balle.
' Numeros de ligne facultatifs : GOTO/GOSUB visent un numero ou une etiquette (LABEL).
10 HGR:COLOR 7:CLRG
20 COLOR 1:SYMBOL 80,240,"MON PROGRAMME"
30 X=124:Y=130
40 #SPRITE balle,X,Y
100 #TRAME
110 T=#TOUCHES
120 IF T=0 THEN 100
130 #EFFACE balle,X,Y
140 IF (T AND 1)<>0 AND X>3 THEN X=X-4
150 IF (T AND 2)<>0 AND X<244 THEN X=X+4
160 IF (T AND 8)<>0 AND Y<216 THEN Y=Y+4
170 IF (T AND 16)<>0 AND Y>11 THEN Y=Y-4
180 GOTO 40
