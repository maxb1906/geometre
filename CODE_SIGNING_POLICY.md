# Code signing policy / Politique de signature de code

**English** · [Français](#français)

Free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org).

> Status: **application pending.** Until the first signed release, Géomètre and the bundled tools are unsigned; verify them with the `SHA256SUMS` and `SHA256SUMS-suite` files attached to each release, and with `geometre tools --verify` (SHA-256 of every tool against `outils/manifest.json`).

## Team roles

| Role | Members |
|---|---|
| Committers and reviewers | [maxb1906](https://github.com/maxb1906) |
| Approvers (signing requests) | [maxb1906](https://github.com/maxb1906) |

## What is signed

`geometre.exe` (windows/amd64, windows/arm64) and the executables of the suite tools shipped in the release bundle (`outils/<arch>/*.exe`: Aplomb, Arpent, Jalon, Relevé, Cadastre, Rodage, Tamis, Scellé), all **built entirely by GitHub Actions** from public GPL-3.0 repositories by the same author, at the revisions pinned in `outils.lock.json` (workflows `.github/workflows/release.yml`, then `.github/workflows/sign.yml`). No binary built elsewhere is ever submitted for signing. Every signing request is approved manually.

## Privacy policy

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it.

Géomètre runs the suite tools on the local machine or, when the user explicitly targets other machines and confirms the operation, on those machines through PowerShell Remoting (WinRM) with the user's own Windows session. Results are only copied back into the intervention folder next to the executable. There is no telemetry, no update check and no cloud service.

---

## Français

Signature de code gratuite fournie par [SignPath.io](https://about.signpath.io), certificat émis par [SignPath Foundation](https://signpath.org).

> Statut : **candidature à déposer.** Jusqu'à la première version signée, Géomètre et les outils du bundle ne sont pas signés ; vérifiez-les avec `SHA256SUMS` / `SHA256SUMS-suite` et `geometre tools --verify`.

- **Rôles** : auteur, relecteur et approbateur des demandes de signature : [maxb1906](https://github.com/maxb1906).
- **Ce qui est signé** : `geometre.exe` (amd64, arm64) et les exe des outils du bundle, tous construits par GitHub Actions depuis des dépôts publics GPL-3.0, aux révisions épinglées dans `outils.lock.json` ; chaque demande est approuvée manuellement.
- **Confidentialité** : aucune donnée n'est transmise ailleurs que dans le dossier d'intervention ; exécution distante uniquement sur les machines choisies et confirmées par l'utilisateur, avec sa session Windows ; aucune télémétrie, aucune vérification de mise à jour, aucun service en ligne.
