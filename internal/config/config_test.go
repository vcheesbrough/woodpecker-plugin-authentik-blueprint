package config

import (
	"os"
	"testing"
)

func TestFromEnvParsesVarsJSON(t *testing.T) {
	t.Setenv("PLUGIN_API_URL", "https://auth.example")
	t.Setenv("PLUGIN_API_TOKEN", "token")
	t.Setenv("PLUGIN_FILE", "authentik/blueprint.yaml")
	t.Setenv("PLUGIN_INSTANCE_NAME", "bored")
	t.Setenv("PLUGIN_VARS", `{"A":"1","B":"2"}`)

	cfg, err := FromEnv()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.Vars["A"] != "1" || cfg.Vars["B"] != "2" {
		t.Fatalf("unexpected vars map: %#v", cfg.Vars)
	}
}

func TestFromCLIParsesVarFlags(t *testing.T) {
	t.Setenv("AUTHENTIK_API_TOKEN", "token")

	cfg, err := FromCLI([]string{
		"--api-url", "https://auth.example",
		"--file", "authentik/blueprint.yaml",
		"--instance-name", "bored",
		"--var", "A=1",
		"--var", "B=2",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.Vars["A"] != "1" || cfg.Vars["B"] != "2" {
		t.Fatalf("unexpected vars map: %#v", cfg.Vars)
	}
}

func TestFromCLIMissingTokenEnv(t *testing.T) {
	_ = os.Unsetenv("AUTHENTIK_API_TOKEN")
	_, err := FromCLI([]string{
		"--api-url", "https://auth.example",
		"--file", "authentik/blueprint.yaml",
		"--instance-name", "bored",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}
}
