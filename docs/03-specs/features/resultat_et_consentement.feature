# language: fr
Fonctionnalité: Connaître son résultat
  @FR-011
  Scénario: Résultat du jour
    Étant donné des ventes confirmées de 65000 et des achats confirmés de 40000 aujourd'hui
    Quand elle demande par la voix "j'ai gagné combien aujourd'hui ?"
    Alors le système répond par un vocal indiquant "environ 25 000 francs"

  @FR-011 @NFR-015
  Scénario: Formulation prudente sans données suffisantes
    Étant donné aucune écriture confirmée aujourd'hui
    Quand elle demande son résultat du jour
    Alors le système répond qu'il n'a rien noté aujourd'hui
    Et ne communique aucun montant

  @FR-012
  Scénario: Bilan du mois à la demande
    Étant donné ce mois des ventes de 200000, des achats de 50000 et une dépense personnelle de 20000
    Quand elle demande "faites-moi le bilan"
    Alors le système indique les ventes (200 000), le gain estimé (150 000)
    Et ce qu'il reste après ses dépenses personnelles (130 000)
    # Hypothèse à valider par le Lead : « épargne possible » = gain moins dépenses personnelles.

  @FR-012 @FR-013
  Scénario: Bilan mensuel vocal
    Étant donné un mois clos avec un résultat de 187000 FCFA
    Quand le bilan mensuel est généré
    Alors un message vocal est envoyé via le modèle WhatsApp approuvé
    Et il mentionne le gain estimé et une épargne possible

Fonctionnalité: Consentement et droits
  @FR-017 @FR-018
  Scénario: Consentement oral à l'inscription
    Étant donné une nouvelle commerçante en onboarding
    Quand elle répond "oui, je suis d'accord" à la question de consentement
    Alors le consentement est enregistré avec date, version du texte lu et référence audio
    Et elle peut commencer à enregistrer ses ventes

  @FR-018
  Scénario: Pas de consentement, pas de traitement
    Étant donné une nouvelle commerçante en onboarding
    Quand elle refuse ou ne répond pas
    Alors aucune donnée financière n'est conservée
    Et son coach est informé

  @FR-019
  Scénario: Demande de suppression
    Étant donné une commerçante avec des écritures
    Quand elle demande la suppression de ses données
    Alors ses audios, transcriptions et écritures sont supprimés ou anonymisés dans le délai défini
    Et un accusé vocal lui est envoyé

  @FR-019 @FR-007
  Scénario: La suppression se confirme
    Étant donné une commerçante avec des écritures
    Quand elle dit "effacez mes données" puis "non"
    Alors rien n'est effacé
    Quand elle dit "effacez mes données" puis "oui"
    Alors ses écritures et son consentement sont effacés
    Et le consentement sera redemandé avant toute nouvelle saisie

  # Trouvé par les parcours de bout en bout du 19/12 : « Peut-on effacer mes données ? » lançait l'effacement.
  @FR-019 @FR-007
  Scénario: Une question sur l'effacement n'efface rien et ne lance rien
    Étant donné une écriture de vente de 65000 FCFA en attente de confirmation
    Quand elle demande "Peut-on effacer mes données ?"
    Alors le système répond comment faire (« effacez mes données ») et dit qu'il demandera de confirmer
    Et il ne pose pas la question « Voulez-vous effacer toutes vos données ? »
    Et l'écriture de vente reste en attente
    Quand elle répond "oui"
    Alors la vente est ajoutée au journal et aucune donnée n'est effacée

  @FR-021 @NFR-010
  Scénario: Correction par un coach tracée
    Étant donné une écriture confirmée de 57000 FCFA
    Quand un coach la corrige à 75000 FCFA
    Alors l'historique conserve l'ancienne valeur, la nouvelle, l'auteur et l'horodatage
