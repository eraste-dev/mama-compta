package conversation

import "errors"

const (
	// maxRepliesPerSession borne la mémoire des réponses rejouables (anti-doublon).
	maxRepliesPerSession = 200
	// maxSessions borne le nombre de commerçantes suivies en mémoire (démonstration).
	maxSessions = 1000
)

// ErrTooManySessions signale que la mémoire de démonstration est pleine.
var ErrTooManySessions = errors.New("trop de commerçantes en mémoire")

// remember garde la réponse d'un message ; au-delà du plafond, la plus ancienne
// est oubliée : un doublon très tardif serait alors traité comme un nouveau message.
func (s *session) remember(id, reply string) {
	if len(s.replyOrder) >= maxRepliesPerSession {
		delete(s.replies, s.replyOrder[0])
		s.replyOrder = s.replyOrder[1:]
	}
	s.replies[id] = reply
	s.replyOrder = append(s.replyOrder, id)
}
