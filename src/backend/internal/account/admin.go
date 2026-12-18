package account

import "context"

// List retourne les comptes pour le back-office : numéro masqué, référence opaque, jamais l'identifiant
// de la commerçante (FR-038). Erreur : lecture impossible ou numéro chiffré illisible.
func (s *Service) List(ctx context.Context) ([]View, error) {
	records, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]View, 0, len(records))
	for _, record := range records {
		phone, err := s.keys.Open(record.PhoneCipher)
		if err != nil {
			return nil, err
		}
		views = append(views, View{
			Ref: s.keys.Fingerprint(domainRef, record.MerchantID)[:16], PhoneHint: Mask(phone),
			CreatedAt: record.CreatedAt, Blocked: record.Blocked,
		})
	}
	return views, nil
}

// Block bloque ou débloque le compte désigné par sa référence, puis le journalise sans le numéro
// (FR-031, FR-038). Erreurs : ErrNotFound si la référence ne correspond à rien ; l'échec du
// journal est retourné aussi, car une action sans trace ne doit pas passer inaperçue.
func (s *Service) Block(ctx context.Context, ref string, blocked bool, actor string) error {
	records, err := s.repo.List(ctx)
	if err != nil {
		return err
	}
	for _, record := range records {
		if s.keys.Fingerprint(domainRef, record.MerchantID)[:16] != ref {
			continue
		}
		if err := s.repo.SetBlocked(ctx, record.MerchantID, blocked); err != nil {
			return err
		}
		return s.note(actor, blocked)
	}
	return ErrNotFound
}

func (s *Service) note(actor string, blocked bool) error {
	if s.audit == nil {
		return nil
	}
	action := "unblock"
	if blocked {
		action = "block"
	}
	return s.audit.Note(actor, action)
}
