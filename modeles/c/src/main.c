/* Les flèches ou la manette déplacent la balle. */
#include "squale.h"

int main(void)
{
    octet x = 124, y = 130, t;

    prepare();
    couleur(JAUNE);
    ecris(80, 240, "MON PROGRAMME");
    sprite(x, y, balle);
    for (;;) {
        trame();
        t = touches();
        if (t & T_GAUCHE && x > 0)   sprite(--x, y, balle_g1);
        if (t & T_DROITE && x < 247) sprite(++x, y, balle_g0);
        if (t & T_HAUT && y < 220)   sprite(x, ++y, balle_g2);
        if (t & T_BAS && y > 8)      sprite(x, --y, balle_g3);
    }
    return 0;
}
