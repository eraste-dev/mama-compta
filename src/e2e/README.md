# Parcours de bout en bout en texte (Playwright)

Ces parcours jouent de vraies conversations écrites contre l'application et l'API réelles. Ils servent à
trouver ce que le système comprend mal, pas à rejouer toujours les mêmes phrases.

## Lancer
Prérequis : l'application (`http://127.0.0.1:5173`) et l'API (Docker) tournent, le modèle local aussi.

```
cd src/e2e
bun install                      # une fois
E2E_SEED=20261222 E2E_ROUNDS=2 node node_modules/@playwright/test/cli.js test
node lib/summarize.mjs 20261222  # écrit reports/rapport-20261222.md
```
- `E2E_SEED` : graine du hasard (même graine = mêmes phrases). Sans elle, une graine est tirée.
- `E2E_ROUNDS` : nombre de reformulations par parcours et par personne (défaut 1).
- `E2E_ONLY` : expression régulière sur le titre (« question au milieu », « sortie d'argent »…).
- Un passage complet (19 parcours × 3 personnes × 2) dure environ 30 minutes (réponses du modèle local).
- Le navigateur est celui déjà installé (`chromium-1248`) ; `E2E_CHROMIUM` pour en indiquer un autre.

## Contenu
- `personas/` : trois personnes types (peu lettrée, instruite, avancée), des phrases par intention, avec des
  habitudes d'écriture au hasard (accents oubliés, « svp », emoji…). Prénoms fictifs seulement.
- `lib/scenarios.ts`, `lib/talkScenarios.ts` : les parcours (opérations, crédit, hier, correction, refus, résultat,
  rapport, bavardage, hésitation, question pendant une confirmation, journée mêlée).
- `lib/context.ts` : constats. « bug » fait échouer le test, « warn » est noté pour amélioration.
- Règle d'or vérifiée partout : rien n'est écrit au journal avant le « oui », et un propos sans demande n'écrit jamais.

## État au 18/12 (soir)
Corrigé et vérifié sur l'API : question sur l'effacement (n'efface plus), « oui » écrit autrement (`wi`, `ok`,
`oui c'est correct`…), effacement resté strict, « sortie de X » (pose la question de la nature), achat lu comme
vente (« chez le grossiste », « pour vendre »), « 200mille » collé.
Passage interrompu à 106 conversations sur 114 (graine 20261222, rapport partiel dans `reports/`).

## À faire (par priorité)
1. ~~« J'ai noté » dit à tort~~ **corrigé le 18/12 (tests écrits, non lancés, non compilé : Go absent de ce poste)** :
   la vraie cause était une vente mal orthographiée (« ma vandu savon ») lue « autre » par le modèle, puis envoyée à
   l'assistant. Désormais une phrase qui dit un montant ne va jamais à l'assistant, et une réponse qui prétend avoir
   noté est écartée (`understand.go`, `chat_test.go`). Reste : la vente mal orthographiée devrait être comprise.
2. ~~**Questions sur le journal**~~ **corrigé (tests écrits, non lancés)** : `asksJournal`, `messages.LastEntries` (3 dernières, depuis le journal). Texte d'origine : (« c'est quoi ma dernière opération ? », « qu'est-ce qui est déjà enregistré ? ») :
   répondre par le code depuis le journal ; le modèle de conversation ne le voit pas.
3. ~~« cé ça » / « c'est ça » seuls~~ **corrigé (tests écrits, non lancés)** : phrases fermées dans `confirmation.go`, effacement resté strict.
4. ~~**Nature mal lue**~~ **corrigé (tests écrits, non lancés)** : `natureIn`, « pour moi/perso/famille » personnel, `checkedKind`. Texte d'origine : : une dépense « pour moi » lue comme dépense du commerce ou achat ; « électricité du commerce »
   redemande la nature alors qu'elle est dite (`route.go`, `isOutflow`).
5. ~~**Crédit avec « donné »**~~ **corrigé (tests écrits, non lancés)** : `checkedKind` recoupe, `yèr`/`yer` = hier. Texte d'origine : (« j'ai donné pour 25 000 de riz, c'est une dette ») refusé ; « yèr » pas lu comme hier.
6. **Questions sur l'outil** (« comment ça marche ? », « cé secré ? », « mes informations sont-elles en sécurité ? ») :
   base d'aide à brancher (embeddinggemma, voir `ETAT-DU-PROJET.md`).
7. ~~Hésitation~~ **corrigé (tests écrits, non lancés)** : `hesitation` (« Un instant », « euh »…) répond « prenez votre temps » sans revue humaine ; `ambiguousPaid` (« ma payé ») demande qui a payé. Texte d'origine : Hésitation (« Un instant ») ne doit pas partir en revue humaine ; « ma payé » reste ambigu (m'a payé / j'ai payé).
8. Rejouer le passage complet, comparer avec `reports/rapport-20261218.md` (45 parcours, 14 échecs au départ).

Les tests Go écrits ce jour-là (`rights_test.go`, `outflow_test.go`, `purchase_cues_test.go`, `confirmation_test.go`,
`money/parse_test.go`) **n'ont jamais été lancés** : à lancer quand l'équipe le décide.
