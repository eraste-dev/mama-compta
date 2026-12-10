# Spécifications exécutables (Spec-Driven Development)

## Principe
La spec est la source de vérité. Le code et les tests en découlent, jamais l'inverse.

```
Exigence (CDC)  →  Spec Gherkin (.feature)  →  Tests (rouge)  →  Code (vert)  →  Refactor
   FR-006             scénario S-006-01          RED               GREEN
```

## Règles
1. Pas de code sans exigence `FR-xxx` / `NFR-xxx` référencée.
2. Chaque exigence « Must » a au moins un scénario nominal et un scénario d'échec.
3. Chaque scénario porte un tag `@FR-xxx` pour la traçabilité.
4. Les exemples de phrases sont **réels** (enregistrés au terrain) dès qu'ils existent ; sinon marqués `@synthetic`.
5. Une spec modifiée = une revue (Métier + Tech).
6. Les décisions structurantes sont consignées en ADR (`decisions/`).

## Organisation
```
03-specs/
  features/
    saisie_vente.feature
    confirmation.feature
    resultat.feature
    consentement.feature
    revue_humaine.feature
  traceabilite.md        # matrice exigence → spec → test → statut
```

## Format de scénario
Langue : français (`# language: fr`). Données : FCFA, entiers.
