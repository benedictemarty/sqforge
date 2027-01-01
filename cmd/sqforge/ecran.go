// SPDX-License-Identifier: EUPL-1.2

package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// copieEcran lance l'émulateur sans fenêtre et range son écran, en .ppm ou en .png selon le nom.
func copieEcran(mots []string, sortie string) error {
	t, err := os.MkdirTemp("", "sqforge-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(t)
	f := filepath.Join(t, "ecran.ppm")
	if o, err := exec.Command(mots[0], append(mots[1:], "--screenshot", f)...).CombinedOutput(); err != nil {
		return fmt.Errorf("émulateur : %v\n%s", err, bytes.TrimSpace(o))
	}
	d, err := os.ReadFile(f)
	if err != nil {
		return err
	}
	if strings.EqualFold(filepath.Ext(sortie), ".png") {
		if d, err = enPNG(d); err != nil {
			return err
		}
	}
	if err := os.WriteFile(sortie, d, 0o644); err != nil {
		return err
	}
	fmt.Println(sortie)
	return nil
}

// enPNG convertit un PPM binaire à 255 niveaux, tel que l'émulateur l'écrit.
func enPNG(d []byte) ([]byte, error) {
	var l, h, niveaux int
	if _, err := fmt.Fscanf(bytes.NewReader(d), "P6\n%d %d\n%d", &l, &h, &niveaux); err != nil || niveaux != 255 || l < 1 || h < 1 || len(d) < 3*l*h {
		return nil, errors.New("écran illisible")
	}
	im, p := image.NewNRGBA(image.Rect(0, 0, l, h)), d[len(d)-3*l*h:]
	for i := 0; i < l*h; i++ {
		copy(im.Pix[4*i:], p[3*i:3*i+3])
		im.Pix[4*i+3] = 255
	}
	var b bytes.Buffer
	err := png.Encode(&b, im)
	return b.Bytes(), err
}
