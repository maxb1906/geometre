package geometre

import (
	"bytes"
	"io/fs"
	"testing"

	"github.com/maxb1906/socle/v2/console/edition"
	"gopkg.in/yaml.v3"
)

// Les profils livrés sont ceux du § 5 (édition Audit) et ne citent que des
// outils connus du registre des suites.
func TestEditionProfiles(t *testing.T) {
	ed := Edition("test")
	want := map[string]bool{"bilan-poste": true, "bilan-reseau": true, "bilan-domaine": true, "comparaison": true, "conformite-parc": true,
		"bilan-cloud": true, "bilan-sauvegardes": true, "bilan-partages": true,
		"bilan-exposition": true, "bilan-equipements": true, "bilan-wifi": true, "bilan-serveurs": true, "documentation": true}
	files, _ := fs.Glob(ed.Profiles, "*.yaml")
	if len(files) != len(want) {
		t.Fatalf("profils : %v", files)
	}
	for _, f := range files {
		b, _ := fs.ReadFile(ed.Profiles, f)
		var p struct {
			ID    string `yaml:"id"`
			Label struct{ FR, NL, EN string }
			Steps []struct{ Tool string }
		}
		dec := yaml.NewDecoder(bytes.NewReader(b))
		if err := dec.Decode(&p); err != nil {
			t.Fatal(f, err)
		}
		if !want[p.ID] || p.Label.NL == "" {
			t.Errorf("%s : id %q, nl %q", f, p.ID, p.Label.NL)
		}
		for _, s := range p.Steps {
			if edition.Lookup(s.Tool) == nil {
				t.Errorf("%s : outil inconnu %s", f, s.Tool)
			}
		}
	}
	if !ed.Remote || ed.Own("rodage") || !ed.Own("cadastre") || !ed.Own("faitage") || !ed.Own("huisserie") || !ed.Own("epure") || !ed.Own("girouette") {
		t.Error("catalogue ou politique distante")
	}
}
