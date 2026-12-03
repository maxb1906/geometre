# Géomètre — Console de la suite : accès centralisé, bilans et audits « en un clic »

> **Statut : v1.0.0** (2026-11-30) — jalons 0 à 10 livrés ; jalons 0 et 2 en PR sur les dépôts des outils (à fusionner) ; jalons 11 (lab Windows, protocole dans `docs/LAB.md`) et 12 (signature SignPath, workflow inactif) à réaliser hors devbox.
> Console qui fédère [[Arpent]], [[Aplomb]], [[Jalon]], [[Rodage]], [[Cadastre]], [[Relevé]], [[Scellé]], [[Tamis]] et [[Trousseau]] en **une suite** : un point d'entrée, des bilans prêts à lancer, un dossier d'intervention consolidé.
> Ce fichier consigne tous les choix et servira de suivi d'implémentation pour Claude Code ; les décisions datées sont dans le **Journal des décisions** en fin de fichier.

## 0. Décisions prises

| Sujet | Choix |
|---|---|
| Nom | À confirmer — proposition **Géomètre** |
| Forme | **Lanceur séparé + contrat commun** : un exe console qui pilote les exe existants via une sous-commande `suite` normalisée ; chaque outil reste autonome et publiable seul |
| Portée | **Local + distant dès la v1** (machine courante et autres machines du réseau) |
| Transport distant | PowerShell Remoting (WinRM) piloté par la console ; aucun agent, aucun service installé |
| Livrable | **Dossier d'intervention** : synthèse consolidée HTML + PDF, rapports de chaque outil, annexes, archivé par client / site / machine |
| Interfaces | Fenêtre Wails v2 + Svelte 5 (comme Aplomb, Jalon, Scellé) **et** CLI complète |
| Plateformes | Console : Windows amd64 + arm64. Binaire Linux CLI pour les tests sur la devbox uniquement |
| Stack | Go, `CGO_ENABLED=0` sous Windows |
| Licence | GPL-3.0 |
| Langues | Français + anglais |
| Dépôt | GitHub public (nom selon § 11) + module partagé `maxb1906/socle` |
| Nature | Lecture seule, comme chaque outil : la console n'exécute **jamais** de remédiation (ni le `.ps1` d'Aplomb, ni le nettoyage de Cadastre) |

**Non-objectifs v1** : pas d'agent permanent ni de supervision continue, pas de planification, pas de serveur central ni de cloud, pas d'activation de WinRM sur les cibles (la console le constate, elle ne le configure pas), pas d'exécution façon PsExec (création de service distant), pas de cibles distantes Linux/macOS, pas de comparaison automatique avec le bilan précédent (piste v2), pas de mise à jour silencieuse des outils.

## 1. Concept

Aujourd'hui, chaque outil est un exe portable autonome, avec sa propre interface, son propre dossier de données et son propre rapport. En intervention, on enchaîne les outils à la main et on recolle les rapports.

La console change l'unité de travail : on ne lance plus « un outil », on lance **un bilan** sur **une ou plusieurs machines**.

1. On choisit un **bilan** (tuile) : « Bilan poste », « Bilan réseau », « Incident »…
2. On choisit les **cibles** : cette machine, une liste, une sélection importée d'Arpent ou de Trousseau
3. Écran de confirmation : matrice machines × outils, droits requis, durée estimée, empreinte laissée
4. **Un clic** : la console prépare, pousse, exécute, suit en direct, rapatrie, vérifie et nettoie
5. Sortie : un **dossier d'intervention** avec un verdict par machine et par domaine, les points d'attention consolidés, et les rapports détaillés de chaque outil

## 2. La suite : état des lieux et rôle de chaque outil

| Outil | Domaine | Portée | Admin | Distant | Profil « suite » rapide |
|---|---|---|---|---|---|
| **Arpent** | Réseau (inventaire, services) | Sous-réseau de la machine qui l'exécute | Non (ARP/Npcap : oui) | Oui, **opt-in** (sonde sur un autre site) | Scan du sous-réseau local, ports courants |
| **Aplomb** | Sécurité Windows | Machine | Recommandé | Oui | Audit complet (< 1 min) |
| **Jalon** | Connectivité | Depuis l'exécutant vers des cibles | Non (TCP SYN : oui) | Oui | Passerelle, DNS, cibles métier du profil |
| **Relevé** | Applicatif | Machine | Recommandé | Oui | Snapshot ; diff entre deux machines |
| **Cadastre** | Stockage | Volumes de la machine | Oui (MFT) | Oui, **résumé seulement** | Scan sans nettoyage, top consommateurs, fantômes |
| **Rodage** | Matériel | Machine | Selon test | `info` oui ; **stress jamais à distance** | Inventaire matériel + état (températures, throttling) sans charge |
| **Tamis** | Trafic | Machine | Oui | Oui, durée bornée | Capture PktMon de 5 min, alertes |
| **Scellé** | Forensic | Machine | Oui | Oui, avec avertissement d'empreinte | Collecte volatile + timeline 48 h |
| **Trousseau** | Active Directory | Domaine | Non (compte standard) | Exécuté une fois par domaine | Cartographie et chemins d'élévation |

### Prérequis d'harmonisation constatés (audit des notes du 30/11)
La suite ne peut s'appuyer que sur des outils au contrat homogène. Écarts relevés :
- **Jalon** : la PR #1 (socle commun : `jalon-data/`, code de sortie 3, `--format`, sous-commandes) **n'est pas fusionnée** ; cache WebView2 dans `%LOCALAPPDATA%` au lieu de l'exe
- **Cadastre** : journal dans `%ProgramData%\Cadastre\journal\` (contredit « rien en dehors du dossier de l'exe »)
- **Rodage, Relevé, Tamis** : pas de CI ni de workflow de release ; Relevé a un binaire ARM64 versionné à la racine
- Injection de version, nommage des archives de release et dossiers de données différents d'un outil à l'autre
- Module i18n copié entre dépôts (« module partagé reste à faire » dans Jalon)

→ Jalon 0 du § 9 : remise à niveau avant toute intégration.

## 3. Contrat de suite (v1)

Chaque outil implémente une sous-commande `suite`, fournie par le module partagé `maxb1906/socle/suite` (types, sérialisation, tests de conformité). C'est la seule surface que la console connaît.

### 3.1 `<outil> suite info --json`
Manifeste de capacités, sans effet de bord :
```json
{
  "contract": "1",
  "tool": "aplomb", "version": "1.2.0", "arch": "amd64",
  "domain": "securite-windows",
  "scope": "machine",            // machine | reseau | domaine | connectivite
  "profiles": [
    {"id": "rapide", "admin": "recommended", "remote": true,
     "duration_s": 60, "params": {}}
  ],
  "outputs": ["html", "md", "json"]
}
```

### 3.2 `<outil> suite run`
```
<outil> suite run --profile <id> --out <dossier> --data <dossier>
                  --lang fr|en --report-lang fr|en
                  [--params params.json] [--deadline 600s] --events ndjson
```
Règles impératives en mode suite :
- **Jamais d'interface** (ni fenêtre Wails, ni TUI, ni navigateur), jamais de question interactive
- Événements NDJSON sur la sortie standard : `start`, `phase`, `progress` (0-100), `log`, `finding`, `end` — même idée que `rodage-cli --json`
- Tout ce qui est produit va dans `--out` ; rien ailleurs (sauf ce que l'outil documente, ex. historique dans `--data`)
- Respect de `--deadline` : arrêt propre et résultat partiel
- Codes de sortie (alignés sur Jalon) : **0** OK, **1** avertissements, **2** problèmes critiques, **3** erreur d'utilisation ou d'exécution, **4** interrompu (délai ou annulation)

### 3.3 `result.json` (enveloppe commune, écrite dans `--out`)
```json
{
  "contract": "1", "tool": "aplomb", "version": "1.2.0", "run_id": "…",
  "host": {"name": "PC-ACCUEIL", "os": "Windows 11 24H2", "arch": "amd64", "domain": "…"},
  "started": "…", "ended": "…",
  "status": "warn",                 // ok | warn | fail | partial | error
  "score": 72,                      // optionnel
  "summary": {"fr": "…", "en": "…"},// 3 à 5 lignes, style « résumé ticket »
  "counts": {"critical": 1, "high": 3, "medium": 7, "low": 4, "info": 12},
  "findings": [                     // top 20 max, le détail reste dans le rapport natif
    {"id": "APL-SMB-001", "severity": "critical",
     "title_key": "…", "params": {…}, "title": {"fr": "…", "en": "…"},
     "hint": {"fr": "…", "en": "…"}}
  ],
  "gaps": [{"reason": "not_admin", "impact": {"fr": "…", "en": "…"}}],
  "artifacts": [{"path": "rapport.html", "kind": "report", "sha256": "…"}]
}
```
Les points d'attention sont transmis en **identifiant + paramètres** (comme Arpent) **et** en texte FR/EN pré-rendu : la console peut produire la synthèse dans l'une ou l'autre langue sans connaître les catalogues des outils.

### 3.4 Conformité
`socle/suite/conformance` : kit de tests que chaque dépôt exécute en CI (manifeste valide, NDJSON valide, `result.json` valide contre le schéma, codes de sortie, aucune écriture hors `--out`/`--data`, pas de fenêtre ouverte). Un outil non conforme est grisé dans la console avec la raison.

## 4. Bilans « en un clic » (profils)

Profils en YAML dans `<console>-data/profils/`, modifiables et partageables. Profils livrés :

| Bilan | Outils (ordre) | Cibles typiques | Durée indicative |
|---|---|---|---|
| **Bilan poste** | Aplomb → Relevé → Cadastre (résumé) → Rodage `info` → Jalon (passerelle, DNS, sites métier) | 1 à N postes | 3-6 min / poste |
| **Bilan réseau** | Arpent (sous-réseau) → Jalon multi-cibles | Machine courante ou une sonde par site | 5-15 min |
| **Bilan domaine** | Trousseau (une fois) → Aplomb sur les contrôleurs de domaine → Arpent | Domaine + DC | 10-20 min |
| **Incident** | **Scellé en premier** (ordre de volatilité) → Tamis 5 min → Aplomb → Relevé | Machine suspecte | 10-15 min |
| **Comparaison** | Relevé snapshot sur A et B → diff | Deux machines | 2-4 min |
| **Matériel / stabilité** | Rodage `info` + stress | **Local uniquement**, confirmation explicite | Selon durée choisie |

Règles d'orchestration :
- Ordre imposé par le profil quand il compte (Incident : rien ne s'exécute avant Scellé sur la machine)
- Outils indépendants d'une même machine en série par défaut (ne pas fausser Tamis, Rodage, Jalon) ; machines en parallèle (défaut 8)
- Outils de portée « domaine » exécutés une seule fois par bilan, depuis la console
- Un outil en échec n'arrête pas le bilan : statut `error` dans la synthèse, la suite continue
- Paramètres de profil surchargeables au lancement (cibles Jalon, durée Tamis, sous-réseau Arpent)

## 5. Exécution distante

### 5.1 Sources de cibles
- Saisie manuelle (noms, IP, plages), fichier texte
- **Import Arpent** : appareils Windows d'un site (export `.arpent` ou base du site)
- **Import Trousseau** : ordinateurs du domaine, filtrables par OU
- Groupes de cibles enregistrés par client / site

### 5.2 Transport
- **PowerShell Remoting (WinRM)**, piloté par la console : un processus `powershell.exe -NoProfile -NonInteractive` par cible, script embarqué dans la console
- Pourquoi PowerShell et pas une bibliothèque WinRM Go : authentification **Kerberos de la session courante** (SSO, aucun mot de passe manipulé par la console), chiffrement WinRM natif, comportement identique à ce que l'admin connaît
- HTTPS (5986) préféré quand disponible ; HTTP (5985) accepté en domaine (trafic chiffré par Kerberos)
- Identifiants explicites (hors domaine) : demandés à l'utilisateur, gardés **en mémoire uniquement**, jamais écrits ; NTLM seulement après acceptation explicite ; **pas de CredSSP** (aucun double saut nécessaire : les fichiers sont poussés depuis la console)

### 5.3 Déroulé par cible
1. **Préflight** : résolution, port WinRM ouvert, authentification, droits admin, OS et architecture, espace libre, WebView2 inutile (CLI seule), politiques bloquantes détectables (AppLocker/WDAC en mode application), outils de la suite déjà présents. Chaque échec est expliqué en langage support (« WinRM n'est pas activé sur ce poste : `Enable-PSRemoting` ou GPO »)
2. **Poussée** : uniquement les exe nécessaires au profil, dans la bonne architecture, vers `C:\ProgramData\<Suite>\run-<id>\` via `Copy-Item -ToSession` ; SHA-256 vérifié à l'arrivée
3. **Exécution** : `suite run` dans la session, événements NDJSON relayés en direct et préfixés par la machine ; délai par outil + budget global
4. **Rapatriement** : dossier `--out` copié dans le dossier d'intervention, SHA-256 vérifiés contre `artifacts`
5. **Nettoyage** : suppression du dossier `run-<id>` (y compris en cas d'échec ou d'annulation) ; option `--keep-remote` réservée au débogage
6. Fermeture de la session

### 5.4 Cas particuliers
- **Scellé à distance** : la session WinRM, la copie des exe et le dossier de travail modifient la machine. Écran d'avertissement dédié, et la console transmet sa propre empreinte (logon réseau, fichiers poussés, horodatages) pour qu'elle figure dans `scelle_footprint` et la fiche de scellé
- **Rodage** : stress interdit à distance (risque d'arrêt d'un serveur de production) ; seul `info` est autorisé
- **Cadastre** : à distance, résumé uniquement ; le snapshot complet n'est rapatrié que sur demande (taille) ; jamais de nettoyage
- **Arpent à distance** : scanne le sous-réseau *de la cible* (usage « sonde de site ») ; signalé comme générateur de trafic à l'écran de confirmation
- **Tamis** : PktMon intégré à Windows, pas de dépendance à Npcap ; durée toujours bornée

## 6. Sécurité et traçabilité

- **Écran de confirmation obligatoire** avant tout lancement distant : machines × outils, droits, durée, empreinte ; rien ne part sans validation
- **Journal des actions** chaîné (même principe que `journal.jsonl` de Scellé) : qui, quand, depuis où, quelle cible, quel outil et quelle version, empreintes poussées et rapatriées. Joint en annexe du dossier
- **Référence d'intervention** obligatoire pour un bilan distant : client, mandat / numéro de ticket, technicien. Un audit distant sans mandat n'a pas lieu d'être ; la console le rend visible
- **Intégrité des outils** : `outils/manifest.json` (version, architecture, SHA-256, version du contrat) vérifié au démarrage et avant chaque poussée ; un exe modifié est refusé
- Aucune donnée envoyée ailleurs que dans le dossier d'intervention ; aucun accès réseau de la console hors cibles (vérification de mises à jour : bouton explicite, `SHA256SUMS` contrôlés)
- Dossier exportable en zip, chiffrement **age** optionnel (brique reprise de Scellé)

## 7. Interfaces et sorties

### 7.1 Fenêtre (Wails)
Écrans :
- **Accueil** : tuiles de bilans, dernières interventions, état de la suite (outils présents, versions, conformité)
- **Cibles** : cette machine, groupes, imports Arpent / Trousseau, préflight à la demande
- **Lancement** : matrice machines × outils qui se remplit en direct (statut, progression, journal), annulation par machine ou globale
- **Résultats** : feux par machine et par domaine, points d'attention consolidés, ouverture des rapports natifs
- **Dossiers** : historique par client / site / machine, réouverture, export
- **Outils** : versions, conformité au contrat, lancement de l'interface native d'un outil (raccourci « ouvrir Aplomb »)
- **Réglages** : `config.yaml` commun (technicien, émetteur, langue), profils, parallélisme, délais

### 7.2 CLI
```
<console> run --profile bilan-poste --target local
<console> run --profile bilan-poste --target PC-01,PC-02 | -f cibles.txt
<console> preflight --target …      <console> tools [--verify]
<console> profiles                  <console> dossiers [ouvrir|exporter]
<console> version
```
Mêmes codes de sortie que le contrat (0 à 4), calculés sur le pire résultat du bilan.

### 7.3 Dossier d'intervention
```
<console>-data/dossiers/<client>/<site>/<AAAA-MM-JJ_HHMM>_<profil>/
  synthese.html  synthese.pdf  synthese.md  ticket.txt
  machines/<MACHINE>/<outil>/result.json + rapports natifs
  domaine/trousseau/…
  annexes/journal.jsonl  empreintes.txt  preflight.json
  intervention.json      (référence, technicien, profil, cibles, versions)
```
Contenu de la synthèse :
- Page de garde à la forme commune (bloc `issuer` : technicien, société, logo, couleur, mentions)
- **Verdict global** puis tableau machines × domaines (Sécurité Windows, Réseau, Connectivité, Applicatif, Stockage, Matériel, Trafic, Forensic, AD) en feux
- **Top 10 des points d'attention** tous outils confondus, triés par sévérité, avec la machine et le lien vers le rapport détaillé
- Résumés de chaque outil (champ `summary`)
- Lacunes : ce qui n'a pas pu être vérifié et pourquoi (`gaps`, préflight en échec)
- Annexes : journal des actions, empreintes SHA-256
- `ticket.txt` : 10 lignes maximum, à coller dans un ticket
- PDF par navigateur sans tête avec profil jetable (méthode d'Arpent)

## 8. Architecture technique

### 8.1 Disposition portable (clé USB ou dossier)
```
<Suite>/
  <console>.exe
  outils/
    manifest.json
    amd64/arpent.exe aplomb.exe jalon.exe releve.exe cadastre.exe rodage-cli.exe tamis.exe scelle.exe trousseau.exe
    arm64/…
  <console>-data/
    config.yaml        (forme commune, répercutée dans le config.yaml de chaque outil)
    profils/*.yaml
    outils/<outil>/    (--data de chaque outil : historique Jalon, bases de sites Arpent…)
    dossiers/
    journal/
    webview2/
```
Les outils restent utilisables seuls depuis `outils/` ; la console leur passe toujours `--data <console>-data/outils/<outil>` pour que tout reste dans un seul dossier.

### 8.2 Briques
| Besoin | Brique |
|---|---|
| Contrat, i18n, config commune, journal chaîné | module `maxb1906/socle` (nouveau, versionné, importé par tous les outils) |
| Orchestration | Ordonnanceur maison : graphe d'étapes par machine, pool de machines, `context` avec délais |
| Exécution locale | `os/exec`, lecture NDJSON ligne à ligne |
| Exécution distante | `powershell.exe` enfant + script embarqué (`embed`), sortie NDJSON préfixée |
| Synthèse | `html/template`, palette commune (bloc `:root` partagé) ; PDF via navigateur sans tête |
| Archive chiffrée | `filippo.io/age` (comme Scellé) |
| Fenêtre | Wails v2.17.1 + `go-webview2` ; Svelte 5 + Vite + TypeScript |
| Ressources de l'exe | `tools/winres` (icône, manifeste `asInvoker`, version) |

### 8.3 Arborescence indicative
```
cmd/<console>/          point d'entrée : fenêtre sans argument, sinon CLI
internal/catalog/       découverte des outils, manifest.json, vérification SHA-256, conformité
internal/profile/       chargement et validation des profils YAML
internal/target/        cibles, groupes, imports Arpent / Trousseau
internal/orchestrator/  plan d'exécution, pool, événements unifiés
internal/runner/local/  exécution locale
internal/runner/remote/ préflight, poussée, exécution, rapatriement, nettoyage (scripts PS embarqués)
internal/dossier/       agrégation, synthèse HTML/MD/PDF, ticket, export zip/age
internal/audit/         journal des actions (via socle)
internal/gui/           objet lié au frontend (testable sous Linux ; seul run_windows.go importe Wails)
frontend/               Svelte 5
assets/                 profils par défaut, modèles, i18n
```

## 9. Jalons de développement
0. [x] **Remise à niveau de la suite** : fusion de la PR #1 de Jalon, journal de Cadastre ramené à côté de l'exe, CI + release GoReleaser pour Rodage, Relevé et Tamis, nettoyage du binaire versionné de Relevé, conventions de version et d'archives communes
1. [x] Module `maxb1906/socle` : contrat `suite` (types, NDJSON, `result.json`, schéma), i18n, config commune, journal chaîné, kit de conformité
2. [x] Sous-commande `suite` dans chaque outil, dans l'ordre : Aplomb, Jalon, Relevé, Cadastre, Arpent, Rodage, Tamis, Scellé, Trousseau (dès qu'il existe) ; conformité en CI
3. [x] Console : squelette CLI + catalogue d'outils + vérification d'intégrité
4. [x] Profils YAML + orchestrateur + exécution locale + événements live
5. [x] Dossier d'intervention : agrégation, synthèse HTML/MD, ticket, PDF, export zip/age
6. [x] Exécution distante : préflight, poussée, exécution, rapatriement, nettoyage, parallélisme, annulation
7. [x] Sources de cibles : manuel, fichier, import Arpent, import Trousseau, groupes
8. [x] Écran de confirmation, référence d'intervention, journal des actions
9. [x] Fenêtre Wails (tous les écrans du § 7.1)
10. [x] i18n FR/EN complète, builds amd64/arm64, bundle de release de la suite (console + outils épinglés + `manifest.json`), README FR/EN
11. [ ] **Lab Windows** de validation : domaine AD (1 DC 2022), 2 postes Windows 11, 1 serveur 2016 sans WebView2, 1 poste hors domaine ; WinRM activé par GPO ; tests distants de bout en bout
12. [ ] Signature de code SignPath de la console **et** des outils (prérequis réel du distant, voir § 10)

## 10. Risques
- **EDR et antivirus** : pousser des exe non signés par WinRM puis les exécuter ressemble trait pour trait à un mouvement latéral. Sans signature, blocage ou alerte quasi certains en entreprise → la signature (jalon 12) conditionne l'usage distant réel ; d'ici là, usage en lab et chez des clients prévenus. Dossier de travail fixe et documenté pour faciliter les exclusions
- **WinRM désactivé** sur la plupart des postes clients (activé par défaut sur les serveurs seulement) → préflight explicite, doc d'activation par GPO, pas d'activation par la console
- **Hétérogénéité des outils** : maturités différentes (CI absente, PR non fusionnée) → jalon 0 et conformité bloquante
- **Contrat qui évolue** : versionné (`contract: "1"`), la console accepte une plage de versions et grise les outils hors plage
- **Empreinte forensic** du mode distant sur Scellé → avertissement et traçabilité dans la fiche de scellé ; recommandation de collecte locale quand c'est possible
- **Charge sur la production** : Arpent, Tamis, Rodage génèrent du trafic ou de la charge → profils prudents par défaut, stress interdit à distance, parallélisme limité
- **Volume** : rapatrier des snapshots Cadastre ou des captures Tamis de 50 postes → résumés par défaut, artefacts lourds sur demande
- **Cadre légal** : audit distant = mandat nécessaire → référence d'intervention obligatoire, journal joint au dossier
- **Tests** : la devbox est Linux ARM64 → logique (orchestrateur, agrégation, synthèse) testée sous Linux avec des `result.json` de fixtures ; distant testé uniquement en lab Windows et en CI Windows (exécution locale du profil Bilan poste)
- Taille du bundle (9 outils × 2 architectures) : ~250-350 Mo, acceptable sur clé ; seuls les exe utiles sont poussés

## 11. Nom
Toute la suite file la métaphore de l'arpentage (Arpent, Jalon, Cadastre, Aplomb, Relevé…). La console est celle qui manie tous ces instruments :
- **Géomètre** (proposition) : le géomètre-expert utilise jalons, aplomb et relevés pour établir le cadastre ; c'est littéralement le rôle de la console. Commande `geometre`, sans accent dans le binaire
- Alternatives : **Théodolite** (l'instrument central du géomètre), **Borne** (point de référence), **Mire**
- Nom de la suite elle-même (README, page GitHub) : à décider en même temps (« Suite Géomètre » ou un nom d'organisation)

## Journal des décisions

- **2026-11-30** — Cadrage (§ 0 à 11) : console séparée pilotant les outils via un contrat commun `suite` (module partagé `maxb1906/socle`), exécution locale et distante dès la v1 par PowerShell Remoting (Kerberos de la session, pas de CredSSP, pas d'agent ni de service), dossier d'intervention consolidé (HTML, PDF, ticket, annexes), profils de bilans en YAML, fenêtre Wails + CLI, Windows amd64/arm64, Go, GPL-3.0, FR + EN, lecture seule. Nom à confirmer (proposition Géomètre). Jalon 0 de remise à niveau des outils ajouté suite à l'audit des notes (PR #1 de Jalon non fusionnée, journal de Cadastre hors du dossier de l'exe, absence de CI pour Rodage, Relevé, Tamis).
- **2026-11-30** — Jalon 0 (remise à niveau) livré **en PR, sans pousser sur main** (consigne) : jalon#2, cadastre#1, releve#1, rodage#1, tamis#1, scelle#1, branches `suite`. Écarts et décisions : (1) la PR #1 de Jalon était en conflit avec main (interface graphique v1.1 ajoutée depuis) ; elle n'est pas fusionnée telle quelle mais reprise dans la branche `suite` (jalon#2) avec main fusionné, conflits résolus (catalogue GUI converti en JSON, rendu `{1}` dans le frontend) — #1 est à fermer après fusion de #2 ; le cache WebView2 de Jalon passe dans `jalon-data/webview2`. (2) Cadastre : `cadastre-data/` à côté de l'exe (`--data`, `CADASTRE_DATA`, repli temporaire) pour le journal **et** le cache WebView2 (qui allait aussi dans `%APPDATA%`). (3) Convention commune fixée pour toute la suite : `go build` avec balises `desktop,production` (sans le CLI Wails, que GoReleaser OSS ne sait pas piloter), `-H windowsgui` pour les outils Wails qui étaient déjà des exe graphiques, version injectée par `-X main.version` (sauf Relevé et Scellé, dont le paquet `main` importe déjà `version` : `-X …/internal/version.Version`), icône et manifeste conservés via un `tools/winres` générique (lit `build/windows/icon.ico` et le manifeste Wails ; `tc-hib/winres` v0.3.1, déjà utilisé par Aplomb et Jalon), archives `<outil>_<version>_windows_<arch>.zip` + `SHA256SUMS`, windows/arm64 ajouté partout. (4) Relevé : binaire ARM64 retiré de l'index (le fichier local est laissé et ignoré) et module renommé `github.com/maxb1906/releve`. (5) Scellé : balise `wv2runtime.error` (équivalent de `wails build -webview2 error`). (6) Arpent et Aplomb déjà conformes, non modifiés au jalon 0 ; **Arpent ne compile pas pour windows/arm64** (gopacket/pcap) : il sera absent du bundle arm64 et grisé par la console. (7) **Trousseau** n'a pas de dépôt GitHub (dépôt local sans remote) : passé, aucun dépôt public créé à sa place.
- **2026-11-30** — Jalon 1 : dépôt public https://github.com/maxb1906/socle (GPL-3.0), version **v0.1.0** (tag, CI verte Linux + Windows). Paquets `suite` (contrat v1 : types, `suite.Main` qui fait tout le travail commun — options, délai avec marge de 10 % / 15 s max, Ctrl+C, panique → `error`, dossier temporaire redirigé dans `--data/tmp/<run-id>`, dossier courant = `--out`, tri et borne à 20 des points d'attention, compteurs, SHA-256 des artefacts, validation et écriture atomique de `result.json`), schémas JSON `result`/`manifest`/`event` embarqués, `suite/conformance` + `cmd/suitecheck` (bac à sable HOME/USERPROFILE/APPDATA/LOCALAPPDATA/ProgramData/TEMP/XDG/dossier courant qui doit rester vide, dossier de l'exe inchangé, pas de données WebView2, codes 3 et 4), `i18n` (bundle commun + `CheckComplete`), `config` (forme commune + `Propagate` qui conserve les clés et commentaires propres à l'outil), `journal` (JSONL chaîné, format de Scellé). Le contrat et les conventions communes sont rédigés dans `CONTRACT.md` du socle. Compléments compatibles par rapport au § 3 : `label` et `footprint` par profil, `os` dans le manifeste, `profile` dans `result.json`, `size` par artefact, `ref` (lien vers le rapport natif) par point d'attention, `extra` libre, option `--run-id` ; validation en Go pur sans bibliothèque JSON Schema (les schémas restent la référence pour d'autres langages). `go 1.26.0` dans le go.mod du socle pour rester importable par les outils encore en 1.26 ; dépendances `golang.org/x/sys` v0.50.0 (2026-11-06) et `gopkg.in/yaml.v3` v3.0.1 (2022). Le socle étant notre propre module, la règle des deux semaines ne s'applique pas à son épinglage par les outils.
- **2026-11-30** — Jalon 2 : sous-commande `suite` (socle v0.1.0) livrée **en PR sur les branches `suite`**, dans l'ordre du cadrage : aplomb#2, jalon#2, releve#1, cadastre#1, arpent#2, rodage#1, tamis#1, scelle#1 (les PR du jalon 0 portent aussi le jalon 2). Conformité vérifiée dans chaque dépôt par un test Go (`TestSuiteConformance`, kit du socle) et par un job CI Windows `suite-windows` qui exécute `suitecheck` sur l'exe réellement compilé. Profils retenus : Aplomb `rapide` (paramètres `profile`, `snapshot`) ; Jalon `rapide` (`cibles`, défaut `https://www.microsoft.com` en plus de la passerelle et des DNS vérifiés par l'environnement ; traceroute désactivé) ; Relevé `rapide` (`.releve` + inventaire HTML, clés de licence jamais exportées ; Relevé n'ayant pas de catalogue anglais, les titres EN sont dérivés de la règle) ; Cadastre **`resume`** (aucun nettoyage, `.cad` complet seulement sur demande) ; Arpent `rapide` (sous-réseau de la machine ou `range`, ports `quick`, `full` refusé, audit enregistré dans un site du dossier de données, autorisation = écran de confirmation de la console) ; Rodage dans **`rodage-cli`** : `info` (distant autorisé) et `stress` (`remote: false`) ; Tamis `capture` (PktMon par défaut, 5 min, 30 min au plus, paramètre `replay`) ; Scellé `rapide` (archive **toujours chiffrée age** vers les destinataires passés par la console ou la trousse, jamais par mot de passe ; empreinte de la console ajoutée à `scelle_footprint` ; sortie sur le volume système autorisée en mode suite et consignée). Correspondance des sévérités : critique → critical, avertissement → medium (Aplomb, Arpent, Jalon : échec → high), info → info/low. Corrections annexes rendues nécessaires par la nouvelle CI : test mémoire de Rodage (écrivain non attendu avant démappage), tests d'intégration de Cadastre sérialisés (`-p 1`), `go mod tidy` de Jalon. **Trousseau** : pas de dépôt GitHub, non traité ; la console l'accepte dès qu'il implémente le contrat (grisé sinon).
- **2026-11-30** — Jalon 3 : module `github.com/maxb1906/geometre` (Go 1.27.4, socle v0.1.0, yaml.v3). Squelette CLI (`version`, `help`, `tools [--verify] [--json]`, `tools manifest`), options globales `--lang`, `--data`, `--tools` (et `GEOMETRE_DATA`, `GEOMETRE_TOOLS`), disposition portable du § 8.1 (`internal/paths`, repli temporaire si le support est en lecture seule), `config.yaml` (forme commune du socle + réglages console, modèle commenté au premier lancement). Catalogue (`internal/catalog`) : `outils/manifest.json` (version, architecture, OS, SHA-256, taille, contrat, origine), états prêt / intègre non exécuté ici / absent / **non listé** (exe hors manifeste : jamais exécuté) / **modifié** (refusé) / contrat incompatible / non conforme, sonde `suite info --json` sur les exe exécutables localement, manifeste repris pour l'autre architecture de la même version, repli amd64 sur Windows arm64. Rodage est appelé par `rodage-cli.exe`. Codes de sortie de `tools` : 0, 1 (outil manquant), 2 (exe modifié ou non conforme). Tests sur la devbox avec un outil factice (`testdata/faketool`, prend l'identité de l'outil d'après le nom de l'exe) et des fixtures `result.json` réalistes par outil. Traductions dans `assets/i18n` vérifiées par test (mêmes clés FR/EN, clés utilisées présentes).
- **2026-11-30** — Jalon 4 : six bilans livrés en YAML (`assets/profils`, installés dans `geometre-data/profils/` sans jamais écraser un profil modifié ; un profil invalide est signalé sans bloquer les autres) : `bilan-poste`, `bilan-reseau`, `bilan-domaine` (Trousseau en portée `console`, une seule fois), `incident` (Scellé en premier), `comparaison` (exactement 2 cibles, puis `releve diff` sur la console : seul appel hors contrat, à la CLI native de Relevé), `materiel` (`local_only`, confirmation explicite). Surcharges au lancement `--param outil.param=valeur` (liste si le paramètre par défaut en est une). Orchestrateur : plan machines × étapes, machines en parallèle (8 par défaut), étapes d'une machine en série, délai par étape = 2 × durée du profil (ou du paramètre `duration`/`duree`) + 1 min, au moins 2 min, borné par `tool_timeout` ; budget global ; annulation par machine ou globale (demande d'arrêt puis arrêt forcé après 15 s ; sous Windows, arrêt direct, l'outil respectant déjà `--deadline`) ; un outil en échec n'arrête pas le bilan ; `result.json` lu et artefacts vérifiés (SHA-256) après chaque étape ; paramètres complétés par la référence d'intervention (Scellé : dossier, opérateur, motif, destinataires ; Arpent : site, technicien). Exécution locale : processus sans fenêtre, NDJSON relayé ligne à ligne, intégrité de l'exe revérifiée juste avant l'exécution, paramètres écrits dans `geometre-data/travail/` (hors `--out`). Logique de lancement commune à la CLI et à la fenêtre dans `internal/bilan` (préparation, confirmation, dossier, exécution). Si aucun destinataire age n'est configuré pour Scellé, une identité age propre à l'intervention est créée dans `annexes/` (décision prudente : l'archive reste chiffrée ; la clé privée est dans le dossier, protégé par l'export chiffré). Nouvelle dépendance `filippo.io/age` v1.3.2 (2026-08-29, celle de Scellé) et ses dépendances `x/crypto` v0.55.0, `hpke` v0.4.0.
- **2026-11-30** — Jalon 5 : dossier d'intervention `dossiers/<client>/<site>/<AAAA-MM-JJ_HHMM>_<profil>/` (« sans-client » / « sans-site » si la référence est vide en local ; lettres accentuées conservées dans les noms de dossier ; suffixe `_2` si le nom est pris). Synthèse HTML (`html/template`, bloc `:root` de la palette commune repris d'Arpent/Aplomb/Jalon, couleur et logo de l'émetteur, mentions légales, thème sombre, impression), Markdown, `synthese.json` (réouverture par la fenêtre), `ticket.txt` (10 lignes au plus), `intervention.json` (référence, technicien, console, cibles, versions et SHA-256 des outils), `annexes/preflight.json`, puis `annexes/empreintes.txt` (SHA-256 de tout le dossier, écrit en dernier ; `geometre dossiers verifier` le revérifie avec la chaîne du journal). Verdict global = pire statut, « partiel » si interrompu ; feux machines × domaines limités aux domaines du bilan ; les outils de portée console colorent le domaine de toutes les machines ; top 10 trié par sévérité avec lien vers le rapport natif (`ref` du point d'attention, sinon premier rapport) ; lacunes = `gaps` des outils + préflight en échec + étapes non exécutées. PDF : navigateur Edge/Chrome/Chromium sans fenêtre, profil jetable dans `geometre-data/travail` ; **écart** : impression par les options `--headless --print-to-pdf` du navigateur au lieu du pilotage DevTools (chromedp) d'Arpent, pour éviter une dépendance ; absence de navigateur = PDF sauté avec message, sans échec. Export `geometre dossiers exporter` en zip, chiffré age (destinataires `age1…` ou phrase de passe de 12 caractères au moins, saisie sans écho). Nouvelle dépendance `golang.org/x/term` v0.45.0 (2026-07-08).
- **2026-11-30** — Jalon 6 : exécution distante par PowerShell Remoting. Un processus Windows PowerShell 5.1 (`%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -File`) par cible, script embarqué `session.ps1` écrit dans `geometre-data/travail/` ; dialogue par lignes JSON sur l'entrée standard (commandes `cred`, `preflight`, `push`, `run`, `fetch`, `cleanup`, `abort`) et réponses `@@G` / événements d'outil `@@T` / code `@@EXIT` sur la sortie standard. Préflight : résolution, port 5986 puis 5985 (HTTP refusé si `https_only`), authentification **Kerberos** par défaut, `Negotiate` seulement avec `--ntlm` / `ntlm: true` (acceptation explicite), **jamais CredSSP** ; droits administrateur (avertissement, pas blocage : mode dégradé des outils), OS et architecture, espace libre (500 Mo), AppLocker / WDAC appliqués (avertissement), dossiers `run-*` restants, outils déjà présents ; chaque échec expliqué en langage support (`preflight.*`), commande `geometre preflight`. Dossier de travail fixe `C:\ProgramData\Geometre\run-<id>\` (configurable dans `remote_dir`, toujours sous `C:\`), **poussée de chaque exe juste avant sa première étape** (ainsi rien n'est copié avant Scellé pour le bilan Incident), SHA-256 vérifié localement avant et à distance après la copie (exe supprimé sinon), exécution `& exe @argv | ForEach-Object` (la redirection fait attendre PowerShell même pour un exe graphique), stderr distant ignoré, rapatriement `Copy-Item -FromSession` puis vérification des artefacts par la console. Nettoyage en fin de session ; après annulation, délai dépassé ou session perdue, un nouveau processus arrête les outils lancés depuis le dossier de travail puis le supprime (`--keep-remote` pour le débogage) ; la racine n'est retirée que si elle est vide. Identifiants explicites (`--credential`) : mot de passe saisi sans écho, transmis au script par l'entrée standard, jamais écrit ni passé en argument. Empreinte de la console (session, dossier de travail, exe poussé avec SHA-256 et horodatage) transmise à Scellé (`console_footprint`). Délai par étape + 2 min de marge pour la copie. Testé sur la devbox avec un simulateur du protocole (`testdata/fakeps`) : préflight en échec (port, accès refusé), Bilan poste distant, paramètres Scellé, annulation avec nettoyage ; **le script PowerShell lui-même n'est exécuté qu'en CI Windows et au lab (jalon 11)**.
- **2026-11-30** — Jalon 7 : sources de cibles. Saisie manuelle et fichier (`--target`, `-f`) : `local`, noms NetBIOS ou DNS, IP, plages `a.b.c.d-e` ou `a.b.c.d-a.b.c.e` et préfixes `/24` à `/32` (256 adresses au plus par plage, doublons retirés). **Import Arpent** : export JSON d'un site (`arpent report --format json`), appareils de type poste, serveur ou hyperviseur exposant SMB, RPC, RDP ou WinRM, nom DNS/NetBIOS préféré à l'IP (Kerberos) ; écart : la base SQLite du site n'est pas lue directement (format interne d'Arpent), seul l'export documenté l'est. **Import Trousseau** : export JSON (`trousseau export`), ordinateurs Windows actifs (drapeau ACCOUNTDISABLE exclu), filtre d'OU sur le nom distinctif (`--ou "OU=Postes"`) ; le format est celui du dépôt local de Trousseau (sans dépôt GitHub), à revalider quand il sera publié. Groupes enregistrés par client / site dans `geometre-data/cibles/groupes.yaml` (`geometre targets save|delete|import … --save`, `geometre run --group`, qui reprend client et site du groupe).
- **2026-11-30** — Jalon 8 : écran de confirmation commun CLI / fenêtre (`internal/bilan`) : matrice machines × étapes (prête, console, indisponible, pas à distance), droits par outil, durée estimée par machine et pour le bilan (vagues de `parallel` machines), empreinte déclarée par chaque profil d'outil (`footprint`), avertissements (exécution distante, trafic Arpent, empreinte Scellé, Tamis, Cadastre résumé seul, exe non signés et EDR, charge du stress, clé Scellé d'intervention), blocages (cible manquante, nombre de cibles, `local_only`, pas d'exécution distante hors Windows, **référence d'intervention incomplète pour un bilan distant : client, mandat / ticket et technicien obligatoires**). En CLI, rien ne part sans « o » / « y » (ou `--yes`, l'écran restant affiché) ; confirmation explicite supplémentaire (« oui ») pour le stress et la collecte forensic à distance. Journal des actions chaîné (`internal/audit` sur `socle/journal`) dans `annexes/journal.jsonl` **et** `geometre-data/journal/journal-<année>.jsonl` : confirmation (profil, cibles, référence, étapes, avertissements, version de la console), ouverture / fermeture de session, poussées (chemin, SHA-256), début d'étape (outil, version, SHA-256 de l'exe), fin d'étape (statut, code, nombre d'artefacts), rapatriement, comparaison, fin du bilan ; acteur = technicien + compte Windows, provenance = nom de la console ; un journal global altéré est conservé et un nouveau est ouvert à côté. Le journal du dossier est fermé avant le calcul des empreintes. `config.yaml` commun répercuté dans `geometre-data/outils/<outil>/config.yaml` avant chaque bilan (et par `geometre config propagate`), sans toucher aux clés propres à l'outil.
- **2026-11-30** — Jalon 9 : fenêtre Wails v2.17.1 + Svelte 5 + Vite + TypeScript, sept écrans du § 7.1 : **Accueil** (tuiles des bilans avec durée et étapes indisponibles, dernières interventions, état de la suite), **Cibles** (cette machine, saisie, imports Arpent / Trousseau par boîte de dialogue, groupes, référence d'intervention, options, compte explicite gardé en mémoire et effacé de la fenêtre au lancement, préflight à la demande), **Lancement** (écran de confirmation identique à la CLI avec case de confirmation explicite, puis matrice machines × étapes en direct avec progression, points d'attention, annulation par machine ou globale, journal en direct), **Résultats** (synthèse rouverte depuis `synthese.json` : verdict, feux, top 10 avec ouverture du rapport natif, résumés, lacunes, ouverture de la synthèse HTML/PDF et du dossier, copie du résumé ticket), **Dossiers** (historique filtrable, réouverture, vérification des empreintes, export zip / age), **Outils** (versions par architecture, conformité, profils, raison des outils grisés, ouverture de l'interface native de l'outil), **Réglages** (forme commune, émetteur et logo, parallélisme, délais, exécution distante, destinataires age). `internal/gui` testable sous Linux (interface `Shell`), seul `run_windows.go` importe Wails ; évènements copiés (`EventView`) pour éviter toute course ; cache WebView2 dans `geometre-data/webview2` ; sans WebView2 ou hors Windows, repli sur la ligne de commande ; `geometre gui --smoke` pour la CI. Exe console + `FreeConsole` au double-clic (comme Aplomb). Icône dessinée par `tools/winres` (équerre et point de visée, couleur d'accent de la palette). Dépendances npm résolues avec `npm install --before=2026-11-16` (`.npmrc`) pour respecter la règle des deux semaines, y compris pour les dépendances transitives : svelte 5.57.3, vite 8.3.8, @sveltejs/vite-plugin-svelte 7.3.1, svelte-check 4.7.8, typescript 5.9.3 (écart : le lockfile d'Aplomb, plus récent, n'a pas été repris). Dépendances Go ajoutées : wails v2.17.1 (2026-11-01), go-webview2 v1.0.22, tc-hib/winres v0.3.1 (outil de build).
- **2026-11-30** — Jalon 10 : i18n FR/EN complète (CLI, synthèse, fenêtre : un seul catalogue `assets/i18n`, 500+ clés, cohérence vérifiée par test, y compris les clés utilisées par le frontend). Builds `windows/amd64` et `windows/arm64` (balises `desktop,production`) + `linux/*` pour la devbox. **Bundle de la suite** (`tools/bundle`, `make bundle`) : chaque outil est cloné à la révision épinglée dans `outils.lock.json` et construit par sa propre commande (convention commune `make build-all`), puis `outils/manifest.json` est généré ; une archive `geometre-suite_<version>_windows_<arch>.zip` par architecture de console, contenant les outils **des deux architectures** (pour les cibles distantes), et `SHA256SUMS`. Vérifié sur la devbox : 15 exe d'outils (8 outils × 2 architectures, sans Arpent arm64), ~100 Mo par archive. **Écart** : faute de releases des outils intégrant `suite` (PR non fusionnées), l'épinglage pointe les têtes des branches `suite` (versions `x.y.z-suite.<sha>`) ; à remplacer par les releases publiées des outils dès leur fusion. `rodage.exe` (interface native) est livré à côté de `rodage-cli.exe` mais hors manifeste (seul `rodage-cli` est vérifié ; « ouvrir Rodage » lance l'exe non vérifié — à ajouter au manifeste quand le contrat prévoira un exe d'interface distinct). Release : GoReleaser (console seule, `geometre_<version>_windows_<arch>.zip`) puis bundle ajouté à la même release (`SHA256SUMS-suite`). CI : tests Linux (-race) et Windows, vet Windows amd64/arm64, build, bundle réel, **job Windows qui exécute réellement le Bilan poste en local avec les outils du bundle** et contrôle le dossier (synthèse, ticket, journal, empreintes, result.json des cinq outils, vérification), ouverture de la fenêtre (`gui --smoke`), syntaxe du script de session sous PowerShell 5.1 et 7, et bilan distant sur `localhost` en WinRM/NTLM (indicatif, `continue-on-error`). README FR/EN, `CLAUDE.md`.
- **2026-11-30** — Jalon 11 (**non coché : impossible depuis la devbox**, Linux ARM64 sans domaine ni WinRM) : montage du lab et protocole de test du mode distant rédigés dans `docs/LAB.md` (domaine `lab.geometre.test` avec 1 DC 2022 et AD CS pour WinRM HTTPS, 2 postes Windows 11 dont un ARM64 si possible, 1 serveur 2016 sans WebView2, 1 poste hors domaine ; WinRM par GPO ; 11 cas : préflight nominal et en échec, Bilan poste distant sur 3 machines, hors domaine avec NTLM et compte explicite, mode dégradé, annulation et nettoyage, Incident et empreinte Scellé, Bilan domaine et imports, fenêtre, EDR et signature, Matériel ; grille de résultats ; points non vérifiables sur la devbox). En attendant, la CI exécute le Bilan poste réel en local sur Windows, vérifie la syntaxe du script de session (PowerShell 5.1 et 7) et tente un bilan distant sur `localhost` (indicatif). Le jalon sera coché après les cas 1 à 7, 9 et 11 conformes au lab.
- **2026-11-30** — Jalon 12 (**non coché : impossible depuis la devbox**, demande un compte SignPath, une candidature acceptée et une approbation manuelle) : workflow `.github/workflows/sign.yml` **inactif** tant que la variable `SIGNPATH_ORGANIZATION_ID` n'est pas définie (même principe que celui d'Arpent), qui signe la console **et** les exe d'outils du bundle pour chaque architecture, régénère les empreintes de `outils/manifest.json` (sinon la console refuserait les exe signés comme modifiés) et met à jour `SHA256SUMS` / `SHA256SUMS-suite` ; procédure dans `docs/SIGNPATH.md`, politique `CODE_SIGNING_POLICY.md`. Seul Arpent a déjà son propre `sign.yml` parmi les outils.
- **2026-11-30** — Constat de la première CI complète (verte) : le Bilan poste s'exécute réellement en local sur un runner Windows avec les outils du bundle (Aplomb, Relevé, Cadastre, Rodage, Jalon : dossier complet, empreintes vérifiées) et la fenêtre s'ouvre (WebView2). L'essai distant indicatif sur `localhost` a révélé un défaut : un écouteur WinRM HTTPS à certificat non approuvé bloquait le préflight alors que HTTP répondait. Correction : **repli HTTPS → HTTP** (sauf `https_only`) signalé par un avertissement `preflight.auth.https_fallback`, aussi pour le processus d'abandon.
- **2026-11-30** — Mode distant validé en CI sur `localhost` (WinRM, NTLM, runner hors domaine), après trois corrections trouvées grâce à la trace de diagnostic : (1) les chaînes renvoyées par `Invoke-Command` portent `PSComputerName`… et `ConvertTo-Json` (PowerShell 5.1) les sérialisait en objets, rendant la réponse `pushed` indécodable : valeurs converties en `[string]` et toute réponse indécodable devient une erreur de protocole immédiate au lieu d'une attente jusqu'au délai ; (2) script écrit avec un BOM UTF-8 (PowerShell 5.1 le lisait en ANSI) ; (3) sortie NDJSON des outils décodée en UTF-8 dans la session distante : l'exe est lancé par `System.Diagnostics.Process` avec `StandardOutputEncoding` UTF-8, lu ligne à ligne (une session distante n'a pas de console : modifier `[Console]::OutputEncoding` y échoue). Bilan poste distant complet : 5 outils poussés, exécutés avec événements en direct, rapatriés et vérifiés, `run-<id>` supprimé ; la racine fixe `C:\ProgramData\Geometre` peut rester, **vide** (seul `run-<id>` doit disparaître, conformément au § 5.3). Kerberos, HTTPS approuvé, ARM64, Server 2016 et EDR restent à valider au lab.
- **2026-11-30** — Release **v1.0.0** publiée après une CI verte (tests Linux et Windows, build, bundle, Bilan poste réel en local sous Windows, fenêtre, syntaxe PowerShell, distant sur localhost). Le bundle épingle les branches `suite` des outils (PR ouvertes) ; une v1.0.x ré-épinglera les releases des outils après fusion.
- **2026-11-30** — Retour du premier test sur un poste réel : tous les bilans grisés (« outil absent, modifié ou non conforme ») sans raison visible. Causes possibles : archive « console seule » téléchargée, exe lancé depuis le zip ouvert dans l'Explorateur (seul l'exe est extrait dans un dossier temporaire ; de plus, la console prenait alors le dossier courant au lieu du sien), ou exe des outils bloqués par Windows (Contrôle intelligent des applications, SmartScreen). Corrections v1.0.1 : raison précise par outil sur l'écran de confirmation, dans `profiles` et dans la fenêtre (état et raison du catalogue), blocage explicite « aucun outil trouvé » qui dit quelle archive prendre et comment la décompresser, dossier de l'exe toujours utilisé (sauf binaires de test de Go), README et notes de release plus clairs.
- **2026-11-30** — Retours de test de la fenêtre (v1.0.2) : (1) le premier bilan n'était possible qu'après l'ouverture de l'écran Outils : l'Accueil mettait en cache un catalogue **non sondé** (sans manifestes d'outils), réutilisé par la préparation du bilan, donc toutes les étapes étaient grisées ; le cache ne contient plus qu'un catalogue sondé (`Tools(false)` réutilise ou sonde, `Tools(true)` force une nouvelle vérification). (2) Après un bilan, l'écran Lancement restait sur le suivi du bilan terminé et un second bilan demandait de relancer le logiciel : le suivi est effacé dès qu'un nouveau bilan est préparé (tuile de l'Accueil, « Préparer le bilan », bouton « Nouveau bilan » sur Lancement et Résultats). Test de la fenêtre étendu : bilan sans passer par Outils, puis second bilan d'un autre type dans la même session.
- **2026-12-02** — Réorganisation des suites (branche `reorg`) : le moteur de la console est extrait dans `socle/console` (édition paramétrable) ; Géomètre devient l'édition Audit (outils Aplomb, Arpent, Relevé, Cadastre, Trousseau). Profils : Bilan poste (Aplomb → Relevé → Cadastre), Bilan réseau (Arpent), Bilan domaine, Comparaison, Conformité de parc (Équerre, si présent) ; Incident part dans Établi, Matériel / stabilité dans Casse. Codes de sortie de la console au contrat v2 (usage 7, refus 6). Les outils d'une autre suite présents dans `outils/` restent utilisables.
- **2026-12-03** — Trousseau 1.0.0 rejoint la suite (dépôt `trousseau`, local sans remote jusqu'au push) : sous-commande `suite` (contrat v2, profil `rapide`, portée domaine, exécuté une fois depuis la console), néerlandais complet, exe amd64 et arm64. Ajouté à `outils.lock.json` (ref `v1.0.0`) et aux bundles `geometre-suite` et `suite-complete` ; l'import `geometre targets import trousseau` a été revalidé sur le format réel de `trousseau export`. Le cas 8 de LAB.md devient jouable.
- **2026-12-03** — Arpent compile désormais pour windows/arm64 (mode avancé Npcap réservé à x64) : il est livré dans le bundle arm64 et n'est plus grisé sur ces machines.
