package compbench

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// HTTPSubject mesure l'application réelle par son API publique : ce qui est mesuré est exactement ce que
// l'interface et WhatsApp recevraient, avec le fournisseur actif au moment du passage.
//
// Pattern : Adapter (Subject sur l'API HTTP). Chaque phrase part d'une commerçante neuve, déjà consentante,
// pour qu'aucune phrase n'influence la suivante ; on ne confirme jamais, donc rien n'est écrit au journal.
type HTTPSubject struct {
	BaseURL string
	// Host est le nom présenté à l'API, qui n'accepte que le poste local (protection contre le « DNS rebinding »).
	Host   string
	Client *http.Client
}

// NewHTTPSubject prépare un sujet avec un délai d'attente par requête.
func NewHTTPSubject(baseURL string) *HTTPSubject {
	return &HTTPSubject{BaseURL: baseURL, Host: "localhost", Client: &http.Client{Timeout: 3 * time.Minute}}
}

// Understand voir Subject. Erreurs : API injoignable, refus ou réponse hors format.
func (h *HTTPSubject) Understand(ctx context.Context, text string) (Observed, error) {
	var merchant struct {
		ID string `json:"merchantId"`
	}
	if err := h.post(ctx, "/api/merchants", struct{}{}, &merchant); err != nil {
		return Observed{}, err
	}
	for _, setup := range []string{"bonjour", "oui, je suis d'accord"} {
		if _, err := h.say(ctx, merchant.ID, setup); err != nil {
			return Observed{}, err
		}
	}
	started := time.Now()
	reply, err := h.say(ctx, merchant.ID, text)
	if err != nil {
		return Observed{}, err
	}
	observed := Classify(reply.Reply, reply.Expects, reply.kind(), reply.amount())
	observed.Elapsed = time.Since(started)
	return observed, nil
}

type apiReply struct {
	Reply    string `json:"reply"`
	Expects  string `json:"expects"`
	Proposal *struct {
		Kind   string `json:"kind"`
		Amount int64  `json:"amount"`
	} `json:"proposal"`
}

func (r apiReply) kind() string {
	if r.Proposal == nil {
		return ""
	}
	return r.Proposal.Kind
}

func (r apiReply) amount() int64 {
	if r.Proposal == nil {
		return 0
	}
	return r.Proposal.Amount
}

func (h *HTTPSubject) say(ctx context.Context, merchant, text string) (apiReply, error) {
	var reply apiReply
	body := map[string]string{"merchantId": merchant, "messageId": rand.Text(), "text": text}
	return reply, h.post(ctx, "/api/messages", body, &reply)
}

func (h *HTTPSubject) post(ctx context.Context, path string, body, into any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, h.BaseURL+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	request.Host = h.Host
	request.Header.Set("Content-Type", "application/json")
	response, err := h.Client.Do(request)
	if err != nil {
		return fmt.Errorf("API injoignable : %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode >= 300 {
		return fmt.Errorf("l'API a refusé %s (code %d)", path, response.StatusCode)
	}
	return json.NewDecoder(response.Body).Decode(into)
}
