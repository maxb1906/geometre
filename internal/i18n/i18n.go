// Package i18n fournit les traductions de Géomètre (assets/i18n/fr.json et
// en.json), avec le module commun de la suite (socle/i18n). Aucune chaîne
// destinée à l'utilisateur n'est écrite en dur dans le code.
package i18n

import (
	"os"
	"strings"
	"sync"

	si18n "github.com/maxb1906/socle/v2/i18n/named"

	"github.com/maxb1906/geometre/assets"
)

// Langues prises en charge.
const (
	FR = "fr"
	NL = "nl"
	EN = "en"
)

// Bundle et Translator du module commun.
type (
	Bundle     = si18n.Bundle
	Translator = si18n.Translator
)

var (
	once   sync.Once
	bundle *Bundle
	err    error
)

// Default renvoie les catalogues embarqués.
func Default() *Bundle {
	once.Do(func() { bundle, err = si18n.Load(assets.FS, "i18n") })
	if err != nil {
		panic(err) // bug de construction, détecté par les tests
	}
	return bundle
}

// T renvoie un traducteur pour lang (français par défaut).
func T(lang string) *Translator { return Default().Translator(Norm(lang)) }

// Norm ramène une langue à fr, nl ou en ("" si inconnue).
func Norm(lang string) string {
	l := strings.ToLower(strings.TrimSpace(lang))
	switch {
	case strings.HasPrefix(l, "fr"):
		return FR
	case strings.HasPrefix(l, "nl"):
		return NL
	case strings.HasPrefix(l, "en"):
		return EN
	}
	return ""
}

// Detect choisit la langue : GEOMETRE_LANG, puis la langue du système, puis le français.
func Detect() string {
	if l := Norm(os.Getenv("GEOMETRE_LANG")); l != "" {
		return l
	}
	if l := Norm(systemLang()); l != "" {
		return l
	}
	return FR
}
