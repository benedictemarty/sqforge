/* SPDX-License-Identifier: EUPL-1.2 */
/* Banc d'essai : exécute l'interpréteur sur un 6809 simulé, avec les points
 * d'entrée du moniteur du Squale (F106, F10C, F10F) ou de FLEX (vecteur
 * D3E5, CD0F, CD4E). L'entrée standard sert de clavier, la sortie standard d'écran.
 * -p N : place sur la disquette FLEX ; -f NOM TEXTE : fichier déjà présent.
 * -c : écrit sur stderr les cycles passés entre deux invites. */
#include "m6809.h"
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static uint8_t m[65536];
static int hi, protege = 0, pc;
static uint8_t rd(void *u, uint16_t a) { (void)u; return m[a]; }
static void wr(void *u, uint16_t a, uint8_t v) {
    (void)u;
    if (a >= 0x100 && a < hi && protege) {
        fprintf(stderr, "\nécriture dans le code en %04X, PC=%04X\n", a, pc); exit(3);
    }
    m[a] = v;
}
static void rts(m6809_t *c) { c->pc = m[c->s] << 8 | m[(uint16_t)(c->s + 1)]; c->s += 2; }

/* fichiers de FLEX, gardés en mémoire ; place : octets libres sur la disquette */
static struct { char nom[12]; uint8_t *d; int n, protege, direct; } fic[16];
static long place = 1000000;
static int cherche(const uint8_t *nom) {
    for (int i = 0; i < 16; i++) if (fic[i].nom[0] && !memcmp(fic[i].nom, nom, 11)) return i;
    return -1;
}
static struct { int fcb, i, ecrit, pos, sec, sale; } ouv[16];      /* fichiers ouverts, par adresse de FCB */
static void aband(const char *t) { fflush(stdout); fprintf(stderr, "\n%s\n", t); exit(3); }
static int reste(void) { for (int k = 0; k < 16; k++) if (ouv[k].fcb) return 1; return 0; }
/* réécrit sur la disquette le secteur modifié du FCB */
static void vide(int o) {
    if (ouv[o].sale) memcpy(fic[ouv[o].i].d + 252 * (ouv[o].sec - 1), m + ouv[o].fcb + 68, 252);
    ouv[o].sale = 0;
}
static int fms(m6809_t *c) {            /* rend le code d'erreur, 0 si tout va bien */
    uint8_t *f = m + c->x; int i = cherche(f + 4), fn = f[0], o = -1, l = -1, pris = 0;
    for (int k = 0; k < 16; k++) {
        if (ouv[k].fcb == c->x) o = k;
        else if (ouv[k].fcb && ouv[k].i == i) pris = 1;
        if (!ouv[k].fcb) l = k;
    }
    if (fn && fn != 4 && fn < 17 && o >= 0) aband("FCB déjà ouvert");
    if (fn && fn != 4 && fn < 17 && i >= 0 && pris) aband("fichier ouvert deux fois");
    switch (fn) {
    case 0:
        if (o < 0) return 18;
        i = ouv[o].i;
        if (ouv[o].ecrit == 3) {        /* agrandissement : dernier octet réécrit, FCB déclaré en écriture */
            if (f[2] != 2 || f[34] != 255 || ouv[o].sec * 252 != fic[i].n || c->a != f[319]) aband("agrandissement incorrect");
            vide(o); ouv[o].ecrit = 2; f[34] = 0; return 0;
        }
        if (!ouv[o].ecrit) { if (ouv[o].pos >= fic[i].n) return 8; c->a = fic[i].d[ouv[o].pos++]; return 0; }
        if (place <= 0) return 7;
        if ((f[23] || fic[i].direct) && f[59] != 0xFF) aband("espaces compressés dans un fichier direct");
        if (fic[i].n >= 199999) aband("fichier trop long pour le banc");
        place--; fic[i].d[fic[i].n++] = c->a; return 0;
    case 1: case 2: case 3:
        if (fn != 2 && i < 0) return 4;
        if (fn == 2) {
            if (i >= 0) return 3;
            for (i = 0; fic[i].nom[0]; i++) if (i == 15) return 5;
            memcpy(fic[i].nom, f + 4, 11); fic[i].d = calloc(1, 200000); fic[i].n = fic[i].protege = fic[i].direct = 0;
        }
        if (f[3] == 0xFF) f[3] = 0;
        ouv[l].fcb = c->x; ouv[l].i = i; ouv[l].ecrit = fn == 1 ? 0 : fn; ouv[l].pos = ouv[l].sec = ouv[l].sale = 0; f[0] = 0;
        f[2] = fn; f[23] = fic[i].direct; { int s = (fic[i].n + 251) / 252 + 2 * fic[i].direct; f[21] = s >> 8; f[22] = s; } f[59] = 0; return 0;
    case 4: if (o < 0) aband("fermeture d'un FCB non ouvert");
        vide(o); i = ouv[o].i; if (ouv[o].ecrit == 2 && f[23]) { fic[i].direct = 1; fic[i].n = (fic[i].n + 251) / 252 * 252; }
        ouv[o].fcb = 0; return 0;
    case 21: {
        if (o < 0 || ouv[o].ecrit == 2) return 18;
        i = ouv[o].i; vide(o); int s = f[32] << 8 | f[33]; if (s < 1 || s * 252 > fic[i].n) return 24;
        ouv[o].sec = s; memset(f + 64, 0xEE, 4); memcpy(f + 68, fic[i].d + 252 * (s - 1), 252); return 0; }
    case 18:
        if (o < 0 || ouv[o].ecrit != 3) return 18;
        if (!ouv[o].sec || f[35] < 4) aband("PUT hors du secteur");
        f[64 + f[35]] = c->a; ouv[o].sale = 1; return 0;
    case 12:
        if (i < 0) return 4;
        if (fic[i].protege) return 12;
        place += fic[i].n; free(fic[i].d); memset(&fic[i], 0, sizeof fic[i]); memset(f + 4, 0, 11); return 0;
    case 13: if (i < 0) return 4; if (cherche(f + 53) >= 0) return 3; memcpy(fic[i].nom, f + 53, 11); return 0;
    }
    return 1;
}
static int getfil(uint8_t *f) {         /* [lecteur.]NOM[.EXT] ; 1 si incorrect */
    uint8_t *p = m + (m[0xCC14] << 8 | m[0xCC15]); int k = 0;
    memset(f + 4, 0, 11); f[3] = 0xFF;
    if (*p >= '0' && *p <= '3' && p[1] == '.') { f[3] = *p - '0'; p += 2; }
    if (*p < 'A' || *p > 'Z') return 1;
    for (; (*p >= 'A' && *p <= 'Z') || (*p >= '0' && *p <= '9') || *p == '_' || *p == '-'; p++) if (k < 8) f[4 + k++] = *p; else return 1;
    if (*p == '.') for (p++, k = 0; *p >= 'A' && *p <= 'Z'; p++) { if (k == 3) return 1; f[12 + k++] = *p; }
    return *p != 13;
}
static void z(m6809_t *c, int v) { c->cc = v ? c->cc | CC_Z : c->cc & ~CC_Z; }

int main(int n, char **v) {
    int flex = 0, cyc = 0; const char *f = NULL; long long max = 4000000000LL;
    for (int i = 1; i < n; i++) {
        if (!strcmp(v[i], "-x")) flex = 1;
        else if (!strcmp(v[i], "-c")) cyc = 1;
        else if (!strcmp(v[i], "-p")) place = atol(v[++i]);
        else if (!strcmp(v[i], "-f")) {         /* fichier déjà présent : NOM8EXT3 (complété par @) et contenu */
            static int k; char *q = v[++i]; for (int j = 0; j < 11; j++) fic[k].nom[j] = q[j] == '@' ? 0 : q[j];
            fic[k].protege = q[11] == 'P'; fic[k].d = calloc(1, 200000); fic[k].n = strlen(v[++i]); memcpy(fic[k].d, v[i], fic[k].n); k++;
        }
        else if (!strcmp(v[i], "-m")) max = atoll(v[++i]);
        else f = v[i];
    }
    FILE *h = f ? fopen(f, "rb") : NULL;
    if (!h) { fprintf(stderr, "usage : banc [-x] [-c] [-m cycles] image.bin\n"); return 2; }
    memset(m, 0xA5, sizeof m);
    hi = 0x100 + fread(m + 0x100, 1, 0xC000, h); fclose(h); protege = 1;
    m[0xCC2B] = 0xBF; m[0xCC2C] = 0xFF;
    m[0xD3E5] = 0xD4; m[0xD3E6] = 0;     /* FLEX : lecture sans écho */
    m6809_t c = {.rd = rd, .wr = wr};
    m6809_reset(&c);
    c.pc = 0x100; c.s = 0xED00; c.dp = 0; c.cc = 0x50;
    long long t = 0, t0 = 0; int nx = -2;
    int in = flex ? 0xD400 : 0xF106, tst = flex ? 0xCD4E : 0xF10C, out = flex ? 0xCD0F : 0xF10F;
    while (t < max) {
        if (c.pc == out) {
            if (c.a != 13) putchar(c.a); 
            rts(&c); t += 50; continue;
        }
        if (c.pc == tst) {              /* une touche n'arrive que si la machine attend, sauf Ctrl-C */
            static long long av; static int suite;
            if (nx == -2) nx = getchar();
            suite = t - av < 200 ? suite + 1 : 0; av = t;
            int k = nx == 3 || suite > 8;
            if (k && nx == EOF) { fflush(stdout); return 0; }
            if (k) suite = 0;
            z(&c, !k); rts(&c); t += 50; continue;
        }
        if (c.pc == in) {
            if (nx == -2) nx = getchar();
            c.a = nx == '\n' ? 13 : nx; nx = -2;
            if (c.a == 13 && cyc) { fprintf(stderr, "%lld\n", t - t0); t0 = t; }
            rts(&c); t += 50; continue;
        }
        if (flex && c.pc == 0xCD2D) { c.cc = getfil(m + c.x) ? c.cc | CC_C : c.cc & ~CC_C; rts(&c); continue; }
        if (flex && c.pc == 0xCD33) { if (!m[c.x + 12] && (c.a == 3 || c.a == 7)) memcpy(m + c.x + 12, c.a == 3 ? "BAS" : "DAT", 3); rts(&c); continue; }
        if (flex && c.pc == 0xD406) { int f_ecrit = m[c.x] != 0; int e = fms(&c); m[c.x + 1] = e; z(&c, !e); if (f_ecrit) c.a = 0xA5; c.b = 0x5A; rts(&c); t += 100; continue; }
        if (flex && c.pc == 0xCD4B) {           /* DOCMND : modèle d'un DOS qui exécute la ligne (LINBUF $C080) et revient par RTS */
            uint8_t nom[11]; memset(nom, 0, 11); int k = 0, bad = 0;
            uint8_t *p = m + 0xC080;
            if (p[0] >= '0' && p[0] <= '3' && p[1] == '.') p += 2;       /* lecteur n. */
            if (*p < 'A' || *p > 'Z') bad = 1;
            for (; (*p >= 'A' && *p <= 'Z') || (*p >= '0' && *p <= '9') || *p == '_' || *p == '-'; p++)
                if (k < 8) nom[k++] = *p; else { bad = 1; break; }
            if (*p == '.') for (p++, k = 8; *p >= 'A' && *p <= 'Z'; p++) { if (k == 11) { bad = 1; break; } nom[k++] = *p; }
            if (!nom[8]) memcpy(nom + 8, "CMD", 3);
            for (uint8_t *q = m + 0xC080; *q != 13; q++) putchar(*q);    /* trace de la commande passée au DOS */
            putchar('\n');
            int e = bad ? 21 : cherche(nom) >= 0 ? 0 : 4;               /* 21 WHAT?, 4 NOT THERE, 0 réussi */
            c.b = e; z(&c, !e); rts(&c); t += 100; continue;
        }
        if (c.pc == (flex ? 0xCD03 : 0xF100)) {
            if (reste()) aband("fichier resté ouvert");
            fflush(stdout); return 0; }
        if (m[c.pc] == 0x3F) {          /* SWI n du moniteur : trace les appels graphiques */
            int k = m[c.pc + 1]; printf("<SWI %02X", k);
            if (k == 0x24) printf(" %d", c.a);
            if (k >= 0x2A && k <= 0x2D)
                for (int i = 0; i < 4; i += 2) printf(" %d", (int16_t)(m[c.x + i] << 8 | m[c.x + i + 1]));
            printf(">"); c.pc += 2; continue;
        }
        /* $8000-$80FF : bac d'essai pour une routine machine appelée par USR */
        if ((c.pc >= hi || c.pc < 0x100) && !(c.pc >= 0x8000 && c.pc < 0x8100)) { fflush(stdout); fprintf(stderr, "\nPC perdu en %04X\n", c.pc); return 3; }
        pc = c.pc; t += m6809_step(&c);
        if (c.illegal) { fflush(stdout); fprintf(stderr, "\ncode illégal avant %04X\n", c.pc); return 3; }
    }
    fflush(stdout); fprintf(stderr, "\ntrop de cycles, PC=%04X\n", c.pc); return 4;
}
