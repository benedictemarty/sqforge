/* SPDX-License-Identifier: EUPL-1.2 */
/* Auteur : bmarty */
/* Assemble un source pour la RAM : asmram source.asm sortie [options]
 *   -l ADR            sortie en blocs FLEX ($02, adresse, nombre, données), lancement en ADR ($16)
 *   -r DEBUT FIN      sortie brute de DEBUT à FIN comprise, complétée par des zéros
 *   -z NOM DEBUT FIN  affiche la place prise et libre d'une zone (répétable)
 *   -Z                refuse tout octet hors des zones
 *   -f ADR            dernière adresse permise, réservations (RMB) comprises
 *   -L FICHIER        liste d'assemblage
 *   -s FICHIER        symboles : « NOM valeur »
 *   -I DOSSIER        où chercher un INCLUDE absent du dossier du source (répétable)
 * asm6809 ne sait écrire que des images de ROM, de $F000 à $FFFF. Son source est inclus ici sans être modifié : l'analyse des
 * lignes et le codage sont les siens. Seul le rangement change : la seconde passe porte le numéro 3, pour laquelle asm6809
 * code chaque ligne sans rien ranger dans la ROM ; ce programme reprend alors les octets de « code ». */
#define main asm6809_principal
#include "asm6809.c"
#undef main

static uint8_t image[0x10000], pris[0x10000];
static long haut = 0xFFFF;                                    /* option -f */
static int avant[SYMS];
static FILE *liste;
static const char *dossiers[16];
static int ndossiers;

static bool inclusion(const char *s, char *nom, size_t n)     /* ligne INCLUDE : rend le nom du fichier */
{
    char mot[9]; size_t k = 0;
    if (*s == '*' || *s == ';') return false;
    while (*s && !isspace((unsigned char)*s)) s++;
    while (isspace((unsigned char)*s)) s++;
    while (isalpha((unsigned char)*s) && k < 8) mot[k++] = (char)toupper((unsigned char)*s++);
    mot[k] = 0;
    if (strcmp(mot, "INCLUDE")) return false;
    while (isspace((unsigned char)*s)) s++;
    if (*s == '"') s++;
    const char *barre = strrchr(path, '/');
    size_t d = barre ? (size_t)(barre - path + 1) : 0;
    if (d + strlen(s) >= n) return false;
    memcpy(nom, path, d);
    for (k = d; *s && *s != '"'; s++) nom[k++] = *s;
    nom[k] = 0;
    FILE *f = fopen(nom, "r");                                /* d'abord à côté du source, puis dans les dossiers de -I */
    if (f) { fclose(f); return true; }
    for (int i = 0; i < ndossiers; i++) {
        char essai[256];
        if (snprintf(essai, sizeof essai, "%s/%s", dossiers[i], nom + d) >= (int)sizeof essai) continue;
        if ((f = fopen(essai, "r"))) { fclose(f); snprintf(nom, n, "%s", essai); return true; }
    }
    return true;
}

static void range(const char *s)
{
    if (start < 0 || start + ncode > 0x10000) { err("hors de la mémoire"); return; }
    for (int i = 0; i < ncode; i++) {
        if (pris[start + i]) { err("$%X déjà occupé", start + i); return; }
        pris[start + i] = 1;
        image[start + i] = code[i];
    }
    if (!liste) return;
    fprintf(liste, "%04X ", start & 0xFFFF);
    for (int i = 0; i < 5; i++) if (i < ncode) fprintf(liste, "%02X", code[i]); else fputs("  ", liste);
    fprintf(liste, " %s\n", s);
}

static void lire(const char *nom, int prof)
{
    char s[512], autre[256]; const char *avant_nom = path; int avant_ligne = line;
    FILE *f = prof < 8 ? fopen(nom, "r") : NULL;
    if (!f) { fprintf(stderr, "%s : illisible\n", nom); errors++; return; }
    path = nom; line = 0;
    while (fgets(s, sizeof s, f)) {
        line++;
        s[strcspn(s, "\r\n")] = 0;
        if (inclusion(s, autre, sizeof autre)) { lire(autre, prof + 1); continue; }
        ncode = 0;
        one(s, 0);
        if (pass == 3 && pc - 1 > haut) { err("dépasse $%lX", (unsigned long)haut); break; }
        if (pass == 3) range(s);
    }
    fclose(f);
    path = avant_nom; line = avant_ligne;
}

static long hexa(const char *s)
{
    char *fin;
    long v = strtol(*s == '$' ? s + 1 : s, &fin, 16);
    if (*fin || v < 0 || v > 0xFFFF) { fprintf(stderr, "Adresse invalide : %s\n", s); exit(2); }
    return v;
}

static void blocs(FILE *f, long lance)
{
    for (int a = 0; a < 0x10000;) {
        if (!pris[a]) { a++; continue; }
        int n = 0;
        while (n < 252 && a + n < 0x10000 && pris[a + n]) n++;
        fputc(2, f); fputc(a >> 8, f); fputc(a & 255, f); fputc(n, f);
        fwrite(image + a, 1, (size_t)n, f);
        a += n;
    }
    fputc(0x16, f); fputc((int)(lance >> 8), f); fputc((int)(lance & 255), f);
}

int main(int argc, char **argv)
{
    static uint8_t zone[0x10000];
    bool strict = false;
    long lance = -1, debut = -1, fin = -1;
    const char *symboles = NULL;
    if (argc < 4) { fprintf(stderr, "asmram source.asm sortie -l ADR | -r DEBUT FIN [-f ADR] [-z NOM DEBUT FIN]... [-L liste] [-s symboles]\n"); return 2; }
    for (int i = 3; i < argc; i++) {
        if (!strcmp(argv[i], "-l") && i + 1 < argc) lance = hexa(argv[++i]);
        else if (!strcmp(argv[i], "-r") && i + 2 < argc) { debut = hexa(argv[++i]); fin = hexa(argv[++i]); }
        else if (!strcmp(argv[i], "-f") && i + 1 < argc) haut = hexa(argv[++i]);
        else if (!strcmp(argv[i], "-z") && i + 3 < argc) { for (long a = hexa(argv[i + 2]); a <= hexa(argv[i + 3]); a++) zone[a] = 1; i += 3; }
        else if (!strcmp(argv[i], "-I") && i + 1 < argc && ndossiers < 16) dossiers[ndossiers++] = argv[++i];
        else if (!strcmp(argv[i], "-Z")) strict = true;
        else if (!strcmp(argv[i], "-L") && i + 1 < argc) { if (!(liste = fopen(argv[++i], "w"))) { perror(argv[i]); return 1; } }
        else if (!strcmp(argv[i], "-s") && i + 1 < argc) symboles = argv[++i];
        else { fprintf(stderr, "Option inconnue : %s\n", argv[i]); return 2; }
    }
    if ((lance < 0) == (debut < 0)) { fprintf(stderr, "Une sortie, et une seule : -l ou -r\n"); return 2; }
    path = argv[1];
    for (pass = 1; pass <= 3 && !errors; pass += 2) {
        pc = bank = dp = 0; *scope = 0;
        for (int i = 0; i < nsyms; i++) avant[i] = syms[i].val;
        int connus = nsyms;
        lire(argv[1], 0);
        for (int i = 0; pass == 3 && i < nsyms; i++)
            if (i >= connus || syms[i].pass != 3 || syms[i].val != avant[i]) { fprintf(stderr, "%s : non défini, ou change entre les passes\n", syms[i].name); errors++; }
    }
    if (liste) fclose(liste);
    if (debut >= 0) for (int a = 0; a < 0x10000; a++) if (pris[a] && (a < debut || a > fin)) { fprintf(stderr, "$%X hors de la sortie\n", (unsigned)a); errors++; break; }
    if (strict) for (int a = 0; a < 0x10000; a++) if (pris[a] && !zone[a]) { fprintf(stderr, "$%X hors des zones\n", (unsigned)a); errors++; break; }
    if (errors) { fprintf(stderr, "%d erreur(s)\n", errors); return 1; }
    FILE *f = fopen(argv[2], "wb");
    if (!f) { perror(argv[2]); return 1; }
    if (lance >= 0) blocs(f, lance); else fwrite(image + debut, 1, (size_t)(fin - debut + 1), f);
    if (fclose(f)) { perror(argv[2]); return 1; }
    if (symboles) {
        if (!(f = fopen(symboles, "w"))) { perror(symboles); return 1; }
        for (int i = 0; i < nsyms; i++) fprintf(f, "%s %04X\n", syms[i].name, (unsigned)syms[i].val & 0xFFFF);
        fclose(f);
    }
    for (int i = 3; i < argc; i++)
        if (!strcmp(argv[i], "-z") && i + 3 < argc) {
            int d = (int)hexa(argv[i + 2]), e = (int)hexa(argv[i + 3]), n = 0;
            for (int a = d; a <= e; a++) n += pris[a];
            printf("%-10s %04X-%04X  pris %4d  libre %4d\n", argv[i + 1], (unsigned)d, (unsigned)e, n, e - d + 1 - n);
            i += 3;
        }
    return 0;
}
