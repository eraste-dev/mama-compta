# Maman Compta — instructions pour l'assistant de code

Comptable IA vocale sur WhatsApp (français simple ; nouchi exclu, langue locale ensuite) pour commerçantes non lettrées. Équipe sans développeur : explique simplement, sois prudent, ne fais rien d'irréversible sans accord.

## Sources de vérité (à lire avant d'agir)
- `docs/01-cadrage/cahier-des-charges.md` : exigences FR/NFR
- `docs/01-cadrage/perimetre-mvp.md` : périmètre MVP recadré (8 semaines)
- `docs/03-specs/` : scénarios d'acceptation
- `docs/06-regles-projet/regles-projet.md` : règles complètes

## Règles impératives
1. **Spec d'abord** : pas de code sans exigence FR/NFR. Si elle manque, propose de l'écrire.
2. **Tests avant code** (rouge → vert → refactor) pour tout le déterministe. Couverture ≥ 80 %.
3. **Argent en entiers de FCFA**, jamais en flottants. Le LLM n'effectue jamais de calcul : il extrait, le code calcule.
4. **Aucune écriture comptable sans confirmation** de l'utilisatrice (FR-007). Corrections = nouvelle écriture tracée, pas de modification en place.
5. **Aucun secret, audio réel, nom ou numéro de personne** dans le code, les tests, les logs ou les prompts. Données de test fictives.
6. **STT / TTS / LLM derrière des interfaces** interchangeables. Prompts versionnés dans le dépôt.
7. **Erreurs jamais silencieuses**, message vocal de secours, logs sans données personnelles.
8. **Petit et simple** : seuils de `regles-projet.md` §6.1 (fichier ≤ 150 lignes cible, 400 bloquant ; fonction ≤ 15 cible, 50 bloquant ; ≤ 3 paramètres ; complexité cyclomatique ≤ 10 ; imbrication ≤ 4). Découpe **avant** d'atteindre l'alerte. Pas de dépendance sans justification, pas de changement hors périmètre.
8 bis. **Docstring sur tout** (rôle, pourquoi, paramètres, retour, erreurs, `FR-xxx`), commentaires = le pourquoi, types stricts. Types/interfaces regroupés dans `types/`, jamais cachés dans un fichier d'implémentation ou de composant. Messages utilisateur dans le catalogue `messages/`.
8 ter. **SOLID + patterns** quand un besoin réel existe (Strategy/Adapter pour fournisseurs, State pour la confirmation, Command + journal en ajout seul, Repository). Nomme le pattern dans la docstring. Pas d'abstraction sans besoin (règle de trois).
8 quater. **Début de session** : lis `docs/ETAT-DU-PROJET.md` et la spec de la carte seulement. **Fin de session** : mets-le à jour (10 lignes max).
9. **Identifiants en anglais**, commentaires courts en français.
10. **Commits** `type: description (FR-xxx)` ; pas de commit sur `main` ; ne committe que si on te le demande. **Jamais de `Co-Authored-By`** ni d'attribution à un outil.
11. **Avance par lots complets** (plusieurs étapes), en privilégiant qualité du code, tests, docstrings et documents Markdown. Backend en Go (ADR-005, `regles-projet.md` §6.0 ter) ; vouvoiement dans les messages. Préfère une bibliothèque éprouvée à du code maison. **Avant tout travail sur le front**, lis `docs/06-regles-projet/recommandations-interface.md`.

## Avant de dire « terminé »
Tests verts, scénarios de la spec passent, pas de secret, diff expliqué simplement, documentation et traçabilité à jour.

## À signaler spontanément
Risques de sécurité ou de données, incohérences avec la spec, tout ce qui sortirait du MVP, tout coût variable supplémentaire (services payants).
