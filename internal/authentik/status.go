package authentik

import (
	"encoding/json"
	"fmt"
)

// parseBlueprintApplyStatusJSON extracts the apply outcome field from a managed
// blueprint GET response. Authentik's model field is `status`; some API layers
// or proxies may emit camelCase or legacy names — try all sensible keys.
func parseBlueprintApplyStatusJSON(body []byte) (string, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return "", fmt.Errorf("decode blueprint JSON: %w", err)
	}
	for _, key := range []string{
		"status",
		"lastAppliedStatus",
		"last_applied_status",
	} {
		raw, ok := m[key]
		if !ok || len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			continue
		}
		return s, nil
	}
	return "", nil
}
