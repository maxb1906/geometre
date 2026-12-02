# Géomètre

**Suite d'audit — réseau, sécurité Windows, Active Directory, applicatif, stockage.**

**Français** · [English](README.en.md) · [Nederlands](README.nl.md)

Géomètre répond à « **dans quel état est ce parc ?** » : la console fédère **Arpent** (réseau), **Aplomb** (sécurité Windows), **Trousseau** (Active Directory, à venir), **Relevé** (applicatif) et **Cadastre** (stockage, lecture seule). On ne lance plus « un outil » : on lance **un bilan**, sur **une ou plusieurs machines**, en un clic, et on obtient **un dossier d'intervention** consolidé.

> **Trois suites, un même moteur** (réorganisation de décembre 2026) : Géomètre (audit), [Casse](https://github.com/maxb1906/casse) (dépannage : Jalon, Tamis, Rodage y sont passés) et [Établi](https://github.com/maxb1906/etabli) (intervention : Scellé et le bilan Incident y sont passés) sont trois éditions du moteur de console commun [`socle/console`](https://github.com/maxb1906/socle). Une console utilise aussi les outils des autres suites présents dans `outils/` : le bundle **`suite-complete`** les réunit tous.

- **Bilans prêts à lancer** : Bilan poste, Bilan réseau, Bilan domaine, Comparaison, Conformité de parc (profils YAML modifiables).
- **Local et distant** : la machine courante ou d'autres machines du réseau, par PowerShell Remoting (WinRM) avec la session Windows du technicien (Kerberos). Aucun agent, aucun service installé, rien ne reste sur les cibles.
- **Dossier d'intervention** : synthèse HTML, PDF et Markdown (verdict global, feux machines × domaines, top 10 des points d'attention, résumés, lacunes), résumé ticket, rapports natifs de chaque outil, journal des actions chaîné et empreintes SHA-256.
- **Lecture seule** : la console n'exécute jamais de remédiation (ni le script d'Aplomb ; Cadastre est lui-même en lecture seule, le nettoyage passe par Purge dans Établi).
- Fenêtre Windows (Wails) **et** ligne de commande complète ; français, néerlandais et anglais ; Windows amd64 et arm64 ; GPL-3.0.

## Démarrage

1. Téléchargez `geometre-suite_<version>_windows_amd64.zip` (ou `windows_arm64`) depuis les [releases](https://github.com/maxb1906/geometre/releases) et vérifiez-le avec `SHA256SUMS-suite`.
2. Décompressez-le sur une clé USB ou dans un dossier : `geometre.exe`, `outils/` (les outils épinglés des deux architectures et leur `manifest.json`), et `geometre-data/` sera créé à côté.
3. Double-cliquez sur `geometre.exe` **dans le dossier décompressé** (pas depuis le zip ouvert dans l'Explorateur, qui n'extrait que l'exe) : choisissez un bilan, les cibles, vérifiez l'écran de confirmation, lancez.

> `geometre_<version>_windows_<arch>.zip` ne contient **que la console**, sans les outils : tous les bilans y sont grisés. L'écran **Outils** (ou `geometre tools --verify`) indique pour chaque outil s'il est absent, modifié ou bloqué par Windows (Contrôle intelligent des applications, SmartScreen, antivirus).

> **Exécutables non signés** (signature SignPath en cours, voir [docs/SIGNPATH.md](docs/SIGNPATH.md)) : SmartScreen peut afficher un avertissement (« Informations complémentaires » → « Exécuter quand même »). Surtout, **pousser des exe non signés par WinRM ressemble à un mouvement latéral** : un antivirus ou un EDR peut bloquer ou alerter. Réservez le mode distant au lab et aux clients prévenus, avec une exclusion documentée sur `C:\ProgramData\Geometre\`.

Sans le composant WebView2 (Windows Server 2016 à 2022), la fenêtre ne s'ouvre pas : utilisez la ligne de commande.

## Bilans

| Bilan | Outils (ordre) | Cibles | Durée |
|---|---|---|---|
| **Bilan poste** | Aplomb → Relevé → Cadastre (résumé) | 1 à N postes | 2 à 5 min / poste |
| **Bilan réseau** | Arpent (sous-réseau) | machine courante ou sonde de site | 4 à 12 min |
| **Bilan domaine** | Trousseau (une fois, depuis la console) → Aplomb sur les DC → Arpent | domaine + DC | 10 à 20 min |
| **Comparaison** | Relevé sur A et B → différences | exactement 2 machines | 2 à 4 min |
| **Conformité de parc** | Équerre (suite Établi, en lecture seule) si présent dans `outils/` | 1 à N postes | 1 à 3 min / poste |

Incident (Scellé → Tamis → Aplomb → Relevé) est désormais dans **Établi** ; Matériel / stabilité (Rodage) dans **Casse**.

Les profils sont dans `geometre-data/profils/*.yaml` (copiés au premier lancement, jamais écrasés ensuite) ; leurs paramètres se surchargent au lancement : `--param jalon.cibles=https://erp.client.local,smtp://mail.client.local`, `--param tamis.duree=10m`, `--param arpent.range=10.0.0.0/24`.

## Ligne de commande

```
geometre run --profile bilan-poste --target local
geometre run --profile bilan-poste --target PC-01,PC-02 --client ACME --site Siège --ticket T-1234 --technician "M. Dupont"
geometre run --profile bilan-poste -f cibles.txt …         # une cible par ligne, # = commentaire
geometre run --profile bilan-poste --group Postes --client ACME --ticket T-1234
geometre preflight --target PC-01,PC-02                    # WinRM, droits, architecture… sans rien copier
geometre tools [--verify]                                  # outils, versions, intégrité, conformité au contrat
geometre profiles                                          # bilans disponibles
geometre targets import arpent site.json --save Windows --client ACME
geometre targets import trousseau export.json --ou "OU=Postes" --save Postes --client ACME
geometre dossiers [liste | ouvrir <id> | verifier <id> | exporter <id> [--age age1… | --passphrase]]
geometre config [propagate]
geometre version
```

Cibles : `local`, noms NetBIOS ou DNS, adresses IP, plages `10.0.0.10-20`, préfixes `/24` à `/32`. Options utiles de `run` : `--yes` (l'écran de confirmation reste affiché), `--ntlm` (postes hors domaine), `--credential DOMAINE\utilisateur` (mot de passe demandé sans écho, gardé en mémoire uniquement), `--parallel 8`, `--report-lang en`, `--no-pdf`, `--keep-remote` (débogage).

**Codes de sortie** (contrat suite v2) : `0` OK, `1` avertissements, `2` problèmes critiques, `3` erreur d'exécution (dont bilan bloqué), `4` interrompu, `6` refusé (confirmation), `7` mauvaise utilisation — calculés sur le pire résultat du bilan. *Changement depuis la 1.x : une erreur d'utilisation renvoyait 3.*

## Exécution distante

Pour chaque cible : **préflight** (résolution, port WinRM 5986 puis 5985, authentification, droits, système et architecture, espace libre, AppLocker / WDAC, restes d'exécutions précédentes, chaque échec expliqué en langage support) → **poussée** des seuls exe nécessaires, juste avant leur première étape, dans `C:\ProgramData\Geometre\run-<id>\` (SHA-256 vérifié à l'arrivée) → **exécution** de `suite run`, événements relayés en direct → **rapatriement** (empreintes vérifiées) → **nettoyage**, y compris après une erreur ou une annulation → fermeture de la session.

- Kerberos de la session courante par défaut ; NTLM seulement sur acceptation explicite (`--ntlm`) ; **jamais CredSSP** ; HTTPS préféré, HTTP accepté en domaine (refusable avec `https_only`).
- La console **n'active jamais WinRM** : elle le constate et explique comment l'activer (GPO, `Enable-PSRemoting`).
- **Référence d'intervention obligatoire** pour un bilan distant (client, mandat / ticket, technicien) ; l'écran de confirmation montre la matrice machines × outils, les droits, la durée et l'empreinte laissée.
- Garde-fous : Rodage stress interdit à distance, Cadastre en résumé sans nettoyage, Tamis à durée bornée, Arpent signalé comme générateur de trafic, Scellé avec avertissement d'empreinte (l'empreinte de la console est inscrite dans la fiche de scellé ; archive toujours chiffrée age).

## Dossier d'intervention

```
geometre-data/dossiers/<client>/<site>/<AAAA-MM-JJ_HHMM>_<bilan>/
  synthese.html  synthese.pdf  synthese.md  synthese.json  ticket.txt
  machines/<MACHINE>/<outil>/result.json + rapports natifs
  domaine/<outil>/…              comparaison/differences.html
  annexes/journal.jsonl  empreintes.txt  preflight.json  [scelle-identite.agekey]
  intervention.json      (référence, technicien, bilan, cibles, versions et SHA-256 des outils)
```

`geometre dossiers verifier` revérifie les empreintes et la chaîne du journal ; `geometre dossiers exporter` produit un zip, chiffré avec age (destinataires `age1…` ou phrase de passe). Si aucun destinataire Scellé n'est configuré, une identité age propre à l'intervention est créée dans `annexes/` : protégez le dossier (export chiffré) ou retirez la clé avant de le transmettre.

## Disposition portable et données

```
Geometre/
  geometre.exe
  outils/manifest.json   outils/amd64/*.exe   outils/arm64/*.exe
  geometre-data/         config.yaml, profils/, outils/<outil>/, dossiers/, cibles/, journal/, travail/, webview2/
```

Rien n'est écrit ailleurs (ni registre, ni `%APPDATA%`) ; sur un support en lecture seule, le dossier temporaire sert de repli. `geometre-data/config.yaml` contient la forme commune de la suite (technicien, langues, émetteur des rapports : société, coordonnées, logo, couleur, mentions légales), répercutée dans la configuration de chaque outil, et les réglages de la console (parallélisme, délais, NTLM, HTTPS, dossier de travail distant, destinataires age de Scellé, navigateur pour le PDF).

**Intégrité** : chaque exe d'outil est vérifié contre `outils/manifest.json` (version, architecture, SHA-256, version du contrat) au démarrage et avant chaque exécution ou poussée ; un exe modifié ou absent du manifeste est grisé, avec la raison, et n'est jamais exécuté.

## Contrat suite

Chaque outil implémente `suite info --json` et `suite run` ([contrat v2 et kit de conformité](https://github.com/maxb1906/socle/blob/main/CONTRACT.md), module `github.com/maxb1906/socle/v2`) : aucune interface, événements NDJSON, `result.json` v2 (constats FR/NL/EN, journal, résumé ticket), rien en dehors de `--out` et `--data`, délai respecté, codes 0 à 8. Les outils encore au contrat 1 restent acceptés. La console ne connaît rien d'autre des outils ; un outil non conforme ou hors de la plage de contrat acceptée est grisé.

## Compilation

Prérequis : [Go](https://go.dev/dl/) (version de `go.mod`). Aucun CGO. Ce dépôt ne contient que l'édition (catalogue, `profils/`, marque) ; le moteur, la fenêtre et l'outil de bundle sont dans [`socle/console`](https://github.com/maxb1906/socle).

```sh
make test        # profils de l'édition (les tests du moteur sont dans le socle)
make vet         # Linux et Windows amd64/arm64 (balises desktop,production)
make build-all   # dist/geometre-windows-{amd64,arm64}.exe (+ linux pour la devbox)
make bundle      # bundle de la suite : outils clonés et construits aux révisions de outils.lock.json (outil bundle du socle)
```

La CI exécute réellement le **Bilan poste en local sur un runner Windows** avec les outils du bundle, ouvre la fenêtre, vérifie la syntaxe du script de session distante sous PowerShell 5.1 et 7, et tente un bilan distant sur `localhost`. Le protocole de validation du mode distant sur un vrai domaine est dans [docs/LAB.md](docs/LAB.md). Cadrage et journal des décisions : [docs/STRUCTURE.md](docs/STRUCTURE.md).

## Licence

[GPL-3.0](LICENSE).
