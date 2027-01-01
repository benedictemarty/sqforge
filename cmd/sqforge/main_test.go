// SPDX-License-Identifier: EUPL-1.2

package main

import (
	"bytes"
	"errors"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDecoupe(t *testing.T) {
	o := []option{support, images, noir}
	for mots, voulu := range map[string]string{"a b": "a b|", "a -s x b": "a b|--support=x", "--support=x a": "a|--support=x", "-f 3 --garder-noir a": "a|--garder-noir= --images=3"} {
		args, opts, err := decoupe(strings.Fields(mots), o)
		if err != nil {
			t.Fatal(mots, err)
		}
		l := []string{}
		for _, k := range slices.Sorted(maps.Keys(opts)) {
			l = append(l, k+"="+opts[k])
		}
		if r := strings.Join(args, " ") + "|" + strings.Join(l, " "); r != voulu {
			t.Error(mots, ":", r)
		}
	}
}

func TestMalEcrit(t *testing.T) {
	for _, mots := range []string{"zut", "nouveau c", "construire a b", "construire -s x", "ecran a b -f", "ecran a b -f zut", "atelier -p 99999", "importer a b -l 0"} {
		var u usage
		if err := execute(strings.Fields(mots)); !errors.As(err, &u) {
			t.Error(mots, ":", err)
		}
	}
}

func TestNouveauEtConstruire(t *testing.T) {
	d := filepath.Join(t.TempDir(), "JEU")
	for _, c := range [][]string{{"nouveau", "asm", d}, {"construire", d}} {
		if err := execute(c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(d, "build/jeu.rom")); err != nil {
		t.Error(err)
	}
	if err := execute([]string{"lancer", d, "-s", "disque"}); err == nil || !strings.Contains(err.Error(), "supports") {
		t.Error(err)
	}
}

func TestEnPNG(t *testing.T) {
	o, err := enPNG([]byte("P6\n2 1\n255\n\x01\x02\x03\xff\x00\x10"))
	if err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(bytes.NewReader(o))
	if err != nil {
		t.Fatal(err)
	}
	if r, v, b, _ := im.At(1, 0).RGBA(); r>>8 != 255 || v != 0 || b>>8 != 16 {
		t.Error(r, v, b)
	}
	if _, err := enPNG([]byte("P6\n9 9\n255\n")); err == nil {
		t.Error("image coupée acceptée")
	}
}
