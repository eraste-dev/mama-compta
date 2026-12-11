# Leçons apprises

Erreurs rencontrées et manière de ne pas les refaire. Une ligne par leçon : **symptôme → cause → règle**. À lire avant de toucher au sujet concerné, à compléter à chaque incident.

## Voix et transcription (Whisper)

- **Phrases inventées sur silence ou bruit** (« Musique de fin », « et au début du 19e. ») → Whisper « small » invente avec assurance, les seuils de confiance ne les repèrent pas → garder ensemble le détecteur de voix (VAD), `--suppress-nst` et le filtre Go `heardOrEmpty` ; ne pas se fier à `no_speech_prob`.
- **Prompt de vocabulaire** (essayé puis retiré) → il fait inventer des phrases sur le silence (« Oui. ») → ne pas le réintroduire sans mesure sur silence et bruit.
- **Le score de confiance ne voit pas les inventions** : mesuré, la tonalité « Sous-titres… » a un `avg_logprob` de -0,0006 (certitude totale) alors que les voix de synthèse vraies tournent autour de -0,07 à -0,34. Le seuil de -1,0 (FR-016) n'attrape que les vraies hésitations ; le double « répétez » et les filtres Go restent indispensables.
- **« Oui » halluciné** pourrait confirmer une écriture → la confirmation (FR-007) reste sur mots explicites et transcription visible ; ne jamais confirmer sur un texte court et ambigu.

- **Choix du modèle** (mesuré le 10/12/2026, voix de synthèse, 2 cœurs, 11 extraits) → `base` ≈ 1,7 s mais se trompe plus (« durée » pour « du riz » sur fond de bruit) ; `small` ≈ 5 à 6 s, 1 seule erreur propre ; `medium` ≈ 20 à 28 s par phrase, inutilisable sans carte graphique et sans gain net. Garder `small` tant qu'aucun test sur de vraies voix ne dit le contraire. Le « Sous-titres réalisés par la communauté d'Amara.org » de `small` sur une tonalité est bien arrêté par le filtre Go.

## Navigateur

- **Bandeau « pas de voix sur cet appareil » à tort** → Chrome/Edge chargent `speechSynthesis.getVoices()` en différé (liste vide au premier appel) → précharger au démarrage et écouter `voiceschanged`.
- **Proxy de dev et contrôle d'origine (403)** → le proxy Vite réécrivait l'en-tête `Host` → le remettre à l'identique ; ne pas assouplir le contrôle côté serveur.

## Go, Docker et outils

- **Go n'est pas installé en local** → tout passe par `docker compose -f src/compose.yaml run --rm test|lint` ; Docker Desktop doit tourner.
- **Toujours lancer les commandes depuis la racine du dépôt** (un `cd src` casse le chemin `-f src/compose.yaml`).
- **gofmt/lint en échec après un script Python** → fins de ligne CRLF écrites dans des `.go` (`.gitattributes` exige LF) → écrire avec `newline=''` ou convertir avec `sed -i 's/\r$//'`.
- **Interface « nil » piégée** → un `*Backoffice` nul placé dans l'interface `Administration` n'est plus nul → n'affecter l'interface que si la valeur est non nulle.
- **Le moteur refuse de démarrer** (`hashedSecret too short`) → `ADMIN_PASSWORD_HASH` du `.env` tronqué (37 caractères au lieu de 60) → régénérer avec `cmd/adminhash`, coller la ligne entière entre apostrophes ; ne jamais afficher le hash.

## Méthode

- **Un test qui encode l'ancien comportement** (`engine_test.go` « j'ai vendu du riz » attendait « répéter ») → le mettre à jour en même temps que la règle, et le dire.
- **Un garde-fou peut créer un nouveau défaut** (écho du prompt : une vraie phrase égale au prompt était jetée) → l'écrire en test avant de le livrer.
- **Mesurer avant de garder** : une amélioration non prouvée (prompt, seuils) se retire.

## Crédit, dates et règlements (11/12/2026)

- **Un mot ignoré fausse une écriture sans erreur visible** (« à crédit » lu comme comptant, « Mariam m'a payé » lu comme dépense) → tout ce qui change le sens d'une opération doit figurer dans la relecture ; le tester par phrase, pas seulement par montant.
- **`\b` de Go ne connaît que l'ASCII** : « à », « é » en bordure de mot ne forment pas de limite → utiliser `(?:^|[^\p{L}])` ou `[^\p{L}]|$` pour les mots accentués.
- **« Elle me paiera demain » n'est pas une vente datée de demain** → retirer les promesses de paiement avant de chercher un jour dans la phrase.
- **« Crédit » est aussi une marchandise** (unités de téléphone vendues comptant) → ne reconnaître que les formes qui disent un paiement différé (« à crédit », « me paiera », « dette »).
- **Un règlement est supposé seulement s'il y a quelque chose à régler** : sans achat à crédit ouvert, « j'ai payé … » reste une dépense ordinaire.
