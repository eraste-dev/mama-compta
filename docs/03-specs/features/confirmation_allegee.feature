# language: fr
# Écrit le 21/12/2026 — PROPOSITION, à valider par le Lead (elle assouplit FR-007).
# Contexte : un « oui » après chaque phrase fatigue les commerçantes. Mais Whisper et le modèle se trompent
# surtout sur les montants, et une personne peu lettrée ne relit pas un écran. Principe retenu : on ne demande
# le « oui » que lorsqu'il y a un doute ; une opération simple et claire est notée tout de suite, relue à voix
# haute, et annulable d'un mot. Tant que le Lead n'a pas validé, le comportement reste « toujours demander »
# (voir saisie_vente.feature).
Fonctionnalité: Confirmation allégée, demandée seulement en cas de doute
  Pour ne pas répéter « oui » à chaque opération
  En tant que commerçant ou commerçante non lettré(e)
  Je veux que le système ne me demande confirmation que lorsque c'est utile

  Contexte:
    Étant donné un utilisateur enregistré avec un consentement actif
    Et la confirmation allégée activée pour cet utilisateur

  # ---- Ce qui est noté tout de suite

  @FR-045 @FR-007 @FR-006 @synthetic
  Scénario: Une opération simple et claire est notée sans demander « oui »
    Quand l'utilisateur dit "j'ai vendu 3 sacs de riz à 75 000"
    Alors l'écriture est ajoutée au journal avec le statut "notée directement"
    Et le système répond "C'est noté : vente de 75 000 francs. Dites « annulez » si ce n'est pas bon."
    Et la réponse relit le montant, la nature et le produit

  @FR-045 @synthetic
  Plan du scénario: Chaque type d'opération simple est concerné
    Quand l'utilisateur dit "<phrase>"
    Alors l'écriture est ajoutée avec le statut "notée directement"
    Et son type est "<type>"

    Exemples:
      | phrase                                 | type                |
      | j'ai vendu du poisson pour 20 000      | vente               |
      | j'ai acheté 10 sacs de riz à 150 000   | achat               |
      | j'ai payé l'électricité 30 000         | dépense du commerce |
      | j'ai pris 10 000 pour la maison        | dépense personnelle |

  # ---- Ce qui demande toujours un « oui » (chaque cas = un doute précis)

  @FR-045 @FR-007 @synthetic
  Plan du scénario: Un doute précis fait redemander confirmation
    Quand l'utilisateur dit "<phrase>"
    Alors le système relit l'opération et attend un « oui » ou un « non »
    Et aucune écriture n'est ajoutée avant la réponse

    Exemples:
      | phrase                                          | doute                                   |
      | j'ai vendu 3 sacs de riz à 75 000 à crédit      | le crédit change le sens                |
      | hier j'ai vendu 20 000 de poisson               | date autre qu'aujourd'hui               |
      | j'ai vendu environ 20 000 de poisson            | montant estimé                          |
      | j'ai vendu 500 000 de riz                       | montant au-dessus du seuil              |

  @FR-045 @FR-016 @synthetic
  Scénario: Une transcription douteuse demande toujours confirmation
    Étant donné que la transcription du vocal est marquée « douteuse »
    Quand l'utilisateur envoie un vocal dont la transcription est "j'ai vendu 75 000 de riz"
    Alors le système relit l'opération et attend un « oui » ou un « non »
    Et aucune écriture n'est ajoutée avant la réponse

  @FR-045 @FR-005 @synthetic
  Scénario: Un montant ambigu garde sa question d'échelle
    Quand l'utilisateur dit "j'ai vendu 75"
    Alors le système demande "75 mille ou 75 francs ?"
    Et aucune écriture n'est ajoutée avant la réponse

  @FR-045 @FR-004 @synthetic
  Scénario: Une nature absente garde sa question
    Quand l'utilisateur dit "sortie de 200 000"
    Alors le système demande « C'est pour la marchandise, pour le commerce ou pour la maison ? »
    Et aucune écriture n'est ajoutée avant la réponse

  @FR-045 @FR-003 @synthetic
  Scénario: Le modèle et les règles du code doivent être d'accord
    Étant donné que le modèle lit une vente et que les règles du code lisent un achat
    Quand l'utilisateur dit "j'ai pris 50 000 de riz chez le grossiste"
    Alors le système relit l'opération et attend un « oui » ou un « non »
    Et aucune écriture n'est ajoutée avant la réponse

  @FR-045 @synthetic
  Scénario: Un propos sans demande n'écrit jamais
    Quand l'utilisateur dit "il fait chaud aujourd'hui"
    Alors aucune écriture n'est ajoutée
    Et le système ne dit pas « c'est noté »

  # ---- Annuler après coup

  @FR-045 @FR-008 @synthetic
  Scénario: Annuler une opération notée directement
    Étant donné une vente de 75000 FCFA "notée directement"
    Quand l'utilisateur dit "annulez"
    Alors une écriture d'annulation est ajoutée au journal
    Et l'écriture d'origine reste visible, marquée « annulée »
    Et le système répond "C'est annulé."

  @FR-045 @FR-008 @synthetic
  Scénario: Corriger le montant d'une opération notée directement
    Étant donné une vente de 75000 FCFA "notée directement"
    Quand l'utilisateur dit "non, c'est 57 000"
    Alors une écriture de correction de 57000 FCFA est ajoutée, liée à l'originale
    Et le système répond "C'est corrigé : vente de 57 000 francs."

  # ---- Garde-fous

  @FR-045 @synthetic
  Scénario: La confirmation allégée est réservée aux opérations de la personne qui parle
    Étant donné un coach rattaché à l'utilisateur
    Quand le coach propose une correction
    Alors la correction demande toujours la confirmation de l'utilisateur

  @FR-045 @FR-019 @synthetic
  Scénario: L'effacement des données reste strict
    Quand l'utilisateur dit "effacez mes données"
    Alors le système demande « Voulez-vous effacer toutes vos données ? »
    Et seul un « oui » sans ambiguïté efface

  @FR-045 @FR-044 @synthetic
  Scénario: Trop d'annulations ramènent à la confirmation systématique
    Étant donné que plus de 10 % des 20 dernières opérations notées directement ont été annulées ou corrigées
    Quand l'utilisateur dit "j'ai vendu 3 sacs de riz à 75 000"
    Alors le système relit l'opération et attend un « oui » ou un « non »
    Et un constat est ajouté pour le coach, sans texte de la conversation

  @FR-045 @synthetic
  Scénario: Une nouvelle utilisatrice commence par la confirmation systématique
    Étant donné une utilisatrice qui a moins de 5 écritures confirmées
    Quand elle dit "j'ai vendu 3 sacs de riz à 75 000"
    Alors le système relit l'opération et attend un « oui » ou un « non »
