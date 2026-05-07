package utils

import "testing"

func TestSubstituteVarsSuccess(t *testing.T) {
	rendered, err := SubstituteVars("client_secret: ${SECRET}", map[string]string{
		"SECRET": "abc123",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if rendered != "client_secret: abc123" {
		t.Fatalf("unexpected output: %q", rendered)
	}
}

func TestSubstituteVarsUnresolved(t *testing.T) {
	_, err := SubstituteVars("client_secret: ${SECRET}", map[string]string{})
	if err == nil {
		t.Fatal("expected unresolved placeholder error")
	}
}
