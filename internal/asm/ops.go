// SPDX-License-Identifier: EUPL-1.2

package asm

// mode : I sans opérande, R branchement, L long, 8 ou 6 accumulateur, M mémoire seule, X LEA, T transfert, P pile, C immédiat seul, S sans immédiat
type op struct {
	mode byte
	op   int
}

var ops = map[string]op{
	"NOP": {'I', 0x12}, "SYNC": {'I', 0x13}, "DAA": {'I', 0x19}, "SEX": {'I', 0x1D}, "RTS": {'I', 0x39}, "ABX": {'I', 0x3A},
	"RTI": {'I', 0x3B}, "MUL": {'I', 0x3D}, "SWI": {'I', 0x3F}, "SWI2": {'I', 0x103F}, "SWI3": {'I', 0x113F}, "ORCC": {'C', 0x1A},
	"ANDCC": {'C', 0x1C}, "CWAI": {'C', 0x3C}, "EXG": {'T', 0x1E}, "TFR": {'T', 0x1F}, "LEAX": {'X', 0x30}, "LEAY": {'X', 0x31},
	"LEAS": {'X', 0x32}, "LEAU": {'X', 0x33}, "PSHS": {'P', 0x34}, "PULS": {'P', 0x35}, "PSHU": {'P', 0x36}, "PULU": {'P', 0x37},
	"BRA": {'R', 0x20}, "BRN": {'R', 0x21}, "BHI": {'R', 0x22}, "BLS": {'R', 0x23}, "BCC": {'R', 0x24}, "BHS": {'R', 0x24},
	"BCS": {'R', 0x25}, "BLO": {'R', 0x25}, "BNE": {'R', 0x26}, "BEQ": {'R', 0x27}, "BVC": {'R', 0x28}, "BVS": {'R', 0x29},
	"BPL": {'R', 0x2A}, "BMI": {'R', 0x2B}, "BGE": {'R', 0x2C}, "BLT": {'R', 0x2D}, "BGT": {'R', 0x2E}, "BLE": {'R', 0x2F},
	"BSR": {'R', 0x8D}, "LBRA": {'L', 0x16}, "LBSR": {'L', 0x17}, "NEG": {'M', 0x00}, "COM": {'M', 0x03}, "LSR": {'M', 0x04},
	"ROR": {'M', 0x06}, "ASR": {'M', 0x07}, "ASL": {'M', 0x08}, "LSL": {'M', 0x08}, "ROL": {'M', 0x09}, "DEC": {'M', 0x0A},
	"INC": {'M', 0x0C}, "TST": {'M', 0x0D}, "JMP": {'M', 0x0E}, "CLR": {'M', 0x0F}, "SUBA": {'8', 0x80}, "CMPA": {'8', 0x81},
	"SBCA": {'8', 0x82}, "ANDA": {'8', 0x84}, "BITA": {'8', 0x85}, "LDA": {'8', 0x86}, "STA": {'S', 0x87}, "EORA": {'8', 0x88},
	"ADCA": {'8', 0x89}, "ORA": {'8', 0x8A}, "ADDA": {'8', 0x8B}, "SUBB": {'8', 0xC0}, "CMPB": {'8', 0xC1}, "SBCB": {'8', 0xC2},
	"ANDB": {'8', 0xC4}, "BITB": {'8', 0xC5}, "LDB": {'8', 0xC6}, "STB": {'S', 0xC7}, "EORB": {'8', 0xC8}, "ADCB": {'8', 0xC9},
	"ORB": {'8', 0xCA}, "ADDB": {'8', 0xCB}, "SUBD": {'6', 0x83}, "CMPX": {'6', 0x8C}, "LDX": {'6', 0x8E}, "STX": {'S', 0x8F},
	"ADDD": {'6', 0xC3}, "LDD": {'6', 0xCC}, "STD": {'S', 0xCD}, "LDU": {'6', 0xCE}, "STU": {'S', 0xCF}, "CMPD": {'6', 0x1083},
	"CMPY": {'6', 0x108C}, "LDY": {'6', 0x108E}, "STY": {'S', 0x108F}, "LDS": {'6', 0x10CE}, "STS": {'S', 0x10CF}, "CMPU": {'6', 0x1183},
	"CMPS": {'6', 0x118C}, "JSR": {'S', 0x8D},
}

// Instructions rend les noms connus, sans les formes « A », « B » et longues qui s'en déduisent.
func Instructions() []string {
	var r []string
	for n := range ops {
		r = append(r, n)
	}
	return r
}
