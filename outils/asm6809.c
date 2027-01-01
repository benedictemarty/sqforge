/* SPDX-License-Identifier: EUPL-1.2 */
/* Assembleur 6809 en deux passes : asm6809 source.asm sortie.bin [liste.txt]
 * Sortie : une image de BANKS x 4 Kio, chaque banque vue de $F000 à $FFFF, remplie de $FF. Directives :
 *   NOM EQU expr | ORG expr | BANK n | SETDP expr | FCB/FDB listes | FCC "texte",expr... | RMB n (avance, sans écrire) | INCLUDE "fichier"
 * Expressions : $hex, %bin, décimal, 'c, *, + - * / & | ^ << >> ~ ( ). « ; » ou « * » en première colonne : commentaire.
 * Étiquette locale : commence par un point, attachée à la dernière étiquette ordinaire. < et > forcent 8 et 16 bits.
 * Une référence en avant prend toujours la forme longue ; hors de la page SETDP aussi. */
#include <ctype.h>
#include <stdarg.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

enum { BANKS = 2, BSIZE = 0x1000, BASE = 0xF000, SYMS = 8192, NAME = 64 };
typedef struct { char name[NAME]; int val, pass; } sym_t;
static sym_t syms[SYMS];
static uint8_t out[BANKS][BSIZE], used[BANKS][BSIZE];
static int nsyms, pass, pc, bank, dp, errors, line, start;
static const char *path, *p;                                  /* position dans la ligne */
static char scope[NAME];
static bool fwd;                                              /* l'expression contient une référence en avant */
static uint8_t code[1024];
static int ncode;
static FILE *list;

static void err(const char *f, ...)
{
    va_list v;
    if (pass == 1 && *f != '!') return;
    va_start(v, f);
    fprintf(stderr, "%s:%d : ", path, line);
    vfprintf(stderr, *f == '!' ? f + 1 : f, v);
    fputc('\n', stderr);
    va_end(v);
    errors++;
}
static void b(int v) { if (ncode < (int)sizeof code) code[ncode++] = (uint8_t)v; }
static void w(int v) { b(v >> 8); b(v); }
static void skip(void) { while (*p == ' ' || *p == '\t') p++; }
static bool ident(int c) { return isalnum(c) || c == '_' || c == '.' || c == '$'; }

static sym_t *find(const char *n)
{
    for (int i = 0; i < nsyms; i++) if (!strcmp(syms[i].name, n)) return &syms[i];
    if (nsyms == SYMS) { fprintf(stderr, "Trop de symboles\n"); exit(1); }
    snprintf(syms[nsyms].name, NAME, "%s", n);
    return &syms[nsyms++];
}
static void word(char *d)                                     /* nom, complété s'il est local */
{
    size_t n = 0;
    if (*p == '.') n = (size_t)snprintf(d, NAME, "%.30s", scope);
    while (ident((unsigned char)*p)) { if (n < NAME - 1) d[n++] = *p; p++; }
    d[n] = 0;
}
static void define(const char *n, int v)
{
    sym_t *s = find(n);
    if (s->pass == pass) err("!%s : déjà défini", n);
    else if (pass == 2 && s->val != v) err("%s : change entre les passes ($%X, $%X)", n, s->val & 0xFFFF, v & 0xFFFF);
    s->val = v; s->pass = pass;
}

static int expr(int level);
static int atom(void)
{
    char *e; int v;
    skip();
    if (*p == '(') { p++; v = expr(0); skip(); if (*p == ')') p++; else err("parenthèse attendue"); return v; }
    if (*p == '-') { p++; return -atom(); }
    if (*p == '~') { p++; return ~atom(); }
    if (*p == '*') { p++; return start; }
    if (*p == '\'' && p[1]) { v = (unsigned char)p[1]; p += 2; if (*p == '\'') p++; return v; }
    if (*p == '$') { v = (int)strtol(p + 1, &e, 16); if (e == p + 1) err("nombre attendu"); p = e; return v; }
    if (*p == '%') { v = (int)strtol(p + 1, &e, 2); if (e == p + 1) err("nombre attendu"); p = e; return v; }
    if (isdigit((unsigned char)*p)) { v = (int)strtol(p, &e, 10); p = e; return v; }
    if (isalpha((unsigned char)*p) || *p == '_' || *p == '.') {
        char n[NAME]; word(n);
        sym_t *s = find(n);
        if (!s->pass) { fwd = true; err("%s : non défini", n); return 0; }
        if (s->pass < pass) fwd = true;                       /* pas encore vu dans cette passe : forme longue, comme en passe 1 */
        return s->val;
    }
    err("expression attendue devant « %s »", p);
    return 0;
}
static int expr(int level)                                    /* | ^ & puis << >> puis + - puis * / */
{
    if (level == 6) return atom();
    int v = expr(level + 1);
    for (;;) {
        skip();
        char c = *p;
        if (level == 0 && c == '|') { p++; v |= expr(1); }
        else if (level == 1 && c == '^') { p++; v ^= expr(2); }
        else if (level == 2 && c == '&') { p++; v &= expr(3); }
        else if (level == 3 && (c == '<' || c == '>') && p[1] == c) { p += 2; int n = expr(4); v = c == '<' ? v << (n & 15) : v >> (n & 15); }
        else if (level == 4 && (c == '+' || c == '-')) { p++; int n = expr(5); v += c == '+' ? n : -n; }
        else if (level == 5 && (c == '*' || c == '/')) { p++; int n = expr(6); if (c == '*') v *= n; else if (n) v /= n; else err("division par zéro"); }
        else return v;
    }
}
static int value(void) { fwd = false; return expr(0); }
static int byte(void) { int v = value(); if (v < -128 || v > 255) err("$%X ne tient pas sur 8 bits", v & 0xFFFF); return v & 0xFF; }

/* mode : I sans opérande, R branchement, L long, 8 ou 6 accumulateur, M mémoire seule, X LEA, T transfert, P pile, C immédiat seul */
typedef struct { const char *n; char mode; int op; } op_t;
static const op_t ops[] = {
    {"NOP",'I',0x12},{"SYNC",'I',0x13},{"DAA",'I',0x19},{"SEX",'I',0x1D},{"RTS",'I',0x39},{"ABX",'I',0x3A},{"RTI",'I',0x3B},{"MUL",'I',0x3D},
    {"SWI",'I',0x3F},{"SWI2",'I',0x103F},{"SWI3",'I',0x113F},{"ORCC",'C',0x1A},{"ANDCC",'C',0x1C},{"CWAI",'C',0x3C},{"EXG",'T',0x1E},{"TFR",'T',0x1F},
    {"LEAX",'X',0x30},{"LEAY",'X',0x31},{"LEAS",'X',0x32},{"LEAU",'X',0x33},{"PSHS",'P',0x34},{"PULS",'P',0x35},{"PSHU",'P',0x36},{"PULU",'P',0x37},
    {"BRA",'R',0x20},{"BRN",'R',0x21},{"BHI",'R',0x22},{"BLS",'R',0x23},{"BCC",'R',0x24},{"BHS",'R',0x24},{"BCS",'R',0x25},{"BLO",'R',0x25},{"BNE",'R',0x26},
    {"BEQ",'R',0x27},{"BVC",'R',0x28},{"BVS",'R',0x29},{"BPL",'R',0x2A},{"BMI",'R',0x2B},{"BGE",'R',0x2C},{"BLT",'R',0x2D},{"BGT",'R',0x2E},{"BLE",'R',0x2F},
    {"BSR",'R',0x8D},{"LBRA",'L',0x16},{"LBSR",'L',0x17},
    {"NEG",'M',0x00},{"COM",'M',0x03},{"LSR",'M',0x04},{"ROR",'M',0x06},{"ASR",'M',0x07},{"ASL",'M',0x08},{"LSL",'M',0x08},{"ROL",'M',0x09},{"DEC",'M',0x0A},
    {"INC",'M',0x0C},{"TST",'M',0x0D},{"JMP",'M',0x0E},{"CLR",'M',0x0F},
    {"SUBA",'8',0x80},{"CMPA",'8',0x81},{"SBCA",'8',0x82},{"ANDA",'8',0x84},{"BITA",'8',0x85},{"LDA",'8',0x86},{"STA",'S',0x87},{"EORA",'8',0x88},{"ADCA",'8',0x89},
    {"ORA",'8',0x8A},{"ADDA",'8',0x8B},{"SUBB",'8',0xC0},{"CMPB",'8',0xC1},{"SBCB",'8',0xC2},{"ANDB",'8',0xC4},{"BITB",'8',0xC5},{"LDB",'8',0xC6},{"STB",'S',0xC7},
    {"EORB",'8',0xC8},{"ADCB",'8',0xC9},{"ORB",'8',0xCA},{"ADDB",'8',0xCB},
    {"SUBD",'6',0x83},{"CMPX",'6',0x8C},{"LDX",'6',0x8E},{"STX",'S',0x8F},{"ADDD",'6',0xC3},{"LDD",'6',0xCC},{"STD",'S',0xCD},{"LDU",'6',0xCE},{"STU",'S',0xCF},
    {"CMPD",'6',0x1083},{"CMPY",'6',0x108C},{"LDY",'6',0x108E},{"STY",'S',0x108F},{"LDS",'6',0x10CE},{"STS",'S',0x10CF},{"CMPU",'6',0x1183},{"CMPS",'6',0x118C},
    {"JSR",'S',0x8D},{NULL, 0, 0}};
static void opcode(int o) { if (o > 0xFF) b(o >> 8); b(o); }

static int reg(void)                                          /* numéro de TFR, ou -1 */
{
    static const char *const names[] = {"D","X","Y","U","S","PC","","","A","B","CC","DP"};
    char n[NAME]; size_t k = 0;
    skip();
    while (isalpha((unsigned char)p[k]) && k < 4) { n[k] = (char)toupper((unsigned char)p[k]); k++; }
    n[k] = 0;
    for (int i = 0; i < 12; i++) if (*n && !strcmp(n, names[i])) { p += k; return i; }
    return -1;
}
static int index_reg(void) { int r = reg(); if (r < 1 || r > 4) { err("registre d'index attendu"); return 0; } return (r - 1) << 5; }

static void indexed(bool ind)                                 /* après l'éventuel [ ; p est sur l'opérande */
{
    int i = ind ? 0x10 : 0, force = 0;
    skip();
    const char *q = p;
    int r = *p == ',' ? -2 : reg();
    skip();
    if (r != -2 && *p != ',') { p = q; r = -1; }
    if (r == 8 || r == 9 || r == 0) {                         /* A,X  B,X  D,X */
        p++; b(0x80 | i | index_reg() | (r == 8 ? 6 : r == 9 ? 5 : 11));
        return;
    }
    if (r == -2) {
        p++; skip();
        int dec = 0;
        while (*p == '-') { p++; dec++; }
        int x = index_reg();
        if (dec) { if (ind && dec == 1) err(",-R interdit en indirect"); b(0x80 | i | x | (dec == 2 ? 3 : 2)); return; }
        int inc = 0;
        while (*p == '+') { p++; inc++; }
        if (inc) { if (ind && inc == 1) err(",R+ interdit en indirect"); b(0x80 | i | x | (inc == 2 ? 1 : 0)); return; }
        b(0x84 | i | x);
        return;
    }
    p = q;
    if (*p == '<') { force = 8; p++; } else if (*p == '>') { force = 16; p++; }
    int v = value(); bool f = fwd;
    skip();
    if (*p != ',') { if (ind) { b(0x9F); w(v); } else err("index attendu"); return; }
    p++; skip();
    if (toupper((unsigned char)p[0]) == 'P' && toupper((unsigned char)p[1]) == 'C') {     /* n,PCR */
        p += 2; if (toupper((unsigned char)*p) == 'R') p++;
        int d = v - (start + ncode + 2);
        if (force == 8 || (!force && !f && d >= -128 && d <= 127)) { if (d < -128 || d > 127) err("hors de portée"); b(0x8C | i); b(d); }
        else { b(0x8D | i); w(v - (start + ncode + 2)); }
        return;
    }
    int x = index_reg();
    if (v > 0x7FFF) v -= 0x10000;
    if (!force && !f && !v) b(0x84 | i | x);
    else if (!force && !f && !ind && v >= -16 && v <= 15) b(x | (v & 0x1F));
    else if (force == 8 || (!force && !f && v >= -128 && v <= 127)) { if (v < -128 || v > 127) err("ne tient pas sur 8 bits"); b(0x88 | i | x); b(v); }
    else { b(0x89 | i | x); w(v); }
}
static bool has_index(void)                                   /* une virgule hors parenthèses ; 'c compte pour une valeur */
{
    int depth = 0;
    for (const char *q = p; *q && *q != ';'; q++) {
        if (*q == '\'' && q[1]) { q++; if (q[1] == '\'') q++; }
        else if (*q == '(') depth++;
        else if (*q == ')') depth--;
        else if (*q == ',' && !depth) return true;
    }
    return false;
}
static void memory(int direct, int idx, int ext)
{
    skip();
    if (*p == '[') { p++; opcode(idx); indexed(true); skip(); if (*p == ']') p++; else err("] attendu"); return; }
    if (has_index()) { opcode(idx); indexed(false); return; }
    int force = 0;
    if (*p == '<') { force = 8; p++; } else if (*p == '>') { force = 16; p++; }
    int v = value();
    if (force == 8 || (!force && !fwd && ((v >> 8) & 0xFF) == dp)) {
        if (((v >> 8) & 0xFF) != dp && (v & 0xFF00)) err("$%X hors de la page directe", v & 0xFFFF);
        opcode(direct); b(v);
    } else { opcode(ext); w(v); }
}

static void instruction(const char *n)
{
    size_t k = strlen(n);
    if (k == 4 && (n[3] == 'A' || n[3] == 'B'))               /* NEGA... */
        for (const op_t *o = ops; o->n; o++) if (o->mode == 'M' && o->op != 0x0E && strlen(o->n) == 3 && !strncmp(o->n, n, 3)) { b((n[3] == 'A' ? 0x40 : 0x50) | o->op); return; }
    const op_t *o = ops;
    while (o->n && strcmp(o->n, n)) o++;
    if (!o->n && *n == 'L') { o = ops; while (o->n && (o->mode != 'R' || strcmp(o->n, n + 1))) o++; if (o->n) { opcode(0x1000 | o->op); int v = value(); w(v - (start + 4)); return; } }
    if (!o->n) { err("!%s : instruction inconnue", n); return; }
    skip();
    switch (o->mode) {
    case 'I': opcode(o->op); break;
    case 'C': opcode(o->op); if (*p == '#') p++; else err("# attendu"); b(byte()); break;
    case 'T': { opcode(o->op); int r = reg(); skip(); if (*p == ',') p++; int s = reg(); if (r < 0 || s < 0 || (r ^ s) & 8) err("registres incompatibles"); b((r & 15) << 4 | (s & 15)); break; }
    case 'P': {
        static const int bits[] = {6, 0x10, 0x20, 0x40, 0x40, 0x80, 0, 0, 2, 4, 1, 8};
        int m = 0;
        opcode(o->op);
        if (*p == '#') { p++; b(byte()); break; }
        do { if (*p == ',') p++; int r = reg(); if (r < 0) { err("registre attendu"); break; } if (r == (o->op < 0x36 ? 4 : 3)) err("pile sur elle-même"); m |= bits[r]; skip(); } while (*p == ',');
        b(m); break; }
    case 'X': opcode(o->op); if (*p == '[') { p++; indexed(true); skip(); if (*p == ']') p++; else err("] attendu"); } else indexed(false); break;
    case 'R': { int d = value() - (start + 2); if (d < -128 || d > 127) err("branchement hors de portée (%d)", d); opcode(o->op); b(d); break; }
    case 'L': { int v = value(); opcode(o->op); w(v - (start + 3)); break; }
    case 'M': memory(o->op, 0x60 | o->op, 0x70 | o->op); break;
    default:
        if (*p == '#') { p++; if (o->mode == 'S') err("immédiat interdit"); opcode(o->op); if (o->mode == '6') w(value()); else b(byte()); }
        else memory(o->op + 0x10, o->op + 0x20, o->op + 0x30);
    }
}

static void assemble(const char *name, int depth);
static void one(char *s, int depth)
{
    char label[NAME] = "", n[NAME]; size_t k = 0;
    ncode = 0; start = pc; p = s;
    if (*s == '*' || *s == ';' || !*s) return;
    if (!isspace((unsigned char)*s)) { bool local = *p == '.'; word(label); if (*p == ':') p++; if (!*label) { err("!étiquette attendue"); return; } if (!local) snprintf(scope, sizeof scope, "%s", label); }
    skip();
    while (isalnum((unsigned char)*p) && k < NAME - 1) n[k++] = (char)toupper((unsigned char)*p++);
    n[k] = 0;
    if (!strcmp(n, "EQU")) { define(label, value()); goto end; }
    if (!strcmp(n, "ORG")) { pc = start = value(); if (*label) define(label, pc); goto end; }
    if (*label) define(label, pc);
    if (!*n) goto end;
    if (!strcmp(n, "BANK")) { bank = value(); if (bank < 0 || bank >= BANKS) { err("!banque inconnue"); bank = 0; } }
    else if (!strcmp(n, "SETDP")) dp = value() & 0xFF;
    else if (!strcmp(n, "RMB")) pc += value();
    else if (!strcmp(n, "FCB") || !strcmp(n, "FCC") || !strcmp(n, "FDB")) {
        do {
            if (*p == ',') p++;
            skip();
            if (*p == '"') { for (p++; *p && *p != '"'; p++) b((unsigned char)*p); if (*p) p++; }
            else if (n[1] == 'D') w(value());
            else b(byte());
            skip();
        } while (*p == ',');
    } else if (!strcmp(n, "INCLUDE")) {
        char f[256]; size_t j = 0;
        skip(); if (*p == '"') p++;
        const char *slash = strrchr(path, '/');
        if (slash) j = (size_t)snprintf(f, sizeof f, "%.*s", (int)(slash - path + 1), path);
        while (*p && *p != '"' && j < sizeof f - 1) f[j++] = *p++;
        f[j] = 0;
        assemble(f, depth + 1);
        return;
    } else instruction(n);
end:
    skip();
    if (*p == '"') p++;
    if (*p && *p != ';' ) err("« %s » en trop", p);
    for (int i = 0; i < ncode; i++) {
        int a = start + i - BASE;
        if (pass != 2) break;
        if (a < 0 || a >= BSIZE) { err("$%X hors de la ROM", start + i); break; }
        if (used[bank][a]) { err("$%X déjà occupé (banque %d)", start + i, bank); break; }
        used[bank][a] = 1; out[bank][a] = code[i];
    }
    if (list && pass == 2) { fprintf(list, "%d:%04X ", bank, start & 0xFFFF); for (int i = 0; i < 5; i++) if (i < ncode) fprintf(list, "%02X", code[i]); else fputs("  ", list); fprintf(list, " %s\n", s); }
    pc += ncode;
}
static void assemble(const char *name, int depth)
{
    char s[512]; const char *opath = path; int oline = line;
    FILE *f = depth < 8 ? fopen(name, "r") : NULL;
    if (!f) { fprintf(stderr, "%s : illisible\n", name); errors++; return; }
    path = name; line = 0;
    while (fgets(s, sizeof s, f)) { line++; s[strcspn(s, "\r\n")] = 0; one(s, depth); }
    fclose(f);
    path = opath; line = oline;
}

int main(int argc, char **argv)
{
    if (argc < 3) { fprintf(stderr, "asm6809 source.asm sortie.bin [liste.txt]\n"); return 2; }
    memset(out, 0xFF, sizeof out);
    path = argv[1];
    if (argc > 3 && !(list = fopen(argv[3], "w"))) { perror(argv[3]); return 1; }
    for (pass = 1; pass <= 2 && !errors; pass++) { pc = BASE; bank = dp = 0; *scope = 0; assemble(argv[1], 0); }
    if (list) fclose(list);
    if (errors) { fprintf(stderr, "%d erreur(s)\n", errors); return 1; }
    FILE *f = fopen(argv[2], "wb");
    if (!f || fwrite(out, 1, sizeof out, f) != sizeof out || fclose(f)) { perror(argv[2]); return 1; }
    for (int k = 0; k < BANKS; k++) { int n = 0; for (int i = 0x100; i < BSIZE; i++) n += !used[k][i]; printf("banque %d : %d octets libres\n", k, n); }
    return 0;
}
