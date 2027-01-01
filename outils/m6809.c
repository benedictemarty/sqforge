/* SPDX-License-Identifier: EUPL-1.2 */
#include "m6809.h"

enum { WAIT_NONE, WAIT_SYNC, WAIT_CWAI };

static uint8_t rd(m6809_t *c, uint16_t a) { return c->rd(c->ud, a); }
static void wr(m6809_t *c, uint16_t a, uint8_t v) { c->wr(c->ud, a, v); }
static uint16_t rd16(m6809_t *c, uint16_t a) { uint8_t h = rd(c, a); return (uint16_t)(h << 8 | rd(c, (uint16_t)(a + 1))); }
static void wr16(m6809_t *c, uint16_t a, uint16_t v) { wr(c, a, (uint8_t)(v >> 8)); wr(c, (uint16_t)(a + 1), (uint8_t)v); }
static uint8_t imm(m6809_t *c) { return rd(c, c->pc++); }
static uint16_t imm16(m6809_t *c) { uint16_t v = rd16(c, c->pc); c->pc += 2; return v; }
static uint16_t getd(const m6809_t *c) { return (uint16_t)(c->a << 8 | c->b); }
static void setd(m6809_t *c, uint16_t v) { c->a = (uint8_t)(v >> 8); c->b = (uint8_t)v; }
static void flag(m6809_t *c, uint8_t f, bool on) { c->cc = on ? c->cc | f : c->cc & (uint8_t)~f; }
static void nz8(m6809_t *c, uint8_t v) { flag(c, CC_N, v & 0x80); flag(c, CC_Z, !v); }
static void nz16(m6809_t *c, uint16_t v) { flag(c, CC_N, v & 0x8000); flag(c, CC_Z, !v); }

static uint8_t add8(m6809_t *c, uint8_t a, uint8_t b, unsigned carry)
{
    unsigned r = a + b + carry;
    flag(c, CC_H, (a ^ b ^ r) & 0x10);
    flag(c, CC_V, ~(a ^ b) & (a ^ r) & 0x80);
    flag(c, CC_C, r > 0xFF);
    nz8(c, (uint8_t)r);
    return (uint8_t)r;
}

static uint8_t sub8(m6809_t *c, uint8_t a, uint8_t b, unsigned carry)
{
    unsigned r = (unsigned)a - b - carry;
    flag(c, CC_V, (a ^ b) & (a ^ r) & 0x80);
    flag(c, CC_C, r > 0xFF);
    nz8(c, (uint8_t)r);
    return (uint8_t)r;
}

static uint16_t add16(m6809_t *c, uint16_t a, uint16_t b)
{
    uint32_t r = (uint32_t)a + b;
    flag(c, CC_V, ~(a ^ b) & (a ^ r) & 0x8000);
    flag(c, CC_C, r > 0xFFFF);
    nz16(c, (uint16_t)r);
    return (uint16_t)r;
}

static uint16_t sub16(m6809_t *c, uint16_t a, uint16_t b)
{
    uint32_t r = (uint32_t)a - b;
    flag(c, CC_V, (a ^ b) & (a ^ r) & 0x8000);
    flag(c, CC_C, r > 0xFFFF);
    nz16(c, (uint16_t)r);
    return (uint16_t)r;
}

static uint8_t logic8(m6809_t *c, uint8_t v) { nz8(c, v); flag(c, CC_V, false); return v; }
static uint16_t logic16(m6809_t *c, uint16_t v) { nz16(c, v); flag(c, CC_V, false); return v; }

/* registres dans l'ordre d'empilement ; other : U pour la pile S, S pour la pile U */
static void push(m6809_t *c, uint16_t *sp, uint16_t other, uint8_t mask)
{
    const uint16_t w[4] = {c->pc, other, c->y, c->x};
    const uint8_t b[4] = {c->dp, c->b, c->a, c->cc};
    for (int i = 0; i < 4; i++)
        if (mask & (0x80 >> i)) {
            wr(c, --*sp, (uint8_t)w[i]);
            wr(c, --*sp, (uint8_t)(w[i] >> 8));
            c->cyc += 2;
        }
    for (int i = 0; i < 4; i++)
        if (mask & (8 >> i)) { wr(c, --*sp, b[i]); c->cyc++; }
}

static void pull(m6809_t *c, uint16_t *sp, uint16_t *other, uint8_t mask)
{
    uint8_t *b[4] = {&c->cc, &c->a, &c->b, &c->dp};
    uint16_t *w[4] = {&c->x, &c->y, other, &c->pc};
    for (int i = 0; i < 4; i++)
        if (mask & (1 << i)) { *b[i] = rd(c, (*sp)++); c->cyc++; }
    for (int i = 0; i < 4; i++)
        if (mask & (16 << i)) { *w[i] = rd16(c, *sp); *sp += 2; c->cyc += 2; }
}

static void vector(m6809_t *c, uint16_t at, uint8_t mask)
{
    c->cc |= mask;
    c->pc = rd16(c, at);
}

void m6809_reset(m6809_t *c)
{
    c->dp = 0;
    c->cc = CC_I | CC_F;
    c->wait = WAIT_NONE;
    c->nmi = c->nmi_armed = false;
    c->illegal = 0;
    c->pc = rd16(c, 0xFFFE);
}

static uint16_t indexed(m6809_t *c)
{
    uint8_t p = imm(c);
    uint16_t *r = (uint16_t *[]){&c->x, &c->y, &c->u, &c->s}[p >> 5 & 3], ea;
    if (!(p & 0x80)) {
        c->cyc++;
        return (uint16_t)(*r + (p & 0x10 ? (p & 0x1F) - 32 : p & 0x1F));
    }
    switch (p & 15) {
    case 0: ea = *r; *r += 1; c->cyc += 2; break;
    case 1: ea = *r; *r += 2; c->cyc += 3; break;
    case 2: *r -= 1; ea = *r; c->cyc += 2; break;
    case 3: *r -= 2; ea = *r; c->cyc += 3; break;
    case 4: ea = *r; break;
    case 5: ea = (uint16_t)(*r + (int8_t)c->b); c->cyc++; break;
    case 6: ea = (uint16_t)(*r + (int8_t)c->a); c->cyc++; break;
    case 8: ea = (uint16_t)(*r + (int8_t)imm(c)); c->cyc++; break;
    case 9: ea = (uint16_t)(*r + imm16(c)); c->cyc += 4; break;
    case 11: ea = (uint16_t)(*r + getd(c)); c->cyc += 4; break;
    case 12: ea = (uint16_t)(int8_t)imm(c); ea += c->pc; c->cyc++; break;
    case 13: ea = imm16(c); ea += c->pc; c->cyc += 5; break;
    case 15: ea = imm16(c); c->cyc += 2; break;
    default: ea = *r; c->illegal++; break;
    }
    if (p & 0x10) { ea = rd16(c, ea); c->cyc += 3; }
    return ea;
}

/* mode : 1 direct, 2 indexé, 3 étendu */
static uint16_t address(m6809_t *c, int mode)
{
    if (mode == 1) return (uint16_t)(c->dp << 8 | imm(c));
    return mode == 2 ? indexed(c) : imm16(c);
}

static bool cond(const m6809_t *c, int n)
{
    bool C = c->cc & CC_C, V = c->cc & CC_V, Z = c->cc & CC_Z, N = c->cc & CC_N, r = true;
    switch (n >> 1) {
    case 0: r = true; break;               /* BRA, BRN */
    case 1: r = !(C || Z); break;          /* BHI, BLS */
    case 2: r = !C; break;
    case 3: r = !Z; break;
    case 4: r = !V; break;
    case 5: r = !N; break;
    case 6: r = N == V; break;             /* BGE, BLT */
    case 7: r = !Z && N == V; break;       /* BGT, BLE */
    }
    return r ^ (n & 1);
}

/* instructions à un opérande ; rend faux s'il ne faut pas réécrire le résultat */
static bool unary(m6809_t *c, int n, uint8_t *v)
{
    uint8_t o = *v, r = o, carry = c->cc & CC_C;
    switch (n) {
    case 0x0: r = sub8(c, 0, o, 0); break;                                               /* NEG */
    case 0x3: r = logic8(c, (uint8_t)~o); c->cc |= CC_C; break;                          /* COM */
    case 0x4: r = o >> 1; nz8(c, r); flag(c, CC_C, o & 1); break;                        /* LSR */
    case 0x6: r = (uint8_t)(o >> 1 | carry << 7); nz8(c, r); flag(c, CC_C, o & 1); break; /* ROR */
    case 0x7: r = (uint8_t)(o >> 1 | (o & 0x80)); nz8(c, r); flag(c, CC_C, o & 1); break; /* ASR */
    case 0x8: case 0x9:                                                                  /* ASL, ROL */
        r = (uint8_t)(o << 1 | (n == 9 ? carry : 0));
        nz8(c, r);
        flag(c, CC_C, o & 0x80);
        flag(c, CC_V, (o ^ o << 1) & 0x80);
        break;
    case 0xA: r = o - 1; nz8(c, r); flag(c, CC_V, o == 0x80); break;                     /* DEC */
    case 0xC: r = o + 1; nz8(c, r); flag(c, CC_V, o == 0x7F); break;                     /* INC */
    case 0xD: logic8(c, o); return false;                                                /* TST */
    case 0xF: r = logic8(c, 0); flag(c, CC_C, false); break;                             /* CLR */
    default: c->illegal++; return false;
    }
    *v = r;
    return true;
}

static uint16_t reg_get(const m6809_t *c, int n)
{
    switch (n) {
    case 0: return getd(c);
    case 1: return c->x;
    case 2: return c->y;
    case 3: return c->u;
    case 4: return c->s;
    case 5: return c->pc;
    case 8: return 0xFF00 | c->a;
    case 9: return 0xFF00 | c->b;
    case 10: return (uint16_t)(c->cc << 8 | c->cc);
    case 11: return (uint16_t)(c->dp << 8 | c->dp);
    default: return 0xFFFF;
    }
}

static void reg_set(m6809_t *c, int n, uint16_t v)
{
    switch (n) {
    case 0: setd(c, v); break;
    case 1: c->x = v; break;
    case 2: c->y = v; break;
    case 3: c->u = v; break;
    case 4: c->s = v; c->nmi_armed = true; break;
    case 5: c->pc = v; break;
    case 8: c->a = (uint8_t)v; break;
    case 9: c->b = (uint8_t)v; break;
    case 10: c->cc = (uint8_t)v; break;
    case 11: c->dp = (uint8_t)v; break;
    default: c->illegal++; break;
    }
}

static void swi(m6809_t *c, uint16_t at, uint8_t mask)
{
    c->cc |= CC_E;
    push(c, &c->s, c->u, 0xFF);
    vector(c, at, mask);
    c->cyc += 7;
}

static void daa(m6809_t *c)
{
    uint8_t lo = c->a & 15, hi = c->a & 0xF0, fix = 0;
    if ((c->cc & CC_H) || lo > 9) fix |= 6;
    if ((c->cc & CC_C) || hi > 0x90 || (hi > 0x80 && lo > 9)) fix |= 0x60;
    unsigned r = c->a + fix;
    c->a = (uint8_t)r;
    nz8(c, c->a);
    flag(c, CC_V, false);
    if (r > 0xFF) c->cc |= CC_C;
}

/* $80 à $FF : accumulateurs et registres de 16 bits. page : 0, $10 ou $11 */
static void group(m6809_t *c, uint8_t op, uint8_t page)
{
    int n = op & 15, mode = op >> 4 & 3;
    bool second = op & 0x40, wide = n == 3 || n >= 12;
    uint8_t *acc = second ? &c->b : &c->a;
    uint16_t ea = 0;
    if (!mode && ((n & 7) == 7 || n == 15 || (n == 13 && second))) { c->illegal++; return; }
    if (page && !(n == 3 && !second) && !(n == 12 && !second) && !(page == 0x10 && n >= 14)) { c->illegal++; return; }
    if (page) c->cyc++;
    if (n == 13 && !second) {                                                            /* BSR, JSR */
        if (!mode) { int8_t d = (int8_t)imm(c); ea = (uint16_t)(c->pc + d); c->cyc += 7; }
        else { ea = address(c, mode); c->cyc += mode == 3 ? 8 : 7; }
        c->s -= 2;
        wr16(c, c->s, c->pc);
        c->pc = ea;
        return;
    }
    if (mode) { ea = address(c, mode); c->cyc += mode == 3 ? 5 : 4; }
    else c->cyc += 2;
    if (!wide) {
        if (n == 7) { wr(c, ea, logic8(c, *acc)); return; }
        uint8_t v = mode ? rd(c, ea) : imm(c), carry = c->cc & CC_C;
        switch (n) {
        case 0: *acc = sub8(c, *acc, v, 0); break;
        case 1: sub8(c, *acc, v, 0); break;
        case 2: *acc = sub8(c, *acc, v, carry); break;
        case 4: *acc = logic8(c, *acc & v); break;
        case 5: logic8(c, *acc & v); break;
        case 6: *acc = logic8(c, v); break;
        case 8: *acc = logic8(c, *acc ^ v); break;
        case 9: *acc = add8(c, *acc, v, carry); break;
        case 10: *acc = logic8(c, *acc | v); break;
        case 11: *acc = add8(c, *acc, v, 0); break;
        }
        return;
    }
    c->cyc++;
    uint16_t *reg = second ? (page ? &c->s : &c->u) : (page ? &c->y : &c->x);            /* LD et ST, n = 14 ou 15 */
    if (n == 15) { wr16(c, ea, logic16(c, *reg)); return; }
    if (n == 13) { wr16(c, ea, logic16(c, getd(c))); return; }
    uint16_t v = mode ? rd16(c, ea) : imm16(c);
    if (n == 14) {
        *reg = logic16(c, v);
        if (reg == &c->s) c->nmi_armed = true;
    } else if (n == 12 && second) setd(c, logic16(c, v));
    else {
        c->cyc++;
        if (n == 3 && second) setd(c, add16(c, getd(c), v));
        else if (n == 3 && !page) setd(c, sub16(c, getd(c), v));
        else if (n == 3) sub16(c, page == 0x10 ? getd(c) : c->u, v);
        else sub16(c, page == 0x10 ? c->y : page ? c->s : c->x, v);
    }
}

static void execute(m6809_t *c, uint8_t op, uint8_t page)
{
    int hi = op >> 4, n = op & 15;
    uint16_t ea;
    uint8_t v;
    if (op >= 0x80) { group(c, op, page); return; }
    if (page) {
        if (hi == 2 && page == 0x10 && n) {                                              /* Bcc longs */
            uint16_t d = imm16(c);
            c->cyc += 5;
            if (cond(c, n)) { c->pc += d; c->cyc++; }
        } else if (op == 0x3F) { c->cyc++; swi(c, page == 0x10 ? 0xFFF4 : 0xFFF2, 0); }
        else { c->illegal++; c->cyc += 2; }
        return;
    }
    switch (hi) {
    case 0: case 6: case 7:
        ea = address(c, hi ? hi - 4 : 1);
        if (n == 14) { c->pc = ea; c->cyc += hi == 7 ? 4 : 3; return; }
        c->cyc += hi == 7 ? 7 : 6;
        v = rd(c, ea);
        if (unary(c, n, &v)) wr(c, ea, v);
        return;
    case 4: unary(c, n, &c->a); c->cyc += 2; return;
    case 5: unary(c, n, &c->b); c->cyc += 2; return;
    case 2: v = imm(c); c->cyc += 3; if (cond(c, n)) c->pc = (uint16_t)(c->pc + (int8_t)v); return;
    default: break;
    }
    switch (op) {
    case 0x12: c->cyc += 2; break;
    case 0x13: c->wait = WAIT_SYNC; c->cyc += 2; break;
    case 0x16: ea = imm16(c); c->pc += ea; c->cyc += 5; break;
    case 0x17: ea = imm16(c); c->s -= 2; wr16(c, c->s, c->pc); c->pc += ea; c->cyc += 9; break;
    case 0x19: daa(c); c->cyc += 2; break;
    case 0x1A: c->cc |= imm(c); c->cyc += 3; break;
    case 0x1C: c->cc &= imm(c); c->cyc += 3; break;
    case 0x1D: c->a = c->b & 0x80 ? 0xFF : 0; nz16(c, getd(c)); c->cyc += 2; break;
    case 0x1E: {
        v = imm(c);
        uint16_t r1 = reg_get(c, v >> 4), r2 = reg_get(c, v & 15);
        reg_set(c, v >> 4, r2);
        reg_set(c, v & 15, r1);
        c->cyc += 8;
        break;
    }
    case 0x1F: v = imm(c); reg_set(c, v & 15, reg_get(c, v >> 4)); c->cyc += 6; break;
    case 0x30: c->x = indexed(c); flag(c, CC_Z, !c->x); c->cyc += 4; break;
    case 0x31: c->y = indexed(c); flag(c, CC_Z, !c->y); c->cyc += 4; break;
    case 0x32: c->s = indexed(c); c->nmi_armed = true; c->cyc += 4; break;
    case 0x33: c->u = indexed(c); c->cyc += 4; break;
    case 0x34: v = imm(c); c->cyc += 5; push(c, &c->s, c->u, v); break;
    case 0x35: v = imm(c); c->cyc += 5; pull(c, &c->s, &c->u, v); break;
    case 0x36: v = imm(c); c->cyc += 5; push(c, &c->u, c->s, v); break;
    case 0x37: v = imm(c); c->cyc += 5; pull(c, &c->u, &c->s, v); break;
    case 0x39: c->pc = rd16(c, c->s); c->s += 2; c->cyc += 5; break;
    case 0x3A: c->x += c->b; c->cyc += 3; break;
    case 0x3B:
        c->cyc += 3;
        pull(c, &c->s, &c->u, 0x01);
        pull(c, &c->s, &c->u, c->cc & CC_E ? 0xFE : 0x80);
        break;
    case 0x3C: c->cc &= imm(c); c->cc |= CC_E; c->cyc += 8; push(c, &c->s, c->u, 0xFF); c->wait = WAIT_CWAI; break;
    case 0x3D: {
        uint16_t r = (uint16_t)(c->a * c->b);
        setd(c, r);
        flag(c, CC_Z, !r);
        flag(c, CC_C, r & 0x80);
        c->cyc += 11;
        break;
    }
    case 0x3F: swi(c, 0xFFFA, CC_I | CC_F); break;
    default: c->illegal++; c->cyc += 2; break;
    }
}

static bool interrupt(m6809_t *c)
{
    bool nmi = c->nmi && c->nmi_armed, firq = c->firq && !(c->cc & CC_F), irq = c->irq && !(c->cc & CC_I);
    if (c->wait == WAIT_SYNC && (c->nmi || c->firq || c->irq)) c->wait = WAIT_NONE;      /* même masquées */
    if (!nmi && !firq && !irq) return false;
    if (c->wait == WAIT_CWAI) c->cyc += 7;                                               /* déjà empilé */
    else {
        bool fast = firq && !nmi;
        flag(c, CC_E, !fast);
        c->cyc += 7;
        push(c, &c->s, c->u, fast ? 0x81 : 0xFF);
    }
    c->wait = WAIT_NONE;
    if (nmi) { c->nmi = false; vector(c, 0xFFFC, CC_I | CC_F); }
    else if (firq) vector(c, 0xFFF6, CC_I | CC_F);
    else vector(c, 0xFFF8, CC_I);
    return true;
}

int m6809_step(m6809_t *c)
{
    c->cyc = 0;
    if (interrupt(c)) return c->cyc;
    if (c->wait) return 1;
    uint8_t op = imm(c), page = 0;
    while (op == 0x10 || op == 0x11) { if (!page) page = op; else c->cyc++; op = imm(c); }
    execute(c, op, page);
    return c->cyc ? c->cyc : 2;
}
