# language: fr
Fonctionnalité: Voir ce qui marche et ne marche pas dans les appels à l'IA
  Pour corriger vite un modèle lent ou en panne
  En tant qu'administrateur du back-office
  Je veux voir l'activité de chaque appel à l'IA, sans jamais lire ce que les commerçantes ont dit

  # Choix de conception (FR-044, FR-031, NFR-005, NFR-006) :
  # - Une trace par appel à un modèle, pas par conversation : on mesure les fournisseurs, pas les personnes.
  # - Métadonnées seulement : heure, action, fournisseur, modèle, rang dans la liste, durée, résultat, et l'intention lue pour une compréhension.
  #   Jamais de phrase, de réponse du modèle, d'identifiant de commerçante ni de clé (le type l'interdit).
  # - Résultat : ok, failed (injoignable ou statut d'erreur), timeout (délai dépassé), bad_format (réponse illisible),
  #   canceled (la commerçante a quitté : ce n'est pas une panne du modèle).
  # - Un « relais » est un appel réussi au rang 2 ou plus : le premier de la liste a échoué avant lui.
  # - Pas de tableau de chiffres par modèle (retiré le 21/12) : la grille filtrable suffit.
  # - Écriture hors du chemin de la conversation : une panne du journal d'activité ne gêne jamais la commerçante.
  # - Conservation 30 jours, puis purge.
  # - Pas de texte de debug : un éventuel mode « phrase gardée » demanderait l'accord du Lead.

  Contexte:
    Étant donné que l'administrateur est connecté au back-office

  Scénario: Un appel réussi laisse une trace sans texte
    Quand la compréhension lit une phrase avec le modèle de rang 1 en 1 200 ms
    Alors l'activité montre une ligne « compréhension », ce modèle, le rang 1, 1 200 ms et le résultat « réussi »
    Et aucune colonne ne contient la phrase ni son résultat

  Scénario: Un test lancé depuis le back-office laisse aussi sa trace
    Quand l'administrateur teste un modèle et que le test échoue
    Alors les logs montrent une ligne « Test d'un modèle » avec le résultat exact (échec, délai dépassé, réponse illisible)

  Scénario: Un échec suivi d'un relais montre les deux appels
    Étant donné que le modèle de rang 1 est injoignable
    Quand la compréhension lit une phrase
    Alors l'activité montre une ligne « échec » pour le rang 1
    Et une ligne « réussi » pour le rang 2
    Et la ligne du rang 2 est marquée « Relais »

  Scénario: Un délai dépassé est distingué d'une panne
    Quand un modèle ne répond pas dans le délai
    Alors la ligne porte le résultat « délai dépassé »

  Scénario: Une réponse illisible est signalée
    Quand un modèle répond hors format
    Alors la ligne porte le résultat « réponse illisible »

  Scénario: Filtrer pour trouver un problème
    Étant donné des appels réussis et échoués sur plusieurs actions
    Quand l'administrateur filtre sur l'action « conversation » et le résultat « échec »
    Alors seules les lignes correspondantes sont montrées

  Scénario: Le journal d'activité n'est jamais lisible sans connexion
    Quand quelqu'un demande l'activité sans session valide
    Alors la réponse est « non autorisé »

  Scénario: Une panne du journal ne gêne pas la conversation
    Étant donné que le stockage de l'activité échoue
    Quand une commerçante parle
    Alors elle reçoit sa réponse normalement

  Scénario: Vider les logs après confirmation
    Étant donné des appels enregistrés
    Quand l'administrateur choisit « Vider les logs » et confirme
    Alors tous les appels disparaissent de l'écran
    Et le journal des modifications garde « Logs vidés » avec le nom de l'administrateur

  Scénario: Annuler le vidage ne supprime rien
    Quand l'administrateur choisit « Vider les logs » puis annule
    Alors tous les appels sont encore là

  Scénario: Le journal des modifications ne se vide jamais
    Alors aucun bouton ni aucune adresse ne permet de supprimer le journal des modifications

  Scénario: Les vieilles traces sont purgées
    Étant donné une trace de plus de 30 jours
    Quand la purge passe
    Alors cette trace disparaît et les récentes restent
