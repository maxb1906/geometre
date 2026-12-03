# Lab Windows de validation (jalon 11)

Le mode distant ne peut pas être validé depuis la devbox (Linux ARM64, pas de domaine, pas de WinRM). Ce document décrit le montage du lab et le protocole de test de bout en bout. La CI couvre déjà : exécution locale réelle du Bilan poste sur un runner Windows (`bilan-poste-windows`), syntaxe du script de session sous PowerShell 5.1 et 7, et un essai distant indicatif sur `localhost` en NTLM (`remote-localhost`). Le lab valide ce que la CI ne peut pas valider : Kerberos, domaine, HTTPS, machines sans WebView2, postes hors domaine, ARM64, EDR.

## 1. Montage

Hyperviseur au choix (Hyper-V, Proxmox, VMware). Un réseau isolé `10.42.0.0/24`, sans accès entrant depuis l'extérieur.

| Machine | Système | Rôle | Adresse |
|---|---|---|---|
| `DC01` | Windows Server 2022 Standard | Contrôleur du domaine `lab.geometre.test`, DNS, AD CS (autorité de certification d'entreprise, pour WinRM HTTPS) | 10.42.0.10 |
| `PC01` | Windows 11 Pro 24H2 (x64) | Poste du domaine — **console Géomètre** (le technicien y ouvre sa session) | 10.42.0.21 |
| `PC02` | Windows 11 Pro 24H2 (ARM64 si possible, sinon x64) | Poste du domaine, cible | 10.42.0.22 |
| `SRV2016` | Windows Server 2016 Standard, **sans WebView2** | Serveur membre, cible | 10.42.0.30 |
| `WG01` | Windows 11 Pro, **hors domaine** (groupe de travail) | Cible hors domaine | 10.42.0.40 |

Comptes (mots de passe générés et rangés dans le coffre du lab, **jamais dans un dépôt ni dans ce document**) :

- `LAB\tech` : technicien, membre de `Admins du domaine` pour les tests nominaux ;
- `LAB\tech-std` : utilisateur standard, membre de `Utilisateurs de gestion à distance` sur les cibles (test du mode dégradé) ;
- `WG01\admin-local` : administrateur local du poste hors domaine.

### 1.1 Domaine et WinRM par GPO

Sur `DC01`, une GPO « Géomètre — WinRM » liée à l'OU des postes et serveurs (pas à `WG01`) :

1. *Configuration ordinateur → Stratégies → Modèles d'administration → Composants Windows → Gestion à distance de Windows (WinRM) → Service WinRM* : « Autoriser la gestion à distance des serveurs via WinRM » activé, filtre IPv4 `10.42.0.0/24` ;
2. *Configuration ordinateur → Stratégies → Paramètres Windows → Paramètres de sécurité → Services système* : `Gestion à distance de Windows (WS-Management)` en démarrage automatique ;
3. *Pare-feu Windows Defender avec fonctions avancées de sécurité* : règle entrante prédéfinie « Gestion à distance de Windows (HTTP-In) », profil Domaine ;
4. **HTTPS** : modèle de certificat « Serveur WinRM » (authentification serveur, nom DNS de la machine) en inscription automatique ; écouteur HTTPS créé par script de démarrage :
   `New-Item -Path WSMan:\localhost\Listener -Transport HTTPS -Address * -CertificateThumbPrint <empreinte> -Force` et règle de pare-feu TCP 5986.

`SRV2016` reçoit la même GPO. `PC02` reçoit la GPO **sans** l'écouteur HTTPS (test du repli HTTP en domaine). `WG01` : `Enable-PSRemoting -Force` manuel, profil réseau Privé, pas de HTTPS.

> La console ne configure jamais WinRM : ces réglages font partie du lab, pas du produit.

### 1.2 Console

Sur `PC01`, session `LAB\tech` :

1. Copier la release `geometre-suite_<version>_windows_amd64.zip`, la décompresser dans `C:\Lab\Geometre` (ou sur une clé USB) ; vérifier `SHA256SUMS-suite`.
2. `geometre.exe tools --verify` : tous les outils « prêt » (Trousseau compris), y compris Arpent en arm64 (sans mode avancé Npcap).
3. Remplir `geometre-data\config.yaml` : technicien, émetteur, `scelle_recipients` (clé publique age du lab).

### 1.3 Antivirus et EDR

Defender actif partout (protection en temps réel, protection cloud selon l'accès Internet du lab). Optionnel : un EDR d'évaluation sur `PC02` pour mesurer la réaction aux exe non signés poussés par WinRM (§ 10). Aucune exclusion au premier passage ; le second passage ajoute une exclusion de dossier sur `C:\ProgramData\Geometre\` et le note.

## 2. Protocole de test du mode distant

Chaque cas est exécuté en ligne de commande **et** depuis la fenêtre (au moins les cas 1, 3, 6 et 9). Pour chaque cas, noter dans la grille du § 3 : code de sortie, verdict, durée, contenu du dossier, écarts.

### Cas 1 — Préflight nominal (Kerberos, HTTPS)

```
geometre preflight --target PC02,SRV2016,DC01
```
Attendu : `PC02` prête en **HTTP** (avertissement HTTPS recommandé) ; `SRV2016` et `DC01` prêtes en **HTTPS**, Kerberos, administrateur, OS et architecture corrects (`arm64` pour `PC02` ARM), espace libre ; aucune écriture sur les cibles (vérifier l'absence de `C:\ProgramData\Geometre`).

### Cas 2 — Préflight en échec, messages en langage support

| Préparation | Attendu |
|---|---|
| `Stop-Service WinRM` sur `PC02` | « WinRM n'est pas activé sur ce poste… Enable-PSRemoting ou GPO » |
| Cible `10.42.0.22` (IP) au lieu du nom | message Kerberos (IP au lieu du nom, `--credential` + `--ntlm`) |
| Session `LAB\tech-std` sans droit distant sur `SRV2016` | « Accès refusé… Utilisateurs de gestion à distance » |
| `geometre preflight --target WG01` (sans `--ntlm`) | message Kerberos (poste hors domaine) |
| Nom inexistant `PC99` | « Le nom ne se résout pas (DNS) » |
| `https_only: true` puis `PC02` | « Seul WinRM HTTP (5985) répond… » |
| AppLocker en mode Appliquer sur `PC02` | avertissement AppLocker |

### Cas 3 — Bilan poste distant sur trois machines

```
geometre run --profile bilan-poste --target PC02,SRV2016,DC01 --client LAB --site Siège --ticket LAB-001 --technician tech
```
Attendu :
- écran de confirmation : matrice 3 × 5, droits, durée, empreinte, avertissements (distant, exe non signés) ; refus sans référence complète (retirer `--ticket` : code 3) ;
- exécution en parallèle, événements préfixés par la machine ;
- `SRV2016` : poussée de l'exe **amd64**, aucune dépendance à WebView2 (CLI seule) ; `PC02` ARM : exe **arm64** ;
- dossier : `machines/<MACHINE>/<outil>/result.json` et rapports natifs pour chaque machine, `synthese.html` / `.pdf` / `.md`, `ticket.txt` (≤ 10 lignes), `intervention.json` (versions et SHA-256), `annexes/journal.jsonl` (sessions, poussées avec SHA-256, rapatriements, nettoyage), `annexes/empreintes.txt` ;
- `geometre dossiers verifier <id>` : empreintes et chaîne intactes ;
- **sur chaque cible** : `C:\ProgramData\Geometre` absent à la fin ; aucun service, aucune tâche créée (`Get-Service`, `Get-ScheduledTask` avant / après) ;
- journaux de sécurité des cibles : ouvertures de session réseau (4624 type 3) du compte `LAB\tech`, cohérentes avec le journal des actions.

### Cas 4 — Poste hors domaine (identifiants explicites, NTLM)

```
geometre run --profile bilan-poste --target WG01 --credential WG01\admin-local --ntlm --client LAB --ticket LAB-002 --technician tech
```
Attendu : mot de passe demandé sans écho ; absent de la ligne de commande (vérifier avec Process Explorer sur `PC01` les arguments de `powershell.exe`), du dossier, du journal et de `geometre-data` (recherche de la chaîne dans tous les fichiers) ; sans `--ntlm`, refus explicite.

### Cas 5 — Mode dégradé sans droits administrateur

Session `LAB\tech-std`, même commande que le cas 3 sur `PC02`. Attendu : avertissement « pas de droits administrateur » au préflight, outils en mode dégradé, lacunes `not_admin` dans la synthèse.

### Cas 6 — Annulation et nettoyage

Lancer le bilan `incident` sur `PC02` (Tamis 5 min) et annuler pendant Tamis (Ctrl+C en CLI, « annuler » pour la machine dans la fenêtre). Attendu : code 4 / verdict partiel, `tamis.exe` arrêté sur la cible, `C:\ProgramData\Geometre` supprimé, pertes consignées dans le journal. Variante : couper le réseau de `PC02` pendant l'exécution, rétablir : la machine passe en erreur, les autres continuent ; noter ce qui reste sur `PC02` (nettoyage au prochain passage : avertissement « dossiers de travail d'exécutions précédentes »).

### Cas 7 — Incident et empreinte Scellé

```
geometre run --profile incident --target PC02 --client LAB --ticket LAB-003 --technician tech
```
Attendu : confirmation explicite demandée (forensic à distance) ; **Scellé exécuté en premier et seul exe présent sur la cible pendant sa collecte** (vérifier `C:\ProgramData\Geometre\run-*\bin` pendant la collecte) ; archive `.scelle` chiffrée pour `scelle_recipients` (ou clé d'intervention dans `annexes/`) ; la fiche de scellé contient l'empreinte de la console (session WinRM, dossier de travail, exe poussé avec SHA-256 et horodatage) ; vérification de l'archive avec `scelle verify`.

### Cas 8 — Bilan domaine et imports

1. Sur `PC01`, `trousseau export` (Trousseau 1.0.0, livré dans le bundle) puis `geometre targets import trousseau export.json --ou "OU=Postes" --save Postes --client LAB --site Siège`.
2. `arpent` sur le sous-réseau du lab, export JSON, `geometre targets import arpent …`.
3. `geometre run --profile bilan-domaine --target DC01 …` : Trousseau une seule fois depuis la console, Aplomb sur `DC01` avec le profil `dc`, Arpent depuis `DC01` (sonde : trafic signalé à la confirmation).

### Cas 9 — Fenêtre

Sur `PC01` : double-clic sur `geometre.exe` ; parcours Accueil → Cibles (import, groupe, préflight) → Lancement (confirmation, suivi en direct, annulation d'une machine) → Résultats (ouverture des rapports natifs, copie du ticket) → Dossiers (export chiffré age, vérification) → Outils (ouvrir Aplomb) → Réglages. Sur `SRV2016` (sans WebView2) : la fenêtre ne s'ouvre pas, message de repli et CLI fonctionnelle.

### Cas 10 — EDR et signature

Sans exclusion : noter pour chaque cible la réaction de Defender / de l'EDR à la poussée et à l'exécution (blocage, alerte, quarantaine), et le message obtenu côté console (étape en erreur avec la raison). Avec exclusion de `C:\ProgramData\Geometre\` : refaire le cas 3. Après le jalon 12 (exe signés SignPath) : refaire sans exclusion.

### Cas 11 — Matériel / stabilité

Sur `PC01` en local : `geometre run --profile materiel` (confirmation explicite, 10 min de stress) ; à distance (`--target PC02`) : refus (« réservé à la machine locale »).

## 3. Grille de résultats

| Cas | Date | Version | Code | Verdict | Durée | Conforme | Écarts / remarques |
|---|---|---|---|---|---|---|---|
| 1 | | | | | | | |
| 2 | | | | | | | |
| 3 | | | | | | | |
| 4 | | | | | | | |
| 5 | | | | | | | |
| 6 | | | | | | | |
| 7 | | | | | | | |
| 8 | | | | | | | |
| 9 | | | | | | | |
| 10 | | | | | | | |
| 11 | | | | | | | |

Le jalon 11 est coché dans `docs/STRUCTURE.md` quand les cas 1 à 7, 9 et 11 sont conformes (le cas 8 est désormais jouable avec Trousseau 1.0.0 ; le cas 10 attend la signature), avec une ligne datée au journal des décisions résumant les écarts.

## 4. Points à surveiller (non vérifiables sur la devbox)

Déjà vérifié en CI sur `localhost` (runner Windows Server 2025 hors domaine, NTLM, WDAC signalé) : préflight avec repli HTTPS → HTTP, poussée et contrôle SHA-256, exécution des cinq outils du Bilan poste avec événements en direct (y compris les exe graphiques Cadastre, Relevé et Rodage), rapatriement, nettoyage de `run-<id>`. En cas de problème au lab, la trace horodatée de chaque cible est dans `geometre-data\travail\session-<cible>.log`.

- Exécution d'un exe **graphique** (`-H windowsgui` : Cadastre, Relevé, Rodage GUI, Tamis, Scellé) dans une session distante : la sortie redirigée fait attendre PowerShell et transporte les événements NDJSON ; à confirmer pour chaque outil.
- Streaming des événements pendant `Invoke-Command` (progression en direct, pas seulement à la fin).
- `Copy-Item -ToSession` / `-FromSession` sur des dossiers volumineux (Cadastre avec `snapshot: true`, Tamis 30 min) : durée, dépassement du délai.
- Mode langage restreint (*Constrained Language Mode*) ou AppLocker **sur la console** : le script de session non signé peut être bloqué ; noter le message.
- Tamis distant : PktMon dans une session WinRM (droits, arrêt propre à l'annulation).
- Kerberos double saut : aucun n'est nécessaire (les fichiers sont poussés depuis la console) ; vérifier qu'aucun outil n'essaie d'accéder à un partage réseau depuis la cible.
