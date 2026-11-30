package main

import (
	"context"

	"github.com/maxb1906/geometre/internal/bilan"
	"github.com/maxb1906/geometre/internal/orchestrator"
)

// remoteRunner : exécution distante (jalon 6).
func (e *env) remoteRunner(o runOptions) orchestrator.Runner { return nil }

// finishHooks : synthèse et PDF (jalon 5).
func (e *env) finishHooks(o runOptions) []func(ctx context.Context, out *bilan.Outcome) error {
	return nil
}

// attachAudit : journal des actions (jalon 8).
func (e *env) attachAudit(orch *orchestrator.Orchestrator, runID string) {}
