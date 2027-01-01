// SPDX-License-Identifier: EUPL-1.2

// Package sqforge porte les fichiers embarqués dans l'exécutable : bibliothèques du Squale, modèles de projets et page de l'atelier.
package sqforge

import (
	"embed"
	"strings"
)

//go:embed biblio modeles web
var Fichiers embed.FS

//go:embed VERSION
var version string

var Version = strings.TrimSpace(version)
