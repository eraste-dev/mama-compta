# Budget, ressources et RACI

> Aucun budget n'est fourni dans le dossier. Les lignes ci-dessous sont une **structure à chiffrer** (devis fournisseurs à obtenir en S0). Aucun montant n'est inventé ici.

## 1. Postes de coût

| Poste | Nature | Récurrent | À chiffrer via |
|-------|--------|-----------|----------------|
| Compte WhatsApp Business, numéro dédié | Setup + messages modèles | Oui (par message) | Tarif Meta / BSP |
| Reconnaissance vocale (STT) | Usage | Oui | Devis fournisseurs |
| Synthèse vocale (TTS) | Usage | Oui | Devis fournisseurs |
| Modèle de langage (extraction) | Usage | Oui | Devis fournisseurs |
| Hébergement, base de données, sauvegardes | Infra | Oui | IT du cabinet |
| Forfaits data / téléphones de prêt pour les commerçantes | Terrain | Ponctuel | Terrain |
| Déplacements et temps terrain | Terrain | Oui | Terrain |
| Supports (affiches vocales, goodies, restauration atelier) | Com | Ponctuel | Com |
| Licences / outils (kanban, visio) | Outils | Oui | IT |
| Conseil juridique / DPO / conformité ARTCI | Prestation | Ponctuel | Juridique |
| Démo finale (matériel, hotspot, double téléphone) | Événement | Ponctuel | Com |

**Indicateur à suivre :** coût d'exploitation par utilisatrice et par mois (NFR-013), calculé dès S10.

## 2. Ressources humaines (hypothèses)

| Cellule | Effectif | Charge indicative | Compétences |
|---------|----------|-------------------|-------------|
| Tech & IA | 2 | 4 h/sem. chacun | Automatisation, API, scripts |
| Métier | 3 (2 compta/audit + 1 fiscaliste) | 3 h/sem. | Modèle comptable, relevé, fiscalité |
| Terrain | 2 | 4 h/sem. (pic au pilote) | Dioula/baoulé, relation commerçantes |
| Partenariats & com | 1 | 3 h/sem. | Relations externes, presse |
| Lead | 1 (inclus dans les 8) | 5 h/sem. | Pilotage |

> Charge cumulée ~ 25-30 h/semaine. Insuffisant si le développement est « à la main » : voir l'impact sur le choix de stack (privilégier des briques managées et du low-code côté orchestration). **Le Tech est le goulot** : 2 personnes × 4 h = 8 h/semaine pour construire le MVP.

## 3. RACI

R = réalise · A = approuve · C = consulté · I = informé

| Activité | Lead | Tech | Métier | Terrain | Part./Com | Sponsor | Risk/Jur. |
|----------|------|------|--------|---------|-----------|---------|-----------|
| Charte et CDC | R | C | C | C | C | A | C |
| Spike ASR | A | R | C | C | I | I | I |
| Modèle comptable | A | C | R | C | I | I | C |
| Cadre juridique du relevé | C | I | R | I | I | A | R |
| Conformité données | A | R | C | C | I | I | R |
| Développement du bot | A | R | C | C | I | I | I |
| Recette terrain | A | C | C | R | I | I | I |
| Pilote et coaching | A | C | C | R | I | I | I |
| Partenariats microfinance | A | I | C | C | R | C | C |
| Démo finale | R | R | C | C | R | A | I |

## 4. Besoins à lever par le Sponsor
1. Plafond budgétaire et propriétaire de la ligne.
2. Autorisation de temps (heures dégagées pour les bénévoles).
3. Désignation du référent Risk/Juridique et du référent IT/sécurité.
4. Accès à un numéro de téléphone professionnel dédié.
