# S1 : user cases

> Tableau de tests à jouer en fin de sprint (ou en continu). Les colonnes de droite sont à remplir **pendant et après les tests** : on y note ce qu'on observe et on valide. Ajouter des lignes au fil des découvertes (agile).
> **Validation :** ✅ conforme · ⚠️ conforme avec réserve · ❌ non conforme · ⏳ à tester
> Les montants sont en francs. Données fictives uniquement.

## 1. Montants (T2, FR-005)

| ID | Scénario | Entrée | Résultat attendu | Résultat obtenu | Observations | Validation | Par / date |
|---|---|---|---|---|---|---|---|
| UC-S1-01 | Montant en chiffres, avec espace | « j'ai vendu 3 sacs de riz à 75 000 » | 75 000 | | | ⏳ | |
| UC-S1-02 | Montant en lettres | « soixante-quinze mille » | 75 000 | | | ⏳ | |
| UC-S1-03 | Forme « mille » abrégée | « 75 mille » | 75 000 | | | ⏳ | |
| UC-S1-04 | Montant seul sans unité | « j'ai vendu 75 » | Ambigu : question « 75 mille ou 75 francs ? » | | | ⏳ | |
| UC-S1-05 | Aucun montant | « j'ai vendu du riz » | Introuvable : on redemande | | | ⏳ | |
| UC-S1-06 | Montant composé en lettres | « deux mille cinq cents » | 2 500 | | | ⏳ | |
| UC-S1-07 | Centaines en lettres | « cent vingt » | 120 | | | ⏳ | |
| UC-S1-08 | Montant négatif ou zéro | « j'ai vendu 0 » | Refusé, on redemande | | | ⏳ | |
| UC-S1-09 | Montant très grand | « 5 000 000 » | Accepté ou signalé (seuil à décider) | | | ⏳ | |
| UC-S1-10 | Chiffres et lettres mélangés | « 75 mille francs » | 75 000 | | | ⏳ | |
| UC-S1-11 | Deux montants dans la phrase | « 3 sacs à 25 000 chacun » | À décider : total ou unitaire | | | ⏳ | |

## 2. Confirmation (T3, FR-006, 007, 008)

| ID | Scénario | Entrée | Résultat attendu | Résultat obtenu | Observations | Validation | Par / date |
|---|---|---|---|---|---|---|---|
| UC-S1-20 | Proposition relue | Vente de 75 000 proposée | Le système relit « 75 000 francs » et demande confirmation ; **rien au journal** | | | ⏳ | |
| UC-S1-21 | Confirmation par oui | « oui » | Écriture ajoutée au journal, statut confirmée | | | ⏳ | |
| UC-S1-22 | Correction du montant | « non, c'est 57 000 » | Relecture de 57 000, nouvelle confirmation demandée | | | ⏳ | |
| UC-S1-23 | Refus simple | « non » | Rien n'est écrit, annulée | | | ⏳ | |
| UC-S1-24 | Réponse inattendue | « peut-être » | Comportement à décider (redemander ?) ; rien n'est écrit | | | ⏳ | |
| UC-S1-25 | Silence | Pas de réponse | Expirée, rien n'est écrit | | | ⏳ | |
| UC-S1-26 | Correction ambiguë | « non, c'est 57 » | Clarification « 57 mille ou 57 francs ? » | | | ⏳ | |
| UC-S1-27 | Double confirmation | « oui » deux fois de suite | Une seule écriture au journal | | | ⏳ | |

## 3. Journal et écritures (T4, FR-009, NFR-010)

| ID | Scénario | Entrée | Résultat attendu | Résultat obtenu | Observations | Validation | Par / date |
|---|---|---|---|---|---|---|---|
| UC-S1-40 | Ajout d'une écriture confirmée | Vente confirmée | Une ligne au journal avec type, montant, date | | | ⏳ | |
| UC-S1-41 | Modification interdite | Tentative de modifier une écriture | Refus ; le journal reste inchangé | | | ⏳ | |
| UC-S1-42 | Suppression interdite | Tentative de supprimer une écriture | Refus | | | ⏳ | |
| UC-S1-43 | Correction tracée | Corriger 57 000 en 75 000 | Nouvelle écriture ; l'historique garde ancienne valeur, nouvelle, auteur, horodatage | | | ⏳ | |
| UC-S1-44 | Nature perso/pro portée | Dépense de transport | Le modèle porte la nature (interface en S2) | | | ⏳ | |

## 4. Premières vues (T5)

| ID | Scénario | Ce que l'on regarde | Résultat attendu | Résultat obtenu | Observations | Validation | Par / date |
|---|---|---|---|---|---|---|---|
| UC-S1-60 | Parcours nominal de saisie | Maquette de la vente | Compréhensible sans explication, vouvoiement, appel par le nom | | | ⏳ | |
| UC-S1-61 | Relecture et confirmation | Maquette de confirmation | Le montant est lu clairement, les réponses possibles sont évidentes | | | ⏳ | |
| UC-S1-62 | Écran du tableau de suivi | Maquette coach | Le coach voit dernier échange, saisies de la semaine, vocaux en erreur | | | ⏳ | |
| UC-S1-63 | Revue par le Lead | Les 3 maquettes | Retours notés, direction validée | | | ⏳ | |

## 5. Observations générales du sprint
| Date | Observation | Décision (corriger, reporter, abandonner) |
|---|---|---|
| | | |
