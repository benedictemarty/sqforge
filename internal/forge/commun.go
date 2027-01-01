// SPDX-License-Identifier: EUPL-1.2

// Package forge : du projet (sources et dessins) à la cartouche, la cassette et la disquette, et l'atelier qui s'en sert.
package forge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/benedictemarty/sqforge"
)

// Erreur : faute de l'utilisateur ou de son programme, montrée telle quelle.
type Erreur string

func (e Erreur) Error() string { return string(e) }

// enErreur dit si err est, ou contient, une Erreur.
func enErreur(err error) (Erreur, bool) {
	var e Erreur
	oui := errors.As(err, &e)
	return e, oui
}

func faute(f string, v ...any) error { return Erreur(fmt.Sprintf(f, v...)) }

// Racine : dossier de l'exécutable. Le compilateur C et l'émulateur s'y cherchent, les projets de l'atelier s'y rangent.
var Racine = func() string {
	p, err := os.Executable()
	if err != nil {
		return "."
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return filepath.Dir(p)
}()

const biblioAsm, biblioBasic = "biblio/asm", "biblio/basic"

// embarque lit un fichier de l'exécutable ; son absence serait un défaut de construction.
func embarque(nom string) []byte {
	d, err := sqforge.Fichiers.ReadFile(nom)
	if err != nil {
		panic(err)
	}
	return d
}

// lit un fichier du projet, ou de l'exécutable si son nom commence par « biblio/ ».
func lit(nom string) ([]byte, error) {
	if strings.HasPrefix(nom, "biblio/") {
		return sqforge.Fichiers.ReadFile(nom)
	}
	return os.ReadFile(nom)
}

// lisTexte lit un fichier UTF-8 ; « montre » est son nom dans le message.
func lisTexte(f, montre string) (string, error) {
	d, err := os.ReadFile(f)
	if err != nil {
		return "", err
	}
	if !utf8.Valid(d) {
		return "", faute("%s : ce n'est pas un fichier texte en UTF-8", montre)
	}
	return string(d), nil
}

var finsDeLigne = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// lignes découpe un texte ; une fin de ligne au bout ne compte pas.
func lignes(t string) []string {
	if t = strings.TrimSuffix(finsDeLigne.Replace(t), "\n"); t == "" {
		return nil
	}
	return strings.Split(t, "\n")
}

func existe(f string) bool { _, err := os.Stat(f); return err == nil }

func estFichier(f string) bool { i, err := os.Stat(f); return err == nil && i.Mode().IsRegular() }

// fichiers rend, triés, les noms des fichiers d'un dossier, avec « / » ; un lien compte comme ce qu'il désigne.
func fichiers(dossier string) ([]string, error) {
	var r []string
	err := filepath.WalkDir(dossier, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && estFichier(p) {
			n, _ := filepath.Rel(dossier, p)
			r = append(r, filepath.ToSlash(n))
		}
		return nil
	})
	return r, err
}

// dedans dit si le fichier, liens suivis, est sous le dossier.
func dedans(dossier, f string) bool {
	d, err := filepath.EvalSymlinks(dossier)
	if err != nil {
		return false
	}
	// un fichier à créer : son dossier, ou celui du dessus, existe
	for {
		if r, err := filepath.EvalSymlinks(f); err == nil {
			n, err := filepath.Rel(d, r)
			return err == nil && filepath.IsLocal(n)
		}
		if i, err := os.Lstat(f); err == nil && i.Mode()&fs.ModeSymlink != 0 { // lien vers rien
			return false
		}
		if f = filepath.Dir(f); len(f) < len(dossier) {
			return false
		}
	}
}

// lance un programme ; rend ce qu'il affiche, ou une Erreur avec ses messages.
func lance(dossier, programme string, mots ...string) (string, error) {
	nom := filepath.Base(programme)
	ctx, fin := context.WithTimeout(context.Background(), 5*time.Minute)
	defer fin()
	c := exec.CommandContext(ctx, programme, mots...)
	var err, sortie bytes.Buffer
	c.Dir, c.Stderr, c.Stdout = dossier, &err, &sortie
	// cmoc cherche lwasm et lwlink dans le PATH
	c.Env = append(os.Environ(), "PATH="+filepath.Dir(programme)+string(os.PathListSeparator)+os.Getenv("PATH"))
	e := c.Run()
	texte := strings.TrimSpace(strings.ToValidUTF8(err.String()+sortie.String(), "\uFFFD"))
	var code *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return "", faute("%s : trop long, arrêté", nom)
	case errors.As(e, &code) && texte != "":
		return "", Erreur(texte)
	case e != nil:
		return "", faute("%s : %v", nom, e)
	}
	return texte, nil
}

// Phosquale rend le dossier de l'émulateur : variable PHOSQUALE, sinon ../Phosquale ; vide s'il n'y est pas.
func Phosquale() string {
	d := os.Getenv("PHOSQUALE")
	if d == "" {
		d = filepath.Join(filepath.Dir(Racine), "Phosquale")
	}
	if _, err := exec.LookPath(filepath.Join(d, "phosquale")); err != nil && !existe(filepath.Join(d, "build/web/index.html")) {
		return ""
	}
	return d
}

func cmoc() (string, error) {
	if c, err := exec.LookPath(filepath.Join(Racine, "build/cmoc/bin/cmoc")); err == nil {
		return c, nil
	}
	c, err := exec.LookPath("cmoc")
	if err == nil {
		_, err = exec.LookPath("lwasm")
	}
	if err != nil {
		return "", faute("compilateur C absent : lancer « make cmoc » dans les sources de la forge, ou mettre cmoc et lwasm dans le PATH")
	}
	return c, nil
}

// re compile les expressions du paquet.
var re = regexp.MustCompile
