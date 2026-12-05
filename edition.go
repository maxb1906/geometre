// Package geometre est l'édition Audit du moteur de console commun des
// suites (github.com/maxb1906/socle/v2/console) : catalogue, profils et
// marque de Géomètre.
package geometre

import (
	"embed"
	"io/fs"

	"github.com/maxb1906/socle/v2/console/edition"
	"github.com/maxb1906/socle/v2/suite"
)

//go:embed profils/*.yaml
var profils embed.FS

// Edition renvoie l'édition Audit (Géomètre) pour la version donnée.
func Edition(version string) *edition.Edition {
	sub, _ := fs.Sub(profils, "profils")
	return &edition.Edition{
		ID: edition.Geometre, Name: "Géomètre", Dir: "Geometre",
		Kind:     suite.T4("Audit", "Audit", "Audit", "Prüfung"),
		Subtitle: suite.T4("Suite d'audit — réseau, sécurité Windows, Active Directory, applicatif, stockage", "Auditsuite — netwerk, Windows-beveiliging, Active Directory, toepassingen, opslag", "Audit suite — network, Windows security, Active Directory, applications, storage", "Prüfsuite — Netzwerk, Windows-Sicherheit, Active Directory, Anwendungen, Speicher"),
		Accent:   "#1f5f8b",
		Tools:    []string{"aplomb", "arpent", "releve", "cadastre", "trousseau", "faitage", "etai", "huisserie", "facade", "calibre", "girouette", "charpente", "epure"},
		Profiles: sub,
		Remote:   true,
		Version:  version,
	}
}
