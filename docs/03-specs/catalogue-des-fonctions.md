# Catalogue des fonctions de Maman Compta

> Brouillon du 18/12, **à valider** (écrit à partir de vos notes). C'est la liste de référence : une fonction n'existe que si elle figure ici, avec son exigence. Le modèle de langage ne peut déclencher que ce qui est dans cette liste (voir `05-stack/adr-008-agent-et-fonctions.md`).

**État :** ✅ fait et essayé · 🟡 fait, exigence à valider · ⬜ spécifié, pas fait · ❓ à décider

## A. Comptabilité (ce que l'application fait avec l'argent)

| Fonction | Ce que dit la commerçante | Exigence | État |
|---|---|---|---|
| Noter une vente | « j'ai vendu du riz pour 5 000 » | FR-003/004/005 | ✅ |
| Noter un achat de marchandise | « j'ai acheté 3 sacs à 60 000 » | FR-003 | ✅ |
| Noter une dépense du commerce / personnelle | « transport 500 » | FR-003 | ✅ |
| Noter une épargne | « j'ai mis 10 000 de côté » | FR-003 | ✅ |
| Quantité × prix | « 5 sacs à 20 000 chacun » | FR-004 | ✅ |
| Vente ou achat à crédit, règlement | « Fatou me doit 15 000 », « elle m'a payé 5 000 » | FR-034 | 🟡 |
| Total approximatif d'une journée | « j'ai vendu environ 25 000 » | FR-033 | 🟡 |
| Annuler la dernière écriture | « annule » | FR-008 | ✅ |
| Résultat du jour, de la semaine, du mois | « combien j'ai gagné ? » | FR-011 | ✅ |
| Bilan du mois | « mon bilan » | FR-012 | ✅ (sens du « reste » à valider) |
| Ce qu'on me doit / ce que je dois | « qui me doit ? » | FR-034 | 🟡 |
| Bilan du soir | envoyé en fin de journée | FR-032 | 🟡 |
| Rapport d'activité et marge par produit | « mon rapport du mois » | FR-040 | 🟡 (voix + écran Suivi) |
| Observations (3 au plus, règles fixes) | affichées dans le rapport | FR-041 | 🟡 |
| Export CSV / PDF | bouton dans l'écran Suivi | FR-022 | 🟡 CSV et PDF faits |
| Clôture de caisse, stock simple, rappel des crédits | — | à écrire | ❓ |

**Règle commune :** toute écriture est relue puis attend un « oui » (FR-007) ; les montants sont des entiers de FCFA calculés par le code, jamais par le modèle.

## B. Harness (le cadre qui entoure le modèle de langage : garde-fous, contrôles, secours, mesure)

| Fonction | Rôle | Exigence | État |
|---|---|---|---|
| Analyse de la demande | le modèle remplit une fiche (nature, montant, personne…) | ADR-007 | ✅ |
| Contrôles du code | montant relu dans la phrase, nom présent dans la phrase, total borné | ADR-007 | ✅ |
| Garde-fous | consigne cachée refusée sans appel au modèle ; pas d'écriture sans « oui » | NFR-005, FR-007 | ✅ |
| Questions de précision | « en tout, ou chacun ? », « À qui ? », « Quel est le montant ? » | NFR-003 | ✅ |
| Secours sans modèle | règles simples si le modèle est absent ou en panne | NFR-001 | ✅ |
| Fournisseurs interchangeables | STT / LLM choisis dans `ai.yaml`, testés avant activation | FR-028…031 | ✅ |
| Banc de mesure | note sur 67 phrases, choix d'un modèle sur des preuves | ADR-007 | ✅ |
| Revue humaine | vocal douteux → file vérifiée par un coach | FR-016 | ✅ |
| Journal d'audit | qui a changé quoi, en ajout seul | FR-021, FR-031 | ✅ |
| Registre des fonctions (liste fermée des actions possibles) | voir ADR-008 | ADR-008 | ⬜ |

## C. Compte et données de la commerçante

| Fonction | Exigence | État |
|---|---|---|
| Consentement oral, révocable | FR-018 | ✅ |
| Effacement de ses données (« effacez mes données ») | FR-019 | ✅ |
| Compte facultatif (numéro + mot de passe), retrouver ses données ailleurs | FR-037 | 🟡 |
| Conversations : liste, reprise, renommer, épingler, supprimer (90 jours) | FR-039 | 🟡 |
| Code d'accès pour téléphone partagé | FR-035 | ⬜ |
| Connexion Google / Facebook | — | ❓ (boutons grisés) |

## D. Administration (équipe, pas les commerçantes)

| Fonction | Exigence | État |
|---|---|---|
| Choisir et tester le fournisseur d'IA | FR-028, 030 | ✅ |
| Créer, modifier, retirer un fournisseur (paramètres d'adaptateur) ; clé d'API saisie en écriture seule (chiffrée, jamais renvoyée), import en lot des modèles du fournisseur, dernier test (vitesse) affiché | FR-042 | 🟡 |
| Composer par action une liste ordonnée de fournisseurs et de modèles (premier = actif, suivants = secours) | FR-043 | 🟡 (aide : sonde de vecteurs à écrire) |
| Voir les logs des appels à l'IA (réussite, durée, relais), sans aucun texte de commerçante | FR-044 | ⬜ spécifié le 21/12 |
| Voir et bloquer des comptes | FR-038 | 🟡 |
| Corriger une écriture pour une commerçante (tracé) | FR-021 | ✅ |
| Vocaux à vérifier | FR-016, 020 | ✅ |
| Tableau de bord du projet | FR-024 | ⬜ |

## E. Conversation générale (nouveau, à spécifier)

| Fonction | Exemple | État |
|---|---|---|
| Aide sur l'application (base d'aide RAG) | « comment j'annule ? », « c'est quoi un bilan ? » | ⬜ décidé le 18/12 |
| Questions générales, sans limite de sujet | une question hors comptabilité | 🟡 fait (modèle local, sans mémoire des échanges) |

## Fonctions volontairement absentes du MVP
Conseil en investissement ou en crédit, notation de solvabilité, paiement, audit ou certification, TVA et plan comptable, langues locales (V2).
