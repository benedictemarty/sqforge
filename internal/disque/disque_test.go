// SPDX-License-Identifier: EUPL-1.2

package disque

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"
)

func pleine(t *testing.T) *Disquette {
	d := Cree("ESSAI", time.Date(1985, 2, 3, 0, 0, 0, 0, time.UTC))
	for _, n := range []string{"UN.CMD", "DEUX.TXT"} {
		if err := d.Ajoute(n, bytes.Repeat([]byte(n), 200)); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

func TestAllerRetour(t *testing.T) {
	d := pleine(t)
	if err := d.Amorce(make([]byte, 256), "UN.CMD"); err != nil {
		t.Fatal(err)
	}
	r, err := Lit(d.Octets())
	if err != nil || *r != *d {
		t.Fatal("la relecture ne rend pas la disquette", err)
	}
	if f := r.Controle(); f != nil {
		t.Error(f)
	}
	if !slices.Equal(r.Noms(), []string{"UN.CMD", "DEUX.TXT"}) {
		t.Error(r.Noms())
	}
	if b := r.sect[0][1]; b[5] != 1 || b[6] != 1 {
		t.Error("l'amorce ne mène pas au fichier")
	}
	if _, err := Lit(d.Octets()[1:]); err == nil {
		t.Error("image coupée acceptée")
	}
}

func TestRefus(t *testing.T) {
	d := pleine(t)
	for quoi, err := range map[string]error{"doublon": d.Ajoute("UN.CMD", []byte{1}), "trop gros": d.Ajoute("GROS.CMD", make([]byte, 200000)), "vide": d.Ajoute("VIDE.CMD", nil), "amorce": d.Amorce(make([]byte, 99), "RIEN.CMD")} {
		if err == nil {
			t.Error(quoi, ": accepté")
		}
	}
	if f := d.Controle(); f != nil {
		t.Error("abîmée par un refus :", f)
	}
}

func TestDisquettePleine(t *testing.T) {
	d := Cree("A", time.Now())
	if err := d.Ajoute("TOUT.BIN", make([]byte, (pistes-1)*parPiste*utiles)); err != nil {
		t.Fatal(err)
	}
	if f := d.Controle(); f != nil || d.libres() != 0 {
		t.Error(f)
	}
}

// Chaque défaut est vu.
func TestControle(t *testing.T) {
	for motif, abime := range map[string]func(*Disquette){
		"boucle":           func(d *Disquette) { relie(d.sect[1][7][:], adr{1, 1}) },
		"impossible":       func(d *Disquette) { relie(d.sect[1][2][:], adr{99, 1}) },
		"numéro":           func(d *Disquette) { met(d.sect[1][2][2:], 9) },
		"finit en":         func(d *Disquette) { relie(d.sect[1][2][:], adr{}) },
		"dans le SIR":      func(d *Disquette) { met(d.sir()[33:], 5) },
		"ni libre":         func(d *Disquette) { d.sect[0][5][16] |= 0x80 },
		"déjà utilisé":     func(d *Disquette) { relie(d.sir()[29:], adr{1, 1}) },
		"au répertoire":    func(d *Disquette) { met(d.sect[0][5][16+17:], 2) },
		"DEUX.TXT : finit": func(d *Disquette) { relie(d.sect[0][5][16+24+15:], adr{1, 1}) },
	} {
		d := pleine(t)
		abime(d)
		if f := strings.Join(d.Controle(), "\n"); !strings.Contains(f, motif) {
			t.Errorf("« %s » attendu : %s", motif, f)
		}
	}
}
