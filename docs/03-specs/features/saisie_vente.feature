# language: fr
# Révisé le 11/12/2026 (v0.3, à valider par le Lead) : texte sans genre grammatical (FR-036), crédit non ignoré
# (FR-034, voir credit.feature) et date de l'opération (FR-033, voir rattrapage.feature). Les scénarios d'avant
# sont conservés, seuls les pronoms et le titre changent.
Fonctionnalité: Enregistrer une vente par la voix
  Pour savoir ce que je gagne
  En tant que commerçant ou commerçante non lettré(e)
  Je veux dire ce que j'ai vendu et que ce soit noté correctement

  Contexte:
    Étant donné un utilisateur enregistré avec un consentement actif

  @FR-002 @FR-003 @FR-004 @FR-005 @synthetic
  Plan du scénario: Extraction d'une vente à partir d'un vocal
    Quand l'utilisateur envoie un vocal dont la transcription est "<transcription>"
    Alors l'intention détectée est "vente"
    Et l'écriture proposée a un montant de <montant> FCFA
    Et la quantité est "<quantite>" et le produit est "<produit>"

    Exemples:
      | transcription                              | montant | quantite | produit |
      | j'ai vendu 3 sacs de riz à 75 000          | 75000   | 3        | riz     |
      | j'ai vendu trois sacs de riz soixante-quinze mille | 75000 | 3  | riz     |
      | ce matin j'ai vendu pour 65 000 de poisson | 65000   |          | poisson |

  @FR-006 @FR-007
  Scénario: La vente n'est pas enregistrée sans confirmation
    Quand l'utilisateur envoie un vocal "j'ai vendu 3 sacs de riz à 75 000"
    Alors le système répond par un vocal qui relit "75 000 francs" et demande confirmation
    Et aucune écriture n'est ajoutée au journal

  @FR-006 @FR-009
  Scénario: Confirmation par oui
    Étant donné une écriture de vente de 75000 FCFA en attente de confirmation
    Quand l'utilisateur répond par un vocal "oui"
    Alors l'écriture est ajoutée au journal avec le statut "confirmée"
    Et le système répond par un vocal "C'est noté"

  # Trouvé par les parcours de bout en bout du 19/12 : ces façons écrites de dire oui n'étaient pas comprises.
  @FR-006 @FR-009
  Plan du scénario: Les façons courantes d'écrire oui ou non sont comprises
    Étant donné une écriture de vente de 75000 FCFA en attente de confirmation
    Quand l'utilisateur écrit "<réponse>"
    Alors la demande est <issue>

    Exemples:
      | réponse             | issue                     |
      | Oui, c'est correct  | confirmée                 |
      | oui c'est bien ça   | confirmée                 |
      | oui cé ça           | confirmée                 |
      | wi                  | confirmée                 |
      | Confirmé            | confirmée                 |
      | nan                 | annulée                   |
      | oui mais pas bien   | posée à nouveau           |

  @FR-019
  Scénario: Un effacement n'est confirmé que par un oui sans ambiguïté
    Étant donné que « Voulez-vous effacer toutes vos données ? » vient d'être demandé
    Quand l'utilisateur répond "ok" ou "correct"
    Alors rien n'est effacé et la question est posée à nouveau

  # Trouvé par les parcours de bout en bout du 19/12 : « sortie de 200 mille » restait sans réponse utile.
  @FR-004 @FR-006 @FR-007
  Plan du scénario: Une sortie d'argent sans nature fait demander pour quoi
    Quand l'utilisateur dit "<phrase>"
    Alors le système demande « C'est pour la marchandise, pour le commerce ou pour la maison ? »
    Et aucune écriture n'est ajoutée
    Quand il répond "<réponse>"
    Alors le système relit une <nature> du même montant et attend la confirmation

    Exemples:
      | phrase                          | réponse              | nature                   |
      | sortie de 200 000               | pour la marchandise  | achat                    |
      | j'ai sorti 75 000 de la caisse  | pour le commerce     | dépense du commerce      |
      | Décaissement de 40 000 FCFA     | pour moi             | dépense personnelle      |

  @FR-008
  Scénario: Correction du montant par la voix
    Étant donné une écriture de vente de 75000 FCFA en attente de confirmation
    Quand l'utilisateur répond par un vocal "non, c'est 57 000"
    Alors le système relit "57 000 francs" et redemande confirmation

  @FR-005
  Scénario: Montant ambigu demandé en clarification
    Quand l'utilisateur envoie un vocal "j'ai vendu 75"
    Alors le système demande "75 mille ou 75 francs ?"
    Et aucune écriture n'est créée avant la réponse

  @FR-003 @FR-007
  Scénario: Tournure inconnue des règles comprise par le modèle
    Quand l'utilisateur dit "j'ai écoulé du poisson pour 2500 francs"
    Alors le système relit la vente de 2 500 francs et demande confirmation
    Et aucune écriture n'est créée avant le "oui"
    Et si le modèle est indisponible, le système demande de répéter

  @FR-004 @FR-006 @FR-007
  Scénario: Une vente dite sans montant fait demander le montant
    Quand l'utilisateur dit "j'ai vendu des bananes"
    Alors le système répond "J'ai compris. Quel est le montant ?"
    Et aucune écriture n'est proposée ni enregistrée
    Quand l'utilisateur répond "cinquante mille"
    Alors le système relit "Vente de 50 000 francs" et attend la confirmation
    Et le produit retenu est "bananes"

  @FR-005
  Scénario: Le montant seul est ambigu, la question d'échelle est posée
    Étant donné que l'utilisateur a dit "j'ai vendu des bananes" sans montant
    Quand il répond "50 bananes"
    Alors le système demande "50 mille ou 50 francs ?"

  @FR-007
  Scénario: Un refus ou une nouvelle opération ferme la demande de montant
    Étant donné que l'utilisateur a dit "j'ai vendu des bananes" sans montant
    Quand il répond "non"
    Alors le système répond qu'il n'a rien noté
    Et la demande de montant est fermée

  @FR-007
  Scénario: Une réponse sans montant fait redemander le montant
    Étant donné que l'utilisateur a dit "j'ai vendu des bananes" sans montant
    Quand il répond "euh je ne sais pas"
    Alors le système redemande le montant

  # ---- Ajouts v0.3 : ce qui change le sens ne doit jamais être ignoré

  @FR-034 @FR-006 @synthetic
  Scénario: Une vente à crédit n'est jamais lue comme payée comptant
    Quand l'utilisateur dit "j'ai vendu 3 sacs de riz à 75 000 à crédit"
    Alors l'écriture proposée est une vente à crédit de 75 000 francs
    Et la relecture contient les mots "à crédit"
    Et aucune écriture n'est créée avant le "oui"
    # Détail du crédit et du règlement : credit.feature.

  @FR-034 @FR-006 @synthetic
  Plan du scénario: La relecture reprend tout ce qui change le sens
    Quand l'utilisateur dit "<phrase>"
    Alors la relecture contient "<elementRelu>"

    Exemples:
      | phrase                                       | elementRelu |
      | j'ai vendu 20 000 de poisson à crédit        | à crédit    |
      | j'ai vendu 20 000, elle me paiera demain     | à crédit    |
      | hier j'ai vendu 20 000 de poisson            | hier        |
      | j'ai vendu environ 20 000 de poisson         | environ     |

  @FR-004 @FR-033 @synthetic
  Scénario: Une vente dite d'hier est datée d'hier
    Étant donné qu'on est le jeudi 10 décembre 2026
    Quand l'utilisateur dit "hier j'ai vendu 3 sacs de riz à 75 000" et confirme
    Alors la date de l'opération est le mercredi 9 décembre 2026
    Et la date d'enregistrement est le jeudi 10 décembre 2026
    # Total de journée et rattrapage : rattrapage.feature.

  @FR-004 @FR-033 @synthetic
  Scénario: Sans date dite, la vente est datée d'aujourd'hui
    Quand l'utilisateur dit "j'ai vendu 3 sacs de riz à 75 000" et confirme
    Alors la date de l'opération est celle du jour

  @FR-004 @FR-033 @FR-007 @synthetic
  Scénario: Une vente datée de demain est refusée
    Quand l'utilisateur dit "demain j'ai vendu 75 000"
    Alors le système répond qu'il ne peut noter que ce qui est déjà passé
    Et aucune écriture n'est ajoutée

  @FR-036 @synthetic
  Scénario: Aucune règle ne dépend du sexe de l'utilisateur
    Étant donné deux utilisateurs enregistrés, l'un se présentant au féminin et l'autre au masculin
    Quand chacun dit "j'ai vendu 3 sacs de riz à 75 000"
    Alors les deux reçoivent la même relecture, les mêmes questions et le même traitement
    Et aucune phrase du système n'emploie d'accord de genre
