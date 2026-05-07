package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/config"
	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/plugin"
	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/types"
)

func main() {
	ctx := context.Background()

	var err error
	var finalCfg types.Config
	if len(os.Args) > 1 {
		finalCfg, err = config.FromCLI(os.Args[1:])
	} else {
		finalCfg, err = config.FromEnv()
	}
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	if finalCfg.Quiet {
		finalCfg.Logger = nil
	} else if finalCfg.Logger == nil {
		finalCfg.Logger = log.New(os.Stdout, "", log.LstdFlags)
	}

	if err := plugin.Run(ctx, finalCfg); err != nil {
		log.Fatal(fmt.Errorf("plugin failed: %w", err))
	}
}
