# Signature de code — procédure SignPath Foundation (jalon 12)

**Impossible depuis la devbox** : la signature demande un compte SignPath, une candidature acceptée et une approbation manuelle. Le dépôt est prêt (`.github/workflows/sign.yml`, **inactif** tant que la variable `SIGNPATH_ORGANIZATION_ID` n'existe pas, comme pour Arpent).

Pourquoi c'est un prérequis réel du mode distant (§ 10) : pousser des exe non signés par WinRM puis les exécuter ressemble trait pour trait à un mouvement latéral. Sans signature, un EDR bloquera ou alertera chez la plupart des clients. D'ici là : lab, clients prévenus, exclusion documentée sur `C:\ProgramData\Geometre\`.

## Ce que signe le workflow

Pour chaque release `vX.Y.Z` et chaque architecture (amd64 puis arm64) : `geometre.exe` **et tous les exe d'outils du bundle** (`outils/<arch>/*.exe`). Le workflow remplace ensuite les deux archives (`geometre_…zip`, `geometre-suite_…zip`), **régénère les empreintes de `outils/manifest.json`** (sinon la console refuserait les exe signés comme « modifiés ») et met à jour `SHA256SUMS` et `SHA256SUMS-suite`.

Chaque outil garde aussi sa propre signature dans son dépôt (Arpent a déjà `sign.yml`) ; le bundle peut alors épingler les releases signées des outils au lieu de les reconstruire.

## Démarches

1. MFA active sur le compte GitHub `maxb1906` et sur SignPath.
2. Publier la v1.0.0 (fait par le workflow *Release* sur le tag).
3. Candidater sur https://signpath.org/apply : dépôt `maxb1906/geometre`, licence GPL-3.0, `CODE_SIGNING_POLICY.md`, workflow `sign.yml`. Préciser que le projet signe aussi les exe des outils de la suite, tous construits par GitHub Actions depuis des dépôts publics GPL-3.0 du même auteur, à une révision épinglée (`outils.lock.json`).
4. Une fois accepté, dans SignPath : projet `geometre`, politique `release-signing` (approbation manuelle), *Trusted Build System* « GitHub.com » lié au dépôt, *artifact configuration* acceptant un dossier d'exe PE (`geometre.exe`, `outils/**/*.exe`).
5. Dans GitHub (Settings → Secrets and variables → Actions) : secret `SIGNPATH_API_TOKEN` ; variables `SIGNPATH_ORGANIZATION_ID`, au besoin `SIGNPATH_PROJECT_SLUG`, `SIGNPATH_POLICY_SLUG`.
6. Actions → *Sign* → Run workflow avec le tag (ou publier une nouvelle version) ; approuver les deux demandes dans SignPath.
7. Vérifier sur Windows : Propriétés → Signatures numériques de `geometre.exe` et de quelques outils ; `geometre tools --verify` doit rester « prêt » partout (manifeste régénéré). Puis cocher le jalon 12 dans `docs/STRUCTURE.md`, retirer la mention « non signé » des README et l'avertissement `confirm.warn.unsigned`.
