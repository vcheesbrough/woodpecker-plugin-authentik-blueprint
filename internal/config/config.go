package config

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/internal/types"
)

const (
	defaultPollIntervalSeconds = 2
	defaultTimeoutSeconds      = 600
)

// FromEnv parses configuration from plugin env vars.
func FromEnv() (types.Config, error) {
	varsJSON := os.Getenv("PLUGIN_VARS")
	vars := map[string]string{}
	if varsJSON != "" {
		if err := json.Unmarshal([]byte(varsJSON), &vars); err != nil {
			return types.Config{}, fmt.Errorf("parse PLUGIN_VARS: %w", err)
		}
	}

	cfg := types.Config{
		APIURL:              strings.TrimRight(os.Getenv("PLUGIN_API_URL"), "/"),
		APIToken:            os.Getenv("PLUGIN_API_TOKEN"),
		File:                os.Getenv("PLUGIN_FILE"),
		InstanceName:        os.Getenv("PLUGIN_INSTANCE_NAME"),
		Vars:                vars,
		PollIntervalSeconds: envIntOr("PLUGIN_POLL_INTERVAL_SECONDS", defaultPollIntervalSeconds),
		TimeoutSeconds:      envIntOr("PLUGIN_TIMEOUT_SECONDS", defaultTimeoutSeconds),
		Quiet:               envBool("PLUGIN_QUIET"),
	}

	return cfg, validate(cfg)
}

func envIntOr(key string, fallback int) int {
	s := strings.TrimSpace(os.Getenv(key))
	if s == "" {
		return fallback
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return fallback
	}
	return n
}

func envBool(key string) bool {
	s := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	switch s {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// FromCLI parses config from local CLI flags.
func FromCLI(args []string) (types.Config, error) {
	fs := flag.NewFlagSet("woodpecker-plugin-authentik-blueprint", flag.ContinueOnError)

	var (
		file         = fs.String("file", "", "Path to blueprint YAML file")
		instanceName = fs.String("instance-name", "", "Authentik blueprint instance name")
		apiURL       = fs.String("api-url", "", "Authentik base URL")
		apiTokenEnv  = fs.String("api-token-env", "AUTHENTIK_API_TOKEN", "Env var containing Authentik API token")
		quiet        = fs.Bool("quiet", false, "Suppress Authentik progress logs")
		varFlags     multiVarFlag
	)
	fs.Var(&varFlags, "var", "Blueprint variable in KEY=VALUE form, repeatable")

	if err := fs.Parse(args); err != nil {
		return types.Config{}, err
	}

	token := os.Getenv(*apiTokenEnv)
	cfg := types.Config{
		APIURL:              strings.TrimRight(*apiURL, "/"),
		APIToken:            token,
		File:                *file,
		InstanceName:        *instanceName,
		Vars:                varFlags.Values(),
		PollIntervalSeconds: envIntOr("PLUGIN_POLL_INTERVAL_SECONDS", defaultPollIntervalSeconds),
		TimeoutSeconds:      envIntOr("PLUGIN_TIMEOUT_SECONDS", defaultTimeoutSeconds),
		Quiet:               *quiet || envBool("PLUGIN_QUIET"),
	}
	return cfg, validate(cfg)
}

type multiVarFlag struct {
	values map[string]string
}

func (m *multiVarFlag) String() string {
	return ""
}

func (m *multiVarFlag) Set(value string) error {
	parts := strings.SplitN(value, "=", 2)
	if len(parts) != 2 || parts[0] == "" {
		return fmt.Errorf("invalid --var value %q, expected KEY=VALUE", value)
	}
	if m.values == nil {
		m.values = map[string]string{}
	}
	m.values[parts[0]] = parts[1]
	return nil
}

func (m *multiVarFlag) Values() map[string]string {
	if m.values == nil {
		return map[string]string{}
	}
	return m.values
}

func validate(cfg types.Config) error {
	var errs []string
	if cfg.APIURL == "" {
		errs = append(errs, "api url is required")
	}
	if cfg.APIToken == "" {
		errs = append(errs, "api token is required")
	}
	if cfg.File == "" {
		errs = append(errs, "file is required")
	}
	if cfg.InstanceName == "" {
		errs = append(errs, "instance_name is required")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}
