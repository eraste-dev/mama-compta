# ADR-005 — Stack du démonstrateur local

Statut : **proposé** (à valider par le Lead et le « technique ») · Date : 2026-11-15
Remplace, pour le démonstrateur, la proposition « option B » de `propositions.md` (pensée pour un pilote réel). Couvre aussi ADR-006 (stockage) en version locale.

## Contexte
- Livrable au 15/12 : **démonstrateur local**, adaptateurs factices puis remplacés un par un (STT, TTS, LLM, canal), pas de pilote réel ni d'hébergement.
- Code **généré par IA**, relu par le « technique » : typage strict, petits fichiers, seuils de `regles-projet.md` §6.1, tests avant le code.
- Besoins : cœur métier déterministe (TDD), scénarios `.feature` en français, simulateur avec **interface soignée** (premières vues), tableau de suivi du coach, appels à des services d'IA (STT, TTS, LLM).
- Les règles du projet décrivent déjà une organisation de type TypeScript : `components/`, `hooks/`, `types/`, schéma unique de validation, docstrings TSDoc/JSDoc.
- **Inconnue majeure : le langage que le « technique » sait relire.** C'est le critère décisif.

## Options considérées

| | **A. TypeScript, un seul langage** | **B. Python (cœur + simulateur)** | **C. Low-code (orchestrateur visuel)** |
|---|---|---|---|
| Cœur métier et TDD | Très bon (types stricts, tests rapides) | Très bon (mypy strict, pytest) | Faible : logique dans l'outil, TDD difficile |
| Scénarios `.feature` en français | Oui | Oui | Non |
| Interface du simulateur et du tableau de suivi | **Même langage** que le cœur, rendu soigné (composants web) | Interface simple rapide, rendu moins maîtrisé ; ou 2 langages | Interface limitée |
| STT/TTS/LLM | Via API ou programme local appelé depuis l'adaptateur | **Meilleur écosystème** pour STT local | Via connecteurs |
| Cohérence avec les règles déjà écrites | **Forte** | Moyenne (règles à adapter) | Faible |
| Réversibilité vers la phase 2 | Bonne | Bonne | Mauvaise |
| Lisibilité pour un « technique » non spécialiste | Bonne si connaît JS/TS | Bonne si connaît Python | Bonne mais fragile |

## Recommandation
**Option A : TypeScript en mode strict, un seul dépôt, un seul langage de bout en bout**, sous réserve que le technique soit à l'aise avec. **Si le technique est plutôt Python, choisir B** : la structure (ports, adaptateurs factices, domaine pur) est identique, seuls les outils changent.

Pourquoi A par défaut : un seul langage pour le cœur, les adaptateurs et l'interface réduit le nombre d'outils à relire ; l'interface du simulateur, qui doit être soignée dès les premières vues, est plus naturelle ; les règles déjà écrites s'y appliquent sans adaptation.

## Composition proposée (candidats, versions à vérifier au T1 de S1)

| Besoin | Candidat | Remarque |
|---|---|---|
| Langage | TypeScript, mode strict | Aucun type `any` |
| Tests | Vitest | Rapide, couverture intégrée |
| Scénarios en français | Cucumber (Gherkin) | Exécute les `.feature` existants |
| Validation et types | Zod (schéma unique, type dérivé) | Règles §6.5 |
| Stockage local | SQLite embarqué, derrière le port de stockage | Migration vers une base managée en phase 2 |
| Interface du simulateur et du suivi | Application web locale (Vite) | Composants / hooks / services séparés |
| Lint, format, complexité | Linter strict + règles de complexité cyclomatique et cognitive | Pour appliquer les seuils §6.1 en CI |
| Contrôle des imports | Outil de règles de dépendances | Empêche le domaine d'importer les adaptateurs |
| Secrets | Détecteur de secrets en CI et en pré-commit | Aucun secret dans le dépôt |
| CI | Celle du dépôt Git utilisé | À préciser selon l'hébergeur du dépôt |

## Ce qui est volontairement exclu
- Orchestrateur low-code, base managée, hébergement cloud : inutiles pour un démonstrateur local, utiles en phase 2.
- Appels réseau vers des services d'IA en dehors des adaptateurs `real` (interrupteur `mock`/`real` par service, `jalons-integration.md` §7).

## Conséquences
**Positives :** un langage et un outillage unique, domaine pur testable à 80 %+, mêmes tests de contrat pour factice et réel, interface soignée, passage à la phase 2 par remplacement d'adaptateurs.
**Négatives :** si le technique ne connaît pas TypeScript, la relecture ralentit ; le STT local demande un programme externe ou une API appelée depuis l'adaptateur ; deux écosystèmes si l'on voulait du STT local lourd en Python plus tard.

## Points à confirmer avant de figer
1. **Quel langage le technique sait-il relire ?** (A ou B)
2. STT de la démo : service distant ou programme local ? Dépend de la politique du cabinet sur l'envoi d'audio (données fictives pour la démo, donc moins sensible) et du budget (non défini).
3. Hébergeur du dépôt Git et CI associée.
4. Outils et versions exactes : à vérifier au T1 de S1 (documentation officielle), pas figés ici.

## Décision
☐ Option A · ☐ Option B · ☐ Autre : ___
Validé par : ___ le ___
