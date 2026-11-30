package main

import (
	"context"
	"fmt"

	"github.com/maxb1906/geometre/internal/bilan"
	"github.com/maxb1906/geometre/internal/orchestrator"
)

// remoteRunner : exécution distante (jalon 6).
func (e *env) remoteRunner(o runOptions) orchestrator.Runner { return nil }

// finishHooks : synthèse (HTML, Markdown, ticket, intervention.json),
// PDF, puis empreintes de tout le dossier (en dernier).
func (e *env) finishHooks(o runOptions) []func(ctx context.Context, out *bilan.Outcome) error {
	return FinishHooks(e.layout.Data, e.layout.Work(), e.cfg, !o.noPDF, func(err error) {
		fmt.Fprintln(e.stderr, e.T("run.pdf_skipped", "error", err.Error()))
	}, e.closeAudit)
}

// attachAudit : journal des actions (jalon 8).
func (e *env) attachAudit(orch *orchestrator.Orchestrator, runID string) {}

// closeAudit : fermeture du journal des actions (jalon 8).
func (e *env) closeAudit(out *bilan.Outcome) {}
