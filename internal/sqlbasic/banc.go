// SPDX-License-Identifier: EUPL-1.2

// Package sqlbasic fait tourner l'interpréteur SQLBasic sur un 6809 simulé, avec un clavier et un écran de texte.
package sqlbasic

import (
	"fmt"
	"strings"
)

// points d'entrée du moniteur du Squale
const (
	debut   = 0x100
	sortie  = 0xF100
	lis     = 0xF106
	attend  = 0xF10C
	affiche = 0xF10F
	cycMax  = 4000000000
)

// Tape lance l'image de l'interpréteur, tape « frappe » et rend ce que l'écran montre jusqu'à la fin de la frappe.
func Tape(image []byte, frappe string) (string, error) {
	c := &cpu{pc: debut, s: 0xED00, cc: ccI | ccF}
	for i := range c.m {
		c.m[i] = 0xA5
	}
	n := copy(c.m[debut:0xC100], image)
	c.protegeJusqua = uint16(debut + n)
	c.m[0xCC2B], c.m[0xCC2C] = 0xBF, 0xFF // haut de la mémoire
	var ecran strings.Builder
	k := 0
	dernier, suite := 0, 0 // l'interpréteur regarde le clavier sans cesse quand il attend une touche, de loin en loin quand il travaille
	retour := func() {
		c.pc = c.rd16(c.s)
		c.s += 2
		c.cycles += 50
	}
	for c.cycles < cycMax {
		switch c.pc {
		case affiche:
			if c.a != 13 {
				ecran.WriteByte(c.a)
			}
			retour()
			continue
		case attend:
			if c.cycles-dernier < 200 {
				suite++
			} else {
				suite = 0
			}
			dernier = c.cycles
			pret := suite > 8
			if pret {
				if k == len(frappe) {
					return ecran.String(), nil
				}
				suite = 0
			}
			c.flag(ccZ, !pret)
			retour()
			continue
		case lis:
			c.a = 0xFF
			if k < len(frappe) {
				c.a = frappe[k]
				k++
			}
			if c.a == '\n' {
				c.a = 13
			}
			retour()
			continue
		case sortie:
			return ecran.String(), nil
		}
		if c.pc >= c.protegeJusqua || c.pc < debut {
			return "", fmt.Errorf("SQLBasic : perdu en $%04X", c.pc)
		}
		if c.m[c.pc] == 0x3F { // SWI n : appels graphiques du moniteur, sans effet ici
			c.pc += 2
			continue
		}
		pc := c.pc
		if c.pas(); c.illegal || c.ecritureFautive {
			return "", fmt.Errorf("SQLBasic : arrêt en $%04X", pc)
		}
	}
	return "", fmt.Errorf("SQLBasic : trop long, arrêté en $%04X", c.pc)
}
