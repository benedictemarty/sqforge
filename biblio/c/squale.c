/* SPDX-License-Identifier: EUPL-1.2 */
/* Appels de la bibliothèque en assembleur, placée par la forge ; les adresses A_... sont dans adresses.h, écrit à chaque construction. */
/* gx, gy, r1, r2 et non x, y, a, b : dans « asm », ces derniers désignent les registres. */
#define SANS_DESSINS                                          /* un dessin peut porter le nom d'un paramètre */
#include "squale.h"
#include "adresses.h"

void prepare(void) { asm { jsr A_prepare } couleur(BLANC); }
void efface(void) { asm { jsr A_efface } }
void trame(void) { asm {
        jsr A_trame
        jsr A_joue } }
void silence(void) { asm { jsr A_arrete } }
void couleur(octet c) { asm {
        lda c
        ora #$40
        sta A_couleur } }
octet touches(void) { octet r; asm {
        jsr A_touches
        sta r } return r; }

void ligne(octet x0, octet y0, octet x1, octet y1)
{
    octet dx, dy, sens = 0x11;                                /* vecteur de l'EF9365 : bit 1, x décroît ; bit 2, y décroît */
    if (x1 >= x0) dx = x1 - x0; else { dx = x0 - x1; sens |= 2; }
    if (y1 >= y0) dy = y1 - y0; else { dy = y0 - y1; sens |= 4; }
    asm {
        jsr A_attente
        lda A_couleur
        sta $F010
        clr $F008
        clr $F00A
        lda x0
        sta $F009
        lda y0
        sta $F00B
        lda dx
        sta $F005
        lda dy
        sta $F007
        lda sens
        sta $F000 }
}
void point(octet gx, octet gy) { ligne(gx, gy, gx, gy); }
void rectangle(octet gx, octet gy, octet l, octet h)
{
    if (!l) return;
    for (--l; h; --h, --gy) ligne(gx, gy, gx + l, gy);
}
void disque(octet gx, octet gy, octet rayon) { asm {
        lda rayon
        sta A_rayon
        lda gx
        ldb gy
        jsr A_disque } }
void polygone(const octet *sommets) { asm {
        ldx sommets
        jsr A_polygon } }
void ecris(octet gx, octet gy, const char *texte) { asm {
        ldx texte
        lda gx
        ldb gy
        jsr A_ecris } }
void petit(octet gx, octet gy, const char *texte) { asm {
        ldx texte
        lda gx
        ldb gy
        jsr A_petit } }
void nombre(octet gx, octet gy, mot n)
{
    char t[6];
    octet i = 5;
    t[5] = 0;
    do { t[--i] = (char)('0' + n % 10); n /= 10; } while (n);
    ecris(gx, gy, t + i);
}
void sprite(octet gx, octet gy, const octet *liste) { asm {
        ldx liste
        lda gx
        ldb gy
        jsr A_sprite } }
void image(octet gx, octet gy, const octet *donnees) { asm {
        ldx donnees
        lda gx
        ldb gy
        jsr A_image } }
octet collision(const rect_t *r1, const rect_t *r2) { octet r; asm {
        pshs u
        ldx r1
        ldd r2
        tfr d,u
        jsr A_touche
        tfr cc,a
        puls u
        anda #4
        sta r } return !r; }                                  /* la réponse est dans l'indicateur Z */
void montre_carte(octet gx, octet gy, octet *carte) { asm {
        ldx carte
        lda gx
        ldb gy
        jsr A_montre_carte } }
void vue_carte(octet colonne, octet ligne_) { asm {
        lda colonne
        ldb ligne_
        jsr A_vue_carte } }
octet tuile_en(octet gx, octet gy) { octet r; asm {
        lda gx
        ldb gy
        jsr A_tuile_en
        sta r } return r; }
octet genre_en(octet gx, octet gy) { octet r; asm {
        lda gx
        ldb gy
        jsr A_tuile_en
        stb r } return r; }
void pose_tuile(octet colonne, octet ligne_, octet numero) { asm {
        lda numero
        sta A_tuile
        lda colonne
        ldb ligne_
        jsr A_pose_tuile } }
void retrace(octet gx, octet gy, octet l, octet h) { asm {
        lda l
        sta A_large
        lda h
        sta A_haute
        lda gx
        ldb gy
        jsr A_retrace } }
void musique(const octet *air) { asm {
        ldx air
        jsr A_musique } }
void bruitage(const octet *effet) { asm {
        ldx effet
        jsr A_bruitage } }
void cadence(octet battements) { asm {
        lda battements
        sta A_cadence } }
void note(mot periode, octet volume) { asm {
        ldx periode
        ldb volume
        jsr A_note } }
void son(octet registre, octet valeur) { asm {
        lda registre
        ldb valeur
        jsr A_son } }
#ifdef A_lis_fichier
octet lis_fichier(const octet *fichier, void *memoire, mot n) { octet r; asm {
        pshs y
        ldx fichier
        ldy memoire
        ldd n
        jsr A_lis_fichier
        puls y
        sta r } return r; }
octet garde_fichier(const octet *fichier, const void *memoire, mot n) { octet r; asm {
        pshs y
        ldx fichier
        ldy memoire
        ldd n
        jsr A_garde_fichier
        puls y
        sta r } return r; }
#endif
