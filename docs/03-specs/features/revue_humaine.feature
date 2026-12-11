# language: fr
Fonctionnalité: Envoyer un vocal mal compris en revue humaine
  Pour qu'une erreur de transcription ne fausse jamais mes comptes
  En tant que commerçante non lettrée
  Je veux qu'une personne vérifie ce que le système n'a pas bien compris

  # Choix de conception (FR-016, NFR-002, NFR-003, NFR-006) :
  # - Signal de doute : confiance de la transcription sous un seuil, OU deux « répétez » de suite.
  #   Le seuil seul ne suffit pas : Whisper invente parfois des phrases avec une confiance élevée
  #   (mesuré le 10/12/2026). Le double « répétez » rattrape ce cas.
  # - Un silence ou un bruit (« rien entendu ») n'est PAS mis en revue : on redemande, c'est tout.
  # - La file garde le TEXTE entendu, jamais l'audio : l'audio reste en mémoire le temps de la
  #   transcription (NFR-006). Un coach qui veut réécouter = pilote, avec consentement corpus.
  # - La revue ne crée jamais d'écriture : la correction du coach redevient une proposition
  #   que la commerçante confirme elle-même (FR-007).
  # - Le seuil est une constante nommée, à calibrer sur de vraies voix (cible NFR-003).
  # - Pas encore codés (différés après la démo) : la purge à 30 jours, et le retour de la
  #   correction vers la commerçante (aujourd'hui le coach corrige et trace, sans canal retour).

  Contexte:
    Étant donné une commerçante enregistrée avec un consentement actif

  @FR-016 @NFR-003
  Scénario: Confiance trop faible, le vocal part en revue
    Quand elle envoie un vocal dont la confiance de transcription est inférieure au seuil
    Alors le système répond par un vocal "Je n'ai pas bien compris. Une personne va vérifier."
    Et le vocal apparaît dans la file de revue avec le motif "confiance faible"
    Et aucune écriture n'est créée

  @FR-016
  Scénario: Deux « répétez » de suite, le vocal part en revue
    Étant donné que le système lui a déjà demandé de répéter
    Quand elle envoie un second vocal que le système ne comprend pas non plus
    Alors le système répond par un vocal "Je n'ai pas bien compris. Une personne va vérifier."
    Et le vocal apparaît dans la file de revue avec le motif "incompris deux fois"
    Et aucune écriture n'est créée

  @FR-016 @FR-002
  Scénario: Un silence n'est pas envoyé en revue
    Quand elle envoie un vocal où rien n'est entendu
    Alors le système répond par un vocal "Je n'ai rien entendu. Recommencez."
    Et la file de revue reste inchangée

  @FR-016 @NFR-006
  Scénario: La file garde le texte entendu, pas l'audio
    Quand un vocal part en revue
    Alors l'élément de la file contient le texte entendu, l'heure et le motif
    Et il ne contient ni audio, ni numéro de téléphone, ni nom

  @FR-016 @FR-020
  Scénario: Le coach voit la file de revue
    Étant donné deux vocaux en attente de revue
    Quand le coach ouvre la file de revue
    Alors il voit, du plus ancien au plus récent, le texte entendu, le motif et l'heure
    Et seul un coach authentifié peut la voir

  @FR-016 @FR-021 @FR-007
  Scénario: Le coach corrige, la commerçante confirme
    Étant donné un vocal en attente de revue dont le texte entendu est "j'ai vendu du riz pour cinq mil"
    Quand le coach saisit le texte corrigé "j'ai vendu du riz pour 5000 francs" et le valide
    Alors la correction est tracée avec qui, quand, avant et après
    Et le vocal passe au statut "traité"
    Et la commerçante reçoit une relecture "Vente de 5 000 francs. Vous confirmez ?"
    Et aucune écriture n'est créée avant son "oui"

  @FR-016 @FR-021
  Scénario: Le coach rejette un vocal inutilisable
    Étant donné un vocal en attente de revue qu'aucune personne ne peut comprendre
    Quand le coach le rejette
    Alors le vocal passe au statut "rejeté" et le rejet est tracé
    Et la commerçante reçoit un vocal lui demandant de le redire

  @FR-016 @NFR-002
  Scénario: La file est indisponible, la commerçante n'est jamais laissée sans réponse
    Étant donné que l'enregistrement dans la file de revue échoue
    Quand elle envoie un vocal dont la confiance de transcription est inférieure au seuil
    Alors l'erreur est journalisée sans donnée personnelle
    Et le système répond par un vocal "Je n'ai pas pu noter votre message. Redites-le, s'il vous plaît."
    Et aucune écriture n'est créée

  @FR-016 @NFR-006
  Scénario: Les éléments traités sont purgés
    Étant donné un élément traité ou rejeté depuis plus de 30 jours
    Quand la purge quotidienne s'exécute
    Alors l'élément est supprimé de la file
    Et la suppression est tracée
