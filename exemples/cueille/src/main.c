/* Cueille : ramasser les fruits avant la fin du temps. Flèches ou manette ; espace pour recommencer. */
#include "squale.h"

#define PAS 2
#define DUREE 1500                                            /* images : trente secondes */

static octet hasard_;
static octet hasard(octet n)                                  /* de 0 à n - 1 */
{
    hasard_ = (octet)(hasard_ * 5 + 77);
    return (octet)(((mot)hasard_ * n) >> 8);
}

static rect_t moi, fruit;
static mot points, temps;

static void pose_fruit(void)
{
    do {
        fruit.x = 8 + hasard(232);
        fruit.y = 24 + hasard(190);
    } while (collision(&moi, &fruit));
    sprite(fruit.x, fruit.y, cerise);
}
static void compteurs(void)
{
    couleur(NOIR);
    rectangle(54, 250, 30, 8);
    couleur(BLANC);
    nombre(54, 243, points);
}
static void partie(void)
{
    octet t, x, y, bip = 0;
    efface();
    couleur(JAUNE);
    ecris(12, 243, "POINTS");
    couleur(VERT);
    rectangle(100, 248, 150, 4);
    moi.x = 120; moi.y = 120; moi.l = 16; moi.h = 12;
    fruit.l = fruit.h = 8;
    points = 0;
    compteurs();
    sprite(moi.x, moi.y, panier);
    pose_fruit();
    for (temps = 0; temps < DUREE; ++temps) {
        trame();
        t = touches();
        x = moi.x; y = moi.y;
        if (t & T_GAUCHE && x > PAS) x -= PAS;
        if (t & T_DROITE && x < 240 - PAS) x += PAS;
        if (t & T_HAUT && y < 230) y += PAS;
        if (t & T_BAS && y > 14) y -= PAS;
        if (x != moi.x || y != moi.y) {
            sprite(moi.x, moi.y, panier_e);
            moi.x = x; moi.y = y;
            sprite(x, y, panier);
        }
        if (collision(&moi, &fruit)) {
            sprite(fruit.x, fruit.y, cerise_e);
            sprite(moi.x, moi.y, panier);
            ++points;
            compteurs();
            pose_fruit();
            bip = 6;
        }
        if (bip) note(60 + bip * 20, --bip ? 12 : 0);
        if (temps % 10 == 0) {                                /* la barre du temps raccourcit */
            couleur(NOIR);
            x = 249 - (octet)(temps / 10);
            rectangle(x, 248, 1, 4);
        }
    }
    silence();
}

int main(void)
{
    prepare();
    for (;;) {
        efface();
        couleur(JAUNE);
        ecris(104, 150, "CUEILLE");
        couleur(CYAN);
        petit(64, 120, "FLECHES : BOUGER - ESPACE : JOUER");
        sprite(120, 100, panier);
        while (!(touches() & T_TIR)) { trame(); ++hasard_; }
        partie();
        couleur(ROSE);
        ecris(80, 130, "TEMPS ECOULE !!!");
        while (touches()) trame();
        while (!(touches() & T_TIR)) trame();
        while (touches()) trame();
    }
    return 0;
}
