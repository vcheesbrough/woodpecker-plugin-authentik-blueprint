//go:build e2e

package e2e

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/plugin"
	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/types"
)

func TestEndToEndWithMockAuthentik(t *testing.T) {
	t.Helper()

	var (
		created   bool
		applied   bool
		rendered  string
		statusHit int
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3/managed/blueprints/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"results":[]}`))
		case http.MethodPost:
			created = true
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			if content, ok := payload["content"].(string); ok {
				rendered = content
			}
			_, _ = w.Write([]byte(`{"pk":"e2e-blueprint"}`))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/v3/managed/blueprints/e2e-blueprint/apply/", func(w http.ResponseWriter, r *http.Request) {
		applied = true
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("/api/v3/managed/blueprints/e2e-blueprint/", func(w http.ResponseWriter, r *http.Request) {
		statusHit++
		status := "unknown"
		if statusHit > 1 {
			status = "successful"
		}
		_, _ = w.Write([]byte(`{"status":"` + status + `"}`))
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	tmpDir := t.TempDir()
	blueprintPath := filepath.Join(tmpDir, "blueprint.yaml")
	if err := os.WriteFile(blueprintPath, []byte("client_secret: ${CLIENT_SECRET}\n"), 0o644); err != nil {
		t.Fatalf("write blueprint: %v", err)
	}

	cfg := types.Config{
		APIURL:              server.URL,
		APIToken:            "token",
		File:                blueprintPath,
		InstanceName:        "bored",
		Vars:                map[string]string{"CLIENT_SECRET": "super-secret"},
		PollIntervalSeconds: 1,
		TimeoutSeconds:      5,
		Quiet:               true,
	}

	if err := plugin.Run(context.Background(), cfg); err != nil {
		t.Fatalf("plugin run failed: %v", err)
	}
	if !created || !applied {
		t.Fatalf("expected create and apply to be called, got created=%v applied=%v", created, applied)
	}
	if rendered != "client_secret: super-secret\n" {
		t.Fatalf("unexpected rendered content: %q", rendered)
	}

	reportDir := "test/e2e/_artifacts"
	_ = os.MkdirAll(reportDir, 0o755)
	report := []byte("e2e mock run successful\n")
	_ = os.WriteFile(filepath.Join(reportDir, "report.txt"), report, 0o644)

	time.Sleep(10 * time.Millisecond)
}
