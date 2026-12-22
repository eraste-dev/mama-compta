# language: fr
# FR-033 (v0.3, à valider par le Lead). Décision D2 du 11/12 : date de l'opération séparée de la date
# d'enregistrement, aucune limite dans le passé, date future refusée. Montants fictifs (@synthetic).
# Hypothèses à valider (D3) : le total de rattrapage est compté dans le bilan, toujours dit « environ » ;
# quand des ventes sont déjà notées, on n'ajoute que la différence.
Fonctionnalité: Saisie de rattrapage et date de l'opération
  On n'a pas toujours le temps de noter chaque vente. L'utilisateur peut donner un total approximatif
  d'une journée, aujourd'hui ou un jour passé. Ce total reste marqué comme estimé.

  Contexte:
    Étant donné un utilisateur enregistré avec un consentement actif

  # ---- Total approximatif d'une journée

  @FR-033 @FR-006 @FR-007 @synthetic
  Scénario: Total de la journée relu comme approximatif
    Quand il dit "aujourd'hui j'ai vendu environ 25 000 en tout"
    Alors le système relit "Ventes de la journée, environ 25 000 francs. C'est bien ça ?"
    Et aucune écriture n'est ajoutée avant le "oui"

  @FR-033 @FR-009 @synthetic
  Scénario: Confirmation d'un total estimé
    Étant donné un total de ventes de 25000 FCFA pour aujourd'hui en attente de confirmation
    Quand il répond "oui"
    Alors une écriture de vente de 25 000 francs est ajoutée, marquée "estimée"
    Et la date de l'opération est aujourd'hui
    Et le système répond "C'est noté, environ 25 000 francs"

  @FR-033 @FR-003 @synthetic
  Scénario: Une vente unique et un total de journée ne se confondent pas
    Quand il dit "j'ai fait 25 000"
    Alors le système demande "C'est une seule vente ou le total de la journée ?"
    Et aucune écriture n'est proposée avant la réponse

  @FR-033 @FR-003 @synthetic
  Plan du scénario: Les façons de donner un total de journée
    Quand il dit "<phrase>"
    Alors l'écriture proposée est un total de ventes estimé de 25 000 francs pour aujourd'hui

    Exemples:
      | phrase                                   |
      | aujourd'hui j'ai vendu environ 25 000    |
      | en tout j'ai vendu 25 000 aujourd'hui    |
      | ma journée fait à peu près 25 000        |
      | j'ai fait 25 000 de vente dans la journée |

  @FR-033 @FR-004 @synthetic
  Scénario: La nature est demandée si elle manque
    Quand il dit "aujourd'hui j'ai dépensé environ 10 000 en tout"
    Alors le système demande si c'est pour la marchandise, pour le commerce ou pour la maison
    Et après sa réponse "la marchandise", il relit un achat estimé de 10 000 francs

  @FR-033 @FR-005 @synthetic
  Scénario: Un total ambigu demande l'échelle
    Quand il dit "aujourd'hui j'ai vendu environ 25 en tout"
    Alors le système demande "25 mille ou 25 francs ?"
    Et aucune écriture n'est proposée avant la réponse

  @FR-033 @FR-007
  Scénario: Un total non confirmé n'est pas noté
    Étant donné un total de ventes de 25000 FCFA en attente de confirmation
    Quand il répond "non"
    Alors le système répond qu'il n'a rien noté
    Et aucune écriture n'est ajoutée

  # ---- Éviter de compter deux fois

  @FR-033 @FR-011 @synthetic
  Scénario: Un total supérieur à ce qui est déjà noté propose seulement la différence
    Étant donné des ventes confirmées de 60000 aujourd'hui
    Quand il dit "aujourd'hui j'ai vendu 65 000 en tout"
    Alors le système répond "J'ai déjà noté 60 000 francs. Voulez-vous ajouter environ 5 000 francs pour le reste ?"
    Et rien n'est ajouté avant le "oui"
    Et après "oui", une écriture estimée de 5 000 francs est ajoutée, pas de 65 000

  @FR-033 @FR-011 @synthetic
  Scénario: Un total inférieur ou égal à ce qui est déjà noté n'ajoute rien
    Étant donné des ventes confirmées de 60000 aujourd'hui
    Quand il dit "aujourd'hui j'ai vendu 50 000 en tout"
    Alors le système répond qu'il a déjà noté 60 000 francs aujourd'hui
    Et aucune écriture n'est proposée

  # ---- Date de l'opération

  @FR-033 @FR-004 @synthetic
  Scénario: Un total pour hier est daté d'hier
    Étant donné qu'on est le jeudi 10 décembre 2026
    Quand il dit "hier j'ai vendu environ 40 000 en tout" et confirme
    Alors la date de l'opération est le mercredi 9 décembre 2026
    Et la date d'enregistrement est le jeudi 10 décembre 2026
    Et le système a relu "hier, mercredi" avant la confirmation

  @FR-033 @FR-011 @synthetic
  Scénario: Le résultat du jour ne compte pas l'écriture d'hier
    Étant donné une vente estimée de 40000 FCFA datée d'hier, enregistrée aujourd'hui
    Quand il demande "j'ai gagné combien aujourd'hui ?"
    Alors le système répond qu'il n'a rien noté aujourd'hui

  @FR-033 @FR-004 @synthetic
  Scénario: Un jour de la semaine désigne le dernier passé
    Étant donné qu'on est le jeudi 10 décembre 2026
    Quand il dit "lundi j'ai vendu environ 30 000 en tout"
    Alors le système relit "lundi 7 décembre, environ 30 000 francs. C'est bien ça ?"

  @FR-033 @FR-004 @synthetic
  Scénario: Le jour de la semaine d'aujourd'hui est ambigu
    Étant donné qu'on est le lundi 7 décembre 2026
    Quand il dit "lundi j'ai vendu environ 30 000 en tout"
    Alors le système demande "Aujourd'hui, ou lundi dernier ?"

  @FR-033 @FR-004 @synthetic
  Scénario: Une période floue demande un jour précis
    Quand il dit "la semaine dernière j'ai vendu environ 100 000"
    Alors le système répond qu'il note un jour à la fois et demande quel jour

  @FR-033 @FR-007 @synthetic
  Scénario: Un jour futur est refusé
    Quand il dit "demain j'ai vendu 50 000"
    Alors le système répond qu'il ne peut noter que ce qui est déjà passé
    Et aucune écriture n'est ajoutée

  @FR-033 @FR-007 @synthetic
  Scénario: Un jour lointain est accepté après relecture
    Étant donné qu'on est le jeudi 10 décembre 2026
    Quand il dit "il y a trois semaines j'ai vendu environ 80 000 en tout"
    Alors le système relit la date complète et le montant avant de demander confirmation
    Et après "oui", l'écriture est ajoutée avec cette date d'opération

  @FR-033 @FR-026 @synthetic
  Scénario: Une saisie tardive reste repérable pour le relevé de crédit
    Étant donné une écriture d'opération datée de 20 jours avant son enregistrement
    Quand le relevé d'activité est préparé
    Alors cette écriture est signalée comme saisie après coup
    Mais elle n'est ni refusée ni retirée des totaux
    # Précaution proposée avec D2, à valider par le Lead.

  # ---- Corriger un total estimé

  @FR-033 @FR-008 @FR-021 @synthetic
  Scénario: Remplacer une estimation par le montant exact
    Étant donné une vente estimée de 25000 FCFA confirmée aujourd'hui
    Quand il dit "annulez le dernier" puis "oui", puis "j'ai vendu 27 000 en tout" et confirme
    Alors le journal contient l'écriture d'origine, son annulation et la nouvelle écriture de 27 000 francs
    Et rien n'est modifié en place

  # ---- Restitution

  @FR-033 @FR-032 @synthetic
  Scénario: Le bilan du soir n'enlève jamais le mot « environ »
    Étant donné un total estimé de 25000 FCFA confirmé aujourd'hui
    Quand le bilan du soir est lu
    Alors le vocal dit "environ 25 000 francs"

  @FR-033 @NFR-011
  Scénario: Les montants et les dates ne sont jamais dans les journaux techniques
    Quand un total de rattrapage est confirmé
    Alors les journaux techniques ne contiennent ni le montant ni la date de l'opération
