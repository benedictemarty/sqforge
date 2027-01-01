/* SPDX-License-Identifier: EUPL-1.2 */
/* Cassette : signal WAV démodulé (1 300 Hz = 1, 2 100 Hz = 0, 1 200 bauds) et enregistrement. */
#ifndef PHOSQUALE_TAPE_H
#define PHOSQUALE_TAPE_H
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#define REC_RATE 22050
enum { TAPE_ONE = 1, TAPE_CARRIER = 2 };

typedef struct { uint8_t *state; uint32_t len, rate; } tape_t;             /* un octet TAPE_* par échantillon */
typedef struct { int16_t *data; size_t len, cap; double phase; bool failed; } tape_rec_t;

bool tape_demod(tape_t *t, const float *s, uint32_t len, uint32_t rate);   /* remplace le contenu de t */
bool tape_load(tape_t *t, const char *path);                               /* WAV PCM, 8 ou 16 bits */
void tape_free(tape_t *t);
void rec_add(tape_rec_t *r, int freq);                                     /* un échantillon ; 0 : silence */
bool rec_save(const tape_rec_t *r, const char *path);
#endif
