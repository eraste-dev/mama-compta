# language: fr
# FR-035 (v0.3, à valider par le Lead). Décision D8 proposée : code à 4 chiffres dit à la voix, jamais conservé
# en clair (empreinte salée), 3 essais puis blocage temporaire. Données fictives (@synthetic).
#
# LIMITE À CONNAÎTRE (voir revue-existant-v0.3.md) : le vocal ou le message qui contient le code reste dans la
# discussion WhatsApp du téléphone, et quelqu'un qui tient le téléphone peut le réécouter. Ce code protège
# contre la curiosité (ouvrir la discussion et demander « le bilan »), pas contre une personne déterminée.
# Le blocage de la discussion par WhatsApp et les messages éphémères sont de meilleures protections ;
# le système les recommande à l'activation.
#
# Hypothèses à valider : accès débloqué 10 minutes ; blocage de 30 minutes après 3 échecs ; le code ne protège
# que ce qui se lit (bilans, résultats, journal, crédits), pas la saisie ; « effacement discret » (ambigu, voir fin).
Fonctionnalité: Code d'accès pour téléphone partagé
  Le code est facultatif et désactivé par défaut. Une fois activé, aucun montant n'est dit ni écrit
  avant que le bon code soit donné.

  Contexte:
    Étant donné un utilisateur enregistré avec un consentement actif

  # ---- Activer, changer, retirer

  @FR-035 @synthetic
  Scénario: Par défaut, aucun code n'est demandé
    Quand il demande "j'ai gagné combien aujourd'hui ?"
    Alors le système répond avec le résultat sans demander de code

  @FR-035 @FR-007 @synthetic
  Scénario: Activer le code en le disant deux fois
    Quand il dit "je veux un code secret"
    Alors le système explique qu'il faut dire quatre chiffres, à voix basse, loin des oreilles
    Quand il dit "quatre, sept, deux, neuf"
    Alors le système demande de le répéter, sans le relire à voix haute
    Quand il répète "quatre, sept, deux, neuf"
    Alors le code est activé
    Et le système répond "Votre code est enregistré" sans dire les chiffres

  @FR-035 @synthetic
  Scénario: Les deux fois ne sont pas identiques
    Étant donné qu'il a dit un premier code à l'activation
    Quand il dit un second code différent
    Alors le code n'est pas activé
    Et le système demande de recommencer

  @FR-035 @synthetic
  Plan du scénario: Un code trop simple est refusé
    Quand il choisit le code "<code>"
    Alors le système répond que ce code est trop facile à deviner
    Et il demande d'en choisir un autre

    Exemples:
      | code |
      | 0000 |
      | 1111 |
      | 1234 |
      | 4321 |

  @FR-035 @NFR-005 @synthetic
  Scénario: Le code n'est jamais gardé en clair
    Quand un code est activé
    Alors seule une empreinte salée du code est conservée
    Et le code n'apparaît ni dans les journaux techniques, ni dans le journal d'audit, ni dans les réponses déjà données

  @FR-035 @FR-016 @NFR-005
  Scénario: Un vocal de code n'entre jamais dans la file de revue humaine
    Étant donné que la transcription d'un vocal de code est douteuse
    Quand le message est traité
    Alors le système demande de répéter le code
    Et aucun texte de ce message n'est envoyé à la file de revue
    Et l'essai n'est pas compté comme un échec

  @FR-035 @synthetic
  Scénario: Changer de code demande l'ancien
    Étant donné un code activé
    Quand il dit "je veux changer mon code"
    Alors le système demande d'abord l'ancien code
    Et le nouveau code n'est demandé qu'après le bon ancien code

  @FR-035 @FR-007 @synthetic
  Scénario: Retirer le code demande le code et une confirmation
    Étant donné un code activé
    Quand il dit "je ne veux plus de code" et donne le bon code
    Alors le système demande "Voulez-vous vraiment enlever le code ?"
    Et après "oui", le code est retiré
    Mais après "non", le code reste actif

  # ---- Ce qui est protégé

  @FR-035 @FR-011 @synthetic
  Scénario: Un résultat demandé sans avoir donné le code
    Étant donné un code activé et des ventes confirmées de 65000 aujourd'hui
    Quand il demande "j'ai gagné combien aujourd'hui ?"
    Alors le système répond qu'il faut d'abord dire le code
    Et aucun montant n'est communiqué

  @FR-035 @FR-011 @FR-012 @FR-034 @synthetic
  Plan du scénario: Toutes les restitutions de montants sont protégées
    Étant donné un code activé et des écritures confirmées
    Quand il demande "<demande>"
    Alors le système demande le code et ne communique aucun montant

    Exemples:
      | demande                      |
      | j'ai gagné combien           |
      | faites-moi le bilan          |
      | faites-moi le bilan de ce soir |
      | combien on me doit           |
      | montrez-moi mes écritures    |

  @FR-035 @FR-009 @synthetic
  Scénario: Noter une vente ne demande pas le code
    Étant donné un code activé
    Quand il dit "j'ai vendu 3 sacs de riz à 75 000"
    Alors le système relit la vente et attend la confirmation
    Mais il ne demande pas le code
    # Hypothèse : on vient de dire ce montant, la relecture ne dévoile rien de plus.

  @FR-035 @synthetic
  Scénario: Le bon code ouvre l'accès pour une durée limitée
    Étant donné un code activé
    Quand il donne le bon code
    Alors le système répond "C'est bon" et donne ce qu'il avait demandé
    Et il peut demander un autre résultat dans les 10 minutes suivantes sans redire le code
    Mais après 10 minutes sans échange, le code est de nouveau demandé

  @FR-035 @synthetic
  Scénario: La conversation neuve referme l'accès
    Étant donné un accès ouvert avec le bon code
    Quand il commence une nouvelle conversation
    Alors le code est de nouveau demandé avant tout montant

  @FR-035 @FR-032
  Scénario: Le bilan du soir part sans montant quand un code existe
    Étant donné un code activé et l'heure du bilan du soir
    Quand le bilan du soir est envoyé
    Alors le message ne contient aucun montant
    Et il invite à dire son code pour écouter le bilan
    # Le détail est dans bilan_du_soir.feature.

  # ---- Mauvais codes, blocage, oubli

  @FR-035 @synthetic
  Scénario: Un mauvais code laisse réessayer
    Étant donné un code activé
    Quand il donne un mauvais code
    Alors le système répond "Ce n'est pas le bon code" et laisse réessayer
    Et aucun montant n'est communiqué

  @FR-035 @NFR-005 @synthetic
  Scénario: Trois mauvais codes bloquent la lecture 30 minutes
    Étant donné un code activé
    Quand il donne trois mauvais codes de suite
    Alors la lecture des montants est bloquée pendant 30 minutes
    Et le système répond que l'accès est bloqué un moment, sans dire combien de temps ni combien d'essais
    Mais il peut toujours noter une vente

  @FR-035 @NFR-005
  Scénario: Le bon code pendant le blocage ne le lève pas
    Étant donné un accès bloqué depuis 10 minutes
    Quand il donne le bon code
    Alors l'accès reste bloqué jusqu'à la fin des 30 minutes

  @FR-035 @NFR-005
  Scénario: Le blocage survit à un redémarrage du service
    Étant donné un accès bloqué
    Quand le service redémarre
    Alors l'accès est toujours bloqué
    # Suppose le profil conservé hors mémoire (décision D4).

  @FR-035 @FR-020 @synthetic
  Scénario: Le coach est prévenu d'un blocage sans rien savoir du contenu
    Étant donné un accès bloqué après trois mauvais codes
    Alors le coach reçoit une alerte qui indique seulement qu'un blocage a eu lieu, avec sa date
    Et l'alerte ne contient ni code, ni montant, ni écriture
    Mais le coach peut lire le journal de cette commerçante dans le cadre du suivi (D6), car le code protège le téléphone, pas le suivi
    Et il ne peut jamais lire le code
    # D6 décidée le 11/12 : rattachement avec accord de la commerçante, lecture de tout le journal, tracée.

  @FR-035 @FR-020 @FR-021 @NFR-010 @synthetic
  Scénario: Code oublié : réinitialisation par le coach, tracée
    Étant donné un code activé et oublié
    Quand son coach demande la réinitialisation après avoir vérifié son identité
    Alors le code est retiré et l'utilisateur est invité à en choisir un nouveau
    Et le journal d'audit conserve qui l'a fait et quand, sans aucun code
    Et le coach ne peut jamais lire le code

  # ---- Droits

  @FR-035 @FR-019 @synthetic
  Scénario: L'effacement des données retire aussi le code
    Étant donné un code activé
    Quand il demande l'effacement de ses données et confirme
    Alors l'empreinte du code est supprimée avec le reste

  @FR-035 @FR-019 @NFR-011 @synthetic
  Scénario: Effacement sans rien dévoiler dans la réponse
    Étant donné un code activé
    Quand il demande l'effacement de ses données
    Alors la question de confirmation ne mentionne aucun montant ni aucun nom
    Et le système rappelle qu'il ne peut pas supprimer les messages déjà présents sur le téléphone
    Et il lui conseille de supprimer lui-même la discussion
    # « Effacement discret » (FR-035) : la formulation est ambiguë, voir la note de revue-existant-v0.3.md.

  @FR-035 @synthetic
  Scénario: Conseil de protection à l'activation
    Quand le code vient d'être activé
    Alors le système conseille de supprimer le message contenant le code dans la discussion
    Et de verrouiller la discussion ou d'activer les messages éphémères dans WhatsApp
