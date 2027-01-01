// SPDX-License-Identifier: EUPL-1.2

package forge

import (
	"strconv"
	"strings"
)

// lisToml lit la part de TOML qu'emploie sqforge.toml : « clé = valeur », où la valeur est un texte, une liste de textes, un entier ou un booléen.
// Rend des string, []string, int et bool.
func lisToml(t string) (map[string]any, error) {
	l := &toml{t: finsDeLigne.Replace(t)}
	r := map[string]any{}
	for l.blancs(true); l.i < len(l.t); l.blancs(true) {
		cle := l.jusqua(func(c byte) bool {
			return !(c == '_' || c == '-' || c >= '0' && c <= '9' || c|32 >= 'a' && c|32 <= 'z')
		})
		if cle == "" {
			return nil, l.faute("« clé = valeur » attendu")
		}
		if _, oui := r[cle]; oui {
			return nil, l.faute("« " + cle + " » écrit deux fois")
		}
		l.blancs(false)
		if !l.prend('=') {
			return nil, l.faute("« = » attendu après « " + cle + " »")
		}
		v, err := l.valeur()
		if err != nil {
			return nil, err
		}
		r[cle] = v
		l.blancs(false)
		if l.i < len(l.t) && l.t[l.i] != '\n' {
			return nil, l.faute("texte en trop après la valeur de « " + cle + " »")
		}
	}
	return r, nil
}

type toml struct {
	t string
	i int
}

func (l *toml) faute(m string) error {
	return faute("sqforge.toml:%d : %s", strings.Count(l.t[:l.i], "\n")+1, m)
}

func (l *toml) prend(c byte) bool {
	if l.i < len(l.t) && l.t[l.i] == c {
		l.i++
		return true
	}
	return false
}

func (l *toml) jusqua(fin func(byte) bool) string {
	d := l.i
	for l.i < len(l.t) && !fin(l.t[l.i]) {
		l.i++
	}
	return l.t[d:l.i]
}

// blancs saute espaces et commentaires, et les fins de ligne si « toutes ».
func (l *toml) blancs(toutes bool) {
	for l.i < len(l.t) {
		switch c := l.t[l.i]; {
		case c == ' ' || c == '\t' || c == '\n' && toutes:
			l.i++
		case c == '#':
			l.jusqua(func(c byte) bool { return c == '\n' })
		default:
			return
		}
	}
}

func (l *toml) valeur() (any, error) {
	l.blancs(false)
	if l.i < len(l.t) && (l.t[l.i] == '"' || l.t[l.i] == '\'') {
		return l.texte()
	}
	if l.prend('[') {
		r := []string{}
		for {
			l.blancs(true)
			if l.prend(']') {
				return r, nil
			}
			s, err := l.texte()
			if err != nil {
				return nil, err
			}
			r = append(r, s)
			l.blancs(true)
			if !l.prend(',') && (l.i == len(l.t) || l.t[l.i] != ']') {
				return nil, l.faute("« , » ou « ] » attendu")
			}
		}
	}
	switch m := l.jusqua(func(c byte) bool { return strings.IndexByte(" \t\n#,", c) >= 0 }); m {
	case "true", "false":
		return m == "true", nil
	default:
		if v, err := strconv.Atoi(m); err == nil {
			return v, nil
		}
		return nil, l.faute("valeur incorrecte : un texte entre guillemets, ou une liste de textes")
	}
}

func (l *toml) texte() (string, error) {
	d := l.i
	if l.prend('\'') {
		s := l.jusqua(func(c byte) bool { return c == '\'' || c == '\n' })
		if l.prend('\'') {
			return s, nil
		}
	} else if l.prend('"') {
		for l.i < len(l.t) && l.t[l.i] != '\n' {
			if l.prend('"') {
				if s, err := strconv.Unquote(l.t[d:l.i]); err == nil {
					return s, nil
				}
				break
			}
			if l.prend('\\') && l.i == len(l.t) {
				break
			}
			l.i++
		}
	}
	l.i = d
	return "", l.faute("texte entre guillemets attendu")
}
