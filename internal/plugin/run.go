package plugin

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/authentik"
	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/types"
	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/utils"
)

func Run(ctx context.Context, cfg types.Config) error {
	raw, err := os.ReadFile(cfg.File)
	if err != nil {
		return fmt.Errorf("read blueprint file %q: %w", cfg.File, err)
	}

	rendered, err := utils.SubstituteVars(string(raw), cfg.Vars)
	if err != nil {
		return fmt.Errorf("render blueprint content: %w", err)
	}

	logOut := cfg.Logger
	if cfg.Quiet {
		logOut = nil
	}

	if logOut != nil {
		apiDisplay := cfg.APIURL
		if u, err := url.Parse(cfg.APIURL); err == nil && u.Hostname() != "" {
			apiDisplay = u.Scheme + "://" + u.Hostname()
		}
		logOut.Printf(
			"authentik blueprint: starting instance_name=%q blueprint_file=%q blueprint_rendered_bytes=%d api_host=%q\n",
			cfg.InstanceName, cfg.File, len(rendered), apiDisplay,
		)
	}

	client := authentik.NewClient(cfg.APIURL, cfg.APIToken)
	pk, created, err := client.UpsertBlueprint(ctx, cfg.InstanceName, rendered)
	if err != nil {
		return fmt.Errorf("upsert blueprint: %w", err)
	}

	if logOut != nil {
		op := "updated"
		if created {
			op = "created"
		}
		logOut.Printf(
			"authentik blueprint: instance upserted blueprint_pk=%s operation=%s instance_name=%q\n",
			pk, op, cfg.InstanceName,
		)
	}

	if err := client.TriggerApply(ctx, pk); err != nil {
		return fmt.Errorf("trigger blueprint apply: %w", err)
	}
	if logOut != nil {
		logOut.Printf("authentik blueprint: POST apply invoked blueprint_pk=%s\n", pk)
	}

	pollEvery := time.Duration(cfg.PollIntervalSeconds) * time.Second
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if err := client.WaitForApply(ctx, pk, pollEvery, timeout, logOut); err != nil {
		return fmt.Errorf("wait for apply completion: %w", err)
	}

	if logOut != nil {
		diag, derr := client.FetchDiagnostics(ctx, pk)
		if derr == nil {
			logOut.Printf(
				"authentik blueprint: apply finished blueprint_pk=%s status=%q last_applied=%q last_applied_hash_prefix=%q managed_models_count=%d\n",
				pk, diag.Status, diag.LastApplied, trimHashDiag(diag.LastAppliedHash), diag.ManagedModelCount,
			)
		}
	}

	return nil
}

func trimHashDiag(hash string) string {
	if hash == "" {
		return ""
	}
	if len(hash) <= 16 {
		return hash
	}
	return hash[:16] + "..."
}
