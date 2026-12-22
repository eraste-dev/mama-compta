# Fournisseurs d'IA : possibilités, configuration, back-office

Statut au 10/12/2026 : **étapes 1 et 2 réalisées** (§9, §10). Le reste est une proposition à valider. Exigences liées : FR-002, FR-003, FR-010, NFR-005, NFR-007, NFR-013, NFR-014.

## 1. Principe

L'application ne connaît que trois **rôles**, chacun derrière une interface (pattern Strategy/Adapter) :

| Rôle | Fait | Ne fait jamais |
|---|---|---|
| Transcription (STT) | audio → texte | |
| Compréhension (LLM) | texte → intention, type, montant **tel que dit**, libellé | calculer, écrire dans le journal |
| Voix (TTS) | texte → audio | |

Le code convertit le montant et calcule ; l'utilisatrice confirme avant toute écriture (FR-007). Les règles passent d'abord ; le modèle n'est appelé que si elles ne comprennent pas, et jamais avant le consentement. Il ne fournit aucun montant (le code le lit dans la phrase) et ne peut déclencher ni effacement, ni annulation, ni confirmation. S'il échoue ou répond hors format, l'application fait répéter.

Aucune liste de fournisseurs ne reste exhaustive. On code donc **par protocole** : tout nouveau fournisseur qui parle un protocole connu s'ajoute par configuration, sans code.

## 2. Compréhension (LLM)

| Famille (un adaptateur chacune) | Fournisseurs | Données |
|---|---|---|
| **Compatible OpenAI, local** | Ollama, LM Studio, llama.cpp (serveur), vLLM, LocalAI, SGLang, Jan | restent sur la machine |
| **Compatible OpenAI, en ligne** | OpenAI, Mistral, Google Gemini, Groq, Together, Fireworks, DeepSeek, xAI, Cerebras, OpenRouter (passerelle) | sortent |
| **Anthropic** (SDK Go officiel) | Claude | sortent |
| **Clouds d'entreprise** (authentification propre) | Azure OpenAI, AWS Bedrock, Google Vertex AI, Microsoft Foundry | sortent, contrat entreprise |

Limites :
- « Compatible OpenAI » ne garantit pas la **sortie JSON conforme à un schéma** : cela varie selon le fournisseur et le modèle. Chaque couple doit passer le jeu de phrases de test avant d'être activable.
- La liste vient de recherches web du 10/12 (surtout des blogs) et de connaissances générales. Vérifier la documentation officielle avant de brancher un fournisseur.
- Claude : `claude-opus-5-5` (4 $ / 20 $ par million de jetons en entrée / sortie) ou `claude-haiku-5-5` (0,10 $ / 0,50 $ jusqu'à 100 000 jetons de contexte), bien moins cher pour une extraction courte. Choix à faire sur mesure de la qualité.

## 3. Transcription et voix

| Rôle | Local | En ligne |
|---|---|---|
| STT | Whisper (whisper.cpp, faster-whisper), Vosk | OpenAI, Groq, Deepgram, AssemblyAI, Speechmatics, Soniox, Gladia, ElevenLabs, Azure, Google, AWS |
| TTS | Piper, voix du navigateur (démo) | OpenAI, ElevenLabs, Azure, Google, AWS Polly, Deepgram |

Les chiffres de précision publiés par les éditeurs ne valent pas mesure : à tester sur nos phrases. La couverture des langues locales ivoiriennes n'a pas été vérifiée.

## 4. Poste de démonstration

31 Go de RAM, carte NVIDIA RTX 500 Ada de **4 Go**, Ollama installé. Un petit modèle (environ 3 milliards de paramètres, compressé) tient sur la carte ; Whisper et le modèle ne tiendront probablement pas ensemble, l'un tournera sur le processeur. Délai à mesurer face à NFR-001.

## 5. Configuration (maintenant, sans back-office)

Un fichier non secret, lu au démarrage et validé (arrêt avec message clair si invalide) :

Fichier : [`src/config/ai.yaml`](../../src/config/ai.yaml).

```yaml
llm:
  active: local
  providers:
    local:  { type: openai_compatible, base_url: "http://host.docker.internal:11434/v1", model: "<à choisir>" }
    claude: { type: anthropic, model: claude-haiku-5-5, api_key_env: ANTHROPIC_API_KEY }
stt: { active: local }
tts: { active: browser }
```

- Le fichier ne contient que le **nom** de la variable d'environnement, jamais la clé. Depuis le 18/12, la clé peut aussi être **saisie dans le back-office** : écriture seule, chiffrée en base (AES-256-GCM, clé maître `AI_KEY_SECRET` hors base), jamais renvoyée ni journalisée ; la clé saisie prime sur la variable.
- `active: rules` reste possible : fonctionnement sans IA.
- Prompts versionnés dans le dépôt.

## 6. Back-office

**Décision du 10/12/2026** : exigences FR-028, FR-030, FR-031 retenues au cahier des charges ; FR-029 (saisie de clé) reportée, les clés restant dans l'environnement. Authentification par identifiant et mot de passe (haché avec bcrypt). Scénarios : `03-specs/features/administration_fournisseurs.feature`. Propositions d'origine :

| Id proposé | Exigence |
|---|---|
| FR-028 | Un administrateur authentifié choisit le fournisseur actif de chaque rôle |
| FR-029 | Il enregistre une clé API, ensuite jamais réaffichée |
| FR-030 | Il teste la connexion et la qualité avant d'activer un fournisseur |
| FR-031 | Chaque changement de configuration est journalisé (qui, quoi, quand) |

Conditions de sécurité (NFR-005), non négociables :
- **Authentification forte avant le premier écran** : l'API actuelle n'en a aucune.
- Clés chiffrées au repos, jamais renvoyées au navigateur ni écrites dans les journaux.
- Adresse (`base_url`) contrôlée : sinon un attaquant fait appeler le réseau interne ou détourne les messages vers son serveur.
- Autres réglages candidats : langues et textes, plafond de dépense, activation des fonctions.

## 7. Données et coût

- Tout fournisseur en ligne reçoit les paroles des commerçantes, hors du pays : texte de consentement, registre et déclaration ARTCI à revoir **avant** activation (NFR-007).
- Un fournisseur en ligne ajoute un coût à l'usage : plafond et suivi (NFR-013).
- Défaut recommandé : **local**.

## 8. Ordre proposé

1. Interface de compréhension, configuration par fichier, adaptateur compatible OpenAI (couvre Ollama et la plupart des API), repli sur les règles.
2. Voix : Whisper en local derrière la même configuration.
3. Adaptateur Anthropic.
4. Après la livraison : back-office et authentification.

## 9. Mesures du 10/12 sur le poste (étape 1)

Dix phrases fictives, une seule passe, modèle déjà chargé.

| Modèle Ollama | Réussite | Délai par phrase |
|---|---|---|
| `qwen3.5:4b` (retenu) | 10/10 | environ 5 s |
| `qwen3.5:2b` | 7/10 | environ 2 s |
| `lfm3` | 7/10 | environ 0,4 s |

Échantillon trop petit et écrit par l'équipe pour conclure sur la précision réelle. À refaire avec des phrases de commerçantes.

- **Premier appel après 5 minutes d'inactivité** : le chargement peut dépasser 20 s, l'application fait alors répéter. Avant une démo, définir `OLLAMA_KEEP_ALIVE` sur le poste ou envoyer une phrase de chauffe.
- Les modèles Ollama en `:cloud` s'exécutent à distance : refusés sans `external_data: true`.
- Refaire la mesure : `docker compose -f src/compose.yaml run --rm -e EVAL_BASE_URL=... -e EVAL_MODEL=... -e EVAL_REASONING=none test go test -count=1 -run EvaluateModel -v ./internal/understanding`

## 10. Voix en local (étape 2, 10/12)

Image officielle whisper.cpp (empreinte figée dans `compose.yaml`), sur processeur pour laisser la carte au modèle de compréhension.

| Modèle Whisper | Six phrases de synthèse | Délai (2 processeurs) |
|---|---|---|
| `small` (retenu) | toutes justes | environ 5 s |
| `large-v3-turbo` compressé | toutes justes | environ 36 s |

Une voix de synthèse n'a ni bruit de marché ni accent : la précision réelle reste inconnue (NFR-003). Un silence peut produire un texte inventé ; la confirmation (FR-007) empêche toute écriture.

Si la transcription passe un jour en ligne, l'audio partira **avant** le consentement (le « oui » est lui-même un vocal) : à traiter avant de l'autoriser.
