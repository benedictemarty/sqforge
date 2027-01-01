/* SPDX-License-Identifier: EUPL-1.2 */
/* Motorola 6809, cadencé à l'instruction. */
#ifndef PHOSQUALE_M6809_H
#define PHOSQUALE_M6809_H
#include <stdbool.h>
#include <stdint.h>

enum { CC_C = 1, CC_V = 2, CC_Z = 4, CC_N = 8, CC_I = 16, CC_H = 32, CC_F = 64, CC_E = 128 };

typedef struct {
    uint8_t (*rd)(void *ud, uint16_t a);
    void (*wr)(void *ud, uint16_t a, uint8_t v);
    void *ud;
    uint16_t x, y, u, s, pc;
    uint8_t a, b, dp, cc;
    bool irq, firq, nmi, nmi_armed;        /* irq, firq : niveaux ; nmi : front mémorisé */
    uint8_t wait;                          /* 0, WAIT_SYNC ou WAIT_CWAI */
    uint32_t illegal;                      /* nombre d'octets de code sans instruction connue */
    int cyc;
} m6809_t;

void m6809_reset(m6809_t *c);
int m6809_step(m6809_t *c);                /* une instruction ou une interruption ; rend ses cycles */
#endif
