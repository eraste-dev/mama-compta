# ADR-008 — Le modèle décode la demande, le code exécute : fonctions, garde-fous et base d'aide

> **Statut : proposé le 18/12 ; vos réponses du 18/12 sont intégrées (section « Décisions du 18/12 »). À valider par le Lead.** Écrit à partir de vos notes (collées dans la conversation). Il prolonge l'ADR-007 : celui-ci fait comprendre *une écriture* ; celui-ci fait comprendre *toute demande* et choisit entre agir et répondre.

## Décisions du 18/12 (vos réponses)
1. **Harness** : le mot est conservé tel quel : le cadre autour du modèle (garde-fous, contrôles, secours, mesure).
2. **Questions générales : pas de limite de sujet.** Le modèle répond à tout (cuisine, santé, politique…). Restent les invariants de la section « Garde-fous » (rien ne s'écrit sans « oui », aucun calcul par le modèle). **L'interdiction de conseiller un placement ou un crédit est levée (vous, le 18/12)** : elle figurait dans le périmètre du MVP, qu'il faut donc corriger avec le Lead (`perimetre-mvp.md`, ligne « Pas de conseil en investissement ou en crédit »).
3. **Base d'aide (RAG) : oui.** Je l'ai comprise comme « maintenant » (votre « oui » répond à « tout de suite, ou après le catalogue en consigne ? ») : dites-le moi si c'était l'inverse. Elle fonctionne en local (voir 4).
4. **Questions générales : modèle local seulement, jamais un fournisseur en ligne.** Conséquence : un rôle `chat` séparé dans `ai.yaml`, verrouillé sur un fournisseur local. Le rôle de compréhension des écritures peut, lui, être essayé avec un modèle en ligne pour le banc (phrases fictives). Les vecteurs de la base d'aide sont calculés par un modèle local aussi.
5. **La voix vient après.** On valide d'abord que tout marche **par le texte, avec le même déroulement** ; la voix sera une **étape supplémentaire** (transformer l'audio en langage naturel pour le modèle). Pas aujourd'hui. Les actions hors comptabilité par la voix (« exporte mon mois », « renomme cette conversation ») sont donc reportées avec elle.

## Votre idée, remise dans l'ordre
Vos notes numérotaient 1, 2, 2.1, 4, 4.1, 3 ; je les ai remises dans l'ordre de lecture.

1. **Demande** : la commerçante écrit ou parle (la voix est d'abord transcrite).
2. **Analyse** : le modèle lit la demande, avec des garde-fous, et décide : *agir* (une fonction du catalogue), *répondre* (une réponse), ou *demander une précision*.
3. **Exécution** : une action passe par le code (qui contrôle, calcule, demande confirmation) ; une réponse peut s'appuyer sur une base d'aide.
4. **Sortie** : un message (texte et voix), parfois une carte, un écran ou un fichier.

Les fonctions possibles sont celles de `03-specs/catalogue-des-fonctions.md` : comptabilité, harness, compte et données, administration, conversation générale.

## Décision proposée

### 1. Un registre de fonctions : le modèle choisit, le code exécute
- Chaque fonction du catalogue a un nom, ses paramètres et un contrôle (par exemple `noter_vente(montant_texte, produit, credit, personne, quantité)`).
- Le modèle rend une **décision** : `action` (nom + paramètres), `reponse` (texte) ou `precision` (la question à poser). C'est l'extension naturelle de la fiche de l'ADR-007 (`intent`, `amount_text`…).
- **Liste fermée** : une action absente du registre est refusée par le code. Le modèle ne peut rien faire d'autre que ce qui est listé.
- Les règles actuelles ne changent pas : le code relit le montant et calcule, toute écriture attend le « oui » (FR-007), le modèle ne calcule jamais.

### 2. Des garde-fous à deux niveaux (utiles, pas étouffants)
Vous voulez que l'application reste utile pour des questions générales : les garde-fous séparent donc ce qui est **toujours interdit** de ce qui est **souple**.

| Niveau | Règle | Appliquée par |
|---|---|---|
| **Toujours** | aucune écriture sans « oui » ; aucun calcul par le modèle ; une consigne donnée au système est refusée sans passer par le modèle | le code |
| **Toujours** | questions générales et aide : modèle **local uniquement** ; aucune donnée du journal envoyée hors de la machine sans accord (NFR-007) | le code (rôle `chat` verrouillé) |
| **Souple** | question générale, **sans limite de sujet** : réponse courte et simple, par le modèle local | le modèle |
| **Souple** | question sur ses chiffres : la réponse vient des fonctions (le modèle ne lit pas le journal pour répondre de mémoire) | le code |

### 3. Base d'aide (RAG) : décidée le 18/12, et jamais pour les chiffres
- **Ce que la base contiendrait :** la description des fonctions (« comment j'annule ? »), des définitions simples (marge, crédit, bilan), la politique de données. Jamais de donnée d'une commerçante.
- **Avis conservé :** pour le catalogue seul (quelques pages), le mettre directement dans la consigne du modèle suffirait. Vous avez décidé de faire la base d'aide : elle servira surtout aux questions générales sur l'application, aux définitions et plus tard à plusieurs langues. On part donc d'un petit index simple, avec un modèle de vecteurs local, et on garde le même fichier de référence (une seule source de vérité).
- **À prévoir dès maintenant :** écrire le catalogue en données structurées (nom, description, exemples), pour qu'il serve à la fois à la documentation, à la consigne du modèle et plus tard à la base d'aide.

## Ce que ça change pour le code
| Existant | Évolution |
|---|---|
| `understanding.Interpretation` (fiche d'écriture) | devient une `Decision` : `action` + paramètres, `reponse` ou `precision` |
| `conversation` (règles et modèle d'abord) | un **registre** de fonctions ; la même relecture et la même confirmation |
| Prompt `interpret.v2.txt` | prompt v3 généré en partie depuis le catalogue ; exemples d'actions et de questions générales |
| Banc `compr-bench` | nouveaux groupes : question générale, aide, hors périmètre, tentative de détournement |

## Conséquences
- **Positives :** une seule liste de fonctions ; ajouter une fonction (rapport, export) = l'inscrire au catalogue et au registre ; le modèle reste un moteur interchangeable ; les garde-fous sont écrits, donc testables.
- **Négatives :** un message général coûte un appel au modèle (coût variable NFR-013, délai) ; une réponse générale d'un modèle peut être fausse : à signaler dans l'interface (« réponse générale, non comptable »).
- **Risque à surveiller :** une question générale peut contenir un nom ou un chiffre. Avec un fournisseur en ligne, ces phrases quittent la machine ; il faut l'accord prévu par NFR-007 avant toute vraie commerçante.

## Plan, étape par étape (chaque étape se termine par un constat de votre côté)
| # | Ce que vous obtenez | Comment vous le vérifiez | Validé ? |
|---|---|---|---|
| 1 | **Le catalogue validé** (`catalogue-des-fonctions.md`) : la liste officielle des fonctions et leur état | Vous le relisez, vous barrez ou ajoutez des fonctions | ☐ |
| 2 | **Les scénarios en français** pour la conversation générale et l'aide, avec ce qui est toujours refusé | Vous relisez : « oui c'est ça » ou « plutôt ça » | ☐ |
| 3 | **Le registre de fonctions** : les actions actuelles passent par lui, rien ne change pour vous | Le banc donne la même note qu'avant (62/67 ou mieux) | ☐ |
| 3 bis | **Le back-office configure les fournisseurs** : créer, modifier, tester, puis composer la liste de chaque action (FR-042, FR-043) | Vous créez un fournisseur, vous le testez, vous le mettez en premier pour une action, et le message suivant est lu par lui, sans redémarrage | ☐ |
| 4 | **Les questions générales et la base d'aide (RAG local)** : vous posez « c'est quoi une marge ? » ou une question hors compta, sur le texte | Vous essayez 10 questions dans l'interface ; aucune écriture sans « oui » ; rien ne sort de la machine | ☐ |
| 5 | **Rapport, observations, export** (FR-040, 041, 022) comme nouvelles fonctions du registre | Vous demandez « mon rapport du mois » et vous téléchargez le CSV | ☐ |
| 6 | **La voix** : transformer l'audio en langage naturel pour le modèle, même déroulement que le texte ; actions hors compta par la voix | Vous dites des phrases au micro et le résultat est celui du texte | ☐ (plus tard) |

## Décisions complémentaires (18/12)
- **Placement et crédit : interdiction levée** (voir 2). Risque à garder en tête : un conseil de placement ou de crédit donné à une commerçante peu lettrée, par un modèle de 4 milliards de paramètres, peut être faux et coûteux pour elle ; certaines activités de conseil financier sont réglementées. À faire relire par le Lead.
- **Pas de mention « réponse générale »** : le chat reste naturel.
- **Modèle du chat : le modèle local déjà installé (`qwen3.5:4b`)**, remplaçable depuis le back-office (FR-042/043). **Modèle de vecteurs : accord donné pour le télécharger** ; je choisirai un modèle qui comprend bien le français et je vous dirai sa taille avant le téléchargement.
- **Back-office** : la configuration des fournisseurs et leur composition par action deviennent des exigences (FR-042, FR-043, `03-specs/features/administration_adaptateurs.feature`). Elles s'ajoutent au plan (étape 3 bis ci-dessous).

## Points restant à trancher
1. **RAG « maintenant » ou « après » ?** J'ai retenu « maintenant ». À corriger si c'était l'inverse.
2. **Liste par action** : « le premier est utilisé, les suivants sont le secours » (ma proposition), ou bien « on choisit un seul fournisseur actif parmi une liste » ?

## Traçabilité
FR-003, FR-007, FR-022, FR-040, FR-041 · NFR-003, NFR-005, NFR-007, NFR-013 · ADR-007 · règles 3, 4, 6, 8 ter du projet.
