# Recette Géomètre 2.0 sur VM Windows (réorganisation des suites)

Le protocole complet du mode distant reste [LAB.md](LAB.md). Ici : ce qui change avec le moteur de console commun
(`socle/console`) et l'édition Audit. VM Windows 11 (et une Windows 10), **snapshot avant recette**.

| # | Vérification | Attendu | État |
|---|---|---|---|
| G1 | Bundle `geometre-suite_2.0.0_windows_amd64.zip` extrait ; double-clic sur `geometre.exe` | Fenêtre « Géomètre · Audit », sous-titre « Suite d'audit — … » sur l'accueil, console noire masquée ; FR / NL / EN | ☐ |
| G2 | Onglet Outils, « Vérifier » (ou `geometre tools --verify`) | Aplomb, Arpent (amd64), Relevé, Cadastre : intègres et conformes au contrat 2 (versions 3.0.0, 1.0.0, 1.1.0, 2.0.0) ; Trousseau absent | ☐ |
| G3 | **Bilan poste** sur la machine locale | Aplomb → Relevé → Cadastre (résumé), suivi en direct, dossier d'intervention (synthèse HTML/PDF, ticket, rapports), verdict | ☐ |
| G4 | Bilan réseau ; Comparaison (deux machines du lab, voir LAB.md) | Arpent seul ; Relevé A/B puis rapport des différences | ☐ |
| G5 | Bundle `suite-complete` : **Conformité de parc** depuis `geometre.exe` | Équerre (suite Établi) exécuté en lecture seule, PV dans le dossier ; outils des autres suites marqués « outil de la suite … » | ☐ |
| G6 | `geometre run --profile inconnu` ; `geometre --nope` ; refuser la confirmation | Codes 7, 7, 6 (contrat v2 ; la 1.x renvoyait 3) | ☐ |
| G7 | Bilan distant (LAB.md) avec la 2.0 | Comportement inchangé : `C:\ProgramData\Geometre\run-<id>\` nettoyé, journal avec les paramètres de chaque étape | ☐ |
