# Géomètre

**The suite console**: a single entry point for Arpent, Aplomb, Jalon, Relevé, Cadastre, Rodage, Tamis, Scellé and Trousseau. You no longer run "a tool": you run **an assessment**, on **one or more machines**, in one click, and you get **one consolidated intervention file**.

[Version française](README.md)

- **Ready-to-run assessments**: workstation, network, domain, incident, comparison, hardware / stability (editable YAML profiles).
- **Local and remote**: the current machine or other machines of the network, through PowerShell Remoting (WinRM) with the technician's Windows session (Kerberos). No agent, no service installed, nothing left on the targets.
- **Intervention file**: HTML, PDF and Markdown synthesis (overall verdict, machines × domains traffic lights, top 10 findings, summaries, gaps), ticket summary, native reports of every tool, hash-chained action log and SHA-256 hashes.
- **Read-only**: the console never runs any remediation (neither Aplomb's script nor Cadastre's cleanup).
- Windows window (Wails) **and** full command line; French and English; Windows amd64 and arm64; GPL-3.0.

## Getting started

1. Download `geometre-suite_<version>_windows_amd64.zip` (or `windows_arm64`) from the [releases](https://github.com/maxb1906/geometre/releases) and check it against `SHA256SUMS-suite`.
2. Unzip it on a USB key or in a folder: `geometre.exe`, `outils/` (the pinned tools for both architectures and their `manifest.json`); `geometre-data/` is created next to it.
3. Double-click `geometre.exe` **in the extracted folder** (not from the zip opened in Explorer, which only extracts the exe): pick an assessment, the targets, review the confirmation screen, run.

> `geometre_<version>_windows_<arch>.zip` contains **the console only**, without the tools: every assessment is greyed out. The **Tools** screen (or `geometre tools --verify`) tells, for each tool, whether it is missing, modified or blocked by Windows (Smart App Control, SmartScreen, antivirus).

> **Unsigned executables** (SignPath signing in progress, see [docs/SIGNPATH.md](docs/SIGNPATH.md)): SmartScreen may warn ("More info" → "Run anyway"). Above all, **pushing unsigned executables over WinRM looks like lateral movement**: an antivirus or EDR may block or alert. Reserve remote mode for the lab and informed customers, with a documented exclusion for `C:\ProgramData\Geometre\`.

Without the WebView2 runtime (Windows Server 2016 to 2022) the window does not open: use the command line.

## Assessments

| Assessment | Tools (order) | Targets | Duration |
|---|---|---|---|
| **Workstation** (`bilan-poste`) | Aplomb → Relevé → Cadastre (summary) → Rodage (inventory) → Jalon | 1 to N workstations | 3 to 6 min / machine |
| **Network** (`bilan-reseau`) | Arpent (subnet) → multi-target Jalon | current machine or site probe | 5 to 15 min |
| **Domain** (`bilan-domaine`) | Trousseau (once, from the console) → Aplomb on DCs → Arpent | domain + DCs | 10 to 20 min |
| **Incident** (`incident`) | **Scellé first** → Tamis 5 min → Aplomb → Relevé | suspect machine | 10 to 15 min |
| **Comparison** (`comparaison`) | Relevé on A and B → differences | exactly 2 machines | 2 to 4 min |
| **Hardware / stability** (`materiel`) | Rodage inventory + stress | **local only**, explicit confirmation | as chosen |

Profiles live in `geometre-data/profils/*.yaml`; their parameters can be overridden at launch: `--param jalon.cibles=https://erp.example.com`, `--param tamis.duree=10m`, `--param arpent.range=10.0.0.0/24`.

## Command line

```
geometre run --profile bilan-poste --target local
geometre run --profile bilan-poste --target PC-01,PC-02 --client ACME --site HQ --ticket T-1234 --technician "J. Smith"
geometre preflight --target PC-01,PC-02
geometre tools [--verify]
geometre profiles
geometre targets import arpent site.json --save Windows --client ACME
geometre targets import trousseau export.json --ou "OU=Workstations" --save Workstations --client ACME
geometre dossiers [liste | ouvrir <id> | verifier <id> | exporter <id> [--age age1… | --passphrase]]
geometre config [propagate]
geometre version
```

Use `--lang en` for English output. Targets: `local`, NetBIOS or DNS names, IP addresses, ranges `10.0.0.10-20`, prefixes `/24` to `/32`. Useful `run` options: `--yes`, `--ntlm` (machines outside the domain), `--credential DOMAIN\user` (password prompted without echo, kept in memory only), `--parallel 8`, `--report-lang en`, `--no-pdf`, `--keep-remote`.

**Exit codes** (those of the suite contract): `0` OK, `1` warnings, `2` critical issues, `3` usage or execution error, `4` interrupted — computed on the worst result of the assessment.

## Remote execution

For each target: **preflight** (name resolution, WinRM port 5986 then 5985, authentication, rights, OS and architecture, free space, AppLocker / WDAC, leftovers; every failure explained in support language) → **push** of the needed executables only, just before their first step, into `C:\ProgramData\Geometre\run-<id>\` (SHA-256 checked on arrival) → **run** of `suite run` with live events → **fetch** (hashes checked) → **cleanup**, also after an error or a cancellation → session closed. Kerberos by default, NTLM only when explicitly accepted, **never CredSSP**, HTTPS preferred. The console **never enables WinRM**. An **intervention reference** (customer, mandate / ticket, technician) is mandatory for remote assessments.

## Intervention file, portable layout

Everything lives next to the executable (`geometre-data/`): configuration, profiles, tool data, intervention files (`dossiers/<customer>/<site>/<date>_<assessment>/` with `synthese.html/.pdf/.md`, `ticket.txt`, `machines/<MACHINE>/<tool>/`, `annexes/journal.jsonl`, `annexes/empreintes.txt`, `intervention.json`), target groups, action log. Every tool executable is checked against `outils/manifest.json` before being run or pushed; a modified or unlisted executable is greyed out and never run.

## Suite contract

Each tool implements `suite info --json` and `suite run` ([contract v1 and conformance kit](https://github.com/maxb1906/socle/blob/main/CONTRACT.md), module `github.com/maxb1906/socle`).

## Building

Requirements: [Go](https://go.dev/dl/) (version from `go.mod`) and Node.js LTS. No CGO.

```sh
make test && make vet && make build-all
make bundle    # suite bundle: tools cloned and built at the revisions pinned in outils.lock.json
```

CI really runs the **workstation assessment locally on a Windows runner** with the bundled tools, opens the window, checks the remote session script with PowerShell 5.1 and 7, and tries a remote assessment on `localhost`. The remote-mode validation protocol on a real domain is in [docs/LAB.md](docs/LAB.md) (French).

## License

[GPL-3.0](LICENSE).
