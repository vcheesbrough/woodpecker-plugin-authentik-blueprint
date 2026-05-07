package types

import "log"

// Config is the validated runtime configuration for a blueprint apply run.
type Config struct {
	APIURL              string
	APIToken            string
	File                string
	InstanceName        string
	Vars                map[string]string
	PollIntervalSeconds int
	TimeoutSeconds      int
	// Quiet suppresses informational progress logs (Authentik status polling).
	Quiet bool
	// Logger emits progress messages. When nil after main wiring or when Quiet is set, no progress output.
	Logger *log.Logger
}

// BlueprintInstance models the subset of Authentik managed blueprint fields this plugin needs.
// See authentik.blueprints.models.BlueprintInstanceStatus — API exposes `status`, not last_applied_status.
type BlueprintInstance struct {
	PK      string `json:"pk,omitempty"`
	Name    string `json:"name,omitempty"`
	Content string `json:"content,omitempty"`
	Path    string `json:"path,omitempty"`
	Enabled bool   `json:"enabled,omitempty"`
	Status  string `json:"status,omitempty"`
}

// BlueprintListResponse is the list payload for managed blueprint lookup.
type BlueprintListResponse struct {
	Results []BlueprintInstance `json:"results"`
}

// UpsertBlueprintRequest is used for POST/PATCH payloads.
type UpsertBlueprintRequest struct {
	Name    string `json:"name"`
	Content string `json:"content"`
	Path    string `json:"path"`
	Enabled bool   `json:"enabled"`
}
