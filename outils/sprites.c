/* SPDX-License-Identifier: EUPL-1.2 */
/* sprites source.txt sortie.inc : convertit des dessins en listes de traits et de pavés de l'EF9365, pour « sprite » (exemples/sprites.inc).
 * Source :  fond N                 couleur derrière les sprites, 0 à F (7, noir, si absent)
 *           sprite NOM L H         puis, au choix, des lignes « glisse DX DY » (y vers le haut), puis H lignes de L signes : « . » transparent, 0 à F couleur
 *           police NOM             puis, pour chaque signe, une ligne « lettre C » et 5 lignes de 3 signes : « # » ou « . » ; pour « petit » (petit.inc)
 * Sortie :  NOM le dessin, NOM_e son effacement, NOM_g0, NOM_g1... ses glissements : tracés à la nouvelle place, ils ne touchent que les points
 *           qui changent ; NOM_l et NOM_h, largeur et hauteur. Chaque liste : couleur, traits (x, y, longueur ou agrandissement, commande) finis par
 *           quatre zéros, autre couleur..., 0. */
#include <ctype.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>

enum { MAX = 32, BORD = 16, G = MAX + 2 * BORD, RIEN = -1, GLISSES = 16 };
static int neuf[G][G], vieux[G][G];                          /* couleurs, lignes de haut en bas */
static bool reste[G][G], permis[G][G];                       /* à peindre ; peut être traversé */

typedef struct { int x, y, p, q, cmd, points; } trait_t;     /* p, q : pavé, ou longueur dans p */
static const struct { int dx, dy, cmd; } sens[] = {{1, 0, 0x18}, {0, -1, 0x1A}, {1, -1, 0x19}, {1, 1, 0x1D}};       /* vers la droite, le haut, le long des diagonales */

/* cycles, en gros : la puce trace deux points par cycle, l'affichage l'arrête plus d'une fois sur deux */
static double prix(int points) { double t = 12 + points * 1.0; return t > 52 ? t : 52; }

enum { REPRISE = 86 };                                       /* fin d'une couleur et reprise */

static void essaie(trait_t *m, double *note, trait_t t, int neufs, int points)
{
    double n = neufs / (prix(points) + (t.q ? REPRISE : 0));
    if (neufs && (n > *note || (n == *note && points < m->points))) { *note = n; *m = t; m->points = points; }
}

static bool meilleur(trait_t *m)
{
    double note = 0;
    for (int y = 0; y < G; y++) for (int x = 0; x < G; x++) {
        if (!permis[y][x]) continue;
        for (int d = 0; d < 4; d++) {
            int neufs = 0, u = x, v = y;
            for (int n = 0; u >= 0 && u < G && v >= 0 && v < G && permis[v][u]; n++, u += sens[d].dx, v += sens[d].dy)
                if (reste[v][u]) essaie(m, &note, (trait_t){.x = x, .y = y, .p = n, .cmd = sens[d].cmd}, ++neufs, n + 1);
        }
        for (int k = 0; k < 2; k++) {                        /* pavés de 4P x 4Q et 5P x 8Q, depuis leur coin en bas à gauche */
            int l = k ? 5 : 4, h = k ? 8 : 4;
            for (int p = 1; p <= 16 && x + p * l <= G; p++) for (int q = 1; q <= 16 && y - q * h + 1 >= 0; q++) {
                int neufs = 0;
                bool bon = true;
                for (int v = y; bon && v > y - q * h; v--) for (int u = x; u < x + p * l; u++) { bon &= permis[v][u]; neufs += reste[v][u]; }
                if (!bon) break;
                essaie(m, &note, (trait_t){.x = x, .y = y, .p = p, .q = q, .cmd = k ? 0x0A : 0x0B}, neufs, k ? 48 * p * q : 16 * p * q);
            }
        }
    }
    return note > 0;
}

static int couche(FILE *o, int couleur, double *cycles)      /* tout ce qui reste, dans cette couleur */
{
    trait_t t = {0};
    int n = 0;
    bool pave = false;
    while (meilleur(&t)) {
        if (!n++ || pave) fprintf(o, "        FCB $4%X\n", (unsigned)couleur);
        if (n == 1) *cycles += REPRISE;
        for (int i = 0, l = t.cmd == 0x0A ? 5 * t.p : 4 * t.p, h = t.cmd == 0x0A ? 8 * t.q : 4 * t.q; t.q && i < l * h; i++) reste[t.y - i / l][t.x + i % l] = false;
        for (int d = 0; d < 4; d++) if (t.cmd == sens[d].cmd) for (int i = 0; i <= t.p; i++) reste[t.y + i * sens[d].dy][t.x + i * sens[d].dx] = false;
        fprintf(o, "        FCB %d,%d,$%02X,$%02X\n", (t.x - BORD) & 255, (BORD - t.y) & 255, (unsigned)(t.q ? (t.p & 15) << 4 | (t.q & 15) : t.p), (unsigned)t.cmd);
        *cycles += prix(t.points);
        pave = t.q;
        if (pave) { fputs("        FCB 0,0,0,0\n", o); *cycles += REPRISE; }      /* au bord droit, X passe à 256 : la couleur reprend, et « sprite » remet XH à zéro */
    }
    if (n && !pave) fputs("        FCB 0,0,0,0\n", o);
    return n;
}

static void fin(FILE *o, int n, double cycles) { fprintf(o, "        FCB 0                   ; %d tracés, environ %.0f cycles\n", n, cycles + 60); }

static int dessin(FILE *o)                                   /* les couleurs les plus présentes d'abord : leurs traits passent sous les suivantes */
{
    int compte[16] = {0}, n = 0;
    bool faite[16] = {false};
    double cycles = 0;
    for (int i = 0; i < G * G; i++) if (neuf[i / G][i % G] != RIEN) compte[neuf[i / G][i % G]]++;
    for (;;) {
        int c = -1;
        for (int i = 0; i < 16; i++) if (compte[i] && !faite[i] && (c < 0 || compte[i] > compte[c])) c = i;
        if (c < 0) break;
        for (int i = 0; i < G * G; i++) { int v = neuf[i / G][i % G]; reste[i / G][i % G] = v == c; permis[i / G][i % G] = v != RIEN && !faite[v]; }
        n += couche(o, c, &cycles);
        faite[c] = true;
    }
    fin(o, n, cycles);
    return n;
}

static void efface(FILE *o, int fond)
{
    double cycles = 0;
    for (int i = 0; i < G * G; i++) reste[i / G][i % G] = permis[i / G][i % G] = neuf[i / G][i % G] != RIEN;
    int n = couche(o, fond, &cycles);
    fin(o, n, cycles);
}

static void glisse(FILE *o, int fond, int dx, int dy)        /* le neuf d'abord, la traînée ensuite : jamais de trou */
{
    double cycles = 0;
    int n = 0;
    for (int y = 0; y < G; y++) for (int x = 0; x < G; x++) {
        int u = x + dx, v = y - dy;
        vieux[y][x] = u >= 0 && u < G && v >= 0 && v < G ? neuf[v][u] : RIEN;
    }
    for (int c = 0; c < 16; c++) {
        for (int i = 0; i < G * G; i++) { permis[i / G][i % G] = neuf[i / G][i % G] == c; reste[i / G][i % G] = permis[i / G][i % G] && vieux[i / G][i % G] != c; }
        n += couche(o, c, &cycles);
    }
    for (int i = 0; i < G * G; i++) permis[i / G][i % G] = reste[i / G][i % G] = neuf[i / G][i % G] == RIEN && vieux[i / G][i % G] != RIEN;
    n += couche(o, fond, &cycles);
    fin(o, n, cycles);
}

/* lettre de 3 x 5 : la suite de traits courts la plus rapide, cherchée parmi toutes. État : points déjà faits, place de la plume (15 : aucune) */
static void lettre(FILE *o, int but)
{
    static const signed char dx[8] = {1, 1, 0, -1, 0, 1, -1, -1}, dy[8] = {0, 1, 1, 1, -1, -1, 0, -1};
    enum { ETATS = 1 << 19 };
    static uint16_t prix_de[ETATS];
    static int avant[ETATS];
    static uint8_t par[ETATS];
    int fin_ = -1;
    memset(prix_de, 0xFF, sizeof prix_de);
    prix_de[15] = 0;
    for (unsigned p = 0; fin_ < 0 && p < 600; p++) for (int e = 0; e < ETATS; e++) {      /* par prix croissant ; tout pas coûte au moins 1 */
        if (prix_de[e] != p) continue;
        int fait = e >> 4, ici = e & 15;
        if (fait == but) { fin_ = e; break; }
        for (int k = 0; k < 15 + 32; k++) {
            int ou = ici, f = fait, code, cout;
            if (k < 15) { if (!(but >> k & 1)) continue; ou = k; code = 0x40 | (k / 3) << 2 | k % 3; cout = 9; }
            else {
                int d = (k - 15) & 7, n = (k - 15) >> 3, x = ici % 3, y = ici / 3;
                bool bon = ici != 15;
                for (int i = 0; bon && i <= n; i++) { int u = x + i * dx[d], v = y + i * dy[d]; bon = u >= 0 && u < 3 && v >= 0 && v < 5 && but >> (v * 3 + u) & 1; if (bon) { f |= 1 << (v * 3 + u); ou = v * 3 + u; } }
                if (!bon) continue;
                code = 0x80 | (dx[d] ? n << 5 : 0) | (dy[d] ? n << 3 : 0) | d; cout = 5;
            }
            int s = f << 4 | ou;
            if (prix_de[s] > p + (unsigned)cout) { prix_de[s] = (uint16_t)(p + (unsigned)cout); avant[s] = e; par[s] = (uint8_t)code; }
        }
    }
    int pile[64], n = 0;
    for (int e = fin_; e != 15; e = avant[e]) pile[n++] = par[e];
    fputs("        FCB ", o);
    while (n) fprintf(o, "$%02X,", (unsigned)pile[--n]);
    fputs("0\n", o);
}

int main(int argc, char **argv)
{
    char s[256], nom[32], mot[16];
    int l, h, fond = 7, ligne = 0, faits = 0;
    FILE *f = argc == 3 ? fopen(argv[1], "r") : NULL, *o = f ? fopen(argv[2], "w") : NULL;
    if (!o) { fprintf(stderr, "sprites source.txt sortie.inc\n"); return 2; }
#define NON(...) do { fprintf(stderr, "%s:%d : ", argv[1], ligne); fprintf(stderr, __VA_ARGS__); fputc('\n', stderr); fclose(o); remove(argv[2]); return 1; } while (0)
    fputs("; Produit par outils/sprites.c, ne pas modifier\n", o);
    while (ligne++, fgets(s, sizeof s, f)) {
        unsigned v;
        if (*s == ';' || strspn(s, " \t\r\n") == strlen(s)) continue;
        if (sscanf(s, "fond %x", &v) == 1) { if (v > 15) NON("couleur de 0 à F"); fond = (int)v; continue; }
        if (sscanf(s, "police %24s", nom) == 1) {
            int but[64] = {0}, c;
            char signe;
            while (ligne++, fgets(s, sizeof s, f)) {
                if (*s == ';' || strspn(s, " \t\r\n") == strlen(s)) continue;
                if (sscanf(s, "lettre %c", &signe) != 1 || (c = (unsigned char)signe - 32) < 1 || c > 63) NON("« lettre » et un signe, de ! à _, attendus");
                if (but[c]) NON("lettre %c : déjà dessinée", signe);
                for (int y = 4; y >= 0; y--) {
                    ligne++;
                    if (!fgets(s, sizeof s, f)) NON("lettre %c : il manque des lignes", signe);
                    s[strcspn(s, " \t\r\n")] = 0;
                    if (strlen(s) != 3 || strspn(s, "#.") != 3) NON("lettre %c : trois signes, # ou .", signe);
                    for (int x = 0; x < 3; x++) if (s[x] == '#') but[c] |= 1 << (3 * y + x);
                }
                if (!but[c]) NON("lettre %c : vide", signe);
            }
            fprintf(o, "%s\n", nom);
            for (int i = 0; i < 64; i++) if (but[i]) fprintf(o, "        FDB %s_%02X\n", nom, (unsigned)i + 32); else fprintf(o, "        FDB %s_v\n", nom);
            for (int i = 0; i < 64; i++) if (but[i]) { fprintf(o, "%s_%02X ", nom, (unsigned)i + 32); lettre(o, but[i]); }
            fprintf(o, "%s_v FCB 0\n", nom);
            faits++;
            break;
        }
        if (sscanf(s, "%15s", mot) != 1 || strcmp(mot, "sprite")) NON("« fond » ou « sprite » attendu");
        if (sscanf(s, "sprite %31s %d %d", nom, &l, &h) != 3) NON("écrire : sprite NOM LARGEUR HAUTEUR");
        if (l < 1 || l > MAX || h < 1 || h > MAX) NON("de 1 à %d points de côté", MAX);
        if (strlen(nom) > 24) NON("nom trop long : 24 signes au plus");
        int gx[GLISSES], gy[GLISSES], ng = 0;
        for (int i = 0; i < G * G; i++) neuf[i / G][i % G] = RIEN;
        for (int y = 0; y < h; y++) {
            ligne++;
            if (!fgets(s, sizeof s, f)) NON("%s : il manque des lignes", nom);
            int dx, dy;
            if (!strncmp(s, "glisse", 6)) {
                if (y || sscanf(s, "glisse %d %d", &dx, &dy) != 2) NON("écrire, avant le dessin : glisse DX DY");
                if ((!dx && !dy) || dx < -BORD || dx > BORD || dy < -BORD || dy > BORD) NON("glissement de 1 à %d points", BORD);
                if (ng == GLISSES) NON("%d glissements au plus", GLISSES);
                gx[ng] = dx; gy[ng++] = dy; y--;
                continue;
            }
            s[strcspn(s, " \t\r\n")] = 0;
            if ((int)strlen(s) != l) NON("%s : %d signes au lieu de %d", nom, (int)strlen(s), l);
            for (int x = 0; x < l; x++) {
                if (s[x] != '.' && !isxdigit((unsigned char)s[x])) NON("%s : « %c » n'est ni un point ni une couleur de 0 à F", nom, s[x]);
                if (s[x] != '.') neuf[BORD + y][BORD + x] = isdigit((unsigned char)s[x]) ? s[x] - '0' : toupper((unsigned char)s[x]) - 'A' + 10;
            }
        }
        fprintf(o, "%s_l EQU %d\n%s_h EQU %d\n%s\n", nom, l, nom, h, nom);
        if (!dessin(o)) NON("%s : dessin vide", nom);
        fprintf(o, "%s_e\n", nom);
        efface(o, fond);
        for (int i = 0; i < ng; i++) { fprintf(o, "%s_g%d                          ; %+d, %+d\n", nom, i, gx[i], gy[i]); glisse(o, fond, gx[i], gy[i]); }
        faits++;
    }
    fclose(f);
    if (!faits) NON("aucun sprite");
    if (fclose(o)) { perror(argv[2]); return 1; }
    return 0;
}
