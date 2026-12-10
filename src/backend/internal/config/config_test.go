package config

import (
	"strings"
	"testing"
)

func noEnv(string) string { return "" }

func TestNoFileMeansRulesOnly(t *testing.T) {
	loaded, err := Load("", noEnv)

	if err != nil || loaded.Provider != nil {
		t.Fatalf("attendu : règles seules ; %v %v", loaded, err)
	}
}

func TestLocalProviderIsAccepted(t *testing.T) {
	loaded, err := parse([]byte(`
llm:
  active: local
  providers:
    local: {type: openai_compatible, base_url: "http://host.docker.internal:11434/v1", model: "m:2b"}
`), noEnv)

	if err != nil || loaded.Provider == nil || loaded.Provider.Model != "m:2b" {
		t.Fatalf("%v %v", loaded, err)
	}
}

func TestKeyIsReadFromTheEnvironment(t *testing.T) {
	env := func(name string) string { return map[string]string{"MY_KEY": "k"}[name] }

	loaded, err := parse([]byte(`
llm:
  active: far
  providers:
    far: {type: openai_compatible, base_url: "https://api.example.com/v1", model: m, api_key_env: MY_KEY, external_data: true}
`), env)

	if err != nil || loaded.Provider.APIKey != "k" {
		t.Fatalf("%v", err)
	}
}

func TestInvalidSettingsAreRefused(t *testing.T) {
	cases := map[string]struct{ provider, reason string }{
		"distant non déclaré": {`{type: openai_compatible, base_url: "https://api.example.com/v1", model: m}`, "external_data"},
		"modèle cloud":        {`{type: openai_compatible, base_url: "http://localhost:11434/v1", model: "x:cloud"}`, "external_data"},
		"distant en clair":    {`{type: openai_compatible, base_url: "http://api.example.com/v1", model: m, external_data: true}`, "https"},
		"clé écrite en dur":   {`{type: openai_compatible, base_url: "http://localhost/v1", model: m, api_key: abc}`, "api_key"},
		"clé absente":         {`{type: openai_compatible, base_url: "http://localhost/v1", model: m, api_key_env: NONE}`, "NONE"},
		"type inconnu":        {`{type: magic, base_url: "http://localhost/v1", model: m}`, "magic"},
		"sans modèle":         {`{type: openai_compatible, base_url: "http://localhost/v1"}`, "model"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := parse([]byte("llm:\n  active: p\n  providers:\n    p: "+c.provider+"\n"), noEnv)

			if err == nil || !strings.Contains(err.Error(), c.reason) {
				t.Fatalf("erreur attendue contenant %q ; %v", c.reason, err)
			}
		})
	}
}

func TestUnknownActiveProviderIsRefused(t *testing.T) {
	if _, err := parse([]byte("llm: {active: absent}"), noEnv); err == nil {
		t.Fatal("erreur attendue")
	}
}
