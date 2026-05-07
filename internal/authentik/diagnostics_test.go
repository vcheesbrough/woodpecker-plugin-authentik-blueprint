package authentik

import (
	"strings"
	"testing"
)

func TestParseBlueprintDiagnostics(t *testing.T) {
	t.Parallel()
	raw := `{
	  "pk": "abc",
	  "status": "successful",
	  "last_applied": "2026-05-07T12:00:00Z",
	  "last_applied_hash": "deadbeefcafef00d",
	  "managed_models": ["oauth2.oauth2provider", "oauth2.application"],
	  "metadata": {"name": "demo", "labels": {"env": "test"}}
	}`
	d, err := ParseBlueprintDiagnostics([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if d.Status != "successful" {
		t.Fatalf("status: got %q", d.Status)
	}
	if d.LastApplied != "2026-05-07T12:00:00Z" {
		t.Fatalf("last_applied: got %q", d.LastApplied)
	}
	if d.LastAppliedHash != "deadbeefcafef00d" {
		t.Fatalf("hash: got %q", d.LastAppliedHash)
	}
	if d.ManagedModelCount != 2 {
		t.Fatalf("managed models: got %d", d.ManagedModelCount)
	}
	if !strings.Contains(d.MetadataPreview, `"name":"demo"`) {
		t.Fatalf("metadata preview: %q", d.MetadataPreview)
	}
}

func TestDiagnosticsLogString(t *testing.T) {
	t.Parallel()
	line := DiagnosticsLogString("[authentik]", "pk-1", BlueprintDiagnostics{
		Status:            "warning",
		LastApplied:       "2026-01-02T00:00:00Z",
		LastAppliedHash:   "0123456789abcdef",
		ManagedModelCount: 3,
		MetadataPreview:   `{"k":"v"}`,
	})
	if !strings.Contains(line, `blueprint_instance="pk-1"`) {
		t.Fatalf("line: %s", line)
	}
	if !strings.Contains(line, `status="warning"`) {
		t.Fatalf("line: %s", line)
	}
}
