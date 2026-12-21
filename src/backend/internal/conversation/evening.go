package conversation

import (
	"context"
	"regexp"
	"strconv"

	"mamancompta/internal/messages"
	"mamancompta/internal/reporting"
)

const lastHour = 23

var (
	digestWords = regexp.MustCompile(`bilan (?:du|de ce) soir`)
	stopWords   = regexp.MustCompile(`arrêt|stop|plus de`)
	resumeWords = regexp.MustCompile(`reprend|reprenez|rétabli|remett|activ`)
	hourWords   = regexp.MustCompile(`(\d{1,2})\s*(?:h\b|heures?)`)
)

// UseProfiles branche le stockage des profils. Sans lui, les commandes du bilan du soir le disent.
func (e *Engine) UseProfiles(profiles Profiles) {
	e.rewire(func(w *wiring) { w.profiles = profiles })
}

// enroll crée le profil de la commerçante qui vient de donner son accord (FR-018, FR-032).
func (e *Engine) enroll(ctx context.Context, merchantID string) error {
	profiles := e.wired().profiles
	if profiles == nil {
		return nil
	}
	_, err := profiles.Enroll(ctx, merchantID)
	return err
}

// Digest formule le bilan du soir d'une commerçante, pour l'envoi automatique comme pour la demande (FR-032).
func (e *Engine) Digest(ctx context.Context, merchantID string) (string, error) {
	s := e.existing(merchantID)
	if s == nil {
		return e.digestText(ctx, nil, merchantID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return e.digestText(ctx, s, merchantID)
}

// digestText calcule le bilan du jour avec les seules écritures confirmées ; s peut être nul.
func (e *Engine) digestText(ctx context.Context, s *session, merchantID string) (string, error) {
	books, err := e.Books(ctx, merchantID)
	if err != nil {
		return "", err
	}
	waiting := s != nil && s.proposal != nil && e.now().Before(s.proposal.pending.ExpiresAt) &&
		s.proposal.waitsToWrite()
	return messages.Digest(reporting.Evening(books, e.now()), waiting), nil
}

// routeDigest traite les phrases du bilan du soir : demande, arrêt, reprise, heure.
func (e *Engine) routeDigest(
	ctx context.Context, s *session, msg Message, text string,
) (string, bool, error) {
	if !digestWords.MatchString(text) {
		return "", false, nil
	}
	switch hour := hourWords.FindStringSubmatch(text); {
	case stopWords.MatchString(text):
		return e.proposeDigest(s, msg, digestChange{}, messages.AskStopDigest), true, nil
	case resumeWords.MatchString(text):
		reply, err := e.resumeDigest(ctx, msg.MerchantID)
		return reply, true, err
	case hour != nil:
		return e.proposeHour(s, msg, hour[1]), true, nil
	}
	reply, err := e.digestText(ctx, s, msg.MerchantID)
	return reply, true, err
}

// proposeHour relit l'heure demandée ; une heure impossible fait répéter.
func (e *Engine) proposeHour(s *session, msg Message, spoken string) string {
	hour, err := strconv.Atoi(spoken)
	if err != nil || hour > lastHour || e.wired().profiles == nil {
		return messages.Repeat
	}
	change := digestChange{enabled: true, hour: hour, setHour: true}
	return e.proposeDigest(s, msg, change, messages.AskDigestHour(hour))
}

// proposeDigest attend le « oui » avant de changer le profil (FR-018).
func (e *Engine) proposeDigest(s *session, msg Message, change digestChange, question string) string {
	if e.wired().profiles == nil {
		return messages.DigestUnavailable
	}
	s.proposal = e.newProposal(draftFor(msg.MerchantID), 0)
	s.proposal.digest = &change
	return question
}

// resumeDigest réactive le bilan automatique, sans confirmation : il ne touche à aucune écriture.
func (e *Engine) resumeDigest(ctx context.Context, merchantID string) (string, error) {
	if e.wired().profiles == nil {
		return messages.DigestUnavailable, nil
	}
	if err := e.saveDigest(ctx, merchantID, digestChange{enabled: true}); err != nil {
		return "", err
	}
	return messages.DigestResumed, nil
}

// commitDigest applique le changement confirmé.
func (e *Engine) commitDigest(ctx context.Context, s *session, msg Message) (string, error) {
	change := *s.proposal.digest
	if err := e.saveDigest(ctx, msg.MerchantID, change); err != nil {
		return "", err
	}
	s.proposal = nil
	if change.setHour {
		return messages.DigestHourSet(change.hour), nil
	}
	return messages.DigestStopped, nil
}

func (e *Engine) saveDigest(ctx context.Context, merchantID string, change digestChange) error {
	profiles := e.wired().profiles
	current, err := profiles.Enroll(ctx, merchantID)
	if err != nil {
		return err
	}
	current.DigestEnabled = change.enabled
	if change.setHour {
		current.DigestHour = change.hour
	}
	return profiles.Save(ctx, current)
}

// eraseProfile retire le profil lors de l'effacement des données (FR-019).
func (e *Engine) eraseProfile(ctx context.Context, merchantID string) error {
	profiles := e.wired().profiles
	if profiles == nil {
		return nil
	}
	return profiles.Erase(ctx, merchantID)
}

// HasConsent dit si la commerçante a donné son accord ; sans lui, aucun envoi automatique (FR-018).
func (e *Engine) HasConsent(merchantID string) bool {
	_, ok := e.ConsentOf(merchantID)
	return ok
}
