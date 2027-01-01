// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestBibliothequePartagee : un projet emploie les ressources d'une bibliothèque partagée,
// les conflits de noms sont signalés, et la Fiche propose les ressources de la bibliothèque.
func TestBibliothequePartagee(t *testing.T) {
	racine := t.TempDir()
	biblio := filepath.Join(racine, "bibliotheques")
	t.Setenv("SQUALE_BIBLIO", biblio)

	ecrire := func(parts ...string) {
		t.Helper()
		contenu := parts[len(parts)-1]
		f := filepath.Join(parts[:len(parts)-1]...)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(contenu), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// une bibliothèque « commun » avec un sprite et un bruitage partagés
	ecrire(biblio, "commun", "dessins", "coeur.spr", "fond 7\nsprite coeur 3 3\n.1.\n111\n.1.\n")
	ecrire(biblio, "commun", "dessins", "bip.son", "effet bip\n110 12\n110 8\n")

	// un projet BASIC qui la déclare et a son propre sprite
	jeu := filepath.Join(racine, "jeu")
	ecrire(jeu, "sqforge.toml", "nom = \"JEU\"\nlangage = \"basic\"\nsupports = [\"cartouche\"]\nbibliotheques = [\"commun\"]\n")
	ecrire(jeu, "src", "main.bas", "10 #SPRITE coeur,10,10\n20 #BRUITAGE bip\n")
	ecrire(jeu, "dessins", "balle.spr", "fond 7\nsprite balle 2 2\n11\n11\n")

	p, err := Ouvre(jeu)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Bibliotheques) != 1 {
		t.Fatalf("bibliothèques résolues : %v", p.Bibliotheques)
	}

	d, err := prepare(p)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(d.sprites, "coeur") {
		t.Errorf("sprite de bibliothèque « coeur » absent : %v", d.sprites)
	}
	if !slices.Contains(d.sprites, "balle") {
		t.Errorf("sprite du projet « balle » absent : %v", d.sprites)
	}
	if !slices.Contains(d.effets, "bip") {
		t.Errorf("bruitage de bibliothèque « bip » absent : %v", d.effets)
	}

	// la Fiche propose la ressource partagée, sans fichier ouvrable et en comptant ses emplois
	var coeur *Ressource
	res := ressourcesBiblio(jeu, p.Bibliotheques[0])
	for i := range res {
		if res[i].N == "coeur" {
			coeur = &res[i]
		}
	}
	if coeur == nil {
		t.Fatal("la Fiche ne propose pas le sprite partagé « coeur »")
	}
	if coeur.F != "" {
		t.Errorf("une ressource de bibliothèque ne doit pas être ouvrable : F=%q", coeur.F)
	}
	if coeur.U != 1 {
		t.Errorf("emplois de « coeur » dans le projet : %d, attendu 1", coeur.U)
	}
	if !strings.Contains(coeur.D, "commun") {
		t.Errorf("le détail devrait nommer la bibliothèque : %q", coeur.D)
	}

	// conflit de nom : le même sprite aussi dans le projet
	ecrire(jeu, "dessins", "coeur.spr", "fond 7\nsprite coeur 2 2\n11\n11\n")
	if _, err := prepare(p); err == nil {
		t.Error("un nom de ressource en double (projet + bibliothèque) devrait être une faute")
	}
}

// TestBibliothequeCode : un projet emploie du code d'une bibliothèque — une routine en
// assembleur (INCLUDE), une fonction en C (.h + .c liés) — et les symboles sont proposés.
func TestBibliothequeCode(t *testing.T) {
	racine := t.TempDir()
	biblio := filepath.Join(racine, "bibliotheques")
	t.Setenv("SQUALE_BIBLIO", biblio)

	ecrire := func(parts ...string) {
		t.Helper()
		contenu := parts[len(parts)-1]
		f := filepath.Join(parts[:len(parts)-1]...)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(contenu), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// assembleur : une routine « cadre » dans la bibliothèque « boite »
	ecrire(biblio, "boite", "src", "cadre.inc", "; cadre : routine d'exemple de la bibliotheque\ncadre   RTS\n")
	asmjeu := filepath.Join(racine, "asmjeu")
	ecrire(asmjeu, "sqforge.toml", "nom = \"ASMJEU\"\nlangage = \"asm\"\nsupports = [\"cartouche\"]\nbibliotheques = [\"boite\"]\n")
	ecrire(asmjeu, "src", "main.asm", "        INCLUDE \"depart.inc\"\ndebut   JSR prepare\n        JSR cadre\n        BRA debut\n\n        INCLUDE \"dessins.inc\"\n        INCLUDE \"sprites.inc\"\n        INCLUDE \"cadre.inc\"\n        INCLUDE \"outils.inc\"\n")

	pa, err := Ouvre(asmjeu)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Construit(pa, func(string) {}); err != nil {
		t.Fatalf("construction asm : %v", err)
	}
	if !slices.ContainsFunc(motsBiblio("asm", pa.Bibliotheques[0]), func(m Mot) bool { return m.N == "cadre" }) {
		t.Error("la routine « cadre » n'est pas proposée à l'autocomplétion")
	}

	// C : une fonction « deux » déclarée dans un .h, définie dans un .c
	if _, err := cmoc(); err != nil {
		t.Skip("compilateur C absent : partie C sautée")
	}
	ecrire(biblio, "util", "src", "util.h", "#include \"squale.h\"\noctet deux(octet n); /* double n */\n")
	ecrire(biblio, "util", "src", "util.c", "#include \"util.h\"\noctet deux(octet n) { return n * 2; }\n")
	cjeu := filepath.Join(racine, "cjeu")
	ecrire(cjeu, "sqforge.toml", "nom = \"CJEU\"\nlangage = \"c\"\nsupports = [\"cartouche\"]\nbibliotheques = [\"util\"]\n")
	ecrire(cjeu, "src", "main.c", "#include \"squale.h\"\n#include \"util.h\"\nint main(void) { prepare(); couleur(VERT); ecris(deux(40), 130, \"OK\"); for (;;) trame(); return 0; }\n")

	pc, err := Ouvre(cjeu)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Construit(pc, func(string) {}); err != nil {
		t.Fatalf("construction C : %v", err)
	}
	if !slices.ContainsFunc(motsBiblioC(pc.Bibliotheques[0]), func(m Mot) bool { return m.N == "deux" }) {
		t.Error("la fonction « deux » n'est pas proposée à l'autocomplétion")
	}
}

// TestBibliothequeIntrouvable : une bibliothèque déclarée mais absente est une faute claire.
func TestBibliothequeIntrouvable(t *testing.T) {
	racine := t.TempDir()
	t.Setenv("SQUALE_BIBLIO", filepath.Join(racine, "bibliotheques"))
	jeu := filepath.Join(racine, "jeu")
	if err := os.MkdirAll(filepath.Join(jeu, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(jeu, "sqforge.toml"), []byte("nom = \"JEU\"\nlangage = \"basic\"\nsupports = [\"cartouche\"]\nbibliotheques = [\"absente\"]\n"), 0o644)
	os.WriteFile(filepath.Join(jeu, "src", "main.bas"), []byte("10 HGR\n"), 0o644)
	if _, err := Ouvre(jeu); err == nil {
		t.Error("une bibliothèque introuvable devrait être refusée")
	}
}
