# Évaluation de la transcription (STT) : jeu de phrases et comparaison

Exigences : NFR-003 (montants corrects ≥ 95 %), NFR-001 (réponse ≤ 10 s en démo), NFR-007 (voix hors de la machine = accord), FR-002.
Pourquoi : on choisit le STT sans chiffres (« WER à fixer après spike »). Cet outil produit les chiffres.

## Ce qu'on mesure
| Mesure | Sens | Pourquoi |
|---|---|---|
| **Montants justes** | le montant lu par l'application (`money.Parse`) dans le texte entendu = celui dit | **la mesure qui décide** : seul un montant faux coûte de l'argent |
| Inventions sur silence | texte non vide sur un silence ou un bruit | Whisper invente (« Bonne soirée. ») |
| Mots faux (WER) | écart mot à mot, borné à 100 % par phrase | indicatif : « 45 000 » contre « quarante-cinq mille » compte faux sans conséquence |
| Délai p90 | 90e centile du temps de transcription | NFR-001 |
| Échecs | fournisseur injoignable ou réponse invalide | fiabilité (NFR-002) |

## Le jeu de phrases
`src/eval/stt/corpus.json` : 39 phrases **fictives**, sans nom ni numéro : ventes (dont à crédit, montants difficiles, hésitations), achats, dépenses, règlements, demandes de bilan, « oui/non », salutations, 2 silences, 2 bruits. Un test vérifie que chaque phrase, dite correctement, redonne son montant (une erreur de corpus ne doit pas passer pour une erreur du fournisseur).

## Procédure
1. **Enregistrer** : `cd src/eval/stt && python -m http.server 8099`, ouvrir http://127.0.0.1:8099/recorder.html (le micro demande une adresse locale), lire chaque phrase d'une voix normale. Chaque fichier se télécharge (`v01.webm`…) : les ranger dans `src/eval/stt/audio/` (ignoré par Git).
2. **Plusieurs voix et conditions** : refaire avec au moins 2 personnes, dont une femme, et en calme **et** avec du bruit (radio, marché) dans des dossiers séparés. Une seule voix ne prouve rien.
3. **Mesurer** (Docker lancé, `just up stt`) :
   - local : `just stt-bench -detail -provider local=http://stt:8080/v1,small`
   - en ligne (après accord, voir ci-dessous) : `just stt-bench -allow-external -provider en-ligne=https://…/v1,<modèle>,NOM_DE_LA_VARIABLE_CLE`
   - plusieurs `-provider` dans la même commande donnent un tableau comparatif. `-audio /eval/stt/<dossier>` change de dossier.
4. **Décider** avec le tableau : le seuil est NFR-003. Noter le résultat dans `lecons-apprises.md`.

## Règles à respecter
- **Aucun audio dans le dépôt** (règle 5) : les `.webm/.wav` sont ignorés ; ne jamais enregistrer la voix d'une vraie cliente ni un vrai nom.
- **Fournisseur en ligne** = les voix de test quittent la machine. L'outil refuse sans `-allow-external` ; la clé se donne par **nom de variable d'environnement**, jamais en argument. Coût variable à signaler (NFR-013) et accord du Lead (NFR-007). Les phrases sont fictives, mais les voix sont celles de personnes réelles.
- Un fournisseur n'est retenu que s'il passe le seuil NFR-003 **et** NFR-001 sur ce corpus ; langues locales (dioula, baoulé) : corpus à créer plus tard, non couvert ici.

## Limites
- Un corpus de 39 phrases dites par peu de voix donne une **tendance**, pas une garantie statistique.
- Les voix de test (équipe) ne ressemblent pas aux vraies utilisatrices (accent, débit, bruit, téléphone d'entrée de gamme) : le vrai test reste le pilote.
- Le délai mesuré inclut le réseau et la charge de la machine du moment.
