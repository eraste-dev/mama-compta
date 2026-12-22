package money

// smallWords donne la valeur des mots français inférieurs à cent.
// « septante » et « nonante » sont acceptés car sans ambiguïté.
var smallWords = map[string]Amount{
	"zéro": 0, "un": 1, "une": 1, "deux": 2, "trois": 3, "quatre": 4, "cinq": 5,
	"six": 6, "sept": 7, "huit": 8, "neuf": 9, "dix": 10, "onze": 11, "douze": 12,
	"treize": 13, "quatorze": 14, "quinze": 15, "seize": 16, "vingt": 20, "vingts": 20,
	"trente": 30, "quarante": 40, "cinquante": 50, "soixante": 60,
	"septante": 70, "nonante": 90,
}

// scaleWords donne la valeur des multiplicateurs.
var scaleWords = map[string]Amount{
	"mille": 1_000, "milles": 1_000, "million": 1_000_000, "millions": 1_000_000,
}

// unitWords désigne la monnaie.
var unitWords = map[string]bool{"franc": true, "francs": true, "f": true, "fcfa": true, "cfa": true}

// unsupportedWords changent la valeur d'une façon qu'on refuse d'interpréter.
// « pièces » a un sens local à confirmer avec le Lead.
var unsupportedWords = map[string]bool{
	"demi": true, "demie": true, "virgule": true, "pièce": true, "pièces": true,
	// Un milliard dépasse tout montant plausible : « mille milliards » ne doit jamais se lire « mille ».
	"milliard": true, "milliards": true,
}
