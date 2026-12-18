# language: fr
# FR-040, FR-041, FR-022 (18/12, à valider par le Lead). Rapport d'activité, observations et export.
# Données fictives (@synthetic).
#
# À SAVOIR (hypothèses à valider) :
# - la marge d'un produit = ventes de ce produit − achats de ce même produit (même libellé), sur la période ; un produit
#   sans achat enregistré n'a PAS de marge affichée (on ne l'invente pas) ;
# - les observations sont des règles fixes calculées par le code : le modèle de langage n'en produit aucune ;
# - pas de conseil de placement, de crédit ni de prix à pratiquer (périmètre MVP) ;
# - export : période choisie (semaine, mois), CSV et PDF, « non audité ».
Fonctionnalité: Rapport, observations et export

  Contexte:
    Étant donné une commerçante avec un consentement actif et ce journal du mois :
      | nature  | produit | montant |
      | vente   | riz     | 75000   |
      | vente   | riz     | 25000   |
      | achat   | riz     | 60000   |
      | vente   | poisson | 20000   |
      | achat   | poisson | 24000   |
      | dépense | transport | 5000  |

  @FR-040 @synthetic
  Scénario: Le rapport du mois donne les chiffres, calculés par le code
    Quand elle demande « mon rapport du mois »
    Alors le rapport indique un chiffre d'affaires de 120 000 francs
    Et des achats de 84 000 francs et des dépenses du commerce de 5 000 francs
    Et un résultat de 31 000 francs

  @FR-040 @synthetic
  Scénario: Le détail par produit montre la marge
    Quand elle ouvre le rapport du mois dans l'écran Suivi
    Alors le riz affiche 100 000 de ventes, 60 000 d'achats et 40 000 de marge
    Et le poisson affiche 20 000 de ventes, 24 000 d'achats et une marge de -4 000

  @FR-040 @synthetic
  Scénario: Un produit sans achat enregistré n'a pas de marge
    Étant donné une vente de piment de 3 000 francs sans aucun achat de piment
    Quand elle ouvre le rapport du mois
    Alors le piment affiche 3 000 de ventes et « marge inconnue »

  @FR-040 @FR-010 @synthetic
  Scénario: La version dite à voix haute est courte
    Quand elle demande « mon rapport du mois » par la voix
    Alors la réponse dit le chiffre d'affaires, le résultat et le produit qui rapporte le plus, en moins de 4 phrases

  @FR-040 @synthetic
  Scénario: Sans écriture sur la période, le rapport le dit
    Étant donné un journal vide
    Quand elle demande « mon rapport du mois »
    Alors la réponse dit qu'il n'y a encore rien de noté, sans chiffre inventé

  @FR-041 @synthetic
  Scénario: Observation sur un produit vendu à perte
    Quand elle ouvre le rapport du mois
    Alors une observation dit que le poisson a coûté plus qu'il n'a rapporté ce mois-ci, sans reproche

  @FR-041 @synthetic
  Scénario: Observation sur les crédits en attente
    Étant donné un crédit client de 15 000 francs noté il y a 20 jours et non réglé
    Quand elle ouvre le rapport du mois
    Alors une observation rappelle ce crédit de 15 000 francs en attente depuis plus de 14 jours

  @FR-041 @synthetic
  Scénario: Au plus trois observations
    Étant donné quatre règles d'observation qui se déclenchent
    Quand elle ouvre le rapport du mois
    Alors trois observations au plus sont affichées, les plus utiles d'abord

  @FR-041 @NFR-003 @synthetic
  Scénario: Le modèle ne produit aucune observation
    Quand le rapport est préparé
    Alors chaque phrase d'observation vient du catalogue de messages et d'une règle du code
    Et aucun appel au modèle de langage n'est fait

  @FR-041 @synthetic
  Scénario: Aucun conseil de placement ou de crédit
    Quand toutes les observations possibles sont produites
    Alors aucune ne recommande d'emprunter, de placer de l'argent, ni de fixer un prix

  @FR-022 @synthetic
  Scénario: Export CSV du mois
    Quand elle demande l'export CSV du mois
    Alors elle reçoit un fichier avec une ligne par écriture : date, nature, produit, montant, personne, état
    Et les montants sont des entiers de francs

  @FR-022 @synthetic
  Scénario: Export PDF du mois
    Quand elle demande l'export PDF du mois
    Alors elle reçoit un document avec le rapport, la marge par produit et la mention « non audité »

  @FR-022 @NFR-005 @synthetic
  Scénario: L'export ne contient ni identifiant interne ni numéro de téléphone
    Quand elle exporte son journal
    Alors le fichier ne contient ni identifiant de commerçante, ni numéro de téléphone, ni référence interne

  @FR-022 @NFR-005 @synthetic
  Scénario: Un export est réservé à la propriétaire du journal
    Quand une autre commerçante demande l'export d'un journal qui n'est pas le sien
    Alors la réponse est « introuvable », identique à un journal inexistant

  @FR-022 @FR-019 @synthetic
  Scénario: Un fichier exporté n'est pas conservé par le serveur
    Quand l'export est généré
    Alors il est envoyé puis oublié : « effacez mes données » n'a rien d'autre à supprimer
