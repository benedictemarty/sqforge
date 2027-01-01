/* SPDX-License-Identifier: EUPL-1.2 */
#include "tape.h"
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define PI 3.14159265358979323846
#define F_ONE 1300.0
#define F_ZERO 2100.0
#define BAUD 1200.0
#define MAX_WAV (512u << 20)

void tape_free(tape_t *t) { free(t->state); *t = (tape_t){0}; }

/* Énergie des deux fréquences sur une fenêtre glissante d'un bit. Le résultat a une demi-fenêtre de retard, sans conséquence. */
bool tape_demod(tape_t *t, const float *s, uint32_t len, uint32_t rate)
{
    uint32_t w = (uint32_t)lround(rate / BAUD), dcw = rate / 100;
    uint8_t *out = len ? malloc(len) : NULL;
    float *e = len ? malloc(len * sizeof *e) : NULL;
    float (*mix)[4] = calloc(w + 1, sizeof *mix);
    if (!out || !e || !mix || w < 3) { free(out); free(e); free(mix); return false; }
    const double k1 = 2 * PI * F_ONE / rate, k0 = 2 * PI * F_ZERO / rate;
    double sum[4] = {0}, dc = 0, top = 0;
    for (uint32_t i = 0; i < len; i++) {
        dc += (double)s[i] - (i >= dcw ? (double)s[i - dcw] : 0);
        double v = s[i] - dc / (i + 1 < dcw ? i + 1 : dcw);
        const double c[4] = {cos(k1 * i), sin(k1 * i), cos(k0 * i), sin(k0 * i)};
        float *m = mix[i % w];
        for (int j = 0; j < 4; j++) {
            float n = (float)(v * c[j]);
            sum[j] += (double)n - m[j];
            m[j] = n;
        }
        double one = sum[0] * sum[0] + sum[1] * sum[1], zero = sum[2] * sum[2] + sum[3] * sum[3];
        double a = sqrt(one > zero ? one : zero) / w;
        out[i] = one >= zero ? TAPE_ONE : 0;
        e[i] = (float)a;
        if (a > top) top = a;
    }
    /* porteuse : 10 % du niveau le plus fort pour l'annoncer, 5 % pour la perdre ; jamais sur un signal quasi nul */
    uint32_t on = 0, delay = rate / 100;     /* annoncée après 10 ms, pour ne pas lire les parasites du début comme un octet */
    for (uint32_t i = 0; i < len; i++) {
        on = top > 0.002 && e[i] > top * (on ? 0.05 : 0.1) ? on + 1 : 0;
        out[i] = on > delay ? out[i] | TAPE_CARRIER : TAPE_ONE;
    }
    free(e);
    free(mix);
    tape_free(t);
    *t = (tape_t){out, len, rate};
    return true;
}

static uint32_t le(const uint8_t *p, int n) { uint32_t v = 0; while (n--) v = v << 8 | p[n]; return v; }

bool tape_load(tape_t *t, const char *path)
{
    FILE *f = fopen(path, "rb");
    uint8_t h[12], c[8], fmt[16] = {0}, *d = NULL;
    uint32_t n = 0;
    bool ok = false;
    if (!f) return false;
    if (fread(h, 1, 12, f) == 12 && !memcmp(h, "RIFF", 4) && !memcmp(h + 8, "WAVE", 4))
        while (fread(c, 1, 8, f) == 8) {
            uint32_t size = le(c + 4, 4);
            if (!memcmp(c, "fmt ", 4) && size >= 16 && size < 1024) {
                if (fread(fmt, 1, 16, f) != 16 || fseek(f, (long)(size - 16 + (size & 1)), SEEK_CUR)) break;
            } else if (!memcmp(c, "data", 4)) {
                long at = ftell(f), end;
                if (at < 0 || fseek(f, 0, SEEK_END) || (end = ftell(f)) < at || fseek(f, at, SEEK_SET)) break;
                n = size < (uint64_t)(end - at) ? size : (uint32_t)(end - at);             /* taille fausse : jusqu'à la fin */
                if (n > MAX_WAV) break;
                d = malloc(n ? n : 1);
                ok = d && fread(d, 1, n, f) == n;
                break;
            } else if (size > MAX_WAV || fseek(f, (long)(size + (size & 1)), SEEK_CUR)) break;
        }
    fclose(f);
    uint32_t ch = le(fmt + 2, 2), rate = le(fmt + 4, 4), bits = le(fmt + 14, 2);
    ok = ok && le(fmt, 2) == 1 && ch >= 1 && ch <= 2 && rate >= 8000 && rate <= 192000 && (bits == 8 || bits == 16);
    if (ok) {
        uint32_t step = ch * bits / 8, len = n / step;
        float *s = malloc((len ? len : 1) * sizeof *s);
        for (uint32_t i = 0; s && i < len; i++) {
            float v = 0;
            for (uint32_t j = 0; j < ch; j++) {
                const uint8_t *p = d + i * step + j * bits / 8;
                v += bits == 8 ? (float)(*p - 128) / 128 : (float)(int16_t)le(p, 2) / 32768;
            }
            s[i] = v / (float)ch;
        }
        ok = s && tape_demod(t, s, len, rate);
        free(s);
    }
    free(d);
    return ok;
}

void rec_add(tape_rec_t *r, int freq)
{
    if (r->failed) return;
    if (r->len == r->cap) {
        size_t cap = r->cap ? r->cap * 2 : REC_RATE * 16;
        int16_t *p = realloc(r->data, cap * sizeof *p);
        if (!p) { r->failed = true; return; }
        r->data = p;
        r->cap = cap;
    }
    r->phase = freq ? fmod(r->phase + 2 * PI * freq / REC_RATE, 2 * PI) : 0;
    r->data[r->len++] = (int16_t)(sin(r->phase) * 20000);
}

static void put(FILE *f, uint32_t v, int n) { for (; n--; v >>= 8) fputc((int)(v & 255), f); }

bool rec_save(const tape_rec_t *r, const char *path)
{
    if (!r->len || r->failed) return false;
    FILE *f = fopen(path, "wb");
    if (!f) return false;
    uint32_t n = (uint32_t)(r->len * 2);
    fputs("RIFF", f); put(f, 36 + n, 4); fputs("WAVEfmt ", f);
    put(f, 16, 4); put(f, 1, 2); put(f, 1, 2); put(f, REC_RATE, 4); put(f, REC_RATE * 2, 4); put(f, 2, 2); put(f, 16, 2);
    fputs("data", f); put(f, n, 4);
    for (size_t i = 0; i < r->len; i++) put(f, (uint16_t)r->data[i], 2);
    bool ok = !ferror(f);
    return !fclose(f) && ok;
}
