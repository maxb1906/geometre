# CLAUDE.md — Géomètre

**Le document de référence du projet est [docs/STRUCTURE.md](docs/STRUCTURE.md).** Lis-le avant toute tâche ; en cas de doute, c'est lui qui tranche. Le contrat avec les outils est dans [socle/CONTRACT.md](https://github.com/maxb1906/socle/blob/main/CONTRACT.md).

## Suivi obligatoire dans docs/STRUCTURE.md

À la fin de chaque jalon : cocher le jalon (§ 9) et ajouter une ligne datée au « Journal des décisions » (`- **AAAA-MM-JJ** — …`) avec tout écart par rapport au cadrage.

## Réorganisation des suites (décembre 2026)

Géomètre est l'**édition Audit** du moteur de console commun, désormais dans `github.com/maxb1906/socle/v2/console` (catalogue, profils, orchestrateur, distant WinRM, dossier, GUI et frontend). Ce dépôt ne contient plus que l'édition : `edition.go` (catalogue Aplomb, Arpent, Relevé, Cadastre, Trousseau ; distant activé), `profils/*.yaml` (§ 5 du cahier des charges), `cmd/geometre`, `tools/winres`, `outils.lock.json`. Jalon, Tamis, Rodage → suite Casse ; Scellé → Établi ; profils Incident → Établi, Matériel → Casse.

## Conventions

- Go dans `/usr/local/go` ; module `github.com/maxb1906/geometre` ; `CGO_ENABLED=0` ; `replace ../socle` tant que le socle v2 n'est pas publié.
- Toute évolution du moteur (CLI, GUI, orchestrateur, distant) se fait dans `socle/console` ; ici seulement le catalogue, les profils et la marque.
- Profils : libellés et descriptions en fr, nl et en ; uniquement des outils du registre (`TestEditionProfiles`).
- Lecture seule : la console n'exécute jamais de remédiation ; elle n'active jamais WinRM.
- Avant de pousser : `make fmt-check vet test build-all`.
