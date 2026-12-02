# Géomètre

**Auditsuite — netwerk, Windows-beveiliging, Active Directory, toepassingen, opslag.**

[Français](README.md) · [English](README.en.md) · **Nederlands**

Géomètre beantwoordt de vraag "**in welke staat is dit park?**": de console brengt **Arpent** (netwerk), **Aplomb** (Windows-beveiliging), **Trousseau** (Active Directory, in voorbereiding), **Relevé** (toepassingen) en **Cadastre** (opslag, alleen-lezen) samen. U start niet langer "een hulpmiddel" maar **een overzicht**, op **één of meer machines**, met één klik, en krijgt **één interventiedossier**.

> **Drie suites, één motor** (reorganisatie december 2026): Géomètre (audit), [Casse](https://github.com/maxb1906/casse) (probleemoplossing: Jalon, Tamis en Rodage zijn daarheen verhuisd) en [Établi](https://github.com/maxb1906/etabli) (interventie: Scellé en het Incident-overzicht) zijn drie edities van de gemeenschappelijke consolemotor [`socle/console`](https://github.com/maxb1906/socle). Een console gebruikt ook de hulpmiddelen van de andere suites die in `outils/` staan: de bundel **`suite-complete`** bevat ze allemaal.

## Overzichten

| Overzicht | Hulpmiddelen (volgorde) | Doelen |
|---|---|---|
| **Overzicht werkpost** (`bilan-poste`) | Aplomb → Relevé → Cadastre (samenvatting) | 1 tot N werkposten |
| **Netwerkoverzicht** (`bilan-reseau`) | Arpent (subnet) | huidige machine of sitesonde |
| **Domeinoverzicht** (`bilan-domaine`) | Trousseau (één keer) → Aplomb op de DC's → Arpent | domein + DC's |
| **Vergelijking** (`comparaison`) | Relevé op A en B → verschillen | precies 2 machines |
| **Conformiteit van het park** (`conformite-parc`) | Équerre (suite Établi, alleen-lezen) indien aanwezig | 1 tot N werkposten |

## Starten

1. Download `geometre-suite_<versie>_windows_amd64.zip` (of `arm64`) of `suite-complete_<versie>_windows_<arch>.zip` en controleer `SHA256SUMS`.
2. Pak uit op een USB-stick of in een map; dubbelklik op `geometre.exe` (interface in het Frans, Nederlands of Engels).
3. Kies een overzicht en de doelen, controleer het bevestigingsscherm en start.

Opdrachtregel: `geometre run --profile bilan-poste --target local`, `geometre profiles`, `geometre tools --verify`, `geometre --lang nl …`.
Afsluitcodes (suitecontract v2): 0 OK, 1 waarschuwingen, 2 kritieke problemen, 3 uitvoeringsfout, 4 onderbroken, 6 geweigerd, 7 verkeerd gebruik.

Alleen-lezen: de console voert nooit herstel uit. Op afstand via PowerShell Remoting (WinRM), zonder agent. Licentie [GPL-3.0](LICENSE).
