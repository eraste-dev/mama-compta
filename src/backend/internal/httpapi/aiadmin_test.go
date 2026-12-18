package httpapi

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"mamancompta/internal/aiconfig"
)

// fakeAI note les demandes transmises et rend l'erreur demandée.
type fakeAI struct {
	err       error
	chains    []aiconfig.ChainRequest
	providers []aiconfig.ProviderInput
	models    []aiconfig.ModelInput
	deleted   []string
}

func (f *fakeAI) View(context.Context) (aiconfig.View, error) {
	return aiconfig.View{Providers: []aiconfig.ProviderView{{ID: "p1", Name: "local"}}, Actions: []aiconfig.ActionView{}}, f.err
}
func (f *fakeAI) SaveProvider(_ context.Context, in aiconfig.ProviderInput, _ string) (string, error) {
	f.providers = append(f.providers, in)
	return "p1", f.err
}
func (f *fakeAI) DeleteProvider(_ context.Context, id, _ string) error {
	f.deleted = append(f.deleted, id)
	return f.err
}
func (f *fakeAI) SaveModel(_ context.Context, in aiconfig.ModelInput, _ string) (string, error) {
	f.models = append(f.models, in)
	return "m1", f.err
}
func (f *fakeAI) DeleteModel(_ context.Context, id, _ string) error {
	f.deleted = append(f.deleted, id)
	return f.err
}
func (f *fakeAI) Test(context.Context, string, string) (aiconfig.TestResult, error) {
	return aiconfig.TestResult{OK: true, Detail: "ok"}, f.err
}
func (f *fakeAI) AvailableModels(context.Context, string) ([]string, error) {
	return []string{"alpha", "beta"}, f.err
}
func (f *fakeAI) SetChain(_ context.Context, req aiconfig.ChainRequest, _ string) error {
	f.chains = append(f.chains, req)
	return f.err
}

func aiRouter(f *fakeAI) http.Handler {
	return NewRouter(Config{Administration: &fakeAdmin{}, AIConfig: f})
}

func aiCall(router http.Handler, method, path, body string) (int, string) {
	got := adminRequest{method: method, path: "/api/admin/ai" + path, cookie: "jeton-valide", body: body}.send(router)
	return got.Code, got.Body.String()
}

// FR-042 : sans service, ces adresses n'existent pas ; sans session, elles refusent.
func TestAIRoutesAreAbsentWithoutServiceAndRefuseAnonymousCalls(t *testing.T) {
	absent := adminRequest{method: http.MethodGet, path: "/api/admin/ai", cookie: "jeton-valide"}.send(adminRouter(&fakeAdmin{}))
	anonymous := adminRequest{method: http.MethodGet, path: "/api/admin/ai"}.send(aiRouter(&fakeAI{}))
	if absent.Code != http.StatusNotFound || anonymous.Code != http.StatusUnauthorized {
		t.Fatalf("%d %d", absent.Code, anonymous.Code)
	}
}

func TestTheAdminSeesTheConfiguration(t *testing.T) {
	code, body := aiCall(aiRouter(&fakeAI{}), http.MethodGet, "", "")
	if code != http.StatusOK || !strings.Contains(body, `"name":"local"`) {
		t.Fatalf("%d %s", code, body)
	}
}

// FR-042 : les réglages d'un fournisseur et d'un modèle sont transmis tels quels, sans champ de clé.
func TestProviderAndModelSettingsAreForwarded(t *testing.T) {
	f := &fakeAI{}
	router := aiRouter(f)

	aiCall(router, http.MethodPost, "/providers", `{"name":"online","type":"openai_compatible","baseUrl":"https://x.example/v1","apiKeyEnv":"LLM_API_KEY","externalData":true}`)
	aiCall(router, http.MethodPost, "/providers/p1/models", `{"name":"grand","kind":"text","reasoningEffort":"none"}`)
	aiCall(router, http.MethodPut, "/models/m1", `{"name":"grand","kind":"text","providerId":"p1"}`)

	if len(f.providers) != 1 || f.providers[0].APIKeyEnv != "LLM_API_KEY" || !f.providers[0].ExternalData {
		t.Fatalf("fournisseur : %+v", f.providers)
	}
	if len(f.models) != 2 || f.models[0].ProviderID != "p1" || f.models[1].ID != "m1" || f.models[1].ProviderID != "p1" {
		t.Fatalf("modèles : %+v", f.models)
	}
}

// FR-043 : la liste est celle du corps, dans l'ordre.
func TestAChainIsForwardedInOrder(t *testing.T) {
	f := &fakeAI{}

	code, _ := aiCall(aiRouter(f), http.MethodPut, "/actions/understanding", `{"modelIds":["m2","m1"],"acceptsExternalData":true}`)

	want := []string{"m2", "m1"}
	if code != http.StatusOK || len(f.chains) != 1 || f.chains[0].Action != aiconfig.Understanding ||
		f.chains[0].ModelIDs[0] != want[0] || f.chains[0].ModelIDs[1] != want[1] || !f.chains[0].AcceptsExternalData {
		t.Fatalf("%d %+v", code, f.chains)
	}
}

func TestDeletionsAreForwarded(t *testing.T) {
	f := &fakeAI{}
	router := aiRouter(f)

	c1, _ := aiCall(router, http.MethodDelete, "/providers/p1", "")
	c2, _ := aiCall(router, http.MethodDelete, "/models/m1", "")

	if c1 != http.StatusNoContent || c2 != http.StatusNoContent || len(f.deleted) != 2 {
		t.Fatalf("%d %d %v", c1, c2, f.deleted)
	}
}

func TestRefusalsHaveClearCodes(t *testing.T) {
	cases := map[error]struct {
		status int
		code   string
	}{
		aiconfig.ErrNotTested:       {http.StatusConflict, "not_tested"},
		aiconfig.ErrConsentRequired: {http.StatusConflict, "consent_required"},
		aiconfig.ErrLocalOnly:       {http.StatusConflict, "local_only"},
		aiconfig.ErrInUse:           {http.StatusConflict, "in_use"},
		aiconfig.ErrInvalidAddress:  {http.StatusBadRequest, "invalid_address"},
		aiconfig.ErrUnknownModel:    {http.StatusNotFound, "unknown_model"},
	}
	for err, want := range cases {
		code, body := aiCall(aiRouter(&fakeAI{err: err}), http.MethodPut, "/actions/chat", `{"modelIds":["m1"]}`)
		if code != want.status || !strings.Contains(body, want.code) {
			t.Errorf("%v : %d %s", err, code, body)
		}
	}
}

func TestAnUnexpectedFailureDoesNotLeakDetailsOnAIRoutes(t *testing.T) {
	code, body := aiCall(aiRouter(&fakeAI{err: context.DeadlineExceeded}), http.MethodGet, "", "")
	if code != http.StatusInternalServerError || strings.Contains(body, "deadline") {
		t.Fatalf("%d %s", code, body)
	}
}

func TestMalformedAIIdentifiersAndBodiesAreRefused(t *testing.T) {
	router := aiRouter(&fakeAI{})
	for _, c := range []struct{ method, path, body string }{
		{http.MethodPut, "/actions/Chat%20x", `{"modelIds":[]}`},
		{http.MethodPut, "/actions/chat", `{"modelIds":["../x"]}`},
		{http.MethodPost, "/providers", `{"name":"a"}`},
		{http.MethodPut, "/models/m1", `{"name":"a","kind":"text"}`},
		{http.MethodDelete, "/providers/..%2Fx", ""},
	} {
		if code, _ := aiCall(router, c.method, c.path, c.body); code != http.StatusBadRequest && code != http.StatusNotFound {
			t.Errorf("%s %s : %d", c.method, c.path, code)
		}
	}
}

// NFR-005 : un autre site ne peut pas modifier la configuration, y compris par PUT et DELETE.
func TestCrossOriginAIWritesAreRefused(t *testing.T) {
	f := &fakeAI{}
	router := aiRouter(f)
	for _, c := range []struct{ method, path, body string }{
		{http.MethodPut, "/api/admin/ai/actions/understanding", `{"modelIds":[]}`},
		{http.MethodDelete, "/api/admin/ai/providers/p1", ""},
		{http.MethodPost, "/api/admin/ai/providers", `{"name":"a","type":"t","baseUrl":"http://x"}`},
	} {
		got := adminRequest{method: c.method, path: c.path, cookie: "jeton-valide", origin: "http://evil.example", body: c.body}.send(router)
		if got.Code != http.StatusForbidden {
			t.Errorf("%s : %d", c.method, got.Code)
		}
	}
	if len(f.chains)+len(f.providers)+len(f.deleted) != 0 {
		t.Fatal("une demande d'un autre site est passée")
	}
}

// FR-042 : la liste des modèles d'un fournisseur se lit ; un identifiant invalide ou une panne sont refusés proprement.
func TestTheAdminCanListAProvidersModels(t *testing.T) {
	code, body := aiCall(aiRouter(&fakeAI{}), http.MethodGet, "/providers/p1/available-models", "")
	if code != http.StatusOK || !strings.Contains(body, `"models":["alpha","beta"]`) {
		t.Fatalf("%d %s", code, body)
	}
	if code, _ := aiCall(aiRouter(&fakeAI{}), http.MethodGet, "/providers/../available-models", ""); code == http.StatusOK {
		t.Fatal("un identifiant invalide ne doit pas passer")
	}
	if code, body := aiCall(aiRouter(&fakeAI{err: aiconfig.ErrUnreachable}), http.MethodGet, "/providers/p1/available-models", ""); code != http.StatusBadGateway || !strings.Contains(body, "unreachable") {
		t.Fatalf("%d %s", code, body)
	}
}

// FR-042, NFR-005 : la clé saisie est transmise au service, et rien dans la réponse ne la répète.
func TestAKeyIsForwardedButNeverEchoed(t *testing.T) {
	f := &fakeAI{}
	code, body := aiCall(aiRouter(f), http.MethodPost, "/providers",
		`{"name":"online","type":"openai_compatible","baseUrl":"https://api.example.com/v1","externalData":true,"apiKey":"sk-clef-fictive-123"}`)
	if code != http.StatusOK || len(f.providers) != 1 || f.providers[0].APIKey != "sk-clef-fictive-123" {
		t.Fatalf("%d %s %+v", code, body, f.providers)
	}
	if strings.Contains(body, "clef-fictive") {
		t.Fatalf("clé renvoyée : %s", body)
	}
}

func TestRemovingAKeyIsForwarded(t *testing.T) {
	f := &fakeAI{}
	aiCall(aiRouter(f), http.MethodPut, "/providers/p1",
		`{"name":"online","type":"openai_compatible","baseUrl":"https://api.example.com/v1","clearKey":true}`)
	if len(f.providers) != 1 || !f.providers[0].ClearKey || f.providers[0].APIKey != "" {
		t.Fatalf("%+v", f.providers)
	}
}

func TestAKeyThatIsTooLongIsRefusedBeforeTheService(t *testing.T) {
	f := &fakeAI{}
	code, _ := aiCall(aiRouter(f), http.MethodPost, "/providers",
		`{"name":"online","type":"openai_compatible","baseUrl":"https://api.example.com/v1","apiKey":"`+strings.Repeat("x", 600)+`"}`)
	if code != http.StatusBadRequest || len(f.providers) != 0 {
		t.Fatalf("%d %+v", code, f.providers)
	}
}

func TestStorageOffIsExplained(t *testing.T) {
	code, body := aiCall(aiRouter(&fakeAI{err: aiconfig.ErrKeyStorageOff}), http.MethodPost, "/providers",
		`{"name":"online","type":"openai_compatible","baseUrl":"https://api.example.com/v1","apiKey":"k"}`)
	if code != http.StatusConflict || !strings.Contains(body, "key_storage_off") {
		t.Fatalf("%d %s", code, body)
	}
}
