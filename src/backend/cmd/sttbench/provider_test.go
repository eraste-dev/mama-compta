package main

import "testing"

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestParseProviderLocal(t *testing.T) {
	name, settings, external, err := parseProvider("local=http://stt:8080/v1,small", env(nil))

	if err != nil || name != "local" || settings.Model != "small" || external || settings.APIKey != "" {
		t.Fatalf("lecture fausse : %q %+v %v %v", name, settings, external, err)
	}
}

func TestParseProviderOnlineReadsKeyFromEnvironment(t *testing.T) {
	_, settings, external, err := parseProvider("en-ligne=https://api.example.com/v1,whisper-1,STT_KEY",
		env(map[string]string{"STT_KEY": "secret"}))

	if err != nil || !external || settings.APIKey != "secret" {
		t.Fatalf("lecture fausse : %+v %v %v", settings, external, err)
	}
}

func TestParseProviderRejectsBadSpecs(t *testing.T) {
	for _, spec := range []string{"", "local", "local=http://stt", "=http://stt,small",
		"x=ftp://stt,small", "x=http://stt,small,ABSENTE", "x=http://stt,small,K,extra"} {
		if _, _, _, err := parseProvider(spec, env(nil)); err == nil {
			t.Errorf("%q devait être refusé", spec)
		}
	}
}
