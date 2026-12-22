# language: fr
Fonctionnalité: Choisir les fournisseurs d'IA depuis le back-office
  Pour changer de modèle sans toucher au code ni envoyer de données par erreur
  En tant qu'administrateur
  Je veux tester puis activer un fournisseur, avec une trace de ce que j'ai fait

  Contexte:
    Étant donné un fichier de configuration décrivant les fournisseurs "local" et "online"
    Et un administrateur avec un mot de passe

  @FR-028 @NFR-005
  Scénario: Rien n'est visible sans connexion
    Quand une requête sans session demande la liste des fournisseurs
    Alors la réponse est « non authentifié » et aucun nom de fournisseur n'est révélé

  @FR-028 @NFR-005
  Scénario: Connexion réussie
    Quand l'administrateur se connecte avec le bon mot de passe
    Alors une session de durée limitée est ouverte, illisible par le script de la page

  @NFR-005
  Scénario: Les essais répétés sont bloqués
    Quand 5 connexions échouent de suite
    Alors toute connexion, même juste, est refusée pendant 5 minutes

  @FR-030
  Scénario: Un fournisseur doit être testé avant d'être activé
    Quand l'administrateur active "online" sans l'avoir testé
    Alors l'activation est refusée et le fournisseur actif ne change pas

  @FR-030 @FR-028
  Scénario: Un test réussi permet l'activation
    Étant donné que "local" a réussi son test il y a moins de 15 minutes
    Quand l'administrateur active "local"
    Alors la conversation utilise "local" dès le message suivant, sans redémarrage
    Et le choix est conservé au redémarrage

  @FR-030 @NFR-007
  Scénario: Un fournisseur hors de la machine demande un accord explicite
    Étant donné que "online" a réussi son test
    Quand l'administrateur l'active sans cocher « les phrases quittent la machine »
    Alors l'activation est refusée

  @FR-030
  Scénario: Un fournisseur sans clé ne s'active pas
    Étant donné que la variable d'environnement de "online" est vide
    Alors "online" est signalé « clé manquante » et ne peut être ni testé ni activé

  @FR-031
  Scénario: Tout est journalisé sans donnée sensible
    Quand l'administrateur se connecte, teste et active un fournisseur
    Alors le journal contient trois lignes : qui, quoi, quand, résultat
    Et il ne contient ni mot de passe, ni clé, ni phrase de commerçante

  @FR-028 @NFR-005
  Scénario: L'adresse d'un fournisseur ne peut pas être choisie depuis le back-office
    Quand l'administrateur demande d'activer un nom absent du fichier de configuration
    Alors la demande est refusée : seules les adresses écrites par l'exploitant sont appelées
