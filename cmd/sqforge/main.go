// SPDX-License-Identifier: EUPL-1.2

// Commande sqforge : sqforge aide.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/benedictemarty/sqforge"
	"github.com/benedictemarty/sqforge/internal/forge"
)

const aide = `Forge logicielle pour le Squale d'Apollo 7 : assembleur, C et BASIC.

  sqforge atelier [-d DOSSIER] [-p PORT] [--sans-navigateur]    ouvre l'atelier dans le navigateur
  sqforge nouveau asm|c|basic DOSSIER                           crée un projet
  sqforge construire [DOSSIER]                                  fabrique cartouche, cassette et disquette
  sqforge lancer [DOSSIER] [-s SUPPORT]                         construit, puis ouvre l'émulateur
  sqforge ecran DOSSIER SORTIE.png|.ppm [-s SUPPORT] [-f IMAGES]
                                                                construit, lance sans fenêtre et copie l'écran ;
                                                                50 images par seconde, 400 si absent
  sqforge importer SOURCE SORTIE.img [-l LARGEUR] [-H HAUTEUR] [--garder-noir]
                                                                convertit une image PNG, JPEG ou GIF ;
                                                                le noir devient transparent, sauf avec --garder-noir
  sqforge lsp                                                   serveur de langage (LSP) sur l'entrée/sortie standard
  sqforge version
`

// option d'une commande : sans valeur si « drapeau ».
type option struct {
	court, long string
	drapeau     bool
}

var (
	support = option{court: "-s", long: "--support"}
	dossier = option{court: "-d", long: "--dossier"}
	port    = option{court: "-p", long: "--port"}
	images  = option{court: "-f", long: "--images"}
	largeur = option{court: "-l", long: "--largeur"}
	hauteur = option{court: "-H", long: "--hauteur"}
	noir    = option{long: "--garder-noir", drapeau: true}
	seul    = option{long: "--sans-navigateur", drapeau: true}
)

var commandes = map[string]struct {
	min, max int // arguments
	options  []option
	fait     func([]string, map[string]string) error
}{
	"nouveau":    {2, 2, nil, nouveau},
	"construire": {0, 1, nil, construire},
	"lancer":     {0, 1, []option{support}, lancer},
	"ecran":      {2, 2, []option{support, images}, ecran},
	"importer":   {2, 2, []option{largeur, hauteur, noir}, importer},
	"atelier":    {0, 0, []option{dossier, port, seul}, atelier},
	"lsp":        {0, 0, nil, servirLangage},
}

// servirLangage ouvre le serveur de langage sur l'entrée/sortie standard, pour un éditeur (VS Code…).
func servirLangage(_ []string, _ map[string]string) error {
	return forge.ServeurLangage(os.Stdin, os.Stdout)
}

// usage : commande mal écrite, code 2.
type usage string

func (u usage) Error() string { return string(u) }

func main() {
	err := execute(os.Args[1:])
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, err)
	if _, oui := err.(usage); oui {
		fmt.Fprintln(os.Stderr, "« sqforge aide » montre les commandes.")
		os.Exit(2)
	}
	os.Exit(1)
}

func execute(mots []string) error {
	if len(mots) == 0 {
		fmt.Print(aide)
		return nil
	}
	switch mots[0] {
	case "aide", "-h", "--help":
		fmt.Print(aide)
		return nil
	case "version", "-V", "--version":
		fmt.Println("SqForge", sqforge.Version)
		return nil
	}
	c, oui := commandes[mots[0]]
	if !oui {
		return usage(fmt.Sprintf("commande inconnue : %s", mots[0]))
	}
	args, opts, err := decoupe(mots[1:], c.options)
	if err != nil {
		return err
	}
	if len(args) < c.min || len(args) > c.max {
		return usage(fmt.Sprintf("%s : nombre d'arguments incorrect", mots[0]))
	}
	return c.fait(args, opts)
}

// decoupe sépare arguments et options, dans n'importe quel ordre ; les options sont rendues sous leur nom long.
func decoupe(mots []string, permises []option) ([]string, map[string]string, error) {
	var args []string
	opts := map[string]string{}
	for i := 0; i < len(mots); i++ {
		if !strings.HasPrefix(mots[i], "-") {
			args = append(args, mots[i])
			continue
		}
		nom, v, egal := strings.Cut(mots[i], "=")
		k := slices.IndexFunc(permises, func(o option) bool { return nom == o.long || nom == o.court })
		if k < 0 {
			return nil, nil, usage("option inconnue : " + nom)
		}
		if !egal && !permises[k].drapeau {
			if i++; i == len(mots) {
				return nil, nil, usage(nom + " : valeur attendue")
			}
			v = mots[i]
		}
		opts[permises[k].long] = v
	}
	return args, opts, nil
}

// entier rend la valeur d'une option, ou « defaut » si elle est absente.
func entier(opts map[string]string, o option, defaut, min, max int) (int, error) {
	s, oui := opts[o.long]
	if !oui {
		return defaut, nil
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < min || v > max {
		return 0, usage(fmt.Sprintf("%s %s : nombre de %d à %d attendu", o.long, s, min, max))
	}
	return v, nil
}

func dit(t string) { fmt.Println(t) }

func nouveau(args []string, _ map[string]string) error {
	p, err := forge.Nouveau(args[1], args[0])
	if err != nil {
		return err
	}
	fmt.Printf("%s créé : modifier %s, puis « sqforge lancer %s »\n", p.Dossier, p.Relatif(p.Sources[0]), args[1])
	return nil
}

func projet(args []string) (*forge.Projet, error) {
	if len(args) == 0 {
		return forge.Ouvre(".")
	}
	return forge.Ouvre(args[0])
}

func construire(args []string, _ map[string]string) error {
	p, err := projet(args)
	if err == nil {
		_, err = forge.Construit(p, dit)
	}
	return err
}

// prepare construit le projet ; rend l'émulateur et ses options pour le support voulu, le premier du projet si rien n'est demandé.
func prepare(args []string, opts map[string]string) (string, []string, error) {
	p, err := projet(args)
	if err != nil {
		return "", nil, err
	}
	s := opts[support.long]
	if s == "" {
		s = p.Supports[0]
	}
	if !slices.Contains(p.Supports, s) {
		return "", nil, fmt.Errorf("%s ne fabrique pas de %s : voir « supports » dans sqforge.toml", p.Nom, s)
	}
	d := forge.Phosquale()
	e, err := exec.LookPath(filepath.Join(d, "phosquale"))
	if d == "" || err != nil {
		return "", nil, fmt.Errorf("émulateur absent : mettre Phosquale, construit, à côté du dossier de sqforge, ou son chemin dans la variable PHOSQUALE")
	}
	r, err := forge.Construit(p, dit)
	if err != nil {
		return "", nil, err
	}
	return e, append([]string{"--rom", "libre"}, map[string][]string{"cartouche": {"-c", r[s]}, "cassette": {"-t", r[s], "--turbo-tape", "--type-keys", "e"}, "disquette": {"--disk", r[s]}}[s]...), nil
}

func lancer(args []string, opts map[string]string) error {
	e, o, err := prepare(args, opts)
	if err != nil {
		return err
	}
	c := exec.Command(e, o...)
	c.Dir = filepath.Dir(o[3]) // l'émulateur écrit ses réglages dans le dossier courant
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}

func ecran(args []string, opts map[string]string) error {
	n, err := entier(opts, images, 400, 1, 1000000)
	if err != nil {
		return err
	}
	e, o, err := prepare(args[:1], opts)
	if err != nil {
		return err
	}
	return copieEcran(append([]string{e}, append(o, "--no-config", "-n", "-f", strconv.Itoa(n))...), args[1])
}

func importer(args []string, opts map[string]string) error {
	l, err := entier(opts, largeur, 0, 1, 256)
	if err != nil {
		return err
	}
	h, err := entier(opts, hauteur, 0, 1, 256)
	if err != nil {
		return err
	}
	_, garde := opts[noir.long]
	l, h, n, err := forge.Importe(args[0], args[1], l, h, !garde)
	if err != nil {
		return err
	}
	fmt.Printf("%s : %d x %d points, %d octets dans le programme\n", args[1], l, h, n)
	return nil
}

func atelier(_ []string, opts map[string]string) error {
	n, err := entier(opts, port, 8095, 0, 65535)
	if err != nil {
		return err
	}
	d, oui := opts[dossier.long]
	if !oui {
		d = filepath.Join(forge.Racine, "projets")
	}
	_, sans := opts[seul.long]
	return forge.Sert(d, n, !sans)
}
