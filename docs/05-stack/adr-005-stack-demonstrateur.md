# ADR-005 — Stack du démonstrateur et hébergement du pilote

Statut : **choix du technique, à valider par le Lead** · Date : 2026-11-15 · Révisé : 2026-12-10
Remplace la version précédente (TypeScript de bout en bout) et, pour le démonstrateur, `propositions.md`. Couvre l'hébergement ; **le stockage est révisé par [ADR-006](adr-006-stockage-base-de-donnees.md)** (PostgreSQL dès le développement, pas de SQLite).

## Contexte
- Livrable au 15/12 : **démonstrateur local** avec simulateur. WhatsApp réel et pilote : phase 2.
- Code **écrit par IA**, organisé et architecturé par le technique : typage vérifié à la compilation, petits fichiers, tests avant le code.
- WhatsApp réel impose un backend joignable en HTTPS public, en permanence pour un pilote.
- Données sensibles (voix, finances) ; équipe réduite, sans exploitation de serveurs.

## Décision
**Go pour le cœur et l'API, React pour l'interface, Python seulement si un traitement IA l'exige.**

| Besoin | Choix | Remarque |
|---|---|---|
| Cœur métier et API | Go, framework Gin | Seul à calculer et à écrire les écritures |
| Interface (simulateur, suivi coach) | React + Vite + TypeScript strict | Application statique, aucun rendu serveur |
| Stockage | ~~SQLite (démo), PostgreSQL (pilote)~~ → **PostgreSQL partout** (ADR-006), accès par sqlc | Derrière une interface ; un seul moteur évite de réécrire les requêtes au pilote |
| Traitement en arrière-plan | River (pilote) | S'appuie sur PostgreSQL |
| Contrat interface / API | OpenAPI | Source unique des formats |
| Tests | `testing`, godog (`.feature` en français), Vitest | Couverture ≥ 80 % |
| Qualité | golangci-lint, ESLint, Prettier | Seuils de `regles-projet.md` §6.1 |
| Voix et IA | API externes derrière des interfaces | Fournisseurs à choisir ; factices d'abord |
| Service IA optionnel | Python + FastAPI | Ajouté sur besoin prouvé, jamais exposé sur Internet, ne calcule ni n'enregistre rien |

## Conversations WhatsApp
- **API officielle WhatsApp Business Cloud de Meta**, appelée depuis Go. Bibliothèques non officielles exclues (risque de bannissement).
- Interface `Channel` : adaptateur simulateur (démo), puis adaptateur WhatsApp.
- Webhook : vérifier la signature `X-Hub-Signature-256`, ignorer les doublons, enregistrer, répondre tout de suite, traiter ensuite.
- Confirmation en machine à états **enregistrée en base** (en attente, confirmée, corrigée, expirée).
- Messages d'une même personne traités **un par un**.
- Hors de la fenêtre de 24 h, seuls des modèles approuvés par Meta peuvent être envoyés.
- Aucun traitement avant consentement (hors ce qu'il faut pour le recueillir). Ni numéro ni contenu dans les logs.

## Hébergement

| Étape | Hébergement |
|---|---|
| Démonstrateur (15/12) | Aucun : ordinateur local |
| Essais WhatsApp | Tunnel HTTPS temporaire, **route du webhook seule**, numéro de test, données fictives, accord de l'IT |
| Pilote | Plateforme managée (ci-dessous) |

**Proposition pour le pilote : Scalingo** (plateforme managée française) : 1 conteneur applicatif de 512 Mo à 1 Go qui sert l'API, le webhook et l'interface, plus PostgreSQL managé avec sauvegardes quotidiennes.
- Pourquoi : pas de serveur à administrer, hébergement en Europe, certification ISO 27001 et conformité RGPD annoncées par le fournisseur.
- Coût : voir « Estimation des coûts ».
- Audios : stockage objet privé chiffré, suppression automatique ; fournisseur à choisir.
- Alternative : Render (service web vers 7 $/mois, base vers 6 $/mois, chiffres indicatifs ; région à vérifier).

**Conditions avant de souscrire**
1. IT du cabinet : cloud ou région imposés ?
2. Juridique : le transfert hors Côte d'Ivoire demande-t-il une autorisation ARTCI (loi n° 2013-450) ?
3. Vérifier les tarifs et la région sur le site du fournisseur.

Accès à la plateforme : comptes nominatifs, double authentification, secrets dans le gestionnaire de la plateforme. Interface du coach : authentification obligatoire avant toute mise en ligne.

## Estimation des coûts (mensuels, au 2026-12-10)
Ordre de grandeur, **pas un devis** : tarifs de sources tierces (sauf Claude), à confirmer chez chaque fournisseur.
Démonstrateur : aucun hébergement ; quelques dollars d'essais d'API si la vraie voix est branchée.

### Hypothèses d'usage, par commerçante et par mois
150 opérations (5 par jour) ; par opération : 18 s d'audio reçu, 2 réponses vocales (300 caractères au total), 2 appels au LLM (1 500 jetons en entrée et 150 en sortie chacun).

| Poste | Tarif retenu | Coût par commerçante |
|---|---|---|
| Transcription (STT) | 0,006 $ par minute (référence OpenAI) | 0,27 $ |
| Synthèse vocale (TTS) | 15 $ par million de caractères (référence OpenAI) | 0,68 $ |
| Extraction (LLM) | Claude Haiku 5.5 : 0,10 $ / 0,50 $ par million de jetons | 0,07 $ |
| WhatsApp, 300 réponses | 0 $ à 0,004 $ par message (zone « reste de l'Afrique ») | 0 $ à 1,20 $ |
| **Total variable** | | **1,00 $ à 2,20 $** |

Les fournisseurs de voix ne sont **pas choisis** : ces tarifs servent de référence, et certains modèles audio d'OpenAI sont annoncés en fin de vie début 2027.
Les sources se contredisent sur la facturation des réponses WhatsApp depuis octobre 2026, et le tarif propre à la Côte d'Ivoire n'est pas confirmé.

### Total par palier

| | 15 commerçantes (pilote) | 100 | 1 000 |
|---|---|---|---|
| Hébergement et stockage | 22 à 27 € | environ 45 € | environ 150 € |
| Voix, IA, WhatsApp | 15 à 33 $ | 100 à 220 $ | 1 000 à 2 200 $ |
| **Total approximatif** | **35 à 60 €** | **140 à 250 €** | **1 100 à 2 200 €** |
| En FCFA | 23 000 à 39 000 | 92 000 à 164 000 | 720 000 à 1 440 000 |

Pilote : conteneur 512 Mo (14,40 €) + PostgreSQL d'entrée (7,20 €). Paliers 100 et 1 000 : hébergement estimé, non chiffré chez le fournisseur.
Conversions : 1 € = 655,957 FCFA ; 1 € ≈ 1,10 $ (hypothèse).

**Non compris :** taxes, numéro de téléphone, temps de développement et d'exploitation, relecture humaine et coach, conseil juridique et démarches ARTCI, forfaits internet des commerçantes.

**Leviers :** pré-enregistrer les phrases fixes (réduit la synthèse vocale), regrouper les réponses en un seul message, plafonner l'usage par personne.

## Options écartées

| Option | Raison |
|---|---|
| TypeScript de bout en bout | Préférence du technique pour Go (sobriété, déploiement simple) |
| Python pour tout | Plus gourmand ; gardé en renfort pour l'IA |
| Rust | Plus exigeant à relire et déboguer, gain invisible quand l'application attend des API |
| Low-code | Tests et revue difficiles |

## Conséquences
**Positives :** faible consommation, déploiement simple, erreurs détectées à la compilation, fournisseurs remplaçables.
**Négatives :** deux langages (trois avec Python) ; `regles-projet.md` est écrit pour TypeScript et **reste à adapter à Go** ; écosystème vocal moins riche en Go.

## Validation
Lead : ___ le ___

## Sources (consultées le 2026-12-10)
- <https://scalingo.com/databases/postgresql>
- <https://www.whtop.com/plans/scalingo.com/150343>
- <https://render.com/pricing>
- <https://europeanstack.com/software/scalingo>
- <https://www.flowcall.co/blog/whatsapp-business-api-pricing>
- <https://costgoat.com/pricing/openai-transcription>
- <https://www.cartesia.ai/learn/openai-whisper-api-pricing>
- Claude : table des tarifs Anthropic (relevé du 2026-11-03)
