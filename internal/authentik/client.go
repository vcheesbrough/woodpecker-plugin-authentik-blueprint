package authentik

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/types"
)

type Client struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

// UpsertBlueprint creates or updates a managed blueprint instance. The second
// return value is true when a new instance was created (POST), false when an
// existing instance was patched.
func (c *Client) UpsertBlueprint(ctx context.Context, instanceName, content string) (pk string, created bool, err error) {
	list, err := c.listByName(ctx, instanceName)
	if err != nil {
		return "", false, err
	}

	payload := types.UpsertBlueprintRequest{
		Name:    instanceName,
		Content: content,
		Path:    "",
		Enabled: true,
	}

	if len(list.Results) == 0 {
		createdInst, err := c.create(ctx, payload)
		if err != nil {
			return "", false, err
		}
		return createdInst.PK, true, nil
	}

	firstPK := list.Results[0].PK
	if err := c.patch(ctx, firstPK, payload); err != nil {
		return "", false, err
	}
	return firstPK, false, nil
}

func (c *Client) TriggerApply(ctx context.Context, pk string) error {
	path := fmt.Sprintf("/api/v3/managed/blueprints/%s/apply/", url.PathEscape(pk))
	_, err := c.doJSON(ctx, http.MethodPost, path, map[string]string{})
	return err
}

// WaitForApply polls the blueprint instance until status is terminal.
// If logOut is non-nil, each distinct API status emits one line of diagnostics from Authentik.
func (c *Client) WaitForApply(ctx context.Context, pk string, pollEvery, timeout time.Duration, logOut *log.Logger) error {
	deadline := time.Now().Add(timeout)
	lastStatus := ""
	var lastDiag BlueprintDiagnostics

	if logOut != nil {
		logOut.Printf(
			"authentik blueprint: waiting for worker (async apply) blueprint_pk=%s\n",
			pk,
		)
	}

	for {
		if time.Now().After(deadline) {
			return fmt.Errorf(
				"timed out after %v waiting for blueprint apply status for %q (last status=%q); "+
					"check authentik-worker logs if status stayed unknown/error; last_diag=%s",
				timeout, pk, lastStatus,
				func() string {
					if lastDiag.Status == "" && lastDiag.LastApplied == "" {
						return "{}"
					}
					return fmt.Sprintf("{status:%q last_applied:%q hash_prefix:%q managed_models:%d}",
						lastDiag.Status, lastDiag.LastApplied, trimHash(lastDiag.LastAppliedHash), lastDiag.ManagedModelCount)
				}(),
			)
		}

		diag, err := c.FetchDiagnostics(ctx, pk)
		if err != nil {
			return err
		}
		status := diag.Status
		lastDiag = diag

		if logOut != nil && status != lastStatus {
			lastStatus = status
			logOut.Printf("%s\n", DiagnosticsLogString("authentik blueprint: apply progress", pk, diag))
		}

		switch status {
		case "successful", "success":
			return nil
		case "warning":
			// Authentik marks non-fatal blueprint issues as warning; treat as success for CI.
			return nil
		case "failed", "error":
			return fmt.Errorf("blueprint apply failed for %q with status %q", pk, status)
		case "orphaned":
			return fmt.Errorf("blueprint instance %q is orphaned (status=%q)", pk, status)
		case "unknown", "":
			// Still applying or not yet updated — keep polling.
		default:
			// Unexpected value; keep polling in case of new Authentik enum values.
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pollEvery):
		}
	}
}

func (c *Client) listByName(ctx context.Context, name string) (types.BlueprintListResponse, error) {
	path := "/api/v3/managed/blueprints/?name=" + url.QueryEscape(name)
	body, err := c.doJSON(ctx, http.MethodGet, path, nil)
	if err != nil {
		return types.BlueprintListResponse{}, err
	}
	var response types.BlueprintListResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return types.BlueprintListResponse{}, fmt.Errorf("decode list response: %w", err)
	}
	return response, nil
}

func (c *Client) create(ctx context.Context, payload types.UpsertBlueprintRequest) (types.BlueprintInstance, error) {
	body, err := c.doJSON(ctx, http.MethodPost, "/api/v3/managed/blueprints/", payload)
	if err != nil {
		return types.BlueprintInstance{}, err
	}
	var response types.BlueprintInstance
	if err := json.Unmarshal(body, &response); err != nil {
		return types.BlueprintInstance{}, fmt.Errorf("decode create response: %w", err)
	}
	return response, nil
}

func (c *Client) patch(ctx context.Context, pk string, payload types.UpsertBlueprintRequest) error {
	path := fmt.Sprintf("/api/v3/managed/blueprints/%s/", url.PathEscape(pk))
	_, err := c.doJSON(ctx, http.MethodPatch, path, payload)
	return err
}

// FetchDiagnostics returns read-only blueprint instance fields exposed by Authentik
// after apply (status, timestamps, hashes, managed_models, metadata).
func (c *Client) FetchDiagnostics(ctx context.Context, pk string) (BlueprintDiagnostics, error) {
	path := fmt.Sprintf("/api/v3/managed/blueprints/%s/", url.PathEscape(pk))
	body, err := c.doJSON(ctx, http.MethodGet, path, nil)
	if err != nil {
		return BlueprintDiagnostics{}, err
	}
	return ParseBlueprintDiagnostics(body)
}

func trimHash(hash string) string {
	if len(hash) <= 16 {
		return hash
	}
	return hash[:16] + "…"
}

func (c *Client) doJSON(ctx context.Context, method, path string, payload any) ([]byte, error) {
	var reader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("encode payload: %w", err)
		}
		reader = bytes.NewBuffer(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("authentik API %s %s failed with %d: %s", method, path, res.StatusCode, string(body))
	}

	return body, nil
}
