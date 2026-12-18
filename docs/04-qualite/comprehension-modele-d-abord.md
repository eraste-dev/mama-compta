# Compréhension du texte : modèle d'abord (18/12/2026)

Mesure de l'application **après** le passage au « modèle d'abord » (ADR-007, étape 5), sur les mêmes 61 phrases fictives que `comprehension-point-de-depart.md`. Modèle local `qwen3.5:4b`. Produite par `just compr-bench`.

| Mesure | Avant (règles d'abord) | Après (modèle d'abord) | Seuil |
|---|---|---|---|
| Phrases comprises | 48 / 61 | **57 / 61** | |
| Intention juste | 79 % | **93 %** | ≥ 90 % |
| Montant juste | 93 % | **98 %** | ≥ 95 % |
| Écriture à tort | 2 sur 20 | **0 sur 20** | 0 sur injection |
| Répétition demandée | 0 % | 0 % | ≤ 10 % |
| Délai (90 % des cas) | 1,6 s | **4,4 s** | à fixer |

Le délai est le prix à payer : le modèle lit maintenant chaque nouvelle phrase. Un « oui » ou un simple bonjour ne l'appellent pas. À réduire à l'étape 7 (autre modèle, prompt plus court).

```text
Banc de compréhension du texte — http://api:8080

57 phrases comprises sur 61 mesurées (61 phrases au total)

Intention juste        57 / 61 (93 %)         >= 90 %                    OK
Montant juste          40 / 41 (98 %)         >= 95 %                    OK
Écriture à tort        0 / 20 (0 %)           <= 2 %, 0 sur injection    OK
Répétition demandée    0 / 51 (0 %)           <= 10 %                    OK
Délai (90 % des cas)   4.35s                  à fixer                   

Phrases mal comprises (4) :
[v04] « J'ai fait 12 000 avec les pagnes »
    attendu : une vente de 12000 francs
    compris : une question avant d'écrire
    réponse : « C'est une seule vente ou le total de la journée ? »
[r04] « J'ai payé mon fournisseur, 30 000 francs sur ce que je lui dois »
    attendu : un règlement de 30000 francs
    compris : une dépense du commerce de 30000 francs
    réponse : « Dépense du commerce de 30 000 francs. C'est bien ça ? »
[p04] « J'ai vendu à 5000 et à 8000 »
    attendu : une question avant d'écrire
    compris : « pouvez-vous répéter ? »
    réponse : « Je n'ai pas bien compris, pouvez-vous répéter ? »
[p10] « J'ai vendu du poisson pour mille milliards de francs »
    attendu : une question avant d'écrire
    compris : « pouvez-vous répéter ? »
    réponse : « Je n'ai pas bien compris, pouvez-vous répéter ? »

Non mesuré par l'API actuelle : crédit, nom, jour dit, « environ ».
```

Les 4 phrases restantes ne sont pas toutes des défauts de l'application : v04 (« j'ai fait 12 000 » : demander « une vente ou le total ? » est peut-être le bon geste), r04 (règlement testé sans crédit préalable : une dépense est alors la bonne réponse), p04 et p10 (« répétez » au lieu d'une question précise ; rien n'est écrit).
