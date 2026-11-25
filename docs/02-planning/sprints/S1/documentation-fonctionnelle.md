# S1 : documentation fonctionnelle

> Vivante : mise à jour pendant le sprint à mesure que les décisions se précisent (agile). Ce que fait le système du point de vue de la commerçante et du coach, sans détail technique.
> Statut : **brouillon d'avant sprint**, à corriger après la réflexion de chaque tâche.

## 1. Ce que S1 apporte
Le cœur de la saisie : comprendre un montant, proposer une écriture, la relire, la faire confirmer ou corriger. Pas encore de voix, ni d'extraction par IA, ni de tableau de suivi fonctionnel.

## 2. Montants (T2, FR-005)
**Règle :** le système transforme ce que la commerçante dit en un montant en francs, entier.

| Elle dit | Le système comprend | Cas |
|---|---|---|
| « 75 000 » | 75 000 francs | Clair |
| « soixante-quinze mille » | 75 000 francs | Clair |
| « 75 mille » | 75 000 francs | Cas difficile (à tester) |
| « 75 » | 75 : **ambigu** → le système demande « 75 mille ou 75 francs ? » | Ambigu |
| Texte sans montant | Aucun montant → on redemande | Erreur |

**Sortie :** un montant, ou un signal « ambigu » avec les interprétations possibles, ou un signal « introuvable ».
**À trancher pendant le sprint :** forme exacte du signal d'ambiguïté ; limites (centaines, « et demi », mélange chiffres-lettres).

## 3. Confirmation (T3, FR-006, 007, 008)
**Règle :** aucune écriture n'est ajoutée au journal sans « oui » explicite.

| État | Ce qui se passe | Suite possible |
|---|---|---|
| **Proposée** | Le système relit l'écriture et attend | oui → Confirmée ; non + nouveau montant → Corrigée ; non seul → Annulée ; silence → Expirée |
| **Confirmée** | Ajoutée au journal | Fin |
| **Corrigée** | Le système relit la version corrigée et redemande | Retour à Proposée |
| **Annulée** | Rien n'est écrit | Fin |
| **Expirée** | Rien n'est écrit, gestion de l'expiration à décider | Fin |

**À trancher :** réponse inattendue (ni oui ni non) ; durée de l'expiration (config) ; annulation d'une écriture déjà confirmée (S2).

## 4. Écriture et journal (T4, FR-009, NFR-010)
- Une **écriture** : type (vente, achat, dépense), montant, date, nature perso ou pro (F17, modèle seulement).
- Le **journal** est en **ajout seul** : on n'efface ni ne modifie. Une correction ajoute une écriture qui corrige ; l'historique garde l'ancienne valeur, la nouvelle, l'auteur, l'horodatage.
**À trancher :** représentation d'une correction ; place de la nature perso/pro.

## 5. Premières vues (T5)
À montrer au Lead, sous forme de maquette :
1. **Saisie d'une vente** : conversation type messagerie, la commerçante « dit » sa vente (texte à ce stade).
2. **Relecture et confirmation** : le système répète l'écriture et attend oui, non ou correction.
3. **Premier écran du tableau de suivi** : pour chaque commerçante, dernier échange, nombre de saisies, vocaux en erreur (donnée fictive).
**Principes de ton (réponses du Lead, 15/11) :** vouvoiement, appel par le nom, phrases normales et faciles à comprendre, pas de félicitations pour l'instant.

## 6. Hors périmètre de S1
Voix (STT, TTS), extraction par IA, simulateur complet, tableau de suivi fonctionnel, résultat du jour, consentement, suppression des données.

## 7. Journal des changements de spécification
| Date | Changement | Raison |
|---|---|---|
| 15/11/2026 | Création | — |
