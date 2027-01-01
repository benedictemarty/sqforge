/* SPDX-License-Identifier: EUPL-1.2 */
/* Bibliothèque C du Squale, pour CMOC. Écran de 256 x 256 points, x vers la droite, y vers le HAUT (0 en bas).
 * Un dessin se place par son coin haut gauche, un texte par son coin bas gauche. */
#ifndef SQUALE_H
#define SQUALE_H
#include <cmoc.h>

typedef unsigned char octet;
typedef unsigned int mot;
typedef struct { octet x, y, l, h; } rect_t;                  /* y du haut */

enum { BLANC, JAUNE, ROSE, ROUGE, CYAN, VERT, BLEU, NOIR };   /* plus SOMBRE : la même, en sombre */
#define SOMBRE 8
enum { T_GAUCHE = 1, T_DROITE = 2, T_TIR = 4, T_HAUT = 8, T_BAS = 16 };

void prepare(void);                                           /* écran noir, clavier et son prêts : à appeler en premier */
void efface(void);
void trame(void);                                             /* attend l'image suivante, 50 fois par seconde, et fait avancer la musique */
octet touches(void);                                          /* somme de T_GAUCHE... ; flèches et espace, ou manette 1 */
void couleur(octet c);                                        /* pour tous les tracés qui suivent, sauf sprites et images */

void point(octet x, octet y);
void ligne(octet x0, octet y0, octet x1, octet y1);
void rectangle(octet x, octet y, octet l, octet h);           /* plein ; y du haut */
void disque(octet x, octet y, octet rayon);                   /* plein, entier dans l'écran */
void polygone(const octet *sommets);                          /* nombre de sommets, puis x, y de chacun ; sans creux */
void ecris(octet x, octet y, const char *texte);              /* 42 lettres par ligne */
void petit(octet x, octet y, const char *texte);              /* 64 lettres par ligne */
void nombre(octet x, octet y, mot n);

void sprite(octet x, octet y, const octet *liste);            /* dessins/x.spr : nom, nom_e (effacement), nom_g0... (glissements) */
void image(octet x, octet y, const octet *donnees);           /* dessins/x.img */
octet collision(const rect_t *a, const rect_t *b);

/* Décor : dessins/x.til (tuiles) et dessins/x.map (carte). À l'écran, x et y ; dans la carte, colonne et ligne, de 0, depuis le haut gauche. */
void montre_carte(octet x, octet y, octet *carte);            /* sur un écran vide ; la vue va jusqu'aux bords droit et bas */
void vue_carte(octet colonne, octet ligne_);                  /* déplace la vue d'une carte plus grande que l'écran */
octet tuile_en(octet x, octet y);                             /* numéro de la tuile sous ce point ; 255 hors de la vue */
octet genre_en(octet x, octet y);                             /* son genre ; 255 hors de la vue */
void pose_tuile(octet colonne, octet ligne_, octet numero);   /* change la carte, et l'écran ; numéros : JEU_TUILE */
void retrace(octet x, octet y, octet l, octet h);             /* remet le décor sous un sprite effacé */
#define TAILLE_CARTE(c) (4 + (mot)(c)[0] * (c)[1])            /* octets, pour en garder une copie */

void musique(const octet *air);                               /* dessins/x.mus ; avance à chaque trame() */
void bruitage(const octet *effet);                            /* dessins/x.son ; prend la troisième voie, puis la rend */
void cadence(octet battements);                               /* battements par trame() : 2 si la boucle dure deux images... */
void note(mot periode, octet volume);                         /* période : 109375 / fréquence ; volume 0 à 15 */
void son(octet registre, octet valeur);                       /* AY-3-8910 */
void silence(void);                                           /* arrête aussi musique et bruitage */

/* Fichiers de la disquette : dessins/x.dat. Rendent 0, ou 1 disquette du programme absente, 2 illisible, 3 protégée, 4 n plus grand que le fichier. */
octet lis_fichier(const octet *fichier, void *memoire, mot n);        /* lit n octets ; un secteur de 252 octets à la fois, musique arrêtée */
octet garde_fichier(const octet *fichier, const void *memoire, mot n); /* écrit n octets au début du fichier, et vérifie */
#define TAILLE_FICHIER(f) (((const mot *)(f))[1])

#ifndef SANS_DESSINS
#include "dessins.h"
#endif
#endif
