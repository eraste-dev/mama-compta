package conversation

import "mamancompta/internal/understanding"

// basisOf dit si le montant d'une phrase avec quantité est un total ou un prix par unité.
// Le modèle donne son avis (c'est lui qui décortique la phrase) ; le code le recoupe avec les mots de la phrase.
//   - les deux sont d'accord, ou un seul sait : on les suit ;
//   - ils se contredisent, ou aucun ne sait : « inconnu », donc la question « en tout, ou chacun ? ».
//
// Les mots du code (perUnit, inAllWords) sont un filet de sécurité qui ne dépend pas du moteur choisi :
// un petit modèle sûr de lui à tort ne suffit pas à écrire un mauvais montant (NFR-003).
func basisOf(text string, found understanding.Interpretation) understanding.PriceBasis {
	byWords := basisByWords(text)
	byModel := found.PriceBasis
	switch {
	case byModel == "" || byModel == understanding.BasisUnknown:
		return byWords
	case byWords == understanding.BasisUnknown || byWords == byModel:
		return byModel
	}
	return understanding.BasisUnknown
}

// basisByWords lit les mots qui disent « chacun » ou « en tout ». Les deux à la fois ne tranchent rien.
func basisByWords(text string) understanding.PriceBasis {
	each, total := perUnit.MatchString(text), inAllWords.MatchString(text)
	switch {
	case each && !total:
		return understanding.BasisEach
	case total && !each:
		return understanding.BasisTotal
	}
	return understanding.BasisUnknown
}
