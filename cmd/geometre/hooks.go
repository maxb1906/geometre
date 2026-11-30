package main

import (
	"context"
	"fmt"
	"os"
	osuser "os/user"

	"github.com/maxb1906/geometre/internal/runner/remote"

	"github.com/maxb1906/geometre/internal/bilan"
	"github.com/maxb1906/geometre/internal/orchestrator"
)

// remoteRunner prépare l'exécution distante (PowerShell Remoting) ; nil hors
// Windows. GEOMETRE_PS_SHELL remplace powershell.exe (tests).
func (e *env) remoteRunner(o runOptions, runID string, cred *remote.Credential) *remote.Runner {
	var shell []string
	if s := os.Getenv("GEOMETRE_PS_SHELL"); s != "" {
		shell = []string{s}
	} else if !remote.Supported() {
		return nil
	}
	host, _ := os.Hostname()
	user := ""
	if u, err := osuser.Current(); err == nil {
		user = u.Username
	}
	return &remote.Runner{Opt: remote.Options{Shell: shell, WorkDir: e.layout.Work(), RemoteRoot: e.cfg.RemoteDir, RunID: runID,
		NTLM: o.ntlm, HTTPSOnly: e.cfg.HTTPSOnly, Keep: o.keepRemote, Credential: cred, ConsoleHost: host, ConsoleUser: user}}
}

// finishHooks : synthèse (HTML, Markdown, ticket, intervention.json),
// PDF, puis empreintes de tout le dossier (en dernier).
func (e *env) finishHooks(o runOptions) []func(ctx context.Context, out *bilan.Outcome) error {
	return FinishHooks(e.layout.Data, e.layout.Work(), e.cfg, !o.noPDF, func(err error) {
		fmt.Fprintln(e.stderr, e.T("run.pdf_skipped", "error", err.Error()))
	}, e.closeAudit)
}

// attachAudit : journal des actions (jalon 8).
func (e *env) attachAudit(orch *orchestrator.Orchestrator, rr *remote.Runner, runID string) {}

// closeAudit : fermeture du journal des actions (jalon 8).
func (e *env) closeAudit(out *bilan.Outcome) {}
