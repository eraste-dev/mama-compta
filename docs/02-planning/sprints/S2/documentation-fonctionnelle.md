# S2 : documentation fonctionnelle

> Vivante : mise à jour pendant le sprint. Statut : **brouillon d'avant sprint**, à corriger après la réflexion de chaque tâche et selon les retours de S1.

## 1. Ce que S2 apporte
Le parcours complet de saisie en texte, de la phrase à l'écriture confirmée, puis le calcul de ce que la commerçante a gagné. Toujours sans voix.

## 2. Comprendre une phrase (F01, F02)
Le système détermine l'**intention** et extrait les éléments. Il ne calcule rien lui-même.

| Elle dit | Intention | Extrait |
|---|---|---|
| « j'ai vendu 3 sacs de riz à 75 000 » | Vente | 75 000 francs, 3, riz |
| « ce matin j'ai vendu pour 65 000 de poisson » | Vente | 65 000 francs, poisson, ce matin |
| « j'ai acheté du tissu 40 000 » | Achat | 40 000 francs, tissu |
| « transport 1 500 » | Dépense | 1 500 francs, transport, nature à confirmer |
| « il fait beau » | Autre | Rien : le système redemande |

## 3. Relire, confirmer, corriger (F03 à F05)
Reprend les états décrits en S1. Ajouts de S2 :
- **Clarification** : « 75 mille ou 75 francs ? » ; rien n'est écrit avant la réponse.
- **Correction** : « non, c'est 57 000 » : le système relit 57 000 et redemande.
- **Annulation de la dernière écriture** : même après confirmation ; le journal garde la trace (voir §4).

## 4. Journal (F06)
Ajout seul. Annuler ou corriger une écriture confirmée ajoute une écriture qui la corrige ; l'ancienne reste visible dans l'historique avec auteur et horodatage. Les données sont conservées localement et survivent à un redémarrage.

## 5. Résultat du jour et de la semaine (F07)
**Calcul :** ventes confirmées − achats confirmés − dépenses professionnelles confirmées.

| Situation | Ce que le système dit |
|---|---|
| Ventes 65 000, achats 40 000 | « environ 25 000 francs » |
| Rien de noté aujourd'hui | « je n'ai rien noté aujourd'hui », **aucun montant** |
| Résultat négatif | Formulation prudente, à rédiger |
| Écritures non confirmées | Ignorées dans le calcul |

**À trancher :** définition du « jour » (fuseau, minuit) ; formulation d'un résultat négatif.

## 6. Dépense personnelle ou professionnelle (F17)
Quand le doute existe, le système demande : « pour le commerce ou pour la maison ? ». Une dépense « maison » est notée mais n'entre pas dans le résultat.
**À trancher :** quand y a-t-il doute (liste de mots, ou toujours demander) ?

## 7. Données de démonstration (début de F16)
Premiers profils de commerces (vivriers, poisson, tissu, restauration de rue) et premières phrases générées de façon reproductible. Prénoms fictifs. Aucune donnée réelle.

## 8. Hors périmètre de S2
Voix, LLM, tableau de suivi fonctionnel, consentement, suppression des données, bilan mensuel.

## 9. Journal des changements de spécification
| Date | Changement | Raison |
|---|---|---|
| 15/11/2026 | Création | — |
