# Registre des risques

Probabilité (P) et Impact (I) : 1 (faible) à 4 (critique). Score = P × I. Revue à chaque sprint.

| ID | Risque | P | I | Score | Réponse (prévention / contingence) | Propriétaire | Statut |
|----|--------|---|---|-------|------------------------------------|--------------|--------|
| R01 | ASR comprend mal les montants et les tournures locales (nouchi hors périmètre depuis le 04/12/2026, cible : français simple) | 2 | 4 | 8 | Spike G0 en français simple, lexique montants/commerce, jeu d'évaluation, confirmation obligatoire, revue humaine | Tech | Ouvert (réévalué) |
| R02 | Écriture erronée non détectée → bénéfice faux | 3 | 4 | 12 | Relecture vocale, journal d'audit, correction coach, formulation prudente | Métier | Ouvert |
| R03 | Responsabilité du cabinet sur le relevé « attesté » | 2 | 4 | 8 | Qualification « non audité », validation Risk avant pilote, mentions explicites | Direction | Ouvert |
| R04 | Non-conformité données (ARTCI, consentement) | 2 | 4 | 8 | Registre, consentement oral tracé, minimisation, rétention courte, DPIA | Juridique | Ouvert |
| R05 | Retard ou refus de l'approbation WhatsApp Business | 3 | 3 | 9 | Démarche dès T0, partenaire BSP, canal de repli via coach | Tech | Ouvert |
| R06 | Faible adoption (peur, méfiance, téléphone partagé) | 3 | 3 | 9 | Coach dédié, démarrage avec leaders du marché, vocal de bienvenue, enquête terrain | Terrain | Ouvert |
| R07 | Indisponibilité des bénévoles / pics de charge | 3 | 3 | 9 | Sprints courts, binômes, calendrier évitant clôtures, charge plafonnée | Lead | Ouvert |
| R08 | Dépendance à une personne (bus factor) | 3 | 3 | 9 | Documentation, suppléant nommé, revues croisées | Lead | Ouvert |
| R09 | Dépassement de coût variable (STT/TTS/messages) | 2 | 3 | 6 | Plafond, suivi coût/utilisatrice, alertes, quotas | Tech | Ouvert |
| R10 | Échec de la démo live | 2 | 4 | 8 | Plan B enregistré, double téléphone, hotspot, répétitions J-14/-7/-1 | Lead | Ouvert |
| R11 | Promesse crédit non tenue (pilote trop court) | 3 | 3 | 9 | Clarifier A1, partenariat microfinance précoce, communiquer prudemment | Part./Com | Ouvert |
| R12 | Fuite de données ou accès non autorisé | 1 | 4 | 4 | Chiffrement, accès restreints, journalisation, revue sécurité | Tech | Ouvert |
| R13 | Dérive de périmètre (« comptable IA » trop large) | 3 | 2 | 6 | MVP à 3 intentions, MoSCoW, revue de backlog | Lead | Ouvert |
| R14 | Réseau/data insuffisants chez les commerçantes | 3 | 2 | 6 | Audio compressé, rattrapage des envois, forfait symbolique | Terrain | Ouvert |
| R15 | Atteinte à l'image (erreur publique, polémique sur l'IA) | 2 | 3 | 6 | Communication prudente, validation com, relecture des témoignages | Part./Com | Ouvert |
| R16 | Indisponibilité du partenaire IA langues locales | 2 | 2 | 4 | Plusieurs partenaires en discussion, V2 non bloquante | Part./Com | Ouvert |

## Seuils
- Score ≥ 9 : traité en COPIL, plan d'action daté.
- Score 6-8 : suivi par le propriétaire, revue en sprint.
- Score ≤ 5 : surveillance.

## Déclencheurs d'arrêt du pilote
- Incident de données avéré non maîtrisé.
- Montant erroné validé et utilisé à l'extérieur (crédit, déclaration).
- Réclamation juridique ou retrait du consentement collectif.
