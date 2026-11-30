package main

import (
	"context"

	"github.com/maxb1906/geometre/internal/bilan"
	"github.com/maxb1906/geometre/internal/config"
	"github.com/maxb1906/geometre/internal/dossier"
)

// FinishHooks renvoie les étapes de fin d'un bilan, communes à la CLI et à
// la fenêtre : synthèse, PDF (facultatif ; onPDFErr signale un échec sans
// bloquer), fermeture du journal, empreintes SHA-256 du dossier.
func FinishHooks(dataDir, work string, cfg *config.Config, pdf bool, onPDFErr func(error), closeJournal func(*bilan.Outcome)) []func(context.Context, *bilan.Outcome) error {
	return []func(context.Context, *bilan.Outcome) error{
		func(ctx context.Context, out *bilan.Outcome) error {
			_, files, err := dossier.Write(dossier.Input{Plan: out.Plan, Started: out.Started, Ended: out.Ended, Interrupted: out.Interrupted,
				Version: out.Version, Common: cfg.Common, DataDir: dataDir}, out.Plan.ReportLang)
			out.Files = append(out.Files, files...)
			if err != nil || !pdf {
				return err
			}
			p, perr := dossier.PDF(ctx, out.Dir, work, cfg.Browser)
			if perr != nil {
				if onPDFErr != nil {
					onPDFErr(perr)
				}
				return nil
			}
			out.Files = append(out.Files, p)
			return nil
		},
		func(ctx context.Context, out *bilan.Outcome) error {
			if closeJournal != nil {
				closeJournal(out)
			}
			p, err := dossier.WriteHashes(out.Dir)
			if err == nil {
				out.Files = append(out.Files, p)
			}
			return err
		},
	}
}
