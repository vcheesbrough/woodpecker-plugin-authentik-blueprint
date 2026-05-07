package authentik

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// BlueprintDiagnostics is a read-only snapshot from GET /api/v3/managed/blueprints/{pk}/.
// See authentik.blueprints.api.BlueprintInstanceSerializer (status, last_applied, metadata, ...).
type BlueprintDiagnostics struct {
	Status            string
	LastApplied       string
	LastAppliedHash   string
	ManagedModelCount int
	MetadataPreview   string
}

const metadataLogMaxRunes = 400

// ParseBlueprintDiagnostics decodes an Authentik managed-blueprint JSON body.
func ParseBlueprintDiagnostics(body []byte) (BlueprintDiagnostics, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return BlueprintDiagnostics{}, fmt.Errorf("decode blueprint JSON: %w", err)
	}

	status, err := parseBlueprintApplyStatusJSON(body)
	if err != nil {
		return BlueprintDiagnostics{}, err
	}

	d := BlueprintDiagnostics{Status: status}
	if s, ok := rawStringField(m, "last_applied", "lastApplied"); ok {
		d.LastApplied = s
	}
	if s, ok := rawStringField(m, "last_applied_hash", "lastAppliedHash"); ok {
		d.LastAppliedHash = s
	}
	if n, ok := rawArrayLen(m, "managed_models", "managedModels"); ok {
		d.ManagedModelCount = n
	}
	if raw, ok := rawFirstKey(m, "metadata"); ok {
		d.MetadataPreview = truncateJSONPreview(raw, metadataLogMaxRunes)
	}

	return d, nil
}

func rawStringField(m map[string]json.RawMessage, keys ...string) (string, bool) {
	for _, key := range keys {
		raw, ok := m[key]
		if !ok || len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			continue
		}
		return s, true
	}
	return "", false
}

func rawArrayLen(m map[string]json.RawMessage, keys ...string) (int, bool) {
	for _, key := range keys {
		raw, ok := m[key]
		if !ok || len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var arr []json.RawMessage
		if err := json.Unmarshal(raw, &arr); err != nil {
			continue
		}
		return len(arr), true
	}
	return 0, false
}

func rawFirstKey(m map[string]json.RawMessage, keys ...string) (json.RawMessage, bool) {
	for _, key := range keys {
		raw, ok := m[key]
		if !ok || len(raw) == 0 || string(raw) == "null" {
			continue
		}
		return raw, true
	}
	return nil, false
}

func truncateJSONPreview(raw json.RawMessage, maxRunes int) string {
	buf := &bytes.Buffer{}
	if err := json.Compact(buf, raw); err != nil {
		return "<metadata: invalid json>"
	}
	s := buf.String()
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes]) + "…"
}

// DiagnosticsLogString is a single human-readable line for stdout (no blueprint content).
func DiagnosticsLogString(prefix string, pk string, d BlueprintDiagnostics) string {
	var b strings.Builder
	_, _ = fmt.Fprintf(&b, "%s blueprint_instance=%q status=%q", prefix, pk, d.Status)
	if d.LastApplied != "" {
		_, _ = fmt.Fprintf(&b, " last_applied=%q", d.LastApplied)
	}
	if d.LastAppliedHash != "" {
		hash := d.LastAppliedHash
		if len(hash) > 16 {
			hash = hash[:16] + "…"
		}
		_, _ = fmt.Fprintf(&b, " last_applied_hash_prefix=%q", hash)
	}
	if d.ManagedModelCount > 0 {
		_, _ = fmt.Fprintf(&b, " managed_models=%d", d.ManagedModelCount)
	}
	if d.MetadataPreview != "" {
		_, _ = fmt.Fprintf(&b, " metadata=%s", d.MetadataPreview)
	}
	return b.String()
}
