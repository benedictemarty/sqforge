// SPDX-License-Identifier: EUPL-1.2

package sqlbasic

// Motorola 6809, sans interruptions matérielles : de quoi faire tourner l'interpréteur.

const (
	ccC, ccV, ccZ, ccN = 1, 2, 4, 8
	ccI, ccH, ccF, ccE = 16, 32, 64, 128
)

type cpu struct {
	m               [0x10000]byte
	x, y, u, s, pc  uint16
	a, b, dp, cc    byte
	cycles          int
	illegal         bool
	protegeJusqua   uint16 // le code, dès $0100, ne doit pas être modifié
	ecritureFautive bool
}

func (c *cpu) rd(a uint16) byte { return c.m[a] }
func (c *cpu) wr(a uint16, v byte) {
	if a >= 0x100 && a < c.protegeJusqua {
		c.ecritureFautive = true
		return
	}
	c.m[a] = v
}
func (c *cpu) rd16(a uint16) uint16    { return uint16(c.m[a])<<8 | uint16(c.m[a+1]) }
func (c *cpu) wr16(a uint16, v uint16) { c.wr(a, byte(v>>8)); c.wr(a+1, byte(v)) }
func (c *cpu) imm() byte               { c.pc++; return c.m[c.pc-1] }
func (c *cpu) imm16() uint16           { c.pc += 2; return c.rd16(c.pc - 2) }
func (c *cpu) d() uint16               { return uint16(c.a)<<8 | uint16(c.b) }
func (c *cpu) setd(v uint16)           { c.a, c.b = byte(v>>8), byte(v) }
func (c *cpu) flag(f byte, on bool) {
	if on {
		c.cc |= f
	} else {
		c.cc &^= f
	}
}
func (c *cpu) nz8(v byte)    { c.flag(ccN, v&0x80 != 0); c.flag(ccZ, v == 0) }
func (c *cpu) nz16(v uint16) { c.flag(ccN, v&0x8000 != 0); c.flag(ccZ, v == 0) }
func etend(v byte) uint16    { return uint16(int8(v)) }

func (c *cpu) add8(a, b, retenue byte) byte {
	r := uint(a) + uint(b) + uint(retenue)
	v := byte(r)
	c.flag(ccH, (a^b^v)&0x10 != 0)
	c.flag(ccV, ^(a^b)&(a^v)&0x80 != 0)
	c.flag(ccC, r > 0xFF)
	c.nz8(v)
	return v
}

func (c *cpu) sub8(a, b, retenue byte) byte {
	r := uint(a) - uint(b) - uint(retenue)
	v := byte(r)
	c.flag(ccV, (a^b)&(a^v)&0x80 != 0)
	c.flag(ccC, r > 0xFF)
	c.nz8(v)
	return v
}

func (c *cpu) add16(a, b uint16) uint16 {
	v := a + b
	c.flag(ccV, ^(a^b)&(a^v)&0x8000 != 0)
	c.flag(ccC, v < a)
	c.nz16(v)
	return v
}

func (c *cpu) sub16(a, b uint16) uint16 {
	v := a - b
	c.flag(ccV, (a^b)&(a^v)&0x8000 != 0)
	c.flag(ccC, a < b)
	c.nz16(v)
	return v
}

func (c *cpu) logic8(v byte) byte      { c.nz8(v); c.cc &^= ccV; return v }
func (c *cpu) logic16(v uint16) uint16 { c.nz16(v); c.cc &^= ccV; return v }

// empile dans l'ordre du 6809 ; autre : U pour la pile S, S pour la pile U
func (c *cpu) empile(sp *uint16, autre uint16, masque byte) {
	for i, v := range [4]uint16{c.pc, autre, c.y, c.x} {
		if masque&(0x80>>i) != 0 {
			*sp -= 2
			c.wr16(*sp, v)
			c.cycles += 2
		}
	}
	for i, v := range [4]byte{c.dp, c.b, c.a, c.cc} {
		if masque&(8>>i) != 0 {
			*sp--
			c.wr(*sp, v)
			c.cycles++
		}
	}
}

func (c *cpu) depile(sp, autre *uint16, masque byte) {
	for i, r := range [4]*byte{&c.cc, &c.a, &c.b, &c.dp} {
		if masque&(1<<i) != 0 {
			*r = c.rd(*sp)
			*sp++
			c.cycles++
		}
	}
	for i, r := range [4]*uint16{&c.x, &c.y, autre, &c.pc} {
		if masque&(16<<i) != 0 {
			v := c.rd16(*sp)
			*sp += 2
			*r = v
			c.cycles += 2
		}
	}
}

func (c *cpu) indexe() uint16 {
	p := c.imm()
	r := [4]*uint16{&c.x, &c.y, &c.u, &c.s}[p>>5&3]
	if p&0x80 == 0 {
		c.cycles++
		return *r + uint16(int16(p&0x1F^0x10)-0x10)
	}
	var ea uint16
	switch p & 15 {
	case 0:
		ea = *r
		*r++
		c.cycles += 2
	case 1:
		ea = *r
		*r += 2
		c.cycles += 3
	case 2:
		*r--
		ea = *r
		c.cycles += 2
	case 3:
		*r -= 2
		ea = *r
		c.cycles += 3
	case 4:
		ea = *r
	case 5:
		ea = *r + etend(c.b)
		c.cycles++
	case 6:
		ea = *r + etend(c.a)
		c.cycles++
	case 8:
		ea = *r + etend(c.imm())
		c.cycles++
	case 9:
		ea = *r + c.imm16()
		c.cycles += 4
	case 11:
		ea = *r + c.d()
		c.cycles += 4
	case 12:
		ea = etend(c.imm())
		ea += c.pc
		c.cycles++
	case 13:
		ea = c.imm16()
		ea += c.pc
		c.cycles += 5
	case 15:
		ea = c.imm16()
		c.cycles += 2
	default:
		c.illegal = true
	}
	if p&0x10 != 0 {
		ea = c.rd16(ea)
		c.cycles += 3
	}
	return ea
}

// adresse ; mode : 1 direct, 2 indexé, 3 étendu
func (c *cpu) adresse(mode byte) uint16 {
	switch mode {
	case 1:
		return uint16(c.dp)<<8 | uint16(c.imm())
	case 2:
		return c.indexe()
	}
	return c.imm16()
}

func (c *cpu) condition(n byte) bool {
	C, V, Z, N := c.cc&ccC != 0, c.cc&ccV != 0, c.cc&ccZ != 0, c.cc&ccN != 0
	r := true // BRA, BRN
	switch n >> 1 {
	case 1:
		r = !(C || Z)
	case 2:
		r = !C
	case 3:
		r = !Z
	case 4:
		r = !V
	case 5:
		r = !N
	case 6:
		r = N == V
	case 7:
		r = !Z && N == V
	}
	return r != (n&1 == 1)
}

// unaire rend faux s'il ne faut pas réécrire le résultat.
func (c *cpu) unaire(n byte, v *byte) bool {
	o, retenue := *v, c.cc&ccC
	r := o
	switch n {
	case 0x0: // NEG
		r = c.sub8(0, o, 0)
	case 0x3: // COM
		r = c.logic8(^o)
		c.cc |= ccC
	case 0x4, 0x6, 0x7: // LSR, ROR, ASR
		r = o >> 1
		if n == 6 {
			r |= retenue << 7
		} else if n == 7 {
			r |= o & 0x80
		}
		c.nz8(r)
		c.flag(ccC, o&1 != 0)
	case 0x8, 0x9: // ASL, ROL
		r = o << 1
		if n == 9 {
			r |= retenue
		}
		c.nz8(r)
		c.flag(ccC, o&0x80 != 0)
		c.flag(ccV, (o^o<<1)&0x80 != 0)
	case 0xA: // DEC
		r = o - 1
		c.nz8(r)
		c.flag(ccV, o == 0x80)
	case 0xC: // INC
		r = o + 1
		c.nz8(r)
		c.flag(ccV, o == 0x7F)
	case 0xD: // TST
		c.logic8(o)
		return false
	case 0xF: // CLR
		r = c.logic8(0)
		c.cc &^= ccC
	default:
		c.illegal = true
		return false
	}
	*v = r
	return true
}

func (c *cpu) lisReg(n byte) uint16 {
	switch n {
	case 0:
		return c.d()
	case 1:
		return c.x
	case 2:
		return c.y
	case 3:
		return c.u
	case 4:
		return c.s
	case 5:
		return c.pc
	case 8:
		return 0xFF00 | uint16(c.a)
	case 9:
		return 0xFF00 | uint16(c.b)
	case 10:
		return uint16(c.cc) * 0x101
	case 11:
		return uint16(c.dp) * 0x101
	}
	return 0xFFFF
}

func (c *cpu) metReg(n byte, v uint16) {
	switch n {
	case 0:
		c.setd(v)
	case 1:
		c.x = v
	case 2:
		c.y = v
	case 3:
		c.u = v
	case 4:
		c.s = v
	case 5:
		c.pc = v
	case 8:
		c.a = byte(v)
	case 9:
		c.b = byte(v)
	case 10:
		c.cc = byte(v)
	case 11:
		c.dp = byte(v)
	default:
		c.illegal = true
	}
}

// groupe : $80 à $FF, accumulateurs et registres de 16 bits ; page : 0, $10 ou $11
func (c *cpu) groupe(op, page byte) {
	n, mode, second := op&15, op>>4&3, op&0x40 != 0
	large := n == 3 || n >= 12
	acc := &c.a
	if second {
		acc = &c.b
	}
	if mode == 0 && (n&7 == 7 || n == 13 && second) ||
		page != 0 && !(n == 3 && !second) && !(n == 12 && !second) && !(page == 0x10 && n >= 14) {
		c.illegal = true
		return
	}
	if page != 0 {
		c.cycles++
	}
	var ea uint16
	if n == 13 && !second { // BSR, JSR
		c.cycles += 7
		if mode == 0 {
			ea = etend(c.imm())
			ea += c.pc
		} else {
			ea = c.adresse(mode)
			if mode == 3 {
				c.cycles++
			}
		}
		c.s -= 2
		c.wr16(c.s, c.pc)
		c.pc = ea
		return
	}
	c.cycles += 2
	if mode != 0 {
		ea = c.adresse(mode)
		c.cycles += 2
		if mode == 3 {
			c.cycles++
		}
	}
	if !large {
		if n == 7 {
			c.wr(ea, c.logic8(*acc))
			return
		}
		var v byte
		if mode != 0 {
			v = c.rd(ea)
		} else {
			v = c.imm()
		}
		switch n {
		case 0:
			*acc = c.sub8(*acc, v, 0)
		case 1:
			c.sub8(*acc, v, 0)
		case 2:
			*acc = c.sub8(*acc, v, c.cc&ccC)
		case 4:
			*acc = c.logic8(*acc & v)
		case 5:
			c.logic8(*acc & v)
		case 6:
			*acc = c.logic8(v)
		case 8:
			*acc = c.logic8(*acc ^ v)
		case 9:
			*acc = c.add8(*acc, v, c.cc&ccC)
		case 10:
			*acc = c.logic8(*acc | v)
		case 11:
			*acc = c.add8(*acc, v, 0)
		}
		return
	}
	c.cycles++
	var reg *uint16 // LD et ST, n = 14 ou 15
	switch {
	case second && page != 0:
		reg = &c.s
	case second:
		reg = &c.u
	case page != 0:
		reg = &c.y
	default:
		reg = &c.x
	}
	if n == 15 {
		c.wr16(ea, c.logic16(*reg))
		return
	}
	if n == 13 {
		c.wr16(ea, c.logic16(c.d()))
		return
	}
	var v uint16
	if mode != 0 {
		v = c.rd16(ea)
	} else {
		v = c.imm16()
	}
	switch {
	case n == 14:
		*reg = c.logic16(v)
		return
	case n == 12 && second:
		c.setd(c.logic16(v))
		return
	}
	c.cycles++
	switch {
	case n == 3 && second:
		c.setd(c.add16(c.d(), v))
	case n == 3 && page == 0:
		c.setd(c.sub16(c.d(), v))
	case n == 3 && page == 0x10:
		c.sub16(c.d(), v)
	case n == 3:
		c.sub16(c.u, v)
	case page == 0x10:
		c.sub16(c.y, v)
	case page != 0:
		c.sub16(c.s, v)
	default:
		c.sub16(c.x, v)
	}
}

func (c *cpu) daa() {
	bas, haut, plus := c.a&15, c.a&0xF0, byte(0)
	if c.cc&ccH != 0 || bas > 9 {
		plus = 6
	}
	if c.cc&ccC != 0 || haut > 0x90 || haut > 0x80 && bas > 9 {
		plus |= 0x60
	}
	r := uint(c.a) + uint(plus)
	c.a = c.logic8(byte(r))
	if r > 0xFF {
		c.cc |= ccC
	}
}

// pas exécute une instruction et ajoute ses cycles.
func (c *cpu) pas() {
	op, page := c.imm(), byte(0)
	for op == 0x10 || op == 0x11 {
		if page == 0 {
			page = op
		} else {
			c.cycles++
		}
		op = c.imm()
	}
	if op >= 0x80 {
		c.groupe(op, page)
		return
	}
	haut, n := op>>4, op&15
	if page != 0 { // Bcc longs ; SWI2 et SWI3 ne servent pas à l'interpréteur
		if haut != 2 || page != 0x10 || n == 0 {
			c.illegal = true
			return
		}
		d := c.imm16()
		c.cycles += 5
		if c.condition(n) {
			c.pc += d
			c.cycles++
		}
		return
	}
	switch haut {
	case 0, 6, 7:
		mode := byte(1)
		if haut != 0 {
			mode = haut - 4
		}
		ea := c.adresse(mode)
		if haut == 7 {
			c.cycles++
		}
		if n == 14 { // JMP
			c.pc = ea
			c.cycles += 3
			return
		}
		c.cycles += 6
		v := c.rd(ea)
		if c.unaire(n, &v) {
			c.wr(ea, v)
		}
		return
	case 4, 5:
		c.cycles += 2
		if haut == 4 {
			c.unaire(n, &c.a)
		} else {
			c.unaire(n, &c.b)
		}
		return
	case 2:
		d := etend(c.imm())
		c.cycles += 3
		if c.condition(n) {
			c.pc += d
		}
		return
	}
	switch op {
	case 0x12: // NOP
		c.cycles += 2
	case 0x16: // LBRA
		d := c.imm16()
		c.pc += d
		c.cycles += 5
	case 0x17: // LBSR
		d := c.imm16()
		c.s -= 2
		c.wr16(c.s, c.pc)
		c.pc += d
		c.cycles += 9
	case 0x19:
		c.daa()
		c.cycles += 2
	case 0x1A:
		c.cc |= c.imm()
		c.cycles += 3
	case 0x1C:
		c.cc &= c.imm()
		c.cycles += 3
	case 0x1D: // SEX
		c.setd(etend(c.b))
		c.nz16(c.d())
		c.cycles += 2
	case 0x1E: // EXG
		v := c.imm()
		r1, r2 := c.lisReg(v>>4), c.lisReg(v&15)
		c.metReg(v>>4, r2)
		c.metReg(v&15, r1)
		c.cycles += 8
	case 0x1F: // TFR
		v := c.imm()
		c.metReg(v&15, c.lisReg(v>>4))
		c.cycles += 6
	case 0x30:
		c.x = c.indexe()
		c.flag(ccZ, c.x == 0)
		c.cycles += 4
	case 0x31:
		c.y = c.indexe()
		c.flag(ccZ, c.y == 0)
		c.cycles += 4
	case 0x32:
		c.s = c.indexe()
		c.cycles += 4
	case 0x33:
		c.u = c.indexe()
		c.cycles += 4
	case 0x34:
		v := c.imm()
		c.cycles += 5
		c.empile(&c.s, c.u, v)
	case 0x35:
		v := c.imm()
		c.cycles += 5
		c.depile(&c.s, &c.u, v)
	case 0x36:
		v := c.imm()
		c.cycles += 5
		c.empile(&c.u, c.s, v)
	case 0x37:
		v := c.imm()
		c.cycles += 5
		c.depile(&c.u, &c.s, v)
	case 0x39: // RTS
		c.pc = c.rd16(c.s)
		c.s += 2
		c.cycles += 5
	case 0x3A: // ABX
		c.x += uint16(c.b)
		c.cycles += 3
	case 0x3B: // RTI
		c.cycles += 3
		c.depile(&c.s, &c.u, 1)
		if c.cc&ccE != 0 {
			c.depile(&c.s, &c.u, 0xFE)
		} else {
			c.depile(&c.s, &c.u, 0x80)
		}
	case 0x3D: // MUL
		r := uint16(c.a) * uint16(c.b)
		c.setd(r)
		c.flag(ccZ, r == 0)
		c.flag(ccC, r&0x80 != 0)
		c.cycles += 11
	default: // dont SYNC et CWAI : rien ne les réveillerait
		c.illegal = true
	}
}
