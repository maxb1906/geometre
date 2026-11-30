package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/maxb1906/geometre/internal/testkit"
)

// cli exécute geometre avec un dossier de données et des outils de test.
func cli(t *testing.T, tools string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	full := append([]string{"--lang", "fr", "--data", t.TempDir(), "--tools", tools}, args...)
	code := run(context.Background(), full, strings.NewReader(""), &out, &errb)
	return code, out.String(), errb.String()
}

func TestVersionHelpAndUsage(t *testing.T) {
	if c, out, _ := cli(t, t.TempDir(), "version"); c != 0 || !strings.Contains(out, "geometre") {
		t.Fatalf("version %d %q", c, out)
	}
	if c, _, _ := cli(t, t.TempDir(), "inconnue"); c != 3 {
		t.Errorf("commande inconnue : %d", c)
	}
	var out, errb bytes.Buffer
	if c := run(context.Background(), []string{"--lang", "de", "version"}, nil, &out, &errb); c != 3 {
		t.Errorf("langue inconnue : %d", c)
	}
}

func TestToolsVerify(t *testing.T) {
	dir := testkit.Suite(t)
	c, out, errs := cli(t, dir, "tools", "--verify")
	if c != 0 {
		t.Fatalf("tools --verify : %d\n%s\n%s", c, out, errs)
	}
	for _, want := range []string{"aplomb", "rodage", "trousseau", "prêt"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q absent :\n%s", want, out)
		}
	}
	// Sans manifeste : code 2.
	if c, _, _ := cli(t, t.TempDir(), "tools"); c != 2 {
		t.Errorf("sans manifeste : %d", c)
	}
}
