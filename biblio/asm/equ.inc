; SPDX-License-Identifier: EUPL-1.2
; Auteur : bmarty
; Adresses publiques du système : les commandes n'en connaissent pas d'autres.

; ---------- mémoire ----------
PILE    EQU $C07F
LIGCMD  EQU $C080       ; ligne de commande, 128 octets
FCBSYS  EQU $C840       ; FCB du système, à la disposition des commandes

; ---------- variables du DOS ----------
EFFAR   EQU $CC00       ; effacement arrière
ANNUL   EQU $CC01       ; annulation de la ligne
SEPAR   EQU $CC02       ; séparateur de commandes
PAGE    EQU $CC03       ; lignes par page
LARGEUR EQU $CC04       ; caractères par ligne
NULS    EQU $CC05       ; zéros après CR LF
ECHO    EQU $CC07       ; écho de l'effacement
BLANCS  EQU $CC08       ; lignes blanches après une page
SUITE   EQU $CC09       ; 0 : attendre à chaque page
ARRET   EQU $CC0A       ; touche d'arrêt
LSYS    EQU $CC0B       ; lecteur des commandes
LTRAV   EQU $CC0C       ; lecteur de travail
DATMOIS EQU $CC0E
DATJOUR EQU $CC0F
DATAN   EQU $CC10
DERNSEP EQU $CC11       ; dernier caractère non alphanumérique
TABPROG EQU $CC12       ; table des commandes du programmeur
PTR     EQU $CC14       ; prochain caractère de la ligne
ABANDON EQU $CC16       ; où aller si Ret est tapé pendant un arrêt
CAR     EQU $CC18       ; caractère courant
CARPREC EQU $CC19       ; caractère précédent
LIGNE   EQU $CC1A       ; ligne dans la page
DECAL   EQU $CC1B       ; décalage de chargement
ALANCER EQU $CC1D       ; non nul : adresse de lancement trouvée
LANCE   EQU $CC1E       ; adresse de lancement
ERREUR  EQU $CC20       ; dernière erreur annoncée
SANSLIM EQU $CC21       ; non nul : ni largeur ni arrêt
SORSP   EQU $CC22       ; non nul : PUTCHR par OUTCH2
ENTSP   EQU $CC23       ; non nul : GETCHR par INCH2
FCBSOR  EQU $CC24       ; FCB de sortie
FCBENT  EQU $CC26       ; FCB d'entrée
ENCMD   EQU $CC28       ; non nul pendant DOCMND
COLONNE EQU $CC29
MEMFIN  EQU $CC2B       ; MEMEND
NOMERR  EQU $CC2D       ; nom du fichier des messages
MONTRE  EQU $CC2F       ; non nul : montrer le fichier d'entrée

; ---------- entrées du DOS ----------
COLDS   EQU $CD00
WARMS   EQU $CD03
RENTER  EQU $CD06
INCH    EQU $CD09
INCH2   EQU $CD0C
OUTCH   EQU $CD0F
OUTCH2  EQU $CD12
GETCHR  EQU $CD15
PUTCHR  EQU $CD18
INBUFF  EQU $CD1B
PSTRNG  EQU $CD1E
CLASS   EQU $CD21
PCRLF   EQU $CD24
NXTCH   EQU $CD27
RSTRIO  EQU $CD2A
GETFIL  EQU $CD2D
LOAD    EQU $CD30
SETEXT  EQU $CD33
ADDBX   EQU $CD36
OUTDEC  EQU $CD39
OUTHEX  EQU $CD3C
RPTERR  EQU $CD3F
GETHEX  EQU $CD42
OUTADR  EQU $CD45
INDEC   EQU $CD48
DOCMND  EQU $CD4B
STAT    EQU $CD4E

; ---------- gestion des fichiers et accès aux disques ----------
FMSINI  EQU $D400
FMSCLS  EQU $D403
FMS     EQU $D406
VERIF   EQU $D435       ; non nul : vérifier après chaque écriture
DLIRE   EQU $DE00
DECRIRE EQU $DE03
DVERIF  EQU $DE06
DRETOUR EQU $DE09
DCHOIX  EQU $DE0C
DPRET   EQU $DE0F

; ---------- FCB ----------
FFCT    EQU 0           ; fonction
FERR    EQU 1           ; erreur
FMODE   EQU 2           ; 0 fermé, 1 lecture, 2 écriture, 3 mise à jour
FLECT   EQU 3           ; lecteur
FNOM    EQU 4           ; entrée de répertoire, 24 octets
FEXT    EQU 12
FPROT   EQU 15
FDEB    EQU 17
FFIN    EQU 19
FTAIL   EQU 21
FCARTE  EQU 23
FDATE   EQU 25          ; mois, jour, année
FLIEN   EQU 28          ; FCB ouvert suivant
FPS     EQU 30          ; piste et secteur du tampon
FENR    EQU 32          ; numéro d'enregistrement
FPLACE  EQU 34          ; prochain octet du tampon
FRANG   EQU 35          ; accès direct
FREPERE EQU 36          ; répertoire : repère contre ceux qui bouclent
FSIGNE  EQU 36          ; fichier ouvert : marque de l'ouverture
FMODIF  EQU 38          ; mise à jour : non nul si le tampon est à récrire
FCAR2   EQU 38          ; fichier direct neuf : second secteur de la carte,
FGRANG  EQU 40          ;   rang du groupe en cours,
FGPS    EQU 41          ;   son premier secteur,
FGN     EQU 43          ;   nombre de secteurs,
FDERS   EQU 44          ;   dernier secteur
FREP    EQU 47          ; entrée courante : piste, secteur, place
FEFF    EQU 50          ; première entrée effacée : piste, secteur, place
FJOINT  EQU 50          ; fichier prolongé : son ancien dernier secteur, à relier à la fermeture ; 0 sinon
FSUITE  EQU 52          ;   et le secteur qui le suit
FNOUV   EQU 53          ; nouveau nom, pour renommer
FCOMP   EQU 59          ; compression
FTAMP   EQU 64          ; tampon

; ---------- moniteur : numéros de SWI ----------
MLIRE   EQU $00
MECRAN  EQU $01
MTOUCHE EQU $03
MIMPR   EQU $04
MIMPRIM EQU $02
IMPR    EQU $F04A       ; imprimante : données, commande
IMPRC   EQU $F04B
MRETOUR EQU $09
MUNITE  EQU $11
MCHOIX  EQU $12
MPISTE0 EQU $13
MSECT   EQU $14
MECRIT  EQU $15
MRELIT  EQU $16
MPISTE  EQU $17
MDATE   EQU $3A
MTEXTE  EQU $40
MREMET  EQU $43

CR      EQU $0D
LF      EQU $0A
FIN     EQU $04         ; fin d'un message
