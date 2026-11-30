Tu développes Géomètre, la console de la suite (Arpent, Aplomb, Jalon, Relevé, Cadastre, Rodage, Tamis, Scellé, Trousseau). Livre un produit fini.

Référence unique : docs/STRUCTURE.md. Lis-le en entier avant de commencer. Lis aussi le CLAUDE.md, le Makefile, la config GoReleaser et la CI d'Arpent (../arpent) : ce sont les conventions de la suite. Les dépendances doivent être en Go pur, dans des versions publiées depuis au moins 2 semaines.

Ordre de travail : les jalons du § 9, un commit par jalon. Après chaque jalon, coche-le dans docs/STRUCTURE.md et ajoute une ligne datée au Journal des décisions, avec tout écart par rapport au cadrage.

- Jalon 1 : crée le dépôt public maxb1906/socle (GPL-3.0) avec gh, avec le contrat suite, le schéma result.json et le kit de conformité.
- Jalons 0 et 2 : ils touchent les dépôts des outils dans ../<outil>. Pour chacun, crée une branche « suite », pousse-la et ouvre une PR avec gh. Ne pousse jamais sur main dans ces dépôts. Pour Jalon, pars de la PR #1 existante. Si un dépôt est absent (Trousseau), passe-le et note-le dans le journal.
- Géomètre : pousse sur main de maxb1906/geometre. Fais les tests sur la devbox avec des fixtures result.json, et vérifie la compilation Windows amd64/arm64 avec les tags desktop,production. Ajoute à la CI un job Windows qui exécute réellement le profil « Bilan poste » en local.
- Jalons 11 et 12 : ils sont impossibles depuis la devbox. Rédige docs/LAB.md (montage du lab et protocole de test du mode distant) et un workflow de signature SignPath inactif, comme dans Arpent.

Ne mets jamais d'identifiants dans le code ni dans les dépôts. Ne pose pas de question : prends la décision la plus prudente, écris-la dans le journal et continue. À la fin, rédige README.md et README.en.md, puis publie la release v1.0.0 seulement si la CI est verte. Termine par un résumé de ce qui est livré, des PR ouvertes et de ce qui reste à valider sur Windows.
