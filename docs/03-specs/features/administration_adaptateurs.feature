# language: fr
# FR-042, FR-043 (18/12, à valider par le Lead). Configurer les fournisseurs d'IA et les composer par action.
# Complète administration_fournisseurs.feature (FR-028, 030, 031). Données fictives (@synthetic).
#
# À SAVOIR (hypothèses à valider) :
# - les actions sont : « compréhension des écritures », « conversation générale », « base d'aide », « transcription » ;
# - la liste d'une action est ordonnée : le premier fournisseur est actif, les suivants sont le secours ;
# - la configuration est conservée dans la base (elle ne dépend plus d'un redémarrage) ; ai.yaml sert de point de départ ;
# - la clé se saisit dans le back-office en écriture seule : chiffrée en base (clé maître AI_KEY_SECRET hors de la base),
#   jamais renvoyée ni journalisée ; sans clé maître, la saisie est désactivée ; un nom de variable d'environnement reste possible.
Fonctionnalité: Configurer les fournisseurs d'IA et les composer par action

  Contexte:
    Étant donné un administrateur connecté
    Et des fournisseurs "local" (sur la machine) et "online" (hors de la machine)

  @FR-042 @synthetic
  Scénario: Créer un fournisseur
    Quand il crée "nouveau-local" avec le type "compatible OpenAI", une adresse, un modèle et « les données restent sur la machine »
    Alors "nouveau-local" apparaît dans la liste, non testé, et n'est utilisé par aucune action

  @FR-042 @synthetic
  Scénario: Modifier un fournisseur remet son test à zéro
    Étant donné que "local" a réussi son test
    Quand il change le modèle de "local"
    Alors "local" repasse à « pas testé » et ne peut plus être activé avant un nouveau test

  @FR-042 @NFR-005 @synthetic
  Scénario: Une clé saisie est chiffrée et ne revient jamais
    Quand il saisit une clé fictive pour "online" et enregistre
    Alors la base ne contient pas la clé en clair
    Et ni l'écran, ni l'API, ni le journal d'audit ne la montrent ; l'écran dit seulement « clé enregistrée »

  @FR-042 @NFR-005 @synthetic
  Scénario: Sans clé maître, la saisie d'une clé est désactivée
    Étant donné que le serveur n'a pas de clé maître
    Quand il ouvre le formulaire d'un fournisseur en ligne
    Alors le champ de la clé est désactivé et l'explique, et une clé envoyée quand même est refusée

  @FR-042 @synthetic
  Scénario: Remplacer ou retirer une clé
    Étant donné que "online" a une clé enregistrée
    Quand il saisit une autre clé, ou demande à la retirer
    Alors la nouvelle clé remplace l'ancienne, ou "online" n'a plus de clé ; ses modèles repassent à « pas testé »

  @FR-042 @synthetic
  Scénario: Laisser le champ vide garde la clé enregistrée
    Étant donné que "online" a une clé enregistrée
    Quand il modifie un autre réglage sans toucher au champ de la clé
    Alors la clé enregistrée est conservée

  @FR-042 @NFR-005 @synthetic
  Scénario: Une adresse dangereuse est refusée
    Quand il saisit une adresse qui n'est pas en http(s), qui contient un identifiant, ou qui vise une adresse du réseau interne non prévue
    Alors l'enregistrement est refusé avec une explication simple

  @FR-042 @NFR-007 @synthetic
  Scénario: Un fournisseur dont les données sortent demande un accord
    Quand il marque "online" comme « les données sortent de la machine »
    Alors l'activation de "online" demande un accord explicite, enregistré avec son nom

  @FR-042 @synthetic
  Scénario: On ne retire pas un fournisseur utilisé
    Étant donné que "local" est dans la liste d'une action
    Quand il essaie de retirer "local"
    Alors le retrait est refusé et dit quelle action l'utilise

  @FR-043 @synthetic
  Scénario: Composer la liste d'une action
    Quand il ajoute "local" puis "online" à l'action « compréhension des écritures » et met "local" en premier
    Alors "local" est utilisé, et "online" n'est appelé que si "local" échoue

  @FR-043 @synthetic
  Scénario: Un fournisseur non testé ne peut pas entrer dans une liste
    Quand il ajoute "nouveau-local" à une action sans l'avoir testé
    Alors l'ajout est refusé

  @FR-043 @NFR-007 @synthetic
  Scénario: La conversation générale refuse un fournisseur hors de la machine
    Quand il ajoute "online" à l'action « conversation générale »
    Alors l'ajout est refusé : cette action n'accepte que des fournisseurs qui gardent les données sur la machine

  @FR-043 @NFR-007 @synthetic
  Scénario: La base d'aide refuse aussi un fournisseur hors de la machine
    Quand il ajoute "online" à l'action « base d'aide »
    Alors l'ajout est refusé pour la même raison

  @FR-043 @synthetic
  Scénario: Le changement s'applique sans redémarrage
    Quand il met "online" en premier pour la « compréhension des écritures »
    Alors le message suivant d'une commerçante est lu par "online"

  @FR-043 @synthetic
  Scénario: Une liste vide retombe sur les règles
    Quand il retire tous les fournisseurs de la « compréhension des écritures »
    Alors les règles de secours comprennent les phrases simples et le reste est refusé poliment

  @FR-031 @synthetic
  Scénario: Chaque changement est journalisé sans secret
    Quand il crée, modifie, retire un fournisseur ou change l'ordre d'une liste
    Alors le journal d'audit note qui, quoi, quand, sans clé ni adresse complète ni phrase
