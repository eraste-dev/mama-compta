# language: fr
# FR-039 (18/12, à valider par le Lead). Gestion des conversations : liste, reprise, renommer, épingler, supprimer.
# Données fictives (@synthetic).
#
# À SAVOIR (hypothèses à valider) :
# - ce qu'on conserve est le TEXTE des échanges (peut contenir un nom ou un montant) : durée de 90 jours, puis effacement ;
# - le titre est tiré de la première phrase, tronqué à 40 caractères, modifiable ; jamais généré par un service externe ;
# - seule l'appareil/compte qui détient l'identifiant lit ses conversations ; l'administration ne les lit pas ;
# - supprimer une conversation n'efface JAMAIS une écriture du journal (FR-007 : corrections tracées).
Fonctionnalité: Gestion des conversations

  Contexte:
    Étant donné une commerçante avec un identifiant délivré et le consentement donné

  @FR-039 @synthetic
  Scénario: Une conversation apparaît dans la liste
    Quand elle envoie « J'ai vendu du riz pour 5000 francs »
    Alors la liste contient une conversation titrée « J'ai vendu du riz pour 5000 francs » à la date du jour

  @FR-039 @synthetic
  Scénario: Reprendre une conversation
    Étant donné une conversation de deux échanges dans la liste
    Quand elle ouvre cette conversation
    Alors elle retrouve les deux échanges dans l'ordre et peut continuer à écrire dedans

  @FR-039 @synthetic
  Scénario: Nouveau chat
    Quand elle demande un nouveau chat
    Alors l'écran est vide et l'ancienne conversation reste dans la liste

  @FR-039 @synthetic
  Scénario: Renommer
    Quand elle renomme une conversation « Marché du lundi »
    Alors la liste affiche « Marché du lundi »
    Mais un titre vide ou de plus de 60 caractères est refusé

  @FR-039 @synthetic
  Scénario: Épingler
    Quand elle épingle une conversation
    Alors elle apparaît en tête de la liste, puis revient à sa place quand elle la désépingle

  @FR-039 @synthetic
  Scénario: Supprimer après confirmation
    Quand elle supprime une conversation et confirme
    Alors la conversation disparaît de la liste
    Et son journal comptable est inchangé

  @FR-039 @FR-019 @synthetic
  Scénario: « Effacez mes données » supprime aussi les conversations
    Quand elle efface ses données
    Alors la liste de conversations est vide

  @FR-039 @synthetic
  Scénario: Une conversation de plus de 90 jours est effacée
    Étant donné une conversation dont le dernier échange date de plus de 90 jours
    Alors elle n'est plus dans la liste

  @FR-039 @NFR-005 @synthetic
  Scénario: Une commerçante ne lit pas les conversations d'une autre
    Quand elle demande une conversation qui appartient à une autre commerçante
    Alors la réponse est « introuvable », identique à une conversation inexistante
