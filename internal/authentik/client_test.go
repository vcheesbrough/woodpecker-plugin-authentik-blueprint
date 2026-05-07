package authentik

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestUpsertCreatesWhenMissing(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3/managed/blueprints/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"results":[]}`))
		case r.Method == http.MethodPost:
			var payload map[string]any
			_ = json.NewDecoder(r.Body).Decode(&payload)
			if payload["name"] != "bored" {
				t.Fatalf("unexpected name payload: %#v", payload)
			}
			_, _ = w.Write([]byte(`{"pk":"blueprint-1"}`))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient(server.URL, "token")
	pk, created, err := client.UpsertBlueprint(context.Background(), "bored", "x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !created {
		t.Fatal("expected created=true")
	}
	if pk != "blueprint-1" {
		t.Fatalf("unexpected pk: %q", pk)
	}
}

func TestUpsertPatchesWhenExisting(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3/managed/blueprints/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			_, _ = w.Write([]byte(`{"results":[{"pk":"blueprint-2"}]}`))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/v3/managed/blueprints/blueprint-2/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient(server.URL, "token")
	pk, created, err := client.UpsertBlueprint(context.Background(), "bored", "x")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created {
		t.Fatal("expected created=false for patch path")
	}
	if pk != "blueprint-2" {
		t.Fatalf("unexpected pk: %q", pk)
	}
}

func TestApplyAndPollStatus(t *testing.T) {
	statusCalls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3/managed/blueprints/blueprint-3/apply/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})
	mux.HandleFunc("/api/v3/managed/blueprints/blueprint-3/", func(w http.ResponseWriter, r *http.Request) {
		statusCalls++
		status := "unknown"
		if statusCalls > 1 {
			status = "successful"
		}
		_, _ = w.Write([]byte(`{"status":"` + status + `"}`))
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient(server.URL, "token")
	if err := client.TriggerApply(context.Background(), "blueprint-3"); err != nil {
		t.Fatalf("unexpected apply error: %v", err)
	}
	if err := client.WaitForApply(context.Background(), "blueprint-3", 10*time.Millisecond, 200*time.Millisecond, nil); err != nil {
		t.Fatalf("unexpected wait error: %v", err)
	}
}

func TestWaitForApplyFailsOnFailedStatus(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v3/managed/blueprints/blueprint-4/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"error"}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	client := NewClient(server.URL, "token")
	err := client.WaitForApply(context.Background(), "blueprint-4", 10*time.Millisecond, 100*time.Millisecond, nil)
	if err == nil || !strings.Contains(err.Error(), "error") {
		t.Fatalf("expected error status, got %v", err)
	}
}
