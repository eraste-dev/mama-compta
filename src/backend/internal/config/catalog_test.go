package config

import "testing"

const twoProviders = `
llm:
  active: local
  providers:
    online: {type: openai_compatible, base_url: "https://api.example.com/v1", model: big, api_key_env: ONLINE_KEY, external_data: true}
    local: {type: openai_compatible, base_url: "http://localhost:11434/v1", model: small}
    broken: {type: magic, base_url: "http://localhost/v1", model: m}
stt:
  active: rules
`

// FR-028 : le back-office propose les fournisseurs décrits, jamais d'autres.
func TestCatalogListsValidProvidersSortedByName(t *testing.T) {
	loaded, err := parse([]byte(twoProviders), noEnv)
	if err != nil {
		t.Fatal(err)
	}
	got := loaded.Catalog[RoleLLM]
	if len(got) != 2 || got[0].Name != "local" || got[1].Name != "online" {
		t.Fatalf("catalogue : %+v", got)
	}
	if loaded.Active[RoleLLM] != "local" || loaded.Active[RoleSTT] != Rules {
		t.Fatalf("actifs : %+v", loaded.Active)
	}
}

// FR-030 : une clé absente ne bloque pas le démarrage mais interdit l'activation.
func TestCatalogFlagsMissingKeyAndExternalData(t *testing.T) {
	loaded, err := parse([]byte(twoProviders), noEnv)
	if err != nil {
		t.Fatal(err)
	}
	online := loaded.Catalog[RoleLLM][1]
	if !online.KeyMissing || !online.ExternalData || online.APIKey != "" {
		t.Fatalf("online : %+v", online)
	}
	if local := loaded.Catalog[RoleLLM][0]; local.KeyMissing || local.ExternalData {
		t.Fatalf("local : %+v", local)
	}
}

func TestCatalogResolvesTheKeyWhenPresent(t *testing.T) {
	env := func(name string) string { return map[string]string{"ONLINE_KEY": "k"}[name] }
	loaded, err := parse([]byte(twoProviders), env)
	if err != nil {
		t.Fatal(err)
	}
	if online := loaded.Catalog[RoleLLM][1]; online.KeyMissing || online.APIKey != "k" {
		t.Fatalf("online : %+v", online)
	}
}

func TestNoFileGivesEmptyCatalogAndRules(t *testing.T) {
	loaded, _ := Load("", noEnv)
	if len(loaded.Catalog[RoleLLM]) != 0 || loaded.Active[RoleLLM] != Rules {
		t.Fatalf("%+v", loaded)
	}
}
