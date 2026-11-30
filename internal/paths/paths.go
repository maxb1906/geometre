// Package paths résout la disposition portable de la suite (§ 8.1) :
//
//	<Suite>/
//	  geometre.exe
//	  outils/manifest.json, outils/amd64/*.exe, outils/arm64/*.exe
//	  geometre-data/ (config.yaml, profils/, outils/<outil>/, dossiers/, journal/, cibles/, webview2/)
//
// Rien n'est écrit ailleurs ; si le dossier de données n'est pas inscriptible
// (support en lecture seule), le dossier temporaire du système est utilisé.
package paths

import (
	"os"
	"path/filepath"
	"strings"
)

// DataName est le nom du dossier de données à côté de l'exe.
const DataName = "geometre-data"

// Layout est la disposition résolue.
type Layout struct {
	Root     string // dossier de la suite (celui de geometre.exe)
	Tools    string // outils/
	Data     string // geometre-data/
	Fallback bool   // Data est le repli dans le dossier temporaire
}

// Resolve résout la disposition. data et tools remplacent les valeurs par
// défaut (--data, --tools) ; sinon GEOMETRE_DATA et GEOMETRE_TOOLS.
func Resolve(data, tools string) Layout {
	root := exeDir()
	l := Layout{Root: root}
	if tools == "" {
		tools = os.Getenv("GEOMETRE_TOOLS")
	}
	if tools == "" {
		tools = filepath.Join(root, "outils")
	}
	l.Tools = abs(tools)
	if data == "" {
		data = os.Getenv("GEOMETRE_DATA")
	}
	if data != "" {
		l.Data = abs(data)
		_ = os.MkdirAll(l.Data, 0o755)
		return l
	}
	l.Data = filepath.Join(root, DataName)
	if !writable(l.Data) {
		l.Data, l.Fallback = filepath.Join(os.TempDir(), DataName), true
		_ = os.MkdirAll(l.Data, 0o755)
	}
	return l
}

// Sous-dossiers du dossier de données.
func (l Layout) Config() string              { return filepath.Join(l.Data, "config.yaml") }
func (l Layout) Profiles() string            { return filepath.Join(l.Data, "profils") }
func (l Layout) Dossiers() string            { return filepath.Join(l.Data, "dossiers") }
func (l Layout) Journal() string             { return filepath.Join(l.Data, "journal") }
func (l Layout) Targets() string             { return filepath.Join(l.Data, "cibles") }
func (l Layout) WebView2() string            { return filepath.Join(l.Data, "webview2") }
func (l Layout) Work() string                { return filepath.Join(l.Data, "travail") }
func (l Layout) ToolData(tool string) string { return filepath.Join(l.Data, "outils", tool) }

func abs(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	dir := filepath.Dir(exe)
	// « go run » et « go test » : binaire dans le cache de build, on prend le
	// dossier courant. Ailleurs (y compris un dossier temporaire), toujours le
	// dossier de l'exe : outils/ et geometre-data/ sont à côté.
	if strings.Contains(filepath.ToSlash(dir), "/go-build") || strings.HasSuffix(filepath.Base(exe), ".test") || strings.HasSuffix(filepath.Base(exe), ".test.exe") {
		if wd, err := os.Getwd(); err == nil {
			return wd
		}
	}
	return dir
}

func writable(dir string) bool {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	f, err := os.CreateTemp(dir, ".w-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	return os.Remove(name) == nil
}
