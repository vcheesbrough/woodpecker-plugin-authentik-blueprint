package authentik

import "testing"

func TestParseBlueprintApplyStatusJSON(t *testing.T) {
	t.Parallel()
	cases := []struct {
		raw  string
		want string
	}{
		{`{"pk":"x","status":"successful"}`, "successful"},
		{`{"pk":"x","lastAppliedStatus":"successful"}`, "successful"},
		{`{"pk":"x","last_applied_status":"error"}`, "error"},
		{`{"pk":"x"}`, ""},
	}
	for _, tc := range cases {
		got, err := parseBlueprintApplyStatusJSON([]byte(tc.raw))
		if err != nil {
			t.Fatalf("raw=%s: %v", tc.raw, err)
		}
		if got != tc.want {
			t.Errorf("raw=%s: got %q want %q", tc.raw, got, tc.want)
		}
	}
}
