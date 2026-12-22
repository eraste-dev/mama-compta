# language: fr
# FR-034 (v0.3, à valider par le Lead). Décision D1 du 11/12 : état de règlement, règlement = nouvelle ligne liée
# (journal en ajout seul), gain compté à l'encaissement ou au paiement. Prénoms et montants fictifs (@synthetic).
# Hypothèses à valider : nom de la personne facultatif ; un seul reste « à encaisser » par vente (pas d'échéancier).
Fonctionnalité: Vente et achat à crédit
  Ce qui n'est pas encore encaissé ou payé ne compte pas dans le gain, mais n'est jamais oublié :
  le bilan dit à part ce qui reste à encaisser ou à payer.

  Contexte:
    Étant donné un utilisateur enregistré avec un consentement actif

  # ---- Enregistrer un crédit

  @FR-034 @FR-006 @FR-007 @synthetic
  Scénario: Une vente à crédit est relue avec le mot « à crédit »
    Quand il dit "j'ai vendu 3 sacs de riz à crédit à Mariam, 45 000"
    Alors le système relit "Vente à crédit de 45 000 francs, pour Mariam. C'est bien ça ?"
    Et aucune écriture n'est ajoutée au journal avant le "oui"

  @FR-034 @FR-009 @synthetic
  Scénario: Confirmation d'une vente à crédit
    Étant donné une vente à crédit de 45000 FCFA pour "Mariam" en attente de confirmation
    Quand il répond "oui"
    Alors une écriture de vente est ajoutée avec l'état "à encaisser" et un reste de 45 000 francs
    Et le système répond "C'est noté. 45 000 francs restent à encaisser."

  @FR-034 @synthetic
  Plan du scénario: Les façons courantes de dire « à crédit » ne sont jamais ignorées
    Quand il dit "<phrase>"
    Alors l'écriture proposée est une vente à crédit de 20 000 francs

    Exemples:
      | phrase                                             |
      | j'ai vendu 20 000 à crédit                         |
      | j'ai vendu 20 000, elle me paiera demain           |
      | j'ai vendu 20 000, il paie plus tard               |
      | j'ai donné pour 20 000 de marchandise, c'est une dette |

  @FR-034 @FR-004 @synthetic
  Scénario: Le nom de la personne est demandé une seule fois
    Quand il dit "j'ai vendu 20 000 à crédit"
    Alors le système demande "À qui avez-vous vendu à crédit ?"
    Quand il répond "un client du marché"
    Alors le système relit "Vente à crédit de 20 000 francs, pour un client du marché. C'est bien ça ?"

  @FR-034 @synthetic
  Scénario: Un achat à crédit est une somme à payer
    Quand il dit "j'ai pris 40 000 de riz à crédit chez mon fournisseur"
    Alors le système relit "Achat à crédit de 40 000 francs, chez votre fournisseur. C'est bien ça ?"
    Et après "oui", l'écriture a l'état "à payer" avec un reste de 40 000 francs

  @FR-034 @FR-007
  Scénario: Un crédit non confirmé n'existe pas
    Étant donné une vente à crédit de 45000 FCFA en attente de confirmation
    Quand il répond "non"
    Alors le système répond qu'il n'a rien noté
    Et aucune écriture n'est ajoutée, ni reste à encaisser

  # ---- Effet sur le gain

  @FR-034 @FR-011 @synthetic
  Scénario: Une vente à crédit n'entre pas dans le gain
    Étant donné des ventes encaissées de 50000, des achats payés de 20000 et une vente à crédit de 45000 aujourd'hui
    Quand il demande "j'ai gagné combien aujourd'hui ?"
    Alors le système répond "environ 30 000 francs"
    Et il ajoute que 45 000 francs restent à encaisser

  @FR-034 @FR-011 @synthetic
  Scénario: Un achat à crédit n'entre pas dans les dépenses tant qu'il n'est pas payé
    Étant donné des ventes encaissées de 50000 et un achat à crédit de 40000 aujourd'hui
    Quand il demande son résultat du jour
    Alors le système répond "environ 50 000 francs"
    Et il ajoute que 40 000 francs restent à payer

  @FR-034 @NFR-015 @synthetic
  Scénario: Les restes sont dits sans conseil ni reproche
    Étant donné une vente à crédit de 45000 FCFA à encaisser depuis 30 jours
    Quand il demande son résultat
    Alors le système rappelle le montant restant sans jugement et sans conseil de relance

  # ---- Régler un crédit

  @FR-034 @FR-006 @FR-007 @synthetic
  Scénario: Encaissement total
    Étant donné une vente à crédit de 45000 FCFA pour "Mariam" à encaisser
    Quand il dit "Mariam m'a payé"
    Alors le système relit "Mariam vous a payé 45 000 francs. C'est bien ça ?"
    Et rien n'est ajouté avant le "oui"
    Quand il répond "oui"
    Alors une ligne de règlement de 45 000 francs est ajoutée, liée à la vente d'origine
    Et le reste à encaisser pour cette vente est de 0
    Et l'encaissement compte dans le gain à la date du règlement, pas à celle de la vente

  @FR-034 @synthetic
  Scénario: Encaissement partiel
    Étant donné une vente à crédit de 45000 FCFA pour "Mariam" à encaisser
    Quand il dit "Mariam m'a donné 15 000" et confirme
    Alors une ligne de règlement de 15 000 francs est ajoutée
    Et le système répond "C'est noté. Il reste 30 000 francs à encaisser pour Mariam."
    Et le gain ne compte que 15 000 francs

  @FR-034 @synthetic
  Scénario: Un règlement ne dépasse jamais ce qui reste
    Étant donné une vente à crédit de 45000 FCFA pour "Mariam" dont 40000 sont déjà encaissés
    Quand il dit "Mariam m'a payé 20 000"
    Alors le système répond qu'il ne reste que 5 000 francs à encaisser pour Mariam
    Et il demande si le montant est bien 5 000 francs
    Et aucune écriture n'est ajoutée avant la réponse

  @FR-034 @synthetic
  Scénario: Plusieurs crédits ouverts pour la même personne
    Étant donné deux ventes à crédit ouvertes pour "Mariam", de 45000 et de 12000 FCFA
    Quand il dit "Mariam m'a payé 12 000"
    Alors le système demande de quelle vente il s'agit en citant les deux montants
    Et rien n'est ajouté avant la réponse

  @FR-034 @synthetic
  Scénario: Règlement sans nom, avec plusieurs crédits ouverts
    Étant donné deux crédits ouverts, pour "Mariam" et pour "Koffi"
    Quand il dit "on m'a payé 10 000"
    Alors le système demande "Qui vous a payé ?"

  @FR-034 @FR-007 @synthetic
  Scénario: Un règlement sans crédit correspondant n'invente rien
    Étant donné aucun crédit ouvert pour "Awa"
    Quand il dit "Awa m'a payé 10 000"
    Alors le système répond qu'il n'a aucun crédit noté pour ce nom
    Et il demande s'il faut noter une vente de 10 000 francs payée comptant
    Et aucune écriture n'est ajoutée avant la réponse

  @FR-034 @synthetic
  Scénario: Paiement d'un achat à crédit
    Étant donné un achat à crédit de 40000 FCFA chez "le fournisseur" à payer
    Quand il dit "j'ai payé le fournisseur 40 000" et confirme
    Alors une ligne de règlement de 40 000 francs est ajoutée
    Et la dépense compte dans le résultat à la date du paiement

  # ---- Consulter, corriger, protéger

  @FR-034 @FR-011 @synthetic
  Scénario: Demander combien on lui doit
    Étant donné des crédits ouverts de 30000 et de 15000 FCFA
    Quand il demande "combien on me doit ?"
    Alors le système répond "On vous doit 45 000 francs en tout"
    Et il propose de dire le détail par personne

  @FR-034 @FR-008 @FR-021 @synthetic
  Scénario: Annuler un règlement rétablit le reste à encaisser
    Étant donné un règlement de 15000 FCFA confirmé sur une vente à crédit de 45000
    Quand il dit "annulez le dernier"
    Alors le système relit l'annulation du règlement et attend le "oui"
    Et après "oui", une ligne d'annulation est ajoutée, le règlement d'origine n'est pas modifié
    Et le reste à encaisser redevient 45 000 francs

  @FR-034 @NFR-010 @synthetic
  Scénario: Annuler un crédit déjà en partie encaissé est refusé
    Étant donné une vente à crédit de 45000 FCFA dont 15000 sont encaissés
    Quand il dit "annulez la vente de Mariam"
    Alors le système explique qu'il faut d'abord annuler l'encaissement
    Et aucune écriture n'est ajoutée

  @FR-034 @NFR-005 @synthetic
  Scénario: Les crédits d'une personne ne se règlent jamais depuis un autre compte
    Étant donné un crédit ouvert pour "Mariam" chez l'utilisateur A
    Quand l'utilisateur B dit "Mariam m'a payé 10 000"
    Alors le système répond à B qu'il n'a aucun crédit noté pour ce nom
    Et le crédit de A reste inchangé

  @FR-034 @FR-019 @NFR-011 @synthetic
  Scénario: Les noms de clients ne sont jamais dans les journaux techniques
    Quand une vente à crédit est confirmée puis réglée
    Alors les journaux techniques ne contiennent ni le nom, ni le montant
    Et la demande d'effacement supprime les écritures, les règlements et les noms

  @FR-034 @FR-032 @synthetic
  Scénario: Le bilan du soir dit ce qui reste à encaisser
    Étant donné des ventes encaissées de 40000 et une vente à crédit de 15000 aujourd'hui
    Quand le bilan du soir est lu
    Alors le reste est calculé sur 40 000 francs
    Et le vocal dit que 15 000 francs restent à encaisser
