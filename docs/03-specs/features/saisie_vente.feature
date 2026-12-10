# language: fr
Fonctionnalité: Enregistrer une vente par la voix
  Pour savoir ce que je gagne
  En tant que commerçante non lettrée
  Je veux dire ce que j'ai vendu et que ce soit noté correctement

  Contexte:
    Étant donné une commerçante enregistrée avec un consentement actif

  @FR-002 @FR-003 @FR-004 @FR-005 @synthetic
  Plan du scénario: Extraction d'une vente à partir d'un vocal
    Quand elle envoie un vocal dont la transcription est "<transcription>"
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
    Quand elle envoie un vocal "j'ai vendu 3 sacs de riz à 75 000"
    Alors le système répond par un vocal qui relit "75 000 francs" et demande confirmation
    Et aucune écriture n'est ajoutée au journal

  @FR-006 @FR-009
  Scénario: Confirmation par oui
    Étant donné une écriture de vente de 75000 FCFA en attente de confirmation
    Quand elle répond par un vocal "oui"
    Alors l'écriture est ajoutée au journal avec le statut "confirmée"
    Et le système répond par un vocal "C'est noté"

  @FR-008
  Scénario: Correction du montant par la voix
    Étant donné une écriture de vente de 75000 FCFA en attente de confirmation
    Quand elle répond par un vocal "non, c'est 57 000"
    Alors le système relit "57 000 francs" et redemande confirmation

  @FR-016 @NFR-003
  Scénario: Vocal incompréhensible envoyé en revue humaine
    Quand elle envoie un vocal dont la confiance de transcription est inférieure au seuil
    Alors le système répond qu'une personne va vérifier
    Et le vocal apparaît dans la file de revue du coach
    Et aucune écriture n'est créée

  @FR-005
  Scénario: Montant ambigu demandé en clarification
    Quand elle envoie un vocal "j'ai vendu 75"
    Alors le système demande "75 mille ou 75 francs ?"
    Et aucune écriture n'est créée avant la réponse

  @FR-003 @FR-007
  Scénario: Tournure inconnue des règles comprise par le modèle
    Quand elle dit "j'ai écoulé du poisson pour 2500 francs"
    Alors le système relit la vente de 2 500 francs et demande confirmation
    Et aucune écriture n'est créée avant le "oui"
    Et si le modèle est indisponible, le système demande de répéter
