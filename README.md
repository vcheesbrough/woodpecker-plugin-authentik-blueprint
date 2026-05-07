# woodpecker-plugin-authentik-blueprint

Woodpecker CI plugin that applies an Authentik blueprint via the Authentik admin API.

[![CI](https://github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/actions/workflows/ci.yml/badge.svg)](https://github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/actions/workflows/ci.yml)
[![GHCR](https://img.shields.io/github/v/release/vcheesbrough/woodpecker-plugin-authentik-blueprint?logo=docker&label=ghcr.io&color=blue)](https://github.com/vcheesbrough/woodpecker-plugin-authentik-blueprint/pkgs/container/woodpecker-plugin-authentik-blueprint)

## Why this exists

Projects should own their own Authentik blueprint and apply it during deployment. This avoids coupling app-specific blueprint files and secrets to central infra compose files.

The plugin is designed to:

- read a project blueprint file from the Woodpecker workspace
- substitute `${KEY}` values from plugin settings only
- upsert a managed Authentik blueprint instance by name
- trigger apply and fail the pipeline if apply fails

## Planned plugin settings

- `api_url` (`PLUGIN_API_URL`) - Authentik base URL
- `api_token` (`PLUGIN_API_TOKEN`) - Authentik admin API token
- `file` (`PLUGIN_FILE`) - blueprint file path
- `instance_name` (`PLUGIN_INSTANCE_NAME`) - upsert key in Authentik
- `vars` (`PLUGIN_VARS`) - map used for `${KEY}` substitution
- Optional: `PLUGIN_POLL_INTERVAL_SECONDS` (default `2`), `PLUGIN_TIMEOUT_SECONDS` (default `600`)

## Logs (Woodpecker step output)

The plugin writes **plain-text lines to stdout** (`log` destination is `os.Stdout` by default) so you can see Authentik API read-only fields returned for the managed blueprint instance:

- On each **distinct** `status` transition while polling: `status`, optional `last_applied`, shortened `last_applied_hash_prefix`, `managed_models=N`, and truncated `metadata=…` (when present)
- Lines for **create vs update** of the instance (POST vs PATCH)

Apply work still runs asynchronously in **`authentik-worker`** — if status stays empty/`unknown`, check worker logs alongside this output.

Disable progress logs: set **`PLUGIN_QUIET`** to `1` / `true` (CLI: `-quiet`).

Replace `https://authentik.example.com` with your Authentik base URL (no trailing slash).

```yaml
steps:
  apply-authentik-blueprint:
    image: ghcr.io/vcheesbrough/woodpecker-plugin-authentik-blueprint:latest
    settings:
      api_url: https://authentik.example.com
      api_token:
        from_secret: authentik_api_token
      file: authentik/blueprint.yaml
      instance_name: my-app
      vars:
        AUTHENTIK_MY_APP_CLIENT_SECRET:
          from_secret: my_app_oidc_client_secret
```

## Development status

Released as **v0.1.0** on GitHub and GHCR (`:v0.1.0`, `:latest`).
