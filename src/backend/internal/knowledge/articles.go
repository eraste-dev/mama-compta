package knowledge

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed articles/fr.json
var rawArticles []byte

// Articles lit les textes d'aide embarqués dans le binaire. Un fichier illisible est une erreur de construction.
func Articles() []Article {
	var list []Article
	if err := json.Unmarshal(rawArticles, &list); err != nil {
		panic(fmt.Sprintf("textes d'aide illisibles : %v", err))
	}
	return list
}
