package messages

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

// Les phrases vivent dans locales/<langue>.json, embarqués dans le binaire : un traducteur
// ne touche pas au code. Pas de bibliothèque : des phrases entières avec {variables}
// suffisent, et les bibliothèques à pluriels ignorent le dioula et le baoulé.
//
//go:embed locales/*.json
var locales embed.FS

// catalog associe une clé à la phrase d'une langue.
type catalog map[string]string

// fr est la langue de référence, la seule servie à ce jour.
var fr = load("fr")

// load lit un catalogue embarqué. Un fichier illisible est une erreur de construction :
// le programme s'arrête au démarrage.
func load(lang string) catalog {
	raw, err := locales.ReadFile("locales/" + lang + ".json")
	if err != nil {
		panic(fmt.Sprintf("catalogue %q absent : %v", lang, err))
	}
	var phrases catalog
	if err := json.Unmarshal(raw, &phrases); err != nil {
		panic(fmt.Sprintf("catalogue %q illisible : %v", lang, err))
	}
	return phrases
}

// text retourne la phrase d'une clé, les {variables} remplacées par les paires données
// (« amount », « 500 »). Une clé inconnue arrête le programme.
func (c catalog) text(key string, pairs ...string) string {
	phrase, ok := c[key]
	if !ok {
		panic(fmt.Sprintf("phrase %q absente du catalogue", key))
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		pairs[i] = "{" + pairs[i] + "}"
	}
	return strings.NewReplacer(pairs...).Replace(phrase)
}
