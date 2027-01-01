/* Mine : une carte de deux écrans. Prendre toutes les gemmes, puis rejoindre la porte. Flèches ou manette ; espace : commencer. */
#include "squale.h"

#define HAUT 223                                              /* la carte commence sous le bandeau de 32 points */
#define MUR 1
#define GEMME 2
#define SORTIE 3
#define GEMMES 12

static octet copie[4 + 32 * 14];                              /* la partie change la carte : on joue sur une copie */
static octet mx, my, vue, gemmes;                             /* coin haut gauche du mineur, colonne de la vue */

static octet libre(octet x, octet y)                          /* aucun mur sous les quatre coins */
{
    return genre_en(x, y) != MUR && genre_en(x + 11, y) != MUR && genre_en(x, y - 11) != MUR && genre_en(x + 11, y - 11) != MUR;
}
static void compte(void)
{
    couleur(NOIR);
    rectangle(60, 249, 14, 8);
    couleur(BLANC);
    nombre(60, 242, GEMMES - gemmes);
}
static void bouge(octet x, octet y, const octet *glisse)
{
    octet ax = mx, ay = my;
    sprite(x, y, glisse);
    mx = x; my = y;
    /* le glissement a noirci l'herbe : remettre le décor, puis le mineur par-dessus */
    if (tuile_en(ax, ay - 11) == roches_herbe || tuile_en(ax + 11, ay - 11) == roches_herbe || tuile_en(x, y - 11) == roches_herbe || tuile_en(x + 11, y - 11) == roches_herbe) {
        retrace(ax, ay, 12, 12);
        sprite(x, y, mineur);
    }
}
static void change_vue(octet colonne, octet x)
{
    sprite(mx, my, mineur_e);
    retrace(mx, my, 12, 12);
    vue = colonne;
    vue_carte(vue, 0);
    mx = x;
    sprite(mx, my, mineur);
}
static void partie(void)
{
    octet t, g, x, y, bip = 0;
    memcpy(copie, niveau, sizeof(copie));
    efface();
    couleur(JAUNE);
    ecris(8, 242, "GEMMES");
    gemmes = vue = 0;
    compte();
    montre_carte(0, HAUT, copie);
    mx = 18; my = HAUT - 18;
    sprite(mx, my, mineur);
    for (;;) {
        trame();
        t = touches();
        if (t & T_GAUCHE) {
            if (mx < 2) { if (vue) change_vue(vue - 16, 244); }
            else if (libre(mx - 2, my)) bouge(mx - 2, my, mineur_g1);
        } else if (t & T_DROITE) {
            if (mx > 242) { if (!vue) change_vue(16, 0); }
            else if (libre(mx + 2, my)) bouge(mx + 2, my, mineur_g0);
        }
        if (t & T_HAUT && libre(mx, my + 2)) bouge(mx, my + 2, mineur_g2);
        else if (t & T_BAS && libre(mx, my - 2)) bouge(mx, my - 2, mineur_g3);
        x = mx + 6; y = my - 6;
        g = genre_en(x, y);
        if (g == GEMME) {
            pose_tuile((x >> 4) + vue, (HAUT - y) >> 4, roches_vide);
            sprite(mx, my, mineur);
            ++gemmes;
            compte();
            bip = 8;
        }
        if (g == SORTIE && gemmes == GEMMES) break;
        if (bip) note(40 + bip * 10, --bip ? 12 : 0);
    }
    silence();
}

int main(void)
{
    prepare();
    for (;;) {
        efface();
        couleur(JAUNE);
        ecris(116, 150, "MINE");
        couleur(CYAN);
        petit(50, 120, "PRENDRE LES GEMMES, PUIS LA PORTE");
        petit(82, 108, "ESPACE : COMMENCER");
        while (!(touches() & T_TIR)) trame();
        partie();
        efface();
        couleur(VERT);
        ecris(104, 130, "GAGNE !!");
        while (touches()) trame();
        while (!(touches() & T_TIR)) trame();
        while (touches()) trame();
    }
    return 0;
}
