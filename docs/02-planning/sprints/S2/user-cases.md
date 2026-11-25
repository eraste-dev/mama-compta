# S2 : user cases

> Tableau de tests à jouer en fin de sprint (ou en continu). Remplir les colonnes de droite pendant et après les tests ; ajouter des lignes au fil des découvertes (agile).
> **Validation :** ✅ conforme · ⚠️ conforme avec réserve · ❌ non conforme · ⏳ à tester
> Montants en francs. Données fictives uniquement.

## 1. Comprendre une phrase (F01, F02)

| ID | Scénario | Entrée | Résultat attendu | Résultat obtenu | Observations | Validation | Par / date |
|---|---|---|---|---|---|---|---|
| UC-S2-01 | Vente complète | « j'ai vendu 3 sacs de riz à 75 000 » | Vente, 75 000, quantité 3, produit riz | | | ⏳ | |
| UC-S2-02 | Vente avec date implicite | « ce matin j'ai vendu pour 65 000 de poisson » | Vente, 65 000, poisson, ce matin | | | ⏳ | |
| UC-S2-03 | Montant en lettres | « j'ai vendu trois sacs de riz soixante-quinze mille » | Vente, 75 000 | | | ⏳ | |
| UC-S2-04 | Achat | « j'ai acheté du tissu 40 000 » | Achat, 40 000, tissu | | | ⏳ | |
| UC-S2-05 | Dépense | « transport 1 500 » | Dépense, 1 500, nature à confirmer | | | ⏳ | |
| UC-S2-06 | Hors sujet | « il fait beau » | Aucune écriture, le système redemande | | | ⏳ | |
| UC-S2-07 | Intention sans montant | « j'ai vendu du riz » | On redemande le montant | | | ⏳ | |

## 2. Confirmer, corriger, annuler (F03 à F05)

| ID | Scénario | Entrée | Résultat attendu | Résultat obtenu | Observations | Validation | Par / date |
|---|---|---|---|---|---|---|---|
| UC-S2-20 | Parcours nominal | Vente, puis « oui » | Écriture au journal, statut confirmée | | | ⏳ | |
| UC-S2-21 | Correction | Vente 75 000, puis « non, c'est 57 000 » | Relecture 57 000, redemande, puis « oui » → 57 000 au journal | | | ⏳ | |
| UC-S2-22 | Montant ambigu | « j'ai vendu 75 » | « 75 mille ou 75 francs ? », rien d'écrit, puis réponse | | | ⏳ | |
| UC-S2-23 | Annuler la dernière | Vente confirmée, puis « annule la dernière » | Écriture corrective ; l'historique garde l'ancienne | | | ⏳ | |
| UC-S2-24 | Nouvelle saisie pendant une confirmation | Vente en attente, puis nouvelle vente | Comportement à décider ; aucune écriture perdue ni doublée | | | ⏳ | |
| UC-S2-25 | Annuler sans écriture | « annule la dernière » sans rien au journal | Message clair, rien ne casse | | | ⏳ | |

## 3. Dépense perso ou pro (F17)

| ID | Scénario | Entrée | Résultat attendu | Résultat obtenu | Observations | Validation | Par / date |
|---|---|---|---|---|---|---|---|
| UC-S2-40 | Doute | « transport 1 500 » | « pour le commerce ou pour la maison ? » | | | ⏳ | |
| UC-S2-41 | Réponse « maison » | « maison » | Écriture notée, nature perso, **exclue du résultat** | | | ⏳ | |
| UC-S2-42 | Réponse « commerce » | « commerce » | Écriture notée, nature pro, **comptée dans le résultat** | | | ⏳ | |
| UC-S2-43 | Achat de marchandise | « j'ai acheté du riz 40 000 » | Pas de question (pro évident), à valider | | | ⏳ | |

## 4. Résultat du jour et de la semaine (F07)

| ID | Scénario | Entrée | Résultat attendu | Résultat obtenu | Observations | Validation | Par / date |
|---|---|---|---|---|---|---|---|
| UC-S2-60 | Résultat du jour | Ventes 65 000, achats 40 000, puis « j'ai gagné combien aujourd'hui ? » | « environ 25 000 francs » | | | ⏳ | |
| UC-S2-61 | Jour vide | Aucune écriture, puis la question | « je n'ai rien noté aujourd'hui », **aucun montant** | | | ⏳ | |
| UC-S2-62 | Résultat négatif | Ventes 20 000, achats 40 000 | Formulation prudente (à valider avec le Lead) | | | ⏳ | |
| UC-S2-63 | Écriture non confirmée | Vente proposée, non confirmée, puis la question | Non comptée | | | ⏳ | |
| UC-S2-64 | Dépense perso exclue | Ventes 65 000, achats 40 000, dépense maison 5 000 | « environ 25 000 francs » | | | ⏳ | |
| UC-S2-65 | Résultat de la semaine | Écritures sur 3 jours | Somme correcte des jours | | | ⏳ | |
| UC-S2-66 | Écriture annulée | Vente confirmée puis annulée | Non comptée | | | ⏳ | |
| UC-S2-67 | Écriture corrigée | 75 000 corrigé en 57 000 | Compte 57 000 | | | ⏳ | |
| UC-S2-68 | Vérification à la main | 3 jeux de saisies calculés à la main | Mêmes résultats | | | ⏳ | |

## 5. Stockage et démo (F06, F16)

| ID | Scénario | Entrée | Résultat attendu | Résultat obtenu | Observations | Validation | Par / date |
|---|---|---|---|---|---|---|---|
| UC-S2-80 | Redémarrage | Saisies, arrêt, relance | Le journal est identique | | | ⏳ | |
| UC-S2-81 | Script de démo rejouable | Même script deux fois | Mêmes résultats | | | ⏳ | |
| UC-S2-82 | Données générées | Profil « poisson » | Phrases plausibles, prénoms fictifs, aucune donnée réelle | | | ⏳ | |

## 6. Observations générales du sprint
| Date | Observation | Décision (corriger, reporter, abandonner) |
|---|---|---|
| | | |
