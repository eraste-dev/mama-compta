# language: fr
# D6 (décidée le 11/12, à valider par le Lead et le juridique) : le coach est rattaché à une commerçante par une
# référence pseudonyme, avec l'accord de celle-ci ; il lit tout le journal des commerçantes qu'il suit ;
# chaque lecture est tracée. Exigences : FR-020, FR-021, FR-023 (relance manuelle), NFR-005, NFR-006, NFR-007, NFR-010.
# Repli si le juridique refuse : activité sans montants (les scénarios « Lecture » sont alors à réduire). Données fictives (@synthetic).
#
# POINT À ARBITRER : le scénario existant « Correction par un coach tracée » (resultat_et_consentement.feature)
# écrit la correction sans confirmation de l'utilisateur. Cela contredit FR-007 et la règle « aucune écriture sans
# confirmation ». Ce fichier suppose qu'une correction du coach est une PROPOSITION que l'utilisateur confirme.
Fonctionnalité: Suivi par un coach
  Le coach accompagne les commerçants qu'il suit. Il ne voit que ceux qui l'ont accepté,
  et chacun de ses accès est tracé.

  # ---- Rattachement et accord

  @FR-020 @NFR-007 @synthetic
  Scénario: Le coach inscrit un commerçant avec une référence pseudonyme
    Quand un coach authentifié inscrit un nouveau commerçant
    Alors le commerçant reçoit une référence interne
    Et aucune vue du coach n'affiche son nom ni son numéro de téléphone

  @FR-020 @FR-018 @synthetic
  Scénario: L'accord au suivi est demandé à la voix, séparément du consentement au service
    Étant donné un commerçant en inscription, rattaché à un coach
    Quand le consentement au service est recueilli
    Alors le système demande ensuite "Votre coach pourra lire vos ventes pour vous aider. Êtes-vous d'accord ?" en citant son prénom
    Et sa réponse est enregistrée avec la date et la version du texte lu

  @FR-020 @FR-018 @synthetic
  Scénario: Sans accord, le coach ne voit rien
    Étant donné un commerçant qui a refusé le suivi par un coach
    Alors il peut utiliser le service normalement
    Et son coach ne voit ni son journal, ni son activité
    Mais son coach sait qu'il n'a pas donné son accord

  @FR-020 @FR-018 @synthetic
  Scénario: Retirer son accord par la voix
    Étant donné un commerçant suivi par un coach
    Quand il dit "je ne veux plus que mon coach voie mes ventes"
    Alors le système demande confirmation
    Et après "oui", l'accès du coach est coupé immédiatement
    Et les lectures déjà faites restent dans le journal des accès

  @FR-020 @FR-018 @synthetic
  Scénario: Un changement de coach demande un nouvel accord
    Étant donné un commerçant suivi par un premier coach
    Quand il est rattaché à un second coach
    Alors le second coach ne voit rien tant que le commerçant n'a pas donné son accord
    Et le premier coach perd son accès au moment du changement

  @FR-020 @synthetic
  Scénario: Le commerçant peut savoir qui le suit
    Étant donné un commerçant suivi par un coach
    Quand il demande "qui voit mon journal ?"
    Alors le système cite le prénom de son coach
    Et rappelle qu'il peut retirer son accord quand il veut

  # ---- Ce que voit le coach

  @FR-020 @NFR-005 @synthetic
  Scénario: Le coach ne voit que les commerçants qui l'ont accepté
    Étant donné un coach qui suit deux commerçants avec accord et un troisième sans accord
    Quand il ouvre sa liste
    Alors la liste contient les deux premiers
    Et le troisième n'y figure pas

  @FR-020 @NFR-005 @synthetic
  Scénario: Un coach ne peut pas lire le journal d'un commerçant suivi par un autre
    Étant donné un commerçant suivi par un autre coach
    Quand le coach demande son journal
    Alors la réponse est « introuvable »
    Et elle ne révèle pas que ce commerçant existe

  @FR-020 @NFR-005
  Scénario: Sans authentification, aucun accès
    Quand quelqu'un demande la liste ou le journal sans être connecté
    Alors l'accès est refusé
    Et aucune donnée n'est renvoyée

  @FR-020 @NFR-010 @synthetic
  Scénario: Chaque lecture du journal est tracée
    Quand un coach ouvre le journal d'un commerçant qu'il suit
    Alors une ligne est ajoutée au journal des accès avec le coach, la référence du commerçant et l'heure
    Et cette ligne ne contient aucun montant ni aucun nom de client

  @FR-020 @FR-034 @NFR-006 @synthetic
  Scénario: Les noms de clients sont masqués par défaut
    Étant donné une vente à crédit pour "Mariam"
    Quand le coach ouvre le journal
    Alors il voit "M." à la place du nom
    Quand il demande à voir le nom
    Alors le nom s'affiche et cette demande est tracée

  @FR-020 @NFR-010
  Scénario: Le coach ne modifie jamais une écriture en place
    Quand un coach cherche à changer le montant d'une écriture confirmée
    Alors la modification directe est refusée
    Et seule une proposition de correction est possible

  @FR-020 @FR-016 @NFR-006
  Scénario: La file de revue du texte reste sans identité
    Étant donné un vocal douteux envoyé à la file de revue
    Quand le coach ouvre la file de revue
    Alors il voit le texte entendu sans référence ni identité du commerçant
    # Le rattachement ne change pas ce comportement de revue_humaine.feature.

  # ---- Corriger : proposition, puis confirmation (FR-007, FR-021)

  @FR-021 @FR-007 @NFR-010 @synthetic
  Scénario: Le coach propose une correction, le commerçant la confirme
    Étant donné une vente confirmée de 57000 FCFA
    Quand le coach propose de la corriger à 75000 FCFA
    Alors rien ne change dans le journal
    Et le commerçant reçoit "Votre coach propose de corriger la vente de 57 000 à 75 000 francs. C'est bien ça ?"
    Quand il répond "oui"
    Alors le journal ajoute la nouvelle écriture et l'annulation de l'ancienne
    Et l'historique garde l'ancienne valeur, la nouvelle, l'auteur "coach" et l'heure de la confirmation

  @FR-021 @FR-007 @synthetic
  Scénario: Le commerçant refuse la correction
    Étant donné une proposition de correction du coach en attente
    Quand le commerçant répond "non"
    Alors le journal ne change pas
    Et le coach voit que la proposition a été refusée

  @FR-021 @FR-007 @synthetic
  Scénario: Une correction non confirmée expire
    Étant donné une proposition de correction du coach en attente depuis plus que le délai de confirmation
    Quand le commerçant répond "oui"
    Alors le système demande de redire la correction ou de la faire reproposer
    Et le journal ne change pas

  @FR-021 @FR-007 @FR-016
  Scénario: Un coach ne confirme jamais à la place du commerçant
    Quand un coach cherche à confirmer une écriture ou une correction
    Alors la confirmation est refusée
    Et seule la réponse du commerçant lui-même peut confirmer

  # ---- Suivi et contact hebdomadaire

  @FR-020 @FR-024 @synthetic
  Scénario: La liste de suivi n'affiche aucun montant
    Quand le coach ouvre sa liste de commerçants
    Alors chaque ligne montre les jours avec une écriture sur 14 jours, la date du dernier échange et le nombre de vocaux en erreur
    Mais aucun montant ni aucun nom de client n'apparaît dans la liste
    # Les montants se lisent dans le journal détaillé, qui est tracé.

  @FR-023 @FR-020 @synthetic
  Scénario: Les commerçants silencieux ressortent pour une relance manuelle
    Étant donné un commerçant sans écriture depuis 3 jours
    Quand le coach ouvre sa liste
    Alors ce commerçant est signalé "à relancer"
    Et aucun message automatique n'a été envoyé

  @FR-020 @synthetic
  Scénario: Un contact hebdomadaire est enregistré
    Quand le coach note un contact avec un commerçant, avec la date et le type (appel, visite, message)
    Alors le contact est ajouté à son suivi
    Et aucun texte libre n'est conservé
    # Le pilote exige au moins un contact par semaine et par commerçant (perimetre-mvp.md §8.2).

  @FR-020 @synthetic
  Scénario: Les contacts manquants sont visibles
    Étant donné un commerçant sans contact depuis 8 jours
    Quand le coach ouvre sa liste
    Alors ce commerçant est signalé "contact en retard"

  @FR-020 @FR-035 @synthetic
  Scénario: Le coach est prévenu d'un blocage du code d'accès
    Étant donné un commerçant dont l'accès est bloqué après trois mauvais codes
    Quand le coach ouvre sa liste
    Alors une alerte indique qu'un blocage a eu lieu, avec sa date
    Et elle ne contient ni code ni contenu du bilan

  @FR-035 @FR-021 @NFR-010 @synthetic
  Scénario: Réinitialiser un code oublié demande de vérifier l'identité
    Étant donné un commerçant qui a oublié son code d'accès
    Quand le coach demande la réinitialisation sans avoir confirmé l'identité
    Alors la demande est refusée
    Quand il confirme avoir vérifié l'identité du commerçant
    Alors le code est retiré et le commerçant est invité à en choisir un nouveau
    Et le journal d'audit conserve qui l'a fait et quand, sans aucun code
    Et le commerçant est prévenu par message qu'une réinitialisation a eu lieu

  # ---- Départ, effacement

  @FR-020 @NFR-005 @synthetic
  Scénario: Un coach qui quitte le projet perd tout accès
    Quand le compte d'un coach est désactivé
    Alors il n'a plus accès à aucun journal
    Et ses commerçants apparaissent comme "sans coach" jusqu'à un nouveau rattachement avec accord

  @FR-019 @FR-020 @NFR-010 @synthetic
  Scénario: L'effacement des données retire aussi le rattachement
    Étant donné un commerçant suivi par un coach
    Quand il demande l'effacement de ses données et confirme
    Alors son rattachement, ses écritures et son profil sont supprimés
    Et le coach ne le voit plus dans sa liste
    Et le journal des accès garde une trace sans référence permettant de le retrouver
    # À valider avec le juridique : durée de conservation de la trace des accès.
