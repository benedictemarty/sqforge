/* SPDX-License-Identifier: EUPL-1.2 */
/* La machine de l'atelier : le cœur de Phosquale, avec de quoi arrêter, avancer et regarder un programme. « make machine » en fait web/coeur.js et web/coeur.wasm.
 * L'adresse d'une ligne : en assembleur et en C, sa première instruction ; en BASIC, la ligne traduite, que « goline » de SQLBasic reçoit dans X avant de l'exécuter. */
#include "debug.h"
#include <emscripten.h>
#include <stdlib.h>
#include <string.h>
#define EXPORTE EMSCRIPTEN_KEEPALIVE

enum { LIBRE, INSTRUCTION, LIGNE, LIGNE_ENTIERE, SORTIE };        /* avance demandée ; LIGNE_ENTIERE : sans entrer dans les sous-programmes */
enum { RIEN, PAS, POINT, ECRITURE, INCONNU, DEMANDE };            /* raison d'un arrêt */
enum { D_LIGNE = 1, D_POINT = 2, D_ECRITURE = 4 };                /* drapeaux d'une adresse */

static squale_t *m;
static uint8_t points[65536 * 4], copie[65536], drapeaux[65536];
static int mode, raison, entree, pause_entree;
static bool actif, repart, milieu, saute, demande, retour;        /* actif : le programme a commencé ; repart : quitte l'adresse où il s'était arrêté */
static uint16_t suite, pile, pile0, touchee, goline, curl, csp;   /* saute : attend la fin du sous-programme, en « suite » avec la pile à « pile » */
static int profondeur0;
static uint32_t inconnus;
static void (*ecrit)(void *ud, uint16_t a, uint8_t v);

static uint8_t lis(const void *ud, uint16_t a) { return squale_peek(ud, a); }
static uint16_t mot(uint16_t a) { return (uint16_t)(squale_peek(m, a) << 8 | squale_peek(m, (uint16_t)(a + 1))); }
static void surveille(void *ud, uint16_t a, uint8_t v)
{
    if (actif && drapeaux[a] & D_ECRITURE && squale_peek(m, a) != v && raison != ECRITURE) { raison = ECRITURE; touchee = a; }
    ecrit(ud, a, v);
}

EXPORTE bool md_debut(void)
{
    if (m) return true;
    if (!(m = calloc(1, sizeof *m))) return false;
    squale_init(m);
    squale_open_rom(m);
    return true;
}
static void repart_de_zero(int depart, int arret_au_depart)
{
    memset(m->key, 0, sizeof m->key);
    m->mods = 0;
    squale_reset(m);
    if (m->cpu.wr != surveille) { ecrit = m->cpu.wr; m->cpu.wr = surveille; }
    m->frame_pos = 0;
    mode = LIBRE; raison = RIEN; entree = depart; pause_entree = arret_au_depart;
    actif = repart = milieu = saute = demande = retour = false;
}
/* genre : c cartouche, t cassette, d disquette ; depart : adresse où le programme commence */
EXPORTE bool md_charge(int genre, const char *chemin, int depart, int arret_au_depart)
{
    squale_remove_cart(m);
    squale_remove_tape(m);
    disk_free(m->fdc.disk[0]);
    m->fdc.disk[0] = NULL;
    if (!(genre == 'c' ? squale_load_cart(m, chemin) : genre == 't' ? squale_load_tape(m, chemin) : squale_load_disk(m, 0, chemin))) return false;
    repart_de_zero(depart, arret_au_depart);
    return true;
}
/* la disquette reste telle que le programme l'a laissée */
EXPORTE void md_redemarre(int depart, int arret_au_depart) { repart_de_zero(depart, arret_au_depart); }
EXPORTE void md_tape(const char *t) { squale_type(m, t); }

/* ---------- lignes, points d'arrêt ---------- */
EXPORTE void md_oublie(int quoi) { for (int i = 0; i < 65536; i++) drapeaux[i] &= (uint8_t)~quoi; }
EXPORTE void md_marque(int a, int quoi) { drapeaux[a & 0xFFFF] |= (uint8_t)quoi; }
EXPORTE void md_basic(int g, int l, int p) { goline = (uint16_t)g; curl = (uint16_t)l; csp = (uint16_t)p; }     /* 0 : pas de BASIC */

/* sous-programmes BASIC en cours : cadres GOSUB, CALL et sauvegardes de LOCAL dans la pile de contrôle */
static int profondeur(void)
{
    static const uint8_t taille[] = {0, 17, 5, 7, 10, 5};
    int n = 0;
    for (uint16_t a = mot(csp), k = 0; k < 200; k++) {
        uint8_t t = squale_peek(m, a);
        if (!t || t >= sizeof taille) break;
        n += t == 2 || t == 3;
        a = (uint16_t)(a + taille[t]);
    }
    return n;
}

static bool appelle(uint16_t pc)
{
    uint8_t o = squale_peek(m, pc), p = squale_peek(m, (uint16_t)(pc + 1));
    return o == 0x8D || o == 0x17 || o == 0x9D || o == 0xAD || o == 0xBD || o == 0x3F || ((o == 0x10 || o == 0x11) && p == 0x3F);
}
static bool rend(uint16_t pc)
{
    uint8_t o = squale_peek(m, pc);
    return o == 0x39 || o == 0x3B || (o == 0x35 && squale_peek(m, (uint16_t)(pc + 1)) & 0x80);
}

static void repars(int nouveau)
{
    mode = nouveau; raison = RIEN; repart = true; saute = retour = demande = false;
    pile0 = m->cpu.s;
    if (goline) profondeur0 = profondeur();
    inconnus = m->cpu.illegal;
}
EXPORTE void md_repars(int nouveau) { repars(nouveau); }
EXPORTE void md_arrete(void) { demande = true; }

/* faut-il s'arrêter avant l'instruction qui vient ? */
static int arret(void)
{
    const m6809_t *c = &m->cpu;
    if (!actif) {
        if (c->pc != entree) return demande ? DEMANDE : RIEN;
        actif = true;
        repars(pause_entree ? LIGNE : LIBRE);
        repart = false;
    }
    if (raison == ECRITURE) return ECRITURE;
    if (demande) return DEMANDE;
    if (c->illegal != inconnus) return INCONNU;
    if (repart) return RIEN;
    uint16_t a = goline ? c->x : c->pc;
    bool debut = !goline || c->pc == goline;
    if (debut && drapeaux[a] & D_POINT) return POINT;
    if (mode == LIBRE || c->wait) return RIEN;
    if (goline && mode != INSTRUCTION) {
        if (!debut || !(drapeaux[a] & D_LIGNE)) return RIEN;
        int p = profondeur();
        return mode == LIGNE || (mode == LIGNE_ENTIERE ? p <= profondeur0 : p < profondeur0) ? PAS : RIEN;
    }
    if (saute) { if (c->pc != suite || c->s < pile) return RIEN; saute = false; }
    if (mode == INSTRUCTION || (mode == SORTIE && retour)) return PAS;
    return mode != SORTIE && drapeaux[a] & D_LIGNE ? PAS : RIEN;
}

static void avance(void)
{
    uint16_t pc = m->cpu.pc;
    bool r = mode == SORTIE && !goline && rend(pc);
    if (mode == LIGNE_ENTIERE && !goline && !saute && appelle(pc)) {
        char t[64];
        suite = (uint16_t)(pc + disasm6809(lis, m, pc, t));
        pile = m->cpu.s;
        saute = true;
    }
    squale_step(m);
    repart = false;
    if (r && m->cpu.s > pile0) retour = true;
}

/* Une image de la machine, ou jusqu'à un arrêt. Rend -raison - 1 si elle s'arrête, sinon le nombre d'échantillons de son, plus 65536 si la bande est lue. */
EXPORTE int md_image(void)
{
    if (!milieu) { m->audio_len = 0; type_tick(m); milieu = true; }
    while (m->frame_pos < FRAME_CYCLES) {
        int r = arret();
        if (r) { raison = r; demande = false; return -r - 1; }
        avance();
    }
    m->frame_pos -= FRAME_CYCLES;
    m->frames++;
    milieu = false;
    return (int)m->audio_len | (squale_tape_busy(m) ? 65536 : 0);
}

/* ---------- ce qu'on montre ---------- */
EXPORTE int16_t *md_son(void) { return m->audio; }
EXPORTE uint8_t *md_points(bool arrete)                           /* arrêtée, la machine montre aussi ce qu'elle vient de tracer */
{
    for (int i = 0; i < 65536; i++) { memcpy(points + i * 4, palette[(arrete ? m->gdp.vram : m->gdp.seen)[i] & 15], 3); points[i * 4 + 3] = 255; }
    return points;
}
EXPORTE uint8_t *md_memoire(void) { for (int i = 0; i < 65536; i++) copie[i] = squale_peek(m, (uint16_t)i); return copie; }
EXPORTE int md_registre(int i)
{
    const m6809_t *c = &m->cpu;
    const int v[] = {c->pc, c->a, c->b, c->x, c->y, c->u, c->s, c->dp, c->cc, touchee, actif, (int)m->frame_pos, goline && c->pc == goline ? c->x : goline ? mot(curl) : c->pc};
    return i >= 0 && i < (int)(sizeof v / sizeof *v) ? v[i] : 0;
}
EXPORTE const char *md_desassemble(int a) { static char t[72]; int n = disasm6809(lis, m, (uint16_t)a, t + 1); t[0] = (char)('0' + n); return t; }
EXPORTE int md_duree(void) { return (int)(1000000.0 * FRAME_CYCLES / CPU_HZ + 0.5); }

/* ---------- clavier ---------- */
EXPORTE int md_cherche(int car)                                   /* rangée * 16 + place, plus 256 s'il faut Shift ; -1 : absent */
{
    int r, b;
    bool s;
    return car > 0 && car < 128 && key_lookup((char)car, &r, &b, &s) ? r << 4 | b | (s ? 256 : 0) : -1;
}
EXPORTE void md_touche(int t, bool bas) { key_set(m, t >> 4 & 7, t & 7, bas); squale_inputs(m); }
EXPORTE void md_mods(int v) { m->mods = (uint8_t)v; squale_inputs(m); }
EXPORTE void md_manette(int i, int v) { m->joy[i & 1] = (uint8_t)v; squale_inputs(m); }
EXPORTE bool md_verrou(void) { return !(m->reg1 & 0x40); }
