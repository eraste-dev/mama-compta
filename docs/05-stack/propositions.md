# Propositions de stack (non décisionnelles)

Statut : **propositions pour discussion**, pas des ADR. Aucun tarif n'est cité ici : la capacité des services (notamment l'accent ivoirien, puis dioula/baoulé en V2) et leurs prix sont à vérifier avant décision. Toute mention de produit est un *candidat à évaluer*, pas une recommandation ferme.

## 1. Contraintes qui guident le choix
| Contrainte | Conséquence |
|---|---|
| Équipe sans développeur | Peu de code, outils visuels, assistance IA, relecture |
| 8 semaines, dév < 6 semaines | Briques managées, pas de développement sur mesure lourd |
| Aucun serveur, aucun budget défini | Hébergement cloud managé, paiement à l'usage, coût par utilisatrice à plafonner |
| Données sensibles (voix, finances, personnes vulnérables) | Région d'hébergement, chiffrement, rétention courte, conformité ARTCI |
| Accent ivoirien et langues locales non garantis par les fournisseurs | STT interchangeable, évaluation avant engagement |
| Pilote de 10-15 utilisatrices | Pas besoin de haute disponibilité ni de montée en charge |

## 2. Architecture logique (indépendante des produits)
```
WhatsApp ─► [Passerelle] ─► [Orchestrateur] ─► [STT] ─► [Extraction] ─► [Moteur compta + confirmation]
                                  │                                            │
                                  ├────────► [TTS] ◄───── réponse ◄────────────┘
                                  └────────► [Base de données] ◄──► [Vue coach / KPI]
```
Chaque case = un composant remplaçable. Le **moteur compta** (calculs, confirmation, audit) est du code simple et testé ; le reste est configuré.

## 3. Trois options

### Option A — Tout low-code
Orchestrateur visuel (type n8n, Make) + services d'IA par API + base de type tableur/Airtable.
- ✅ Le plus rapide, adapté aux non-développeurs, modifiable sans déploiement
- ❌ Logique de confirmation/état difficile à tester, peu de TDD possible, données chez plusieurs SaaS, risque de dérive silencieuse
- Convient si : démonstration seule, données fictives

### Option B — Hybride : orchestration visuelle + petit cœur de code testé ⭐ proposée
Orchestrateur visuel pour l'enchaînement (webhook WhatsApp → STT → extraction → réponse), **un petit service de code** (≈ 500-1 000 lignes, écrit avec l'IA, testé) pour : normalisation des montants, machine de confirmation, journal, calculs. Base Postgres managée. Vue coach via l'outil d'administration de la base ou une feuille synchronisée.
- ✅ Le déterministe est testé (TDD, specs Gherkin) ; l'orchestration reste lisible ; STT/TTS/LLM interchangeables ; données dans une seule base protégée
- ❌ Demande un « technique » capable de relire du code ; 2 outils à maintenir
- Convient si : vrai pilote avec données réelles — **c'est le cas**

### Option C — Application sur mesure
Backend complet (API, file de tâches, console web) développé from scratch.
- ✅ Contrôle total, meilleure base long terme
- ❌ Incompatible avec les 6 semaines et l'équipe sans développeur
- Convient si : après le challenge, phase de passage à l'échelle

## 4. Comparaison pondérée (1 à 5, à affiner en équipe)

| Critère | Poids | A | B | C |
|---|---|---|---|---|
| Faisabilité en 6 semaines | 5 | 5 | 4 | 1 |
| Adapté à une équipe non développeuse | 5 | 5 | 3 | 1 |
| Testabilité (TDD / specs) | 4 | 2 | 5 | 5 |
| Maîtrise des données personnelles | 5 | 2 | 4 | 5 |
| Réversibilité fournisseurs | 3 | 3 | 4 | 5 |
| Coût d'exploitation maîtrisé | 3 | 3 | 4 | 3 |
| Évolutivité (dioula, 50 000 mamans) | 2 | 2 | 3 | 5 |
| **Total pondéré** | | **90** | **105** | **89** |

*Lecture : B passe devant parce que les données de personnes vulnérables et le risque d'erreur comptable pèsent lourd ; A reste le meilleur choix si on ne fait qu'une démo sur données fictives ; C n'est pas tenable dans le délai.* Les notes sont des jugements, à contester.

## 5. Candidats par composant (à évaluer, rien d'arrêté)

| Composant | Candidats | Point de vigilance |
|---|---|---|
| Passerelle WhatsApp | API Cloud de Meta en direct ; ou prestataire officiel (BSP) | Délai d'approbation, modèles de messages, coût par message, numéro dédié |
| STT | Services type Whisper (hébergé), Google, Azure, autres | **Français simple à accent ivoirien : à tester**, coût à la minute, rétention des audios |
| Extraction | LLM via API, avec sortie structurée + règles | Aucun calcul par le LLM ; données minimales ; rétention |
| TTS | Services avec voix françaises naturelles | Naturel, accent, vitesse lente, licence d'usage |
| Orchestration | n8n, Make, ou code minimal | Où est hébergé, accès aux secrets, versionnage des flux |
| Base de données | Postgres managé | **Région** et transfert hors Côte d'Ivoire (ARTCI), sauvegardes, chiffrement, accès par rôles |
| Vue coach / KPI | Interface d'administration de la base, tableur synchronisé | Contrôle d'accès, pas de données en clair partagées |
| Code & CI | Dépôt privé + intégration continue du fournisseur | Détection de secrets |

## 6. Hébergement : points à trancher
1. Aucun hébergement n'existe : un cloud public managé est inévitable ; choisir **une** région et la documenter.
2. Vérifier avec le cabinet (IT/sécurité) : liste de fournisseurs autorisés, localisation exigée, exigences de sécurité.
3. Vérifier avec le référent données : base légale du transfert hors CI, autorisation ARTCI éventuelle.
4. Prévoir l'export et la suppression complète (NFR-014, FR-019).

## 7. Ce que je recommande de décider, dans l'ordre
1. **ADR-005** : adopter l'option B (ou A pour une démo seule).
2. **ADR-006** : cloud et région d'hébergement (après échange IT + juridique).
3. **ADR-001** : accès WhatsApp (en parallèle, car c'est le chemin critique).
4. **ADR-002/003/004** : STT, extraction, TTS — **après** une évaluation sur des vocaux réels ; ne rien acheter avant.
5. **ADR-007/008** : vue coach, intégration continue.

## 8. Risques propres à l'option B
| Risque | Parade |
|---|---|
| Le « technique » ne sait pas relire le code | Code court, tests nommés en français lisibles, relecture par un second, gabarit de PR |
| Verrouillage sur l'orchestrateur | Logique métier dans le code testé, pas dans l'outil visuel ; export des flux versionné |
| Coût variable imprévu | Plafonds et alertes chez chaque fournisseur, suivi hebdo |
| Fuite de secrets | Gestionnaire de secrets, contrôle automatique, rotation |
