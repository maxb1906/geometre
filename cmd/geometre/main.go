// Commande geometre : la console Géomètre (édition Audit du moteur de console
// commun des suites). Sans argument, la fenêtre ; sinon la ligne de commande :
//
//	geometre run --profile bilan-poste --target local
//	geometre run --profile bilan-poste --target PC-01,PC-02 | -f cibles.txt
//	geometre preflight --target …      geometre tools [--verify]
//	geometre profiles                  geometre dossiers [ouvrir|exporter]
//	geometre launch                    geometre version
//
// Codes de sortie : contrat suite v2 (socle/CONTRACT.md).
package main

import (
	"github.com/maxb1906/geometre"
	"github.com/maxb1906/socle/v2/console"
)

// version est injectée à la compilation (-ldflags "-X main.version=2.0.0").
var version = "dev"

func main() { console.Main(geometre.Edition(version)) }
