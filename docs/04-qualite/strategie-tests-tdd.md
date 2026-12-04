# Stratégie de tests, TDD et définition de « Fait »

## 1. Constat : deux natures de code
| Nature | Exemples | Approche |
|--------|----------|----------|
| **Déterministe** | Normalisation des montants, calcul du résultat, machine d'états de confirmation, journal, droits | **TDD classique** (RED → GREEN → REFACTOR), couverture ≥ 80 % |
| **Probabiliste** | Transcription (ASR), détection d'intention, extraction par LLM, synthèse vocale | **Développement piloté par l'évaluation** : jeu d'évaluation figé, métriques, seuils de non-régression |

Le TDD pur est inadapté à la partie probabiliste : un test unitaire ne prouve pas qu'un modèle comprend le français parlé simple. On mesure sur un corpus.

## 2. Pyramide
1. **Unitaires** (nombreux) : parseur de montants, catégorisation par règles, calcul, états.
2. **Contrat/intégration** : adaptateurs WhatsApp, STT, TTS, LLM, base de données (avec doublures de test et un petit nombre d'appels réels).
3. **Scénarios de spec** (BDD) : fichiers `.feature`, exécutés sur le système avec STT/TTS simulés.
4. **Évaluation** : jeu de vocaux réels → métriques (voir §3).
5. **E2E** : un vocal réel sur un numéro de test jusqu'à la réponse vocale.
6. **Terrain** : recette avec 10 commerçantes, observation.

## 3. Jeu d'évaluation (golden set)
- 100-200 phrases enregistrées dans le spike, puis enrichies avec les corrections du pilote.
- Diversité : voix, âges, bruit de marché, débit, accents, montants dits de plusieurs façons, argot.
- Chaque entrée : audio, transcription de référence, intention attendue, montant attendu, produit.
- Données stockées chiffrées, accès restreint, consentement spécifique « corpus ».

| Métrique | Définition | Seuil proposé (à confirmer au spike) |
|----------|------------|--------------------------------------|
| Exactitude du montant | montant extrait = référence | ≥ 90 % avant confirmation, ≥ 95 % après |
| Exactitude de l'intention | intention = référence | ≥ 92 % |
| WER | taux d'erreur de mots | rapporté, seuil fixé après mesure |
| Taux de repli humain | vocaux envoyés en revue | ≤ 20 % |
| Faux « confirmé » | écriture validée avec montant erroné | ≤ 1 % (critique) |
| Latence p90 | vocal reçu → réponse envoyée | ≤ 20 s |

Règle de non-régression : tout changement de modèle, de prompt ou de paramètre est refusé s'il dégrade une métrique de plus d'un seuil convenu sur le golden set.

## 4. Cycle TDD sur un exemple
1. Exigence FR-005 → scénario « 75 mille ou 75 francs ? ».
2. Test unitaire du parseur : `"soixante-quinze mille" → 75000` (rouge).
3. Implémentation minimale (vert).
4. Cas limites ajoutés : « cent vingt », « deux mille cinq cents », pièces, ambiguïté (rouge puis vert).
5. Refactor, couverture, revue.

## 5. Qualité et sécurité
- Revue de code obligatoire avant fusion.
- Analyse des secrets et des dépendances dans l'intégration continue.
- Aucune donnée personnelle réelle dans les logs, jeux de test ou dépôts.
- Revue sécurité avant G2 : authentification console, contrôle d'accès par coach, chiffrement, sauvegardes, suppression effective.
- Tests de charge simples avant le pilote (50 utilisatrices simultanées en heure de pointe).

## 6. Intégration continue
À chaque envoi : unitaires + contrat + scénarios BDD + évaluation rapide (sous-ensemble) + contrôle des secrets. Évaluation complète nocturne et avant chaque release.

## 7. Définition de « Prêt » (Definition of Ready)
- [ ] Rattachée à des exigences FR/NFR
- [ ] Scénarios d'acceptation écrits (nominal + échec)
- [ ] Dépendances et données identifiées
- [ ] Estimée, tient dans un sprint

## 8. Définition de « Fait » (Definition of Done)
- [ ] Tests écrits avant le code, tous verts
- [ ] Couverture ≥ 80 % sur le code déterministe
- [ ] Scénarios BDD passent ; golden set sans régression
- [ ] Revue de code faite ; risques sécurité/données examinés
- [ ] Traçabilité mise à jour
- [ ] Documentation et journal des décisions à jour
- [ ] Démo en revue de sprint

## 9. Traçabilité (matrice, extrait)

| Exigence | Spec | Tests | Statut |
|----------|------|-------|--------|
| FR-005 | saisie_vente.feature (plan, ambigu) | unit: parseur montants | À faire |
| FR-006 / 007 | saisie_vente.feature (confirmation) | unit: machine d'états | À faire |
| FR-011 | resultat_et_consentement.feature | unit: calcul | À faire |
| FR-018 | resultat_et_consentement.feature | intégration | À faire |
| NFR-003 | — | évaluation golden set | À faire |
