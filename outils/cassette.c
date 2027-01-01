/* SPDX-License-Identifier: EUPL-1.2 */
/* Bandes pour les commandes C (charger) et E (charger et lancer) du moniteur.
 *   cassette creer BANDE.wav [-l LANCEMENT] [-v VOLUME] [-a SECONDES] FICHIER[@ADRESSE]...
 *   cassette lire BANDE.wav [DOSSIER]
 * FICHIER : octets bruts avec leur ADRESSE, ou programme FLEX .CMD, qui porte les siennes. Adresses en hexadécimal ; VOLUME de 1 à 100 ; SECONDES de porteuse au début.
 * creer relit sa bande avant de la garder. lire montre les morceaux d'une bande, même enregistrée par un vrai Squale, et les range dans DOSSIER.
 * Format, rom/SPEC.md section 8 : début, fin, lancement, données, puis 1 si un autre morceau suit, 0 sinon. À 1 200 bauds, 8 bits, 2 stops ; 1 300 Hz = 1, 2 100 Hz = 0. */
#include "tape.h"
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

enum { MORCEAUX = 512, LIBRE = 0xE600 };
typedef struct { unsigned debut, taille, lance; uint8_t *d; } morceau_t;
static morceau_t m[MORCEAUX], relu[MORCEAUX];
static tape_rec_t r;
static unsigned acc;

static int faute(const char *f, ...)
{
    va_list v;
    va_start(v, f);
    vfprintf(stderr, f, v);
    va_end(v);
    fputc('\n', stderr);
    return 1;
}

/* ---------- écriture ---------- */
static void bit(int v) { for (acc += REC_RATE; acc >= 1200; acc -= 1200) rec_add(&r, v ? 1300 : 2100); }
static void octet(unsigned v) { bit(0); for (int i = 0; i < 8; i++) bit(v >> i & 1); bit(1); bit(1); }
static void mot(unsigned v) { octet(v >> 8 & 255); octet(v & 255); }
static void porteuse(int bits) { while (bits--) bit(1); }

static bool ajoute(morceau_t *t, int *n, unsigned debut, const uint8_t *d, unsigned taille)
{
    if (*n && t[*n - 1].debut + t[*n - 1].taille == debut) {                     /* à la suite du précédent : un seul morceau */
        morceau_t *p = &t[*n - 1];
        uint8_t *q = realloc(p->d, p->taille + taille);
        if (!q) return false;
        memcpy(q + p->taille, d, taille);
        p->d = q;
        p->taille += taille;
        return true;
    }
    if (*n == MORCEAUX || !(t[*n].d = malloc(taille))) return false;
    memcpy(t[*n].d, d, taille);
    t[*n].debut = debut;
    t[(*n)++].taille = taille;
    return true;
}

/* blocs FLEX : $02 adresse nombre données, $16 adresse de lancement, zéros entre les deux */
static bool flex(const uint8_t *d, size_t n, int *nm, long *lance)
{
    bool vu = false;
    for (size_t i = 0; i < n;) {
        if (!d[i]) { i++; continue; }
        if (d[i] == 0x16 && i + 3 <= n) { if (*lance < 0) *lance = d[i + 1] << 8 | d[i + 2]; i += 3; continue; }
        if (d[i] != 2 || i + 4 > n || i + 4 + d[i + 3] > n) return false;
        if (d[i + 3] && !ajoute(m, nm, (unsigned)(d[i + 1] << 8 | d[i + 2]), d + i + 4, d[i + 3])) return false;
        vu = true;
        i += 4u + d[i + 3];
    }
    return vu;
}

/* ---------- lecture : un octet commence au passage de 1 à 0 et se lit au milieu de chaque bit ---------- */
static int suivant(const tape_t *t, double *p)
{
    double b = t->rate / 1200.0;
    uint32_t i = (uint32_t)*p;
    while (i < t->len && !((t->state[i] & TAPE_CARRIER) && (t->state[i] & TAPE_ONE))) i++;
    while (i < t->len && (t->state[i] & TAPE_CARRIER) && (t->state[i] & TAPE_ONE)) i++;
    if (i + 11 * b >= t->len || !(t->state[i] & TAPE_CARRIER)) return -1;
    int v = 0;
    for (int k = 0; k < 8; k++) v |= (t->state[(uint32_t)(i + (1.5 + k) * b)] & TAPE_ONE ? 1 : 0) << k;
    if ((t->state[(uint32_t)(i + b / 2)] & TAPE_ONE) || !(t->state[(uint32_t)(i + 9.5 * b)] & TAPE_ONE)) return -2;
    *p = i + 9.5 * b;
    return v;
}

static int lit(const char *nom, morceau_t *t, int *n)
{
    tape_t b = {0};
    double p = 0;
    int suite = 1;
    *n = 0;
    if (!tape_load(&b, nom)) return faute("%s : illisible ; il faut un WAV non compressé, 8 ou 16 bits", nom);
    while (suite) {
        int e[6];
        for (int i = 0; i < 6; i++) if ((e[i] = suivant(&b, &p)) < 0) { tape_free(&b); return faute("%s : %s", nom, *n ? "coupée après le dernier morceau lu" : "aucun programme trouvé"); }
        unsigned debut = (unsigned)(e[0] << 8 | e[1]), fin = (unsigned)(e[2] << 8 | e[3]);
        if (fin <= debut || *n == MORCEAUX) { tape_free(&b); return faute("%s : en-tête incorrect, %04X-%04X", nom, debut, fin); }
        morceau_t *q = &t[*n];
        *q = (morceau_t){debut, fin - debut, (unsigned)(e[4] << 8 | e[5]), malloc(fin - debut)};
        for (unsigned i = 0; q->d && i < q->taille; i++) {
            int v = suivant(&b, &p);
            if (v < 0) { tape_free(&b); return faute("%s : erreur à l'octet %04X, vers %.1f s", nom, debut + i, p / b.rate); }
            q->d[i] = (uint8_t)v;
        }
        ++*n;
        if ((suite = suivant(&b, &p)) < 0) { tape_free(&b); return faute("%s : coupée à la fin du morceau %d", nom, *n); }
    }
    tape_free(&b);
    return 0;
}

static void montre(const morceau_t *t, int n)
{
    unsigned total = 0;
    for (int i = 0; i < n; i++) { printf("  morceau %d : %04X à %04X, %u octets\n", i + 1, t[i].debut, t[i].debut + t[i].taille - 1, t[i].taille); total += t[i].taille; }
    printf("  lancement en %04X, %u octets en tout\n", t[n - 1].lance, total);
}

static int creer(int argc, char **argv)
{
    long lance = -1, volume = 60, avant = 3;
    int n = 0, nr = 0;
    for (int a = 3; a < argc; a++) {
        if (*argv[a] == '-' && a + 1 < argc && strlen(argv[a]) == 2 && strchr("lva", argv[a][1])) {
            char o = argv[a][1], *fin;
            long v = strtol(argv[++a], &fin, o == 'l' ? 16 : 10);
            if (*fin || !*argv[a] || (o == 'l' ? v < 0 || v > 0xFFFF : o == 'v' ? v < 1 || v > 100 : v < 1 || v > 30)) return faute("-%c %s : valeur incorrecte", o, argv[a]);
            if (o == 'l') lance = v; else if (o == 'v') volume = v; else avant = v;
            continue;
        }
        static uint8_t d[0x40000];
        char nom[1024], *fin = NULL;
        if (snprintf(nom, sizeof nom, "%s", argv[a]) >= (int)sizeof nom) return faute("Nom trop long");
        char *ou = strrchr(nom, '@');
        long adr = -1;
        if (ou) { *ou = 0; adr = strtol(ou + 1, &fin, 16); if (*fin || !ou[1] || adr < 0 || adr > 0xFFFF) return faute("%s : adresse incorrecte", argv[a]); }
        FILE *f = fopen(nom, "rb");
        size_t t = f ? fread(d, 1, sizeof d, f) : 0;
        if (f) fclose(f);
        if (!t) return faute("%s : absent ou vide", nom);
        if (adr >= 0) { if (t > 0x10000u - (unsigned)adr || !ajoute(m, &n, (unsigned)adr, d, (unsigned)t)) return faute("%s : trop grand pour %04lX", nom, (unsigned long)adr); }
        else if (!flex(d, t, &n, &lance)) return faute("%s : ce n'est pas un programme .CMD ; ajouter son adresse, par exemple %s@C100", nom, nom);
    }
    if (!n) return faute("Aucun fichier");
    if (lance < 0) lance = m[0].debut;
    for (int i = 0; i < n; i++) {
        if (m[i].debut + m[i].taille > LIBRE) return faute("%04X-%04X déborde sur la mémoire du moniteur, à partir de %04X", m[i].debut, m[i].debut + m[i].taille - 1, LIBRE);
        for (int j = 0; j < i; j++) if (m[i].debut < m[j].debut + m[j].taille && m[j].debut < m[i].debut + m[i].taille) return faute("Deux morceaux se recouvrent en %04X", m[i].debut > m[j].debut ? m[i].debut : m[j].debut);
        m[i].lance = (unsigned)lance;
    }
    porteuse((int)avant * 1200);
    for (int i = 0; i < n; i++) {
        mot(m[i].debut); mot(m[i].debut + m[i].taille); mot(m[i].lance);
        for (unsigned k = 0; k < m[i].taille; k++) octet(m[i].d[k]);
        octet(i + 1 < n);
    }
    porteuse(600);
    double s = (double)r.len / REC_RATE;
    for (size_t i = 0; i < r.len; i++) r.data[i] = (int16_t)(r.data[i] * volume * 32767 / 2000000);   /* rec_add culmine à 20 000 */
    bool ecrit = rec_save(&r, argv[2]);
    free(r.data);
    if (!ecrit) return faute("%s : écriture impossible", argv[2]);
    bool bon = !lit(argv[2], relu, &nr) && nr == n;
    for (int i = 0; bon && i < n; i++) bon = relu[i].debut == m[i].debut && relu[i].taille == m[i].taille && relu[i].lance == m[i].lance && !memcmp(relu[i].d, m[i].d, m[i].taille);
    if (!bon) { remove(argv[2]); return faute("%s : la relecture ne rend pas le programme, bande supprimée", argv[2]); }
    printf("%s : %d min %02d s de bande, relue et bonne\n", argv[2], (int)(s + 0.5) / 60, (int)(s + 0.5) % 60);
    montre(m, n);
    return 0;
}

static int lire(const char *nom, const char *dossier)
{
    int n, e = lit(nom, relu, &n);
    if (n) { printf("%s : %d morceau%s%s\n", nom, n, n > 1 ? "x" : "", e ? " avant l'erreur" : ""); montre(relu, n); }
    for (int i = 0; dossier && i < n; i++) {
        char ch[1200];
        snprintf(ch, sizeof ch, "%s/%02d-%04X.bin", dossier, i + 1, relu[i].debut);
        FILE *f = fopen(ch, "wbx");
        if (!f) return faute("%s : existe déjà, ou dossier absent", ch);
        bool bon = fwrite(relu[i].d, 1, relu[i].taille, f) == relu[i].taille;
        if (fclose(f) || !bon) return faute("%s : écriture impossible", ch);
        printf("  écrit : %s\n", ch);
    }
    return e;
}

int main(int argc, char **argv)
{
    int e = 2;
    if (argc >= 4 && !strcmp(argv[1], "creer")) e = creer(argc, argv);
    else if ((argc == 3 || argc == 4) && !strcmp(argv[1], "lire")) e = lire(argv[2], argc == 4 ? argv[3] : NULL);
    else fputs("cassette creer BANDE.wav [-l LANCEMENT] [-v VOLUME] [-a SECONDES] FICHIER[@ADRESSE]...\n"
               "cassette lire BANDE.wav [DOSSIER]\n"
               "Exemple : cassette creer jeu.wav -l C12E jeu.bin@C100\n", stderr);
    for (int i = 0; i < MORCEAUX; i++) { free(m[i].d); free(relu[i].d); }
    return e;
}
