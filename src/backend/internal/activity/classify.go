package activity

import (
	"context"
	"errors"
	"net"
)

// Classify traduit l'erreur d'un appel en résultat. Une erreur nil donne OK. L'erreur elle-même n'est jamais
// gardée : seul le code court l'est (elle peut contenir une adresse). badFormat est la marque que l'adaptateur
// de l'appel met autour d'une réponse illisible (son ErrFormat) : elle la distingue d'une panne réseau.
func Classify(err error, badFormat error) Result {
	var network net.Error
	switch {
	case err == nil:
		return OK
	case errors.Is(err, context.Canceled):
		return Canceled
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &network) && network.Timeout():
		return Timeout
	case badFormat != nil && errors.Is(err, badFormat):
		return BadFormat
	}
	return Failed
}
