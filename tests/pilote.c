/* SPDX-License-Identifier: EUPL-1.2 */
/* Essais : fait tourner un programme dans le cœur de Phosquale, touches tenues comprises.
 * pilote libre|MONITEUR.bin c|t|d FICHIER ORDRE... ; ordres : N (images), +T ou -T (touche g d h b e), s:F.ppm (écran), m:ADR (affiche l'octet), k:TEXTE (tape), a:N (N images, registres de son 0 à 10 relevés au milieu de chacune, loin des écritures),
 * d:F (disquette F au lecteur 0), v (lecteur 0 vide), p (disquette protégée), r (redémarre), o:F (garde la disquette dans F) */
#include "squale.h"
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

int main(int n, char **v)
{
    static const struct { char c; int r, b; } t[] = {{'g', 5, 7}, {'d', 6, 7}, {'h', 0, 7}, {'b', 7, 7}, {'e', 4, 4}};
    squale_t *m = calloc(1, sizeof *m);
    if (!m || n < 4) return 2;
    squale_init(m);
    if (!strcmp(v[1], "libre")) squale_open_rom(m);
    else if (!squale_load_rom(m, v[1])) return 2;
    squale_reset(m);
    if (!(*v[2] == 'c' ? squale_load_cart(m, v[3]) : *v[2] == 't' ? squale_load_tape(m, v[3]) : squale_load_disk(m, 0, v[3]))) { puts("support illisible"); return 1; }
    for (int i = 4; i < n; i++) {
        const char *o = v[i];
        if (*o == '+' || *o == '-') { for (size_t k = 0; k < sizeof t / sizeof *t; k++) if (t[k].c == o[1]) key_set(m, t[k].r, t[k].b, *o == '+'); squale_inputs(m); }
        else if (*o == 's') { if (!squale_screenshot(m, o + 2)) return 1; }
        else if (*o == 'm') printf("%d\n", squale_peek(m, (uint16_t)strtol(o + 2, NULL, 16)));
        else if (*o == 'a') for (int k = atoi(o + 2); k > 0; k--) { squale_frame(m); while (m->frame_pos < FRAME_CYCLES / 2) squale_step(m); m->audio_len = 0; for (int r = 0; r < 11; r++) printf("%d\n", m->ay.reg[r]); }
        else if (*o == 'd') { if (!squale_load_disk(m, 0, o + 2)) return 1; }
        else if (*o == 'v') { disk_free(m->fdc.disk[0]); m->fdc.disk[0] = NULL; }
        else if (*o == 'p') m->fdc.disk[0]->protect = true;
        else if (*o == 'r') squale_reset(m);
        else if (*o == 'o') { if (!disk_save(m->fdc.disk[0], o + 2)) return 1; }
        else if (*o == 'k') { if (!squale_type(m, o + 2)) return 1; }
        else for (int k = atoi(o); k > 0; k--) { type_tick(m); squale_frame(m); m->audio_len = 0; }
    }
    squale_free(m);
    return 0;
}
