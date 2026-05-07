package plugin

import (
	"context"
	"fmt"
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

	client := authentik.NewClient(cfg.APIURL, cfg.APIToken)
	pk, err := client.UpsertBlueprint(ctx, cfg.InstanceName, rendered)
	if err != nil {
		return fmt.Errorf("upsert blueprint: %w", err)
	}

	if err := client.TriggerApply(ctx, pk); err != nil {
		return fmt.Errorf("trigger blueprint apply: %w", err)
	}

	pollEvery := time.Duration(cfg.PollIntervalSeconds) * time.Second
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if err := client.WaitForApply(ctx, pk, pollEvery, timeout); err != nil {
		return fmt.Errorf("wait for apply completion: %w", err)
	}

	return nil
}
