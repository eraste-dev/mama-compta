# Directives du Lead : questionnaire

> **En pause (15/11/2026) :** les questions de détail (ton, vocabulaire, phrases) seront tranchées au fil des tests, pas avant. Priorité actuelle : clarifier les features et le périmètre (`features-perimetre.md`), puis définir les sprints. Les réponses déjà données restent valables.
> **À remplir par le Lead. Réponses attendues au plus tard le 18/11/2026.**
> Chaque question propose une **option par défaut** (marquée ⭐). Écrire « OK » suffit pour l'accepter ; sinon, corrigez ou complétez sous « Réponse ». Ces réponses décident du design des premières vues : plus tôt elles arrivent, plus il reste de temps de développement.

---

## A. Ton et manière de parler

**A1. Tutoiement ou vouvoiement ?**
⭐ Vouvoiement respectueux (« Vous avez vendu… »), chaleureux, sans formules administratives.
Réponse : **Vouvoiement.**

**A2. Comment le système appelle-t-il la commerçante ?**
⭐ Par son prénom, précédé de « Maman » si le Lead le souhaite (« Maman Awa »). À préciser : appellation à utiliser, ou à proscrire.
Réponse : **Par son nom** (pas de « Maman » ajouté).

**A3. Quelle voix pour les réponses ?**
⭐ Voix de femme, lente, calme, accent français neutre. À préciser : accent ivoirien souhaité ou non, si le service de synthèse le permet.
Réponse : **Voix paramétrables** : on pourra activer ou désactiver les options voulues (pas de choix figé).

**A4. Longueur des phrases.**
⭐ Une idée par phrase, 15 secondes maximum par message (NFR-008), pas de chiffre répété plus d'une fois.
Réponse : **Longueur normale, facile à comprendre** (pas de limite stricte fixée).

**A5. Le système doit-il féliciter, encourager ?**
⭐ Oui, sobrement (« C'est noté. »). Pas d'enthousiasme appuyé, pas de leçon.
Réponse : **Non**, mais à revoir selon les résultats des tests.

---

## B. Vocabulaire

**B1. Mots et expressions que les commerçantes emploient vraiment** pour : vendre, acheter un stock, dépenser, « j'ai gagné », « j'ai perdu », crédit, tontine, remise, retour de marchandise.
(Liste libre, avec nouchi si possible. C'est la matière première du jeu de données de test.)
Réponse :

**B2. Façons de dire un montant** que vous entendez sur le terrain. Exemples déjà prévus : « 75 000 », « soixante-quinze mille », « 75 mille », « 75 » seul. D'autres ?
(Par exemple : « 5 francs » pour 5 000, « un billet », « deux pièces », « mille cinq cents ».)
Réponse : **« 75 000 » et « soixante-quinze mille »** pour le moment. Les autres formes (« 75 mille », « 75 » seul, etc.) sont traitées comme cas difficiles de test, hors liste validée.

**B3. Mots à éviter** (trop techniques, mal compris, ou mal perçus) : « bénéfice », « résultat », « épargne », « comptabilité », « charges »…
⭐ Remplacer par des mots du quotidien : « ce que vous avez gagné », « ce qu'il vous reste », « ce que vous pouvez mettre de côté ». Dites quels mots employer.
Réponse : **Pas de liste définie pour l'instant.** Le Lead signalera les mots à retirer au fil des tests ; en attendant, l'IA applique la règle par défaut (mots du quotidien) et signale ses choix à la validation.

**B4. Unité monétaire dite à voix haute.**
⭐ « francs » (« soixante-quinze mille francs »), jamais « FCFA » ni « XOF ».
Réponse :

---

## C. Parcours prioritaires

**C1. Classez par priorité** ce que la commerçante fait en premier (1 = le plus important). Le démonstrateur couvre au moins les 4 premiers.

| Parcours | Rang |
|---|---|
| Dire une vente | |
| Dire un achat de marchandise ou une dépense | |
| Corriger une erreur (« non, c'est 57 000 ») | |
| Demander « j'ai gagné combien ? » (jour, semaine) | |
| Bilan du mois (gain estimé, épargne possible) | |
| Première utilisation et consentement | |
| Demander la suppression de ses données | |

**C2. Le parcours « star » de la démo finale.**
Quelle scène doit impressionner le jury ? ⭐ Une commerçante dit une vente en nouchi, le système relit, elle corrige un montant, puis demande son gain de la journée et reçoit la réponse en voix.
Réponse :

**C3. Dépenses personnelles mélangées au commerce** (transport, repas, tontine).
⭐ Le système demande « C'est pour le commerce ou pour la maison ? » à chaque fois que le doute existe. À trancher : poser la question ou ranger par défaut ?
Réponse :

**C4. Ventes à crédit, retours, remises.**
⭐ Hors périmètre de démonstration, sauf si vous jugez qu'ils sont indispensables au récit du jury. Les voulez-vous dans la démo ?
Réponse :

---

## D. Confirmation, erreurs et silences

**D1. Que fait le système quand il n'est pas sûr du montant ?**
⭐ Il pose une seule question courte (« 75 mille ou 75 francs ? ») et n'écrit rien tant qu'elle n'a pas répondu.
Réponse :

**D2. Que fait le système quand il ne comprend pas du tout ?**
⭐ Il dit qu'une personne va vérifier, n'écrit rien, et le message apparaît dans la file du coach.
Réponse :

**D3. Délai d'attente de la confirmation.**
Si la commerçante ne répond pas « oui » ou « non » : combien de temps avant que l'écriture soit abandonnée ? ⭐ Fin de journée, avec un rappel unique au bout d'un temps à fixer. Qu'en pensez-vous ?
Réponse :

**D4. Que dit-on quand il n'y a rien de noté ?**
⭐ « Je n'ai rien noté aujourd'hui », sans aucun montant (formulation prudente, NFR-015).
Réponse :

---

## E. Limites et garde-fous

**E1. Ce que le système ne doit jamais dire ou faire.**
⭐ Pas de conseil de crédit ou d'investissement, pas de promesse de prêt, pas de jugement sur les dépenses, pas de montant inventé ou arrondi sans le dire.
À compléter :
Réponse :

**E2. Mot à employer pour annoncer un chiffre calculé.**
⭐ « environ 25 000 francs » (jamais un chiffre faussement précis).
Réponse :

**E3. Texte du consentement oral.**
Le texte lu à la commerçante avant toute saisie : qui nous sommes, ce que nous gardons (voix, montants), combien de temps, comment demander la suppression, qui peut voir ses données.
⭐ Je rédige un premier texte de moins de 30 secondes pour votre relecture. Autre souhait ?
Réponse :

**E4. Que fait le système en cas de refus ou de silence au consentement ?**
⭐ Rien n'est conservé, le coach est informé (déjà prévu dans la spécification).
Réponse :

---

## F. Coach et tableau de suivi

**F1. Ce que le coach doit voir d'un coup d'œil** sur l'écran de suivi.
⭐ Pour chaque commerçante : date du dernier échange, nombre de saisies de la semaine, vocaux en erreur à traiter.
Autre information utile ? À éviter ?
Réponse :

**F2. Le coach peut-il corriger une écriture ?**
⭐ Oui, toujours avec trace : qui, quand, ancienne et nouvelle valeur (FR-021).
Réponse :

---

## G. Données et réalisme de la démonstration

**G1. Profils de commerces à simuler.**
⭐ Vivriers, poisson, tissu, restauration de rue. À ajouter, retirer ?
Réponse :

**G2. Prénoms fictifs et contexte** (marché, quartier) à utiliser dans la démo.
⭐ Prénoms inventés, aucun nom de personne réelle.
Réponse :

**G3. Qui valide le réalisme des données de test, et quand ?**
⭐ Vous, par un échantillon de 20 phrases avant la fin de la première semaine.
Réponse :

---

## H. Questions encore ouvertes sur le projet

**H1. Qui est le « technique » ?** (bloquant avant le 18/11)
Réponse :

**H2. Livrable mi-décembre.** Confirmez-vous un démonstrateur local avec dossier et démo, sans pilote réel ?
Réponse :

**H3. WhatsApp.** Lancer malgré tout la demande d'approbation Meta pour la phase 2 ?
Réponse :

**H4. Date du challenge** (janvier 2027, jour exact) et format de la démo (durée, public, salle).
Réponse :

---

*Une fois rempli, ce document devient la source des directives : il alimente le catalogue de phrases, les parcours et le jeu de données de test.*
