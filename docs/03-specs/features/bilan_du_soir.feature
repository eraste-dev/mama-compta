# language: fr
# FR-032 (v0.3, à valider par le Lead). Phrases et montants fictifs (@synthetic).
# Hypothèses à valider : heure d'envoi par défaut 19 h ; « reste » = ventes − achats − dépenses pro (comme FR-011).
Fonctionnalité: Bilan vocal du soir
  Le bilan du soir redit à l'utilisateur ce qu'il a noté dans la journée : ventes, dépenses, reste.
  Il ne compte que les écritures confirmées (FR-007) et ne juge jamais les dépenses.

  Contexte:
    Étant donné un utilisateur enregistré qui a donné son consentement
    Et une heure d'envoi du bilan fixée à 19 h

  @FR-032 @synthetic
  Scénario: Bilan nominal
    Étant donné des ventes confirmées de 65000, des achats confirmés de 40000 et une dépense pro confirmée de 5000 aujourd'hui
    Quand l'heure du bilan du soir arrive
    Alors un vocal est envoyé indiquant des ventes de 65 000 francs et des dépenses de 45 000 francs
    Et il indique un reste d'environ 20 000 francs
    Et le vocal dure 15 secondes au plus (NFR-008)

  @FR-032 @NFR-015
  Scénario: Rien noté aujourd'hui
    Étant donné aucune écriture confirmée aujourd'hui
    Quand l'heure du bilan du soir arrive
    Alors le vocal dit qu'aucune vente ni dépense n'a été notée aujourd'hui
    Et ne communique aucun montant
    Et il invite à dire ses ventes de la journée

  @FR-032 @FR-007
  Scénario: Une écriture non confirmée n'est jamais comptée
    Étant donné des ventes confirmées de 30000 et une vente de 20000 en attente de confirmation
    Quand l'heure du bilan du soir arrive
    Alors le bilan indique des ventes de 30 000 francs
    Et il rappelle qu'une vente attend sa confirmation

  @FR-032 @FR-033
  Scénario: Un total de rattrapage est annoncé comme approximatif
    Étant donné un total de rattrapage confirmé de 25000 aujourd'hui
    Quand l'heure du bilan du soir arrive
    Alors le vocal indique "environ 25 000 francs"
    Et le mot « environ » n'est pas retiré du montant

  @FR-032 @FR-034
  Scénario: Une vente à crédit n'entre pas dans le reste
    Étant donné des ventes encaissées de 40000 et une vente à crédit de 15000 aujourd'hui
    Quand l'heure du bilan du soir arrive
    Alors le reste est calculé sur 40 000 francs
    Et le vocal dit que 15 000 francs restent à encaisser

  @FR-032 @FR-014 @NFR-015
  Scénario: Les dépenses personnelles ne sont jamais commentées
    Étant donné des ventes de 50000 et une dépense personnelle de 45000 aujourd'hui
    Quand l'heure du bilan du soir arrive
    Alors le vocal indique les montants sans mot de jugement ni conseil
    Et aucune alerte de dépense n'est ajoutée si l'alerte n'a pas été activée

  @FR-032 @FR-035
  Scénario: Le code d'accès protège le bilan sur un téléphone partagé
    Étant donné un code d'accès activé par l'utilisateur
    Quand l'heure du bilan du soir arrive
    Alors le message envoyé ne contient aucun montant
    Et il invite à dire son code pour écouter le bilan
    Quand l'utilisateur donne le bon code
    Alors le bilan complet est lu

  @FR-032 @FR-035
  Scénario: Mauvais code d'accès
    Étant donné un code d'accès activé et un bilan en attente
    Quand l'utilisateur donne trois mauvais codes
    Alors aucun montant n'est communiqué
    Et son coach est informé sans connaître le contenu du bilan

  @FR-032
  Scénario: Un seul bilan par jour
    Étant donné un bilan du soir déjà envoyé aujourd'hui
    Quand l'heure du bilan du soir se représente (reprise après panne)
    Alors aucun second bilan n'est envoyé

  @FR-032
  Scénario: Bilan demandé avant l'heure
    Quand l'utilisateur dit "faites-moi le bilan de ce soir" à 15 h
    Alors le bilan est lu avec les écritures déjà confirmées
    Et le bilan automatique de 19 h est tout de même envoyé avec les écritures de la journée entière

  @FR-032 @FR-010
  Scénario: Voix indisponible, aucun silence
    Étant donné que la synthèse vocale est en panne
    Quand l'heure du bilan du soir arrive
    Alors le bilan est réessayé plus tard
    Et l'incident est journalisé sans donnée personnelle (NFR-011)
    Et si l'échec persiste, le coach en est informé

  @FR-032 @FR-013
  Scénario: Envoi hors de la fenêtre de 24 heures de WhatsApp
    Étant donné que l'utilisateur n'a rien écrit depuis plus de 24 heures
    Quand l'heure du bilan du soir arrive
    Alors le bilan part par le modèle de message WhatsApp approuvé
    Et le message n'affiche aucun montant avant que l'utilisateur ouvre l'échange

  @FR-032 @FR-018
  Scénario: Arrêt du bilan du soir
    Quand l'utilisateur dit "arrêtez le bilan du soir"
    Alors le système demande confirmation
    Et après "oui", plus aucun bilan automatique n'est envoyé
    Mais le bilan reste disponible à la demande

  @FR-032 @FR-018
  Scénario: Pas de consentement, pas de bilan
    Étant donné un utilisateur sans consentement enregistré
    Quand l'heure du bilan du soir arrive
    Alors aucun bilan n'est envoyé
