/* SPDX-License-Identifier: EUPL-1.2 */
/* Auteur : bmarty */
/* Disquettes FLEX du Squale, en fichiers .imd : création, rangement de fichiers, amorçage, catalogue, contrôle.
 * Les commandes sont décrites par aide(). La commande « defaut » abîme exprès une disquette, pour les essais. */
#include <ctype.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>

enum { PISTES = 84, SECTEURS = 64, UTILES = 252, CARTE = 84 };
typedef struct { uint8_t d[256]; bool la, mauvais; } secteur_t;
static secteur_t sect[PISTES][SECTEURS + 1];                  /* numéros à partir de 1 */
static struct { int faces, par_face; bool dd; } piste[PISTES];
static int pistes;                                            /* nombre de pistes présentes */

static void fatal(const char *f, ...)
{
    va_list v;
    va_start(v, f);
    vfprintf(stderr, f, v);
    fputc('\n', stderr);
    va_end(v);
    exit(1);
}

/* ---------- fichier .imd ---------- */

static const uint8_t ordre10[] = {1, 8, 5, 2, 9, 6, 3, 10, 7, 4};
static const uint8_t ordre16[] = {1, 14, 11, 8, 5, 2, 15, 12, 9, 6, 3, 16, 13, 10, 7, 4};

static void sauver(const char *nom)
{
    FILE *f = fopen(nom, "wb");
    if (!f) fatal("Écriture impossible : %s", nom);
    fputs("IMD 1.18: 01/01/1985 00:00:00\r\nDisquette FLEX du Squale\r\n\x1A", f);
    for (int c = 0; c < pistes; c++)
        for (int h = 0; h < piste[c].faces; h++) {
            int n = piste[c].par_face;
            uint8_t ordre[SECTEURS];
            for (int i = 0; i < n; i++) ordre[i] = (uint8_t)(h * n + (n == 10 ? ordre10[i] : n == 16 ? ordre16[i] : i + 1));
            uint8_t tete[5] = {piste[c].dd ? 5 : 2, (uint8_t)c, (uint8_t)h, (uint8_t)n, 1};
            fwrite(tete, 1, 5, f);
            fwrite(ordre, 1, (size_t)n, f);
            for (int i = 0; i < n; i++) {
                const secteur_t *s = &sect[c][ordre[i]];
                fputc(s->mauvais ? 5 : 1, f);
                fwrite(s->d, 1, 256, f);
            }
        }
    if (ferror(f) | fclose(f)) fatal("Écriture impossible : %s", nom);
}

static void charger(const char *nom)
{
    static uint8_t p[4 << 20];
    FILE *f = fopen(nom, "rb");
    if (!f) fatal("Illisible : %s", nom);
    size_t n = fread(p, 1, sizeof p, f), i = 0;
    fclose(f);
    if (n < 4 || memcmp(p, "IMD ", 4)) fatal("Pas une image .imd : %s", nom);
    while (i < n && p[i] != 0x1A) i++;
    for (i++; i + 5 <= n;) {
        int mode = p[i], c = p[i + 1], h = p[i + 2], k = p[i + 3], taille = p[i + 4];
        i += 5;
        if (!k) continue;
        if (mode > 5 || c >= PISTES || taille != 1 || k > SECTEURS) fatal("Image hors du format attendu : %s", nom);
        const uint8_t *num = p + i;
        i += (size_t)k * (1u + !!(h & 0x80) + !!(h & 0x40));
        if (c >= pistes) pistes = c + 1;
        if (piste[c].faces < (h & 1) + 1) piste[c].faces = (h & 1) + 1;
        piste[c].par_face = k;
        piste[c].dd = mode > 2;
        for (int j = 0; j < k; j++) {
            if (i >= n || num[j] < 1 || num[j] > SECTEURS) fatal("Image tronquée ou numéro de secteur impossible : %s", nom);
            secteur_t *s = &sect[c][num[j]];
            int type = p[i++];
            s->la = true;
            s->mauvais = !type || type > 4;
            size_t m = !type ? 0 : type & 1 ? 256 : 1;
            if (i + m > n) fatal("Image tronquée : %s", nom);
            if (m == 256) memcpy(s->d, p + i, 256); else memset(s->d, m ? p[i] : 0, 256);
            i += m;
        }
    }
    if (!pistes || !sect[0][3].la) fatal("Pas de secteur d'information : %s", nom);
}

/* ---------- accès FLEX ---------- */

typedef struct { int p, s; } adr_t;
static uint8_t *sir(void) { return sect[0][3].d; }
static int par_piste(void) { return sir()[39]; }
static int mot(const uint8_t *d) { return d[0] << 8 | d[1]; }
static void met(uint8_t *d, int v) { d[0] = (uint8_t)(v >> 8); d[1] = (uint8_t)v; }
static uint8_t *a_l_adresse(adr_t a) { return a.p < pistes && a.s >= 1 && a.s <= SECTEURS && sect[a.p][a.s].la ? sect[a.p][a.s].d : NULL; }
static adr_t lien(const uint8_t *d) { return (adr_t){d[0], d[1]}; }
static void relie(uint8_t *d, adr_t a) { d[0] = (uint8_t)a.p; d[1] = (uint8_t)a.s; }
static bool nulle(adr_t a) { return !a.p && !a.s; }

static void nom_flex(const char *s, uint8_t d[11])            /* NOM.EXT */
{
    memset(d, 0, 11);
    int n = 0, max = 8, base = 0;
    for (; *s; s++) {
        int c = toupper((unsigned char)*s);
        if (c == '.' && !base && n) { base = 8; max = 3; n = 0; continue; }
        if (n >= max || !(isalpha(c) || (n && (isdigit(c) || c == '-' || c == '_')))) fatal("Nom incorrect : NOM.EXT attendu, 8 et 3 caractères");
        d[base + n++] = (uint8_t)c;
    }
    if (!d[0]) fatal("Nom incorrect : vide");
}

static void nom_clair(const uint8_t *e, char *s)
{
    for (int i = 0; i < 8 && e[i]; i++) *s++ = (char)e[i];
    if (e[8]) *s++ = '.';
    for (int i = 8; i < 11 && e[i]; i++) *s++ = (char)e[i];
    *s = 0;
}

/* Parcourt le répertoire ; rend l'entrée du nom, ou, si nom est NULL, la première libre. borne : chaîne qui boucle */
static uint8_t *entree(const uint8_t *nom)
{
    adr_t a = {0, 5};
    for (int borne = 0; !nulle(a) && borne < PISTES * SECTEURS; borne++) {
        uint8_t *d = a_l_adresse(a);
        if (!d) fatal("Répertoire abîmé en %d,%d", a.p, a.s);
        for (int i = 16; i < 256; i += 24) {
            if (nom ? !memcmp(d + i, nom, 11) : !d[i] || d[i] & 0x80) return d + i;
            if (nom && !d[i]) return NULL;
        }
        a = lien(d);
    }
    return NULL;
}

static uint8_t *trouve(const char *nom)
{
    uint8_t n[11];
    nom_flex(nom, n);
    uint8_t *e = entree(n);
    if (!e) fatal("Introuvable sur la disquette : %s", nom);
    return e;
}

static adr_t prend(void)                                      /* un secteur, en tête de la place libre */
{
    uint8_t *i = sir();
    adr_t a = lien(i + 29);
    uint8_t *d = a_l_adresse(a);
    if (!mot(i + 33) || !d || !a.p) fatal("Disquette pleine");
    relie(i + 29, lien(d));
    met(i + 33, mot(i + 33) - 1);
    if (!mot(i + 33)) memset(i + 29, 0, 4);
    memset(d, 0, 256);
    return a;
}

/* ---------- création ---------- */

static void date_lue(const char *s, uint8_t d[3])             /* JJ/MM/AA vers mois, jour, année */
{
    int j, m, a; char z;
    if (sscanf(s, "%d/%d/%d%c", &j, &m, &a, &z) != 3 || j < 1 || j > 31 || m < 1 || m > 12 || a < 0 || a > 99) fatal("Date incorrecte, JJ/MM/AA attendu : %s", s);
    d[0] = (uint8_t)m; d[1] = (uint8_t)j; d[2] = (uint8_t)a;
}

static void date_du_jour(uint8_t d[3])
{
    time_t t = time(NULL);
    const struct tm *l = localtime(&t);
    d[0] = (uint8_t)(l->tm_mon + 1); d[1] = (uint8_t)l->tm_mday; d[2] = (uint8_t)(l->tm_year % 100);
}

static int premier_commun(int n, int pas)                     /* premier entier >= pas sans diviseur commun avec n */
{
    for (;; pas++) {
        int a = n, b = pas;
        while (b) { int r = a % b; a = b; b = r; }
        if (a == 1) return pas;
    }
}

static void creer(int argc, char **argv)
{
    int faces = 2, pas = 1, numero = 1;
    bool simple = false;
    const char *volume = "SANSNOM";
    uint8_t date[3];
    date_du_jour(date);
    pistes = 40;
    for (int i = 3; i < argc; i++) {
        const char *v = i + 1 < argc ? argv[i + 1] : "";
        if (!strcmp(argv[i], "-s")) { simple = true; continue; }
        if (!strcmp(argv[i], "-n")) volume = v;
        else if (!strcmp(argv[i], "-v")) numero = atoi(v);
        else if (!strcmp(argv[i], "-f")) faces = atoi(v);
        else if (!strcmp(argv[i], "-p")) pistes = atoi(v);
        else if (!strcmp(argv[i], "-m")) pas = atoi(v);
        else if (!strcmp(argv[i], "-d")) date_lue(v, date);
        else fatal("Option inconnue : %s", argv[i]);
        i++;
    }
    if (faces < 1 || faces > 2 || pistes < 2 || pistes > PISTES || pas < 1 || numero < 0 || numero > 65535 || strlen(volume) > 11) fatal("Valeur impossible");
    for (int c = 0; c < pistes; c++) {
        bool dd = c && !simple;
        piste[c].faces = faces; piste[c].dd = dd; piste[c].par_face = dd ? 16 : 10;
        for (int s = 1; s <= faces * piste[c].par_face; s++) sect[c][s].la = true;
    }
    int rep = faces * 10, par = faces * piste[1].par_face, n = (pistes - 1) * par;
    for (int s = 5; s < rep; s++) relie(sect[0][s].d, (adr_t){0, s + 1});
    uint8_t *d = sir();
    memcpy(d + 16, volume, strlen(volume));
    met(d + 27, numero);
    met(d + 33, n);
    memcpy(d + 35, date, 3);
    d[38] = (uint8_t)(pistes - 1);
    d[39] = (uint8_t)par;
    /* place libre dans l'ordre des numéros ; avec -m, un secteur sur « pas », en tournant : fichiers en morceaux */
    pas = premier_commun(n, pas);
    adr_t avant = {0, 0};
    for (int i = 0, k = 0; i < n; i++, k = (k + pas) % n) {
        adr_t a = {1 + k / par, 1 + k % par};
        relie(nulle(avant) ? d + 29 : a_l_adresse(avant), a);
        avant = a;
    }
    relie(d + 31, avant);
}

/* ---------- conversion des textes ---------- */

typedef struct { uint8_t *d; size_t n, cap; } octets_t;
static void ajoute(octets_t *o, int v)
{
    if (o->n == o->cap && !(o->d = realloc(o->d, o->cap = o->cap ? 2 * o->cap : 4096))) fatal("Mémoire insuffisante");
    o->d[o->n++] = (uint8_t)v;
}

static octets_t lire_hote(const char *nom)
{
    octets_t o = {0};
    FILE *f = fopen(nom, "rb");
    if (!f) fatal("Illisible : %s", nom);
    for (int c; (c = fgetc(f)) != EOF;) ajoute(&o, c);
    fclose(f);
    return o;
}

static const char *const accents[] = {"é", "ñ", "¿", "§", "è", "ù", "ç", "à", "°", "¡", "ä", "ë", "ï", "ö", "ü", "â", "ê", "î", "ô", "û"};     /* $80 et suivants */
static const char *const capitales[] = {"ÉE", "ÈE", "ÊE", "ËE", "ÀA", "ÂA", "ÄA", "ÇC", "ÎI", "ÏI", "ÔO", "ÖO", "ÙU", "ÛU", "ÜU", "’'", "«\"", "»\""};

static octets_t en_squale(const octets_t *t)                  /* UTF-8 vers les caractères du moniteur, tabulations tous les 8 */
{
    octets_t o = {0};
    int col = 0;
    for (size_t i = 0; i < t->n;) {
        int c = t->d[i];
        if (c == '\r') { i++; continue; }
        if (c == '\n') { ajoute(&o, 0x0D); col = 0; i++; continue; }
        if (c == '\t') { do ajoute(&o, ' '); while (++col % 8); i++; continue; }
        col++;
        if (c < 0x80) { if (c >= 0x20 && c < 0x7F) ajoute(&o, c); i++; continue; }
        size_t k = 1;
        while (i + k < t->n && (t->d[i + k] & 0xC0) == 0x80) k++;
        int v = '?';
        for (size_t j = 0; j < sizeof accents / sizeof *accents; j++) if (strlen(accents[j]) == k && !memcmp(accents[j], t->d + i, k)) v = 0x80 + (int)j;
        for (size_t j = 0; j < sizeof capitales / sizeof *capitales; j++) if (strlen(capitales[j]) == k + 1 && !memcmp(capitales[j], t->d + i, k)) v = capitales[j][k];
        ajoute(&o, v);
        i += k;
    }
    return o;
}

static octets_t serre(const octets_t *t)                      /* suites d'espaces : $09 puis le nombre, 2 à 127 */
{
    octets_t o = {0};
    for (size_t i = 0; i < t->n;) {
        int n = 0;
        while (i + (size_t)n < t->n && t->d[i + (size_t)n] == ' ' && n < 127) n++;
        if (n < 2) { ajoute(&o, t->d[i++]); continue; }
        ajoute(&o, 0x09); ajoute(&o, n);
        i += (size_t)n;
    }
    return o;
}

static octets_t messages(const octets_t *t)                   /* « numéro texte » par ligne vers des cases de 63 caractères */
{
    octets_t s = en_squale(t), o = {0};
    static uint8_t cases[256][63];
    int max = 0;
    memset(cases, ' ', sizeof cases);
    for (size_t i = 0; i < s.n;) {
        char ligne[256]; size_t k = 0;
        for (; i < s.n && s.d[i] != 0x0D; i++) if (k < sizeof ligne - 1) ligne[k++] = (char)s.d[i];
        ligne[k] = 0; i++;
        if (!*ligne || *ligne == '#') continue;
        char *p;
        long n = strtol(ligne, &p, 10);
        while (*p == ' ') p++;
        if (n < 1 || n > 255 || !*p || strlen(p) > 63) fatal("Message incorrect : %s", ligne);
        memcpy(cases[n - 1], p, strlen(p));
        if (n > max) max = (int)n;
    }
    for (int n = 0; n < (max + 3) / 4 * 4; n++) for (int i = 0; i < 63; i++) ajoute(&o, cases[n][i]);
    return o;
}

/* ---------- rangement d'un fichier ---------- */

static void ranger(char genre, const char *source, const char *nom)
{
    uint8_t n[11];
    nom_flex(nom, n);
    if (entree(n)) fatal("Existe déjà sur la disquette : %s", nom);
    octets_t t = lire_hote(source);
    if (genre == 't') { t = en_squale(&t); t = serre(&t); }
    if (genre == 'e') t = messages(&t);
    bool direct = genre == 'd' || genre == 'e';
    int donnees = (int)((t.n + UTILES - 1) / UTILES), total = donnees + (direct ? 2 : 0);
    if (total > mot(sir() + 33)) fatal("Disquette pleine : %s", nom);
    uint8_t *e = entree(NULL);
    if (!e) fatal("Répertoire plein");
    memset(e, 0, 24);
    memcpy(e, n, 11);
    adr_t *a = calloc((size_t)total + 1, sizeof *a);
    if (!a) fatal("Mémoire insuffisante");
    for (int i = 0; i < total; i++) a[i] = prend();
    for (int i = 0; i < total; i++) {
        uint8_t *d = a_l_adresse(a[i]);
        int r = i - (direct ? 2 : 0);
        if (i + 1 < total) relie(d, a[i + 1]);
        if (r < 0) continue;
        met(d + 2, r + 1);
        size_t reste = t.n - (size_t)r * UTILES;
        memcpy(d + 4, t.d + (size_t)r * UTILES, reste < UTILES ? reste : UTILES);
    }
    if (direct) {                                             /* carte : piste, secteur, nombre de secteurs qui se suivent */
        int g = -1, long_g = 0;
        for (int i = 2; i < total; i++) {
            bool suit = i > 2 && long_g < 255 && (a[i].p == a[i - 1].p ? a[i].s == a[i - 1].s + 1 : a[i].p == a[i - 1].p + 1 && a[i].s == 1 && a[i - 1].s == par_piste());
            if (!suit) { g++; long_g = 0; }
            if (g >= 2 * CARTE) fatal("Fichier direct en trop de morceaux : %s", nom);
            uint8_t *c = a_l_adresse(a[g / CARTE]) + 4 + g % CARTE * 3;
            if (!suit) relie(c, a[i]);
            c[2] = (uint8_t)++long_g;
        }
        e[19] = 2;
    }
    if (total) { relie(e + 13, a[0]); relie(e + 15, a[total - 1]); }
    met(e + 17, total);
    memcpy(e + 21, sir() + 35, 3);
    free(a);
}

static void extraire(const char *nom, const char *sortie, bool texte)
{
    const uint8_t *e = trouve(nom);
    FILE *f = fopen(sortie, "wb");
    if (!f) fatal("Écriture impossible : %s", sortie);
    adr_t a = lien(e + 13);
    int saut = e[19] ? 2 : 0, espaces = 0;
    for (int i = 0, n = mot(e + 17); i < n && !nulle(a); i++) {
        const uint8_t *d = a_l_adresse(a);
        if (!d) fatal("Chaîne abîmée : %s", nom);
        if (i >= saut) {
            if (!texte) fwrite(d + 4, 1, UTILES, f);
            for (int k = 4; texte && k < 256; k++) {
                if (espaces) { fprintf(f, "%*s", d[k], ""); espaces = 0; }
                else if (d[k] == 0x09) espaces = 1;
                else if (d[k] == 0x0D) fputc('\n', f);
                else if (d[k] >= 0x80 && d[k] < 0x94) fputs(accents[d[k] - 0x80], f);
                else if (d[k] && d[k] != 0x18) fputc(d[k], f);
            }
        }
        a = lien(d);
    }
    if (fclose(f)) fatal("Écriture impossible : %s", sortie);
}

/* Efface comme FLEX : bit 7 du nom, chaîne raccrochée à la fin de la place libre */
static void effacer(const char *nom)
{
    uint8_t *e = trouve(nom), *i = sir();
    int n = mot(e + 17);
    e[0] |= 0x80;
    if (!n) return;
    if (mot(i + 33)) relie(a_l_adresse(lien(i + 31)), lien(e + 13)); else memcpy(i + 29, e + 13, 2);
    adr_t a = lien(e + 13);
    for (int k = 0; k < n; k++) { uint8_t *d = a_l_adresse(a); met(d + 2, 0); a = lien(d); }
    memcpy(i + 31, e + 15, 2);
    met(i + 33, mot(i + 33) + n);
}

static void amorcer(const char *fichier, const char *nom)
{
    octets_t t = lire_hote(fichier);
    if (t.n < 7 || t.n > 512) fatal("Secteur d'amorçage de 7 à 512 octets attendu : %s", fichier);
    const uint8_t *e = trouve(nom);
    memset(sect[0][1].d, 0, 256);
    memset(sect[0][2].d, 0, 256);
    memcpy(sect[0][1].d, t.d, t.n < 256 ? t.n : 256);
    if (t.n > 256) memcpy(sect[0][2].d, t.d + 256, t.n - 256);
    memcpy(sect[0][1].d + 5, e + 13, 2);
}

/* ---------- catalogue et contrôle ---------- */

/* Une ligne par fichier, pour comparer à un modèle : nom, secteurs, somme CRC-32 des données (remplissage compris), protections, carte, mois/jour/année */
static void sommes(void)
{
    adr_t a = {0, 5};
    for (int borne = 0; !nulle(a) && borne < PISTES * SECTEURS; borne++) {
        const uint8_t *d = a_l_adresse(a);
        if (!d) break;
        for (int k = 16; k < 256; k += 24) {
            const uint8_t *e = d + k;
            char n[16];
            if (!e[0]) return;
            if (e[0] & 0x80) continue;
            uint32_t s = 0xFFFFFFFF;
            adr_t b = lien(e + 13);
            for (int i = 0, total = mot(e + 17); i < total; i++) {
                const uint8_t *p = a_l_adresse(b);
                if (!p) break;
                for (int j = 4; j < 256 && i >= (e[19] ? 2 : 0); j++) { s ^= p[j]; for (int z = 0; z < 8; z++) s = s >> 1 ^ (s & 1 ? 0xEDB88320 : 0); }
                b = lien(p);
            }
            nom_clair(e, n);
            printf("%s %d %08X %02X %d %d/%d/%d\n", n, mot(e + 17), (unsigned)~s, e[11], e[19] != 0, e[21], e[22], e[23]);
        }
        a = lien(d);
    }
}

static void lister(void)
{
    const uint8_t *i = sir();
    printf("Volume %.11s, numéro %d, du %02d/%02d/%02d ; %d pistes, %d secteurs par piste, %s\n", (const char *)i + 16, mot(i + 27), i[36], i[35], i[37],
           i[38] + 1, i[39], piste[1].dd ? "double densité" : "simple densité");
    adr_t a = {0, 5};
    for (int borne = 0; !nulle(a) && borne < PISTES * SECTEURS; borne++) {
        const uint8_t *d = a_l_adresse(a);
        if (!d) break;
        for (int k = 16; k < 256; k += 24) {
            const uint8_t *e = d + k;
            char n[16];
            if (!e[0]) goto fini;
            if (e[0] & 0x80) continue;
            nom_clair(e, n);
            printf("  %-12s %4d  %02d/%02d/%02d  %s%s%s%s%s\n", n, mot(e + 17), e[22], e[21], e[23], e[19] ? "direct " : "", e[11] & 0x80 ? "W" : "",
                   e[11] & 0x40 ? "D" : "", e[11] & 0x20 ? "R" : "", e[11] & 0x10 ? "C" : "");
        }
        a = lien(d);
    }
fini:
    printf("%d secteurs libres\n", mot(i + 33));
}

static int fautes;
static void faute(const char *f, ...)
{
    va_list v;
    va_start(v, f);
    fputs("  ", stdout);
    vprintf(f, v);
    putchar('\n');
    va_end(v);
    fautes++;
}

/* Suit une chaîne ; les « nuls » premiers secteurs portent le numéro 0 ; sans numeros, ils ne sont pas regardés. Rend sa longueur, ou -1 */
static int suivre(const char *quoi, adr_t a, adr_t fin, int nuls, bool numeros, uint8_t vu[PISTES][SECTEURS + 1])
{
    int n = 0;
    adr_t avant = {0, 0};
    for (; !nulle(a); n++) {
        const uint8_t *d = a_l_adresse(a);
        if (!d) { faute("%s : adresse impossible %d,%d", quoi, a.p, a.s); return -1; }
        if (vu[a.p][a.s]++) { faute("%s : %d,%d déjà utilisé, ou chaîne qui boucle", quoi, a.p, a.s); return -1; }
        if (sect[a.p][a.s].mauvais) faute("%s : %d,%d illisible", quoi, a.p, a.s);
        int voulu = n >= nuls ? n - nuls + 1 : 0;             /* effacer un fichier laisse ses numéros dans la place libre */
        if (numeros && mot(d + 2) != voulu) faute("%s : %d,%d porte le numéro %d au lieu de %d", quoi, a.p, a.s, mot(d + 2), voulu);
        avant = a;
        a = lien(d);
    }
    if (avant.p != fin.p || avant.s != fin.s) faute("%s : finit en %d,%d et non en %d,%d", quoi, avant.p, avant.s, fin.p, fin.s);
    return n;
}

static void controler_carte(const char *nom, const uint8_t *e)
{
    const uint8_t *d = a_l_adresse(lien(e + 13));
    adr_t reel = d ? lien(d) : (adr_t){0, 0};
    const uint8_t *cartes[2] = {d, a_l_adresse(reel)};
    if (!cartes[0] || !cartes[1]) { faute("%s : carte absente", nom); return; }
    reel = lien(cartes[1]);
    int n = 0;
    for (int g = 0; g < 2 * CARTE; g++) {
        const uint8_t *c = cartes[g / CARTE] + 4 + g % CARTE * 3;
        adr_t a = lien(c);
        if (nulle(a)) break;
        for (int k = 0; k < c[2]; k++, n++) {
            const uint8_t *s = a_l_adresse(reel);
            if (!s || a.p != reel.p || a.s != reel.s) { faute("%s : la carte ne suit pas la chaîne à l'enregistrement %d", nom, n + 1); return; }
            reel = lien(s);
            if (++a.s > par_piste()) { a.s = 1; a.p++; }
        }
    }
    if (n != mot(e + 17) - 2) faute("%s : la carte compte %d enregistrements, le fichier %d", nom, n, mot(e + 17) - 2);
}

/* coupure : disquette d'une machine arrêtée en route. Des secteurs perdus sont permis, et une place libre qui continue après son dernier secteur ;
 * des chaînes brisées, ou un secteur à la fois libre et dans un fichier, jamais */
static int controler(bool coupure)
{
    static uint8_t vu[PISTES][SECTEURS + 1];
    const uint8_t *i = sir();
    if (i[38] != pistes - 1) faute("SIR : dernière piste %d, trouvée %d", i[38], pistes - 1);
    for (int c = 1; c < pistes; c++) if (piste[c].faces * piste[c].par_face != i[39]) faute("Piste %d : %d secteurs, %d dans le SIR", c, piste[c].faces * piste[c].par_face, i[39]);
    int libres = 0;
    if (coupure) {
        adr_t b = lien(i + 29), fin = {0, 0};
        for (; libres < mot(i + 33); libres++, b = lien(a_l_adresse(b))) {
            if (!a_l_adresse(b) || !b.p) { faute("Place libre : brisée après %d secteurs", libres); break; }
            if (vu[b.p][b.s]++) { faute("Place libre : boucle en %d,%d", b.p, b.s); break; }
            fin = b;
        }
        if (fin.p != i[31] || fin.s != i[32]) faute("Place libre : finit en %d,%d et non en %d,%d", fin.p, fin.s, i[31], i[32]);
    } else libres = suivre("Place libre", lien(i + 29), lien(i + 31), 0, false, vu);
    if (libres != mot(i + 33)) faute("Place libre : %d secteurs, %d dans le SIR", libres, mot(i + 33));
    adr_t a = {0, 5};
    bool fini = false;
    while (!nulle(a)) {
        const uint8_t *d = a_l_adresse(a);
        if (!d || vu[a.p][a.s]++) { faute("Répertoire : %d,%d impossible ou déjà vu", a.p, a.s); break; }
        if (sect[a.p][a.s].mauvais) faute("Répertoire : %d,%d illisible", a.p, a.s);
        if (mot(d + 2)) faute("Répertoire : %d,%d porte un numéro", a.p, a.s);
        for (int k = 16; k < 256; k += 24) {
            const uint8_t *e = d + k;
            char n[16];
            if (!e[0]) { fini = true; continue; }
            if (e[0] & 0x80) continue;
            nom_clair(e, n);
            if (fini) faute("%s : après une entrée jamais servie", n);
            int l = suivre(n, lien(e + 13), lien(e + 15), e[19] ? 2 : 0, true, vu);
            if (l != mot(e + 17)) faute("%s : %d secteurs, %d au répertoire", n, l, mot(e + 17));
            if (e[19]) controler_carte(n, e);
        }
        a = lien(d);
    }
    for (int c = 1; c < pistes; c++) for (int s = 1; s <= i[39] && s <= SECTEURS; s++) if (!vu[c][s] && !coupure) faute("%d,%d : ni libre, ni dans un fichier", c, s);
    puts(fautes ? "Disquette abîmée" : "Disquette bonne");
    return fautes != 0;
}

/* ---------- défauts volontaires, pour les essais ---------- */

static void defaut(int argc, char **argv)
{
    const char *q = argv[3];
    int x = argc > 4 ? atoi(argv[4]) : 0, y = argc > 5 ? atoi(argv[5]) : 0;
    if (!strcmp(q, "illisible") && argc == 6) {
        if (!a_l_adresse((adr_t){x, y})) fatal("Secteur absent : %d,%d", x, y);
        sect[x][y].mauvais = true;
    } else if (!strcmp(q, "boucle") && argc == 5) {           /* la fin du fichier renvoie au début */
        const uint8_t *e = trouve(argv[4]);
        relie(a_l_adresse(lien(e + 15)), lien(e + 13));
    } else if (!strcmp(q, "boucle-rep") && argc == 4) relie(sect[0][8].d, (adr_t){0, 6});
    else if (!strcmp(q, "numero") && argc == 5) met(a_l_adresse(lien(trouve(argv[4]) + 15)) + 2, 999);
    else if (!strncmp(q, "libre-", 6) && argc == 5) {         /* place libre abîmée après N secteurs, ou nombre faux */
        adr_t a = lien(sir() + 29);
        if (!strcmp(q, "libre-compte")) { met(sir() + 33, x); return; }
        for (int n = 1; n < x; n++) a = lien(a_l_adresse(a));
        relie(a_l_adresse(a), !strcmp(q, "libre-boucle") ? lien(sir() + 29) : !strcmp(q, "libre-hors") ? (adr_t){0, 5} : (adr_t){0, 0});
    } else if (!strcmp(q, "coupe") && argc == 5) relie(a_l_adresse(lien(trouve(argv[4]) + 13)), (adr_t){0, 0});
    else if (!strcmp(q, "perdre") && argc == 5) trouve(argv[4])[0] |= 0x80;      /* effacé sans rendre sa place, comme après une coupure */
    else fatal("Défaut inconnu : %s", q);
}

static void aide(void)
{
    puts("disque creer F.imd [-n VOLUME] [-v NUMÉRO] [-f FACES] [-p PISTES] [-s] [-m PAS] [-d JJ/MM/AA]\n"
         "      -s : simple densité partout ; -m : place libre en morceaux, un secteur sur PAS\n"
         "disque ajouter F.imd -t|-b|-d|-e SOURCE NOM.EXT\n"
         "      -t texte converti, espaces serrés ; -b tel quel ; -d fichier direct ; -e messages d'erreur, direct\n"
         "disque amorce F.imd AMORCE.bin NOM.EXT      secteur d'amorçage et lien vers le système\n"
         "disque extraire F.imd NOM.EXT SORTIE [-t]\n"
         "disque brut F.imd SORTIE.dsk                image sans en-tête, pour le lecteur N: d'un serveur\n"
         "disque effacer F.imd NOM.EXT\n"
         "disque proteger F.imd NOM.EXT [WDRC]        écriture, effacement, lecture, catalogue ; rien : lève tout\n"
         "disque lister F.imd\n"
         "disque sommes F.imd                         contenu de chaque fichier, pour les essais\n"
         "disque controler F.imd [-c]                 rend 1 si la disquette est abîmée ; -c : après une coupure, des secteurs perdus sont permis\n"
         "disque defaut F.imd illisible P S | boucle NOM | boucle-rep | numero NOM | coupe NOM | perdre NOM\n"
         "                    | libre-boucle N | libre-hors N | libre-coupe N | libre-compte N");
}

/* Image sans en-tête, pour N: : secteurs de 256 octets, autant dans chaque piste, piste 0 comprise (complétée par des zéros) */
static void brut(const char *nom)
{
    static const uint8_t zero[256];
    const int fin = sir()[38];
    FILE *f = fopen(nom, "wb");
    if (!f) fatal("Écriture impossible : %s", nom);
    for (int p = 0; p <= fin; p++) for (int s = 1; s <= par_piste(); s++) {
        const uint8_t *d = p < PISTES && s <= SECTEURS && sect[p][s].la ? sect[p][s].d : zero;
        if (fwrite(d, 1, 256, f) != 256) fatal("Écriture impossible : %s", nom);
    }
    if (fclose(f)) fatal("Écriture impossible : %s", nom);
}

int main(int argc, char **argv)
{
    if (argc < 3) { aide(); return argc < 2 || strcmp(argv[1], "aide") ? 2 : 0; }
    const char *c = argv[1], *image = argv[2];
    if (!strcmp(c, "creer")) { creer(argc, argv); sauver(image); return 0; }
    charger(image);
    if (!strcmp(c, "lister") && argc == 3) { lister(); return 0; }
    if (!strcmp(c, "sommes") && argc == 3) { sommes(); return 0; }
    if (!strcmp(c, "controler") && (argc == 3 || (argc == 4 && !strcmp(argv[3], "-c")))) return controler(argc == 4);
    if (!strcmp(c, "brut") && argc == 4) { brut(argv[3]); return 0; }
    if (!strcmp(c, "extraire") && (argc == 5 || (argc == 6 && !strcmp(argv[5], "-t")))) { extraire(argv[3], argv[4], argc == 6); return 0; }
    if (!strcmp(c, "ajouter") && argc == 6 && argv[3][0] == '-' && argv[3][1] && strchr("tbde", argv[3][1]) && !argv[3][2]) ranger(argv[3][1], argv[4], argv[5]);
    else if (!strcmp(c, "amorce") && argc == 5) amorcer(argv[3], argv[4]);
    else if (!strcmp(c, "effacer") && argc == 4) effacer(argv[3]);
    else if (!strcmp(c, "proteger") && (argc == 4 || argc == 5)) {
        static const char lettres[] = "WDRC";
        int v = 0;
        for (const char *p = argc == 5 ? argv[4] : ""; *p; p++) {
            const char *k = strchr(lettres, toupper((unsigned char)*p));
            if (!k) fatal("Protection inconnue : %c", *p);
            v |= 0x80 >> (k - lettres);
        }
        trouve(argv[3])[11] = (uint8_t)v;
    } else if (!strcmp(c, "defaut") && argc >= 4) defaut(argc, argv);
    else { aide(); return 2; }
    sauver(image);
    return 0;
}
