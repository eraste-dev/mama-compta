# language: fr
# FR-037, FR-038 (18/12, à valider par le Lead). Compte facultatif : numéro de téléphone + mot de passe, rattachés
# à l'identifiant aléatoire déjà délivré (ADR-006). Données fictives (@synthetic).
#
# À SAVOIR : le compte sert à RETROUVER ses données depuis un autre appareil. L'identifiant reste la clé d'accès
# aux données ; se déconnecter l'oublie sur l'appareil. Hypothèses à valider : mot de passe de 8 caractères
# minimum ; 5 échecs en 15 minutes bloquent la connexion pour ce numéro pendant 15 minutes ; numéros ivoiriens
# à 10 chiffres seulement ; pas de récupération de mot de passe oublié dans le MVP (l'équipe peut bloquer).
Fonctionnalité: Compte facultatif (numéro et mot de passe)

  Contexte:
    Étant donné une commerçante avec un identifiant délivré et quelques écritures

  @FR-037 @synthetic
  Scénario: Créer un compte garde les données
    Quand elle crée un compte avec un numéro valide et un mot de passe de 8 caractères ou plus
    Alors son journal est inchangé et le compte est enregistré

  @FR-037 @synthetic
  Scénario: Se connecter depuis un autre appareil
    Étant donné un compte créé
    Quand elle se connecte depuis un autre appareil avec le même numéro et le bon mot de passe
    Alors elle retrouve le même identifiant et donc le même journal

  @FR-037 @synthetic
  Scénario: Mauvais mot de passe ou numéro inconnu : même réponse
    Quand elle se connecte avec un mauvais mot de passe, ou avec un numéro inconnu
    Alors la réponse est identique et ne dit pas lequel des deux est faux

  @FR-037 @synthetic
  Scénario: Trop d'essais bloquent la connexion
    Quand elle échoue 5 fois en 15 minutes
    Alors la connexion de ce numéro est refusée même avec le bon mot de passe, puis rouverte après 15 minutes

  @FR-037 @synthetic
  Scénario: Un numéro ne sert qu'à un seul compte
    Étant donné un numéro déjà utilisé par un compte
    Quand une autre commerçante crée un compte avec ce numéro
    Alors la création est refusée et rien n'est modifié

  @FR-037 @synthetic
  Scénario: Mot de passe trop court, numéro invalide
    Quand elle crée un compte avec un mot de passe de 7 caractères ou un numéro qui n'a pas 10 chiffres
    Alors la création est refusée avec la raison

  @FR-037 @FR-019 @synthetic
  Scénario: Effacer mes données efface aussi le compte
    Quand elle dit « effacez mes données » et confirme
    Alors le numéro et le mot de passe sont supprimés avec le reste

  @FR-037 @synthetic
  Scénario: Le numéro n'est jamais stocké ni journalisé en clair
    Quand un compte est créé
    Alors la base ne contient que le numéro chiffré, son empreinte à clé secrète et l'empreinte lente du mot de passe

  @FR-038 @synthetic
  Scénario: L'administrateur voit des numéros masqués
    Quand l'administrateur ouvre la liste des comptes
    Alors il voit « +225 •• •• •• •• 42 », la date et l'état, jamais le numéro complet ni de montants

  @FR-038 @synthetic
  Scénario: Bloquer un compte
    Quand l'administrateur bloque un compte
    Alors la connexion de ce compte est refusée, l'action est journalisée sans le numéro, et il peut le débloquer
