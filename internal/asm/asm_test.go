// SPDX-License-Identifier: EUPL-1.2

package asm

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func fait(source string) (*Resultat, error) {
	return Assemble("a.asm", Options{Haut: 0xFFFF, Lit: func(f string) ([]byte, error) {
		if f == "a.asm" {
			return []byte(source), nil
		}
		return nil, errors.New("absent")
	}})
}

// Codes attendus : d'après la fiche du 6809.
func TestCodes(t *testing.T) {
	for source, attendu := range map[string]string{
		"LDA #$12": "8612", "LDA $12": "9612", "LDA >$12": "B60012", "LDA $1234": "B61234", "LDD #1": "CC0001", "LDY #$1234": "108E1234", "CMPU #1": "11830001",
		"LDA ,X": "A684", "LDA ,X+": "A680", "LDA ,X++": "A681", "LDA ,-Y": "A6A2", "LDA ,--U": "A6C3", "LDA [,S]": "A6F4", "LDA [$1234]": "A69F1234", "LDA B,X": "A685", "LDA D,S": "A6EB",
		"LDA 5,X": "A605", "LDA -16,X": "A610", "LDA 16,X": "A68810", "LDA 200,X": "A68900C8", "LDA [5,X]": "A69805", "LDA *,PCR": "A68CFD", "LEAX -1,X": "301F",
		"NEGA": "40", "CLRB": "5F", "ASL 3,Y": "6823", "JMP [2,X]": "6E9802", "JSR $F100": "BDF100", "PSHS A,B,X,PC": "3496", "PULU S,CC": "3741", "TFR D,X": "1F01", "EXG A,DP": "1E8B", "ANDCC #$FE": "1CFE",
		"BRA *": "20FE", "BSR *+4": "8D02", "LBRA *": "16FFFD", "LBNE *": "1026FFFC", "FCB 1,'A,%101,-1": "014105FF", `FCC "ab",0`: "616200", "FDB 1+2*3,(1+2)*3,$FF&~$F,1<<4|1": "0007000900F00011",
	} {
		r, err := fait(" ORG $1000\n " + source + "\n")
		if err != nil {
			t.Errorf("%s : %v", source, err)
			continue
		}
		if m := r.Morceaux(256); fmt.Sprintf("%X", m[0].Octets) != attendu || m[0].Adresse != 0x1000 {
			t.Errorf("%s : %X, %s attendu", source, m[0].Octets, attendu)
		}
	}
}

func TestEtiquettes(t *testing.T) {
	r, err := fait(" ORG $1000\na BRA .x\n.x RTS\nb BRA .x\n.x RTS\nn EQU b-a\n RMB 2\n FCB n\n RMB 300\n FCB 1\n")
	if err != nil {
		t.Fatal(err)
	}
	m := r.Morceaux(256)
	if len(m) != 2 || fmt.Sprintf("%X", m[0].Octets) != "200039200039000003" || m[1].Adresse != 0x1000+9+300 {
		t.Errorf("%X", m)
	}
	if v, oui := r.Valeur("b.x"); !oui || v != 0x1005 {
		t.Errorf("b.x = %X", v)
	}
}

func TestFautes(t *testing.T) {
	for source, motif := range map[string]string{
		" LDA #rien": "a.asm:1 : rien : non défini", "\n BIDULE": "a.asm:2 : BIDULE : instruction inconnue", "a RTS\na RTS": "déjà défini", " LDA #300": "8 bits", " BRA *+500": "hors de portée",
		" PSHS S": "elle-même", " TFR A,X": "incompatibles", " STA #1": "immédiat interdit", " LDA 1 x": "en trop", " INCLUDE \"z\"": "illisible", " FCB 1\n ORG 0\n FCB 2": "déjà occupé", " FCB (1": "parenthèse", " FCB 1/0": "zéro",
	} {
		if _, err := fait(source + "\n"); err == nil || !strings.Contains(err.Error(), motif) {
			t.Errorf("%q : %v, « %s » attendu", source, err, motif)
		}
	}
}

// faitN assemble « a.asm » avec des fichiers d'INCLUDE supplémentaires.
func faitN(fichiers map[string]string) (*Resultat, error) {
	return Assemble("a.asm", Options{Haut: 0xFFFF, Lit: func(f string) ([]byte, error) {
		if s, ok := fichiers[f]; ok {
			return []byte(s), nil
		}
		return nil, errors.New("absent")
	}})
}

func TestConditionnel(t *testing.T) {
	cas := []struct {
		source, octets string
	}{
		// IFNDEF pose le défaut quand le symbole est absent
		{" ORG $1000\n IFNDEF K\nK EQU 9\n ENDC\n FCB K\n", "09"},
		// ... et le saute (sans « déjà défini ») quand le projet l'a défini avant
		{" ORG $1000\nK EQU 5\n IFNDEF K\nK EQU 9\n ENDC\n FCB K\n", "05"},
		// IFDEF vrai -> branche IF
		{" ORG $1000\nF EQU 1\n IFDEF F\n FCB 1\n ELSE\n FCB 2\n ENDC\n", "01"},
		// IFDEF faux -> branche ELSE
		{" ORG $1000\n IFDEF F\n FCB 1\n ELSE\n FCB 2\n ENDC\n", "02"},
		// imbrication : extérieur vrai, intérieur faux -> ELSE intérieur
		{" ORG $1000\nA EQU 1\n IFDEF A\n FCB $AA\n IFDEF B\n FCB $BB\n ELSE\n FCB $CC\n ENDC\n ENDC\n", "AACC"},
		// imbrication : extérieur faux -> intérieur entièrement sauté, ELSE extérieur
		{" ORG $1000\nB EQU 1\n IFDEF A\n FCB $AA\n IFDEF B\n FCB $BB\n ENDC\n ELSE\n FCB $DD\n ENDC\n", "DD"},
	}
	for _, c := range cas {
		r, err := fait(c.source)
		if err != nil {
			t.Errorf("%q : %v", c.source, err)
			continue
		}
		m := r.Morceaux(256)
		if len(m) == 0 || fmt.Sprintf("%X", m[0].Octets) != c.octets {
			t.Errorf("%q : %X, %s attendu", c.source, m, c.octets)
		}
	}
}

func TestConditionnelInclude(t *testing.T) {
	// un INCLUDE dans un bloc sauté ne doit rien émettre
	r, err := faitN(map[string]string{
		"a.asm":   " ORG $1000\n IFDEF NON\n INCLUDE \"inc.asm\"\n ENDC\n FCB 1\n",
		"inc.asm": " FCB $EE\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if m := r.Morceaux(256); len(m) != 1 || fmt.Sprintf("%X", m[0].Octets) != "01" {
		t.Errorf("%X : l'INCLUDE sauté a émis du code", r.Morceaux(256))
	}
	// le même INCLUDE actif émet bien son code
	r2, err := faitN(map[string]string{
		"a.asm":   " ORG $1000\nOUI EQU 1\n IFDEF OUI\n INCLUDE \"inc.asm\"\n ENDC\n FCB 1\n",
		"inc.asm": " FCB $EE\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if m := r2.Morceaux(256); len(m) != 1 || fmt.Sprintf("%X", m[0].Octets) != "EE01" {
		t.Errorf("%X : l'INCLUDE actif n'a pas émis son code", r2.Morceaux(256))
	}
}

func TestConditionnelFautes(t *testing.T) {
	for source, motif := range map[string]string{
		" IFDEF X\n FCB 1":       "sans ENDC",
		" ELSE\n":                "ELSE sans",
		" ENDC\n":                "ENDC sans",
		" IFDEF\n FCB 1\n ENDC":  "symbole attendu",
	} {
		if _, err := fait(source + "\n"); err == nil || !strings.Contains(err.Error(), motif) {
			t.Errorf("%q : %v, « %s » attendu", source, err, motif)
		}
	}
}
