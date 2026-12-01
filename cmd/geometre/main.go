// Commande geometre : la console de la suite (Arpent, Aplomb, Jalon, Relevé,
// Cadastre, Rodage, Tamis, Scellé, Trousseau). Sans argument, la fenêtre ;
// sinon la ligne de commande :
//
//	geometre run --profile bilan-poste --target local
//	geometre run --profile bilan-poste --target PC-01,PC-02 | -f cibles.txt
//	geometre preflight --target …      geometre tools [--verify]
//	geometre profiles                  geometre dossiers [ouvrir|exporter]
//	geometre version
//
// Codes de sortie (ceux du contrat suite) : 0 OK, 1 avertissements,
// 2 problèmes critiques, 3 erreur d'utilisation ou d'exécution, 4 interrompu.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/maxb1906/socle/v2/suite"

	"github.com/maxb1906/geometre/internal/catalog"
	"github.com/maxb1906/geometre/internal/config"
	"github.com/maxb1906/geometre/internal/i18n"
	"github.com/maxb1906/geometre/internal/paths"
)

// version est injectée à la compilation (-ldflags "-X main.version=1.0.0").
var version = "dev"

// env regroupe ce dont une commande a besoin.
type env struct {
	ctx    context.Context
	lang   string
	tr     *i18n.Translator
	layout paths.Layout
	cfg    *config.Config
	cfgErr error
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

func (e *env) T(key string, pairs ...string) string { return e.tr.T(key, pairs...) }

// fail affiche une erreur traduite ; code 3 (erreur d'exécution).
func (e *env) fail(err error) int {
	fmt.Fprintln(e.stderr, e.T("cli.error", "error", err.Error()))
	return suite.ExitError
}

// usageErr affiche une erreur d'utilisation ; code 3.
func (e *env) usageErr(key string, pairs ...string) int {
	fmt.Fprintln(e.stderr, e.T(key, pairs...))
	return suite.ExitError
}

func (e *env) newFlags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

// parse analyse les options ; renvoie (code, false) si la commande doit s'arrêter.
func (e *env) parse(fs *flag.FlagSet, args []string) (int, bool) {
	err := fs.Parse(args)
	if err == nil {
		return 0, true
	}
	if errors.Is(err, flag.ErrHelp) {
		e.commandHelp(fs, e.stdout)
		return 0, false
	}
	fmt.Fprintln(e.stderr, e.T("cli.error", "error", err.Error()))
	e.commandHelp(fs, e.stderr)
	return suite.ExitError, false
}

func (e *env) commandHelp(fs *flag.FlagSet, w io.Writer) {
	fmt.Fprintln(w, e.T("cli.cmd_usage", "command", fs.Name()))
	fs.VisitAll(func(f *flag.Flag) {
		fmt.Fprintf(w, "  --%-16s %s\n", f.Name, e.T("flag."+fs.Name()+"."+f.Name))
	})
}

// catalog charge les outils ; probe exécute « suite info » sur chaque outil.
func (e *env) catalog(probe bool) *catalog.Catalog {
	c := catalog.Load(e.layout.Tools)
	if probe {
		c.Probe(e.ctx, e.cfg.AcceptsContract)
	}
	return c
}

type command struct {
	run func(e *env, args []string) int
}

var commands = map[string]command{}

// order fixe l'ordre d'affichage des commandes dans l'aide.
var order = []string{"gui", "run", "preflight", "tools", "profiles", "targets", "dossiers", "config", "version", "help"}

func init() {
	commands["version"] = command{run: func(e *env, _ []string) int { fmt.Fprintln(e.stdout, "geometre", version); return 0 }}
	commands["help"] = command{run: func(e *env, _ []string) int { usage(e, e.stdout); return 0 }}
}

func usage(e *env, w io.Writer) {
	fmt.Fprintln(w, e.T("cli.usage", "version", version))
	fmt.Fprintln(w, e.T("cli.commands"))
	for _, c := range order {
		if _, ok := commands[c]; ok {
			fmt.Fprintf(w, "  %-11s %s\n", c, e.T("cmd."+c))
		}
	}
	fmt.Fprintln(w, e.T("cli.global"))
	fmt.Fprintln(w, e.T("cli.exit_codes"))
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := func() (code int) {
		defer func() {
			if r := recover(); r != nil {
				fmt.Fprintf(os.Stderr, "panic: %v\n%s\n", r, debug.Stack())
				code = suite.ExitError
			}
		}()
		return run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	}()
	stop()
	os.Exit(code)
}

// run analyse les options globales puis exécute la commande.
func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	e := &env{ctx: ctx, stdin: stdin, stdout: stdout, stderr: stderr}
	fs := flag.NewFlagSet("geometre", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	lang := fs.String("lang", "", "")
	data := fs.String("data", "", "")
	tools := fs.String("tools", "", "")
	parseErr := fs.Parse(args)

	e.layout = paths.Resolve(*data, *tools)
	_ = config.WriteTemplate(e.layout.Config())
	e.cfg, e.cfgErr = config.Load(e.layout.Config())
	e.lang = i18n.Norm(*lang)
	if e.lang == "" && *lang != "" {
		e.tr = i18n.T(i18n.Detect())
		return e.usageErr("cli.unknown_lang", "lang", *lang)
	}
	if e.lang == "" {
		e.lang = i18n.Norm(e.cfg.Lang)
	}
	if e.lang == "" {
		e.lang = i18n.Detect()
	}
	e.tr = i18n.T(e.lang)
	if parseErr != nil {
		fmt.Fprintln(stderr, e.T("cli.error", "error", parseErr.Error()))
		usage(e, stderr)
		return suite.ExitError
	}
	if e.cfgErr != nil {
		fmt.Fprintln(stderr, e.T("cli.config_error", "error", e.cfgErr.Error()))
	}
	if e.layout.Fallback {
		fmt.Fprintln(stderr, e.T("cli.data_fallback", "dir", e.layout.Data))
	}
	name, rest := defaultCommand(), []string(nil)
	if fs.NArg() > 0 {
		name, rest = fs.Arg(0), fs.Args()[1:]
	}
	c, ok := commands[name]
	if !ok {
		fmt.Fprintln(stderr, e.T("cli.unknown_command", "command", name))
		usage(e, stderr)
		return suite.ExitError
	}
	return c.run(e, rest)
}

// defaultCommand : la fenêtre sous Windows (double-clic), l'aide ailleurs.
func defaultCommand() string {
	if _, ok := commands["gui"]; ok && guiDefault {
		return "gui"
	}
	return "help"
}

// splitList découpe une liste séparée par des virgules.
func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
