package aiconfig

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"mamancompta/internal/config"
)

// Les noms saisis sont bornés : un nom est écrit dans le journal d'audit, il ne doit pas pouvoir porter une clé.
var (
	providerName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,39}$`)
	modelName    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/-]{0,63}$`)
	keyEnvName   = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}$`)
	efforts      = []string{"", "none", "low", "medium", "high"}
)

// maxKeyLength borne une clé : les clés des fournisseurs courants font moins de 200 caractères.
const maxKeyLength = 512

// ProviderInput est la demande de création (ID vide) ou de modification d'un fournisseur.
type ProviderInput struct {
	ID           string
	Name         string
	Type         string
	BaseURL      string
	APIKeyEnv    string
	ExternalData bool
	// APIKey est la clé saisie : en écriture seule, vide pour garder celle qui existe. Elle n'est jamais relue,
	// jamais journalisée (FR-042, NFR-005). ClearKey retire la clé enregistrée.
	APIKey   string
	ClearKey bool
}

// ModelInput est la demande de création (ID vide) ou de modification d'un modèle.
type ModelInput struct {
	ID              string
	ProviderID      string
	Name            string
	Kind            Kind
	ReasoningEffort string
}

// SaveProvider crée ou modifie un fournisseur. Une modification qui touche l'adresse, la clé ou la sortie des
// données remet à zéro le test de ses modèles. Retourne l'identifiant. Erreurs : refus listés dans types.go.
func (s *Service) SaveProvider(ctx context.Context, in ProviderInput, actor string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	providers, _, err := s.index(ctx)
	if err != nil {
		return "", err
	}
	previous, exists := providers[in.ID]
	if err := s.checkProvider(in, previous, exists, providers); err != nil {
		return "", s.refuse(actor, "provider_save", in.Name, err)
	}
	sealed, err := s.sealKey(in)
	if err != nil {
		return "", s.refuse(actor, "provider_save", in.Name, err)
	}
	if exists && s.touchesLocalOnly(ctx, previous, in) {
		return "", s.refuse(actor, "provider_save", in.Name, ErrLocalOnly)
	}
	id := in.ID
	if !exists {
		id = newID()
	}
	provider := Provider{ID: id, Name: in.Name, Type: in.Type, BaseURL: in.BaseURL, APIKeyEnv: in.APIKeyEnv,
		ExternalData: in.ExternalData, KeySealed: previous.KeySealed}
	if err := s.record(actor, "provider_save", in.Name, "ok", ""); err != nil {
		return "", err
	}
	if err := s.d.Repo.SaveProvider(ctx, provider); err != nil {
		return "", err
	}
	keyChanged := in.APIKey != "" || (in.ClearKey && previous.KeySealed != "")
	if keyChanged {
		if err := s.d.Repo.SetProviderKey(ctx, id, sealed); err != nil {
			return "", err
		}
	}
	if exists && (keyChanged || changed(previous, provider)) {
		if err := s.d.Repo.ResetTests(ctx, id); err != nil {
			return "", err
		}
	}
	return id, s.applyAll(ctx)
}

func changed(a, b Provider) bool {
	return a.BaseURL != b.BaseURL || a.APIKeyEnv != b.APIKeyEnv || a.ExternalData != b.ExternalData || a.Type != b.Type
}

// checkProvider valide le nom, l'adaptateur, l'adresse et la variable de clé.
func (s *Service) checkProvider(in ProviderInput, previous Provider, exists bool, all map[string]Provider) error {
	if in.ID != "" && !exists {
		return ErrUnknownProvider
	}
	if !providerName.MatchString(in.Name) {
		return ErrInvalidName
	}
	for id, other := range all {
		if other.Name == in.Name && id != in.ID {
			return ErrDuplicate
		}
	}
	if err := config.CheckProvider(in.Type, in.BaseURL, in.ExternalData); err != nil {
		return ErrInvalidAddress
	}
	if in.APIKeyEnv == "" {
		return nil
	}
	if !keyEnvName.MatchString(in.APIKeyEnv) {
		return ErrInvalidSetting
	}
	// Une variable introuvable est refusée, sauf si une clé est déjà saisie ou fournie : elle sert alors à sa place.
	hasKey := in.APIKey != "" || (exists && previous.KeySealed != "" && !in.ClearKey)
	if !hasKey && s.d.Getenv(in.APIKeyEnv) == "" {
		return ErrKeyMissing
	}
	return nil
}

// sealKey contrôle la clé saisie et la chiffre. Retourne « » quand il n'y a rien à écrire (champ vide, ou retrait).
// Erreurs : ErrKeyStorageOff (pas de clé maître), ErrInvalidSetting (forme refusée). Jamais la clé dans l'erreur.
func (s *Service) sealKey(in ProviderInput) (string, error) {
	if in.APIKey == "" {
		return "", nil
	}
	if s.d.Sealer == nil {
		return "", ErrKeyStorageOff
	}
	if len(in.APIKey) > maxKeyLength || strings.ContainsFunc(in.APIKey, unicode.IsSpace) || strings.ContainsFunc(in.APIKey, unicode.IsControl) {
		return "", ErrInvalidSetting
	}
	return s.d.Sealer.Seal(in.APIKey)
}

// touchesLocalOnly dit si la modification ferait sortir les données d'un fournisseur d'une action « sur la machine ».
func (s *Service) touchesLocalOnly(ctx context.Context, previous Provider, in ProviderInput) bool {
	if !in.ExternalData || previous.ExternalData {
		return false
	}
	return s.usedByLocalOnly(ctx, previous.ID)
}

// usedByLocalOnly dit si un modèle du fournisseur est dans la liste d'une action réservée à la machine.
func (s *Service) usedByLocalOnly(ctx context.Context, providerID string) bool {
	_, models, err := s.index(ctx)
	if err != nil {
		return true
	}
	for _, info := range Actions {
		ids, _ := s.d.Repo.Chain(ctx, info.Action)
		for _, id := range ids {
			if info.LocalOnly && models[id].ProviderID == providerID {
				return true
			}
		}
	}
	return false
}

// DeleteProvider retire un fournisseur et ses modèles, s'ils ne sont dans aucune liste.
func (s *Service) DeleteProvider(ctx context.Context, id, actor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	providers, models, err := s.index(ctx)
	if err != nil {
		return err
	}
	provider, ok := providers[id]
	if !ok {
		return ErrUnknownProvider
	}
	for _, m := range models {
		if m.ProviderID == id && s.inAChain(ctx, m.ID) {
			return s.refuse(actor, "provider_delete", provider.Name, ErrInUse)
		}
	}
	if err := s.record(actor, "provider_delete", provider.Name, "ok", ""); err != nil {
		return err
	}
	return s.d.Repo.DeleteProvider(ctx, id)
}

// inAChain dit si un modèle figure dans la liste d'une action.
func (s *Service) inAChain(ctx context.Context, modelID string) bool {
	for _, info := range Actions {
		ids, err := s.d.Repo.Chain(ctx, info.Action)
		if err != nil || slices.Contains(ids, modelID) {
			return true
		}
	}
	return false
}

// SaveModel crée ou modifie un modèle ; toute modification remet son test à zéro. Retourne l'identifiant.
func (s *Service) SaveModel(ctx context.Context, in ModelInput, actor string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	providers, models, err := s.index(ctx)
	if err != nil {
		return "", err
	}
	provider, hasProvider := providers[in.ProviderID]
	previous, exists := models[in.ID]
	if err := checkModel(in, hasProvider, exists, provider, models); err != nil {
		return "", s.refuse(actor, "model_save", in.Name, err)
	}
	id := in.ID
	if !exists {
		id = newID()
	}
	if err := s.record(actor, "model_save", in.Name, "ok", ""); err != nil {
		return "", err
	}
	model := Model{ID: id, ProviderID: in.ProviderID, Name: in.Name, Kind: in.Kind, ReasoningEffort: in.ReasoningEffort,
		CreatedAt: previous.CreatedAt}
	if !exists {
		model.CreatedAt = s.d.Now().UTC()
	}
	if exists && previous.Name == model.Name && previous.Kind == model.Kind && previous.ReasoningEffort == model.ReasoningEffort {
		model.TestedAt = previous.TestedAt // rien n'a changé : le test reste valable
		model.LatencyMs = previous.LatencyMs
	}
	if err := s.d.Repo.SaveModel(ctx, model); err != nil {
		return "", err
	}
	return id, s.applyAll(ctx)
}

// checkModel valide un modèle : fournisseur connu, nom, genre, effort, unicité du nom chez ce fournisseur.
func checkModel(in ModelInput, hasProvider, exists bool, provider Provider, all map[string]Model) error {
	switch {
	case !hasProvider:
		return ErrUnknownProvider
	case in.ID != "" && !exists:
		return ErrUnknownModel
	case !modelName.MatchString(in.Name):
		return ErrInvalidName
	case !slices.Contains([]Kind{KindText, KindEmbedding, KindSpeech}, in.Kind) || !slices.Contains(efforts, in.ReasoningEffort):
		return ErrInvalidSetting
	case config.CheckModel(in.Name, provider.ExternalData) != nil:
		return ErrInvalidAddress
	}
	for id, other := range all {
		if other.ProviderID == in.ProviderID && other.Name == in.Name && id != in.ID {
			return ErrDuplicate
		}
	}
	return nil
}

// DeleteModel retire un modèle qui n'est dans aucune liste.
func (s *Service) DeleteModel(ctx context.Context, id, actor string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, models, err := s.index(ctx)
	if err != nil {
		return err
	}
	model, ok := models[id]
	if !ok {
		return ErrUnknownModel
	}
	if s.inAChain(ctx, id) {
		return s.refuse(actor, "model_delete", model.Name, ErrInUse)
	}
	if err := s.record(actor, "model_delete", model.Name, "ok", ""); err != nil {
		return err
	}
	return s.d.Repo.DeleteModel(ctx, id)
}

// applyAll remet en service la chaîne de chaque action (un changement de fournisseur peut toucher plusieurs).
func (s *Service) applyAll(ctx context.Context) error {
	for _, info := range Actions {
		if err := s.applyAction(ctx, info.Action); err != nil {
			return err
		}
	}
	return nil
}
