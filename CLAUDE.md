# CLAUDE.md — Géomètre

**Le document de référence du projet est [docs/STRUCTURE.md](docs/STRUCTURE.md).** Lis-le avant toute tâche ; en cas de doute, c'est lui qui tranche. Le contrat avec les outils est dans [socle/CONTRACT.md](https://github.com/maxb1906/socle/blob/main/CONTRACT.md).

## Suivi obligatoire dans docs/STRUCTURE.md

À la fin de chaque jalon : cocher le jalon (§ 9) et ajouter une ligne datée au « Journal des décisions » (`- **AAAA-MM-JJ** — …`) avec tout écart par rapport au cadrage.

## Conventions

- Go dans `/usr/local/go` ; module `github.com/maxb1906/geometre` ; `CGO_ENABLED=0` ; dépendances Go pures publiées depuis au moins deux semaines (npm : `.npmrc` `before=`).
- Code propre à Windows dans des fichiers `_windows.go` ; seul `internal/gui/run_windows.go` importe Wails.
- **Aucune chaîne utilisateur en dur** : clés dans `assets/i18n/fr.json` et `en.json` (tests `TestEmbeddedCatalogsAreComplete`, `TestUsedKeysExist`).
- Lecture seule : la console n'exécute jamais de remédiation ; elle n'active jamais WinRM.
- Jamais d'identifiants dans le code ni dans les dépôts ; les mots de passe ne transitent qu'en mémoire.
- Tests sur la devbox avec `testdata/faketool` (fixtures `result.json`) et `testdata/fakeps` (simulateur du script distant) ; le distant réel se valide au lab (docs/LAB.md).
- Avant de pousser : `make fmt-check vet test build-all`.
