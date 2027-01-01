// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBasicLabels : GOTO/GOSUB/THEN visent une étiquette ; la forge la résout en numéro,
// signale une étiquette inconnue ou définie deux fois.
func TestBasicLabels(t *testing.T) {
	l, err := traduit("HGR\nLABEL boucle\nPLOT 1,1\nIF X<5 THEN boucle\nGOTO boucle\n", "main.bas", &Dessins{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var num string
	var joint string
	for _, x := range l {
		joint += x.t + "\n"
		if strings.Contains(x.t, "LABEL") {
			num = strings.SplitN(x.t, " ", 2)[0]
		}
	}
	if num == "" {
		t.Fatalf("ligne LABEL absente : %q", joint)
	}
	if !strings.Contains(joint, "GOTO "+num) {
		t.Errorf("GOTO non résolu vers %s : %q", num, joint)
	}
	if !strings.Contains(joint, "THEN "+num) {
		t.Errorf("THEN non résolu vers %s : %q", num, joint)
	}

	if _, err := traduit("HGR\nGOTO nulle\n", "main.bas", &Dessins{}, nil); err == nil || !strings.Contains(err.Error(), "inconnue") {
		t.Errorf("étiquette inconnue non signalée : %v", err)
	}
	if _, err := traduit("LABEL a\nHGR\nLABEL a\nPLOT 1,1\n", "main.bas", &Dessins{}, nil); err == nil || !strings.Contains(err.Error(), "deux fois") {
		t.Errorf("étiquette en double non signalée : %v", err)
	}

	// ON … GOTO vise une liste d'étiquettes
	l, err = traduit("LABEL un\nPLOT 1,1\nLABEL deux\nPLOT 2,2\nON X GOTO un,deux\n", "main.bas", &Dessins{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	joint = ""
	nums := map[string]string{}
	for _, x := range l {
		joint += x.t + "\n"
		if strings.Contains(x.t, "LABEL un") {
			nums["un"] = strings.SplitN(x.t, " ", 2)[0]
		}
		if strings.Contains(x.t, "LABEL deux") {
			nums["deux"] = strings.SplitN(x.t, " ", 2)[0]
		}
	}
	if !strings.Contains(joint, "GOTO "+nums["un"]+","+nums["deux"]) {
		t.Errorf("ON … GOTO non résolu (%s,%s) : %q", nums["un"], nums["deux"], joint)
	}
}

// TestBasicImport : #import insère le BASIC d'une bibliothèque, ses étiquettes préfixées pour
// ne pas heurter celles du projet ; un #import non déclaré est refusé.
func TestBasicImport(t *testing.T) {
	racine := t.TempDir()
	t.Setenv("SQUALE_BIBLIO", filepath.Join(racine, "bibliotheques"))
	ecrire := func(parts ...string) {
		t.Helper()
		f := filepath.Join(parts[:len(parts)-1]...)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(parts[len(parts)-1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// bibliothèque avec un sous-programme « pose », et le projet a sa PROPRE étiquette « pose »
	ecrire(racine, "bibliotheques", "physique", "src", "physique.bas", "LABEL pose\nCOLOR 1:PLOT PX,100\nRETURN\n")
	jeu := filepath.Join(racine, "jeu")
	ecrire(jeu, "sqforge.toml", "nom = \"JEU\"\nlangage = \"basic\"\nsupports = [\"cartouche\"]\nbibliotheques = [\"physique\"]\n")
	ecrire(jeu, "src", "main.bas", "HGR:COLOR 7:CLRG\nPX=40:GOSUB physique_pose\nGOSUB pose\nLABEL fin\nGOTO fin\nLABEL pose\nPLOT 10,10:RETURN\n#import physique\n")

	p, err := Ouvre(jeu)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Construit(p, func(string) {}); err != nil {
		t.Fatalf("construction avec #import : %v", err) // l'étiquette « pose » du projet et celle de la bibliothèque coexistent
	}

	// #import d'une bibliothèque non déclarée
	ecrire(jeu, "src", "main.bas", "HGR\n#import absente\n")
	if _, err := Construit(p, func(string) {}); err == nil || !strings.Contains(err.Error(), "non déclarée") {
		t.Errorf("#import non déclaré non refusé : %v", err)
	}
}

// TestBasicLabelsConstruit : un programme BASIC à base d'étiquettes, sans numéros, se construit
// jusqu'au bout (SQLBasic accepte la sortie résolue) ; une étiquette inconnue est refusée.
func TestBasicLabelsConstruit(t *testing.T) {
	racine := t.TempDir()
	jeu := filepath.Join(racine, "jeu")
	ecrire := func(parts ...string) {
		t.Helper()
		f := filepath.Join(parts[:len(parts)-1]...)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(parts[len(parts)-1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ecrire(jeu, "sqforge.toml", "nom = \"JEU\"\nlangage = \"basic\"\nsupports = [\"cartouche\"]\n")
	ecrire(jeu, "src", "main.bas", "HGR:COLOR 7:CLRG\nN=0\nLABEL pousse\nCOLOR 1:PLOT N,100:N=N+1\nIF N<80 THEN pousse\nLABEL fin\nGOTO fin\n")

	p, err := Ouvre(jeu)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Construit(p, func(string) {}); err != nil {
		t.Fatalf("construction avec étiquettes : %v", err)
	}

	ecrire(jeu, "src", "main.bas", "HGR\nLABEL a\nGOTO absente\n")
	if _, err := Construit(p, func(string) {}); err == nil || !strings.Contains(err.Error(), "inconnue") {
		t.Errorf("étiquette inconnue à la construction non refusée : %v", err)
	}
}
