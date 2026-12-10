package admin

import "errors"

// isUnexpected distingue une réponse à côté d'une panne.
func isUnexpected(err error) bool { return errors.Is(err, ErrUnexpected) }

// orUnknown remplace un « sans IA » (non testable) par ErrUnknownProvider.
func orUnknown(err error) error {
	if err != nil {
		return err
	}
	return ErrUnknownProvider
}

// reasonOf donne le code court d'un refus pour le journal.
func reasonOf(err error) string {
	switch {
	case errors.Is(err, ErrUnknownProvider):
		return "unknown_provider"
	case errors.Is(err, ErrKeyMissing):
		return "key_missing"
	case errors.Is(err, ErrNotTested):
		return "not_tested"
	case errors.Is(err, ErrConsentRequired):
		return "consent_required"
	}
	return "refused"
}

// record écrit un événement ; l'erreur d'écriture est remontée, jamais avalée.
func (s *Service) record(event Event) error {
	if err := s.audit.Record(event); err != nil {
		return errors.Join(errors.New("journal d'audit indisponible"), err)
	}
	return nil
}

// refuse journalise un refus puis le retourne ; si le journal échoue, les deux sont retournés.
func (s *Service) refuse(event Event, cause error) error {
	return errors.Join(cause, s.record(event))
}
