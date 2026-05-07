# project-owned authentik blueprints

Build a small CLI that applies an Authentik blueprint via the admin API at app-deploy time, move bored's blueprint into the bored repo, and remove per-app blueprint and secret coupling from mini-config.

## Todos

- [x] Bootstrap empty repo at `/home/vincent/dev/woodpecker-plugin-authentik-blueprint` - switch default from master to main, commit scaffold-only (LICENSE Apache-2.0, stub README, `.gitignore`, `.dockerignore`), push to origin main, set GitHub default branch to main
- [x] Cut `feat/bootstrap-plugin` off main; add Go module skeleton (`go.mod`, `main.go`, `internal/types/utils`), Dockerfile (pinned-digest builder + distroless-nonroot runtime), `RELEASING.md`, fleshed-out `README`, `.woodpecker/pr-review.yml`
- [x] On `feat/bootstrap-plugin` add `.github/workflows/ci.yml` (test + multi-arch docker smoke), `release.yml` (workflow_dispatch with build-candidate -> e2e -> retag-to-vX/latest via buildx imagetools + softprops/action-gh-release), `e2e.yml` (workflow_call + workflow_dispatch)
- [ ] Push `feat/bootstrap-plugin` and open PR against main; verify CI test + docker smoke jobs go green on the PR
- [x] Implement plugin binary in Go: parse `PLUGIN_API_URL`/`PLUGIN_API_TOKEN`/`PLUGIN_FILE`/`PLUGIN_INSTANCE_NAME`/`PLUGIN_VARS`, `${KEY}` substitution from `PLUGIN_VARS` only, BlueprintInstance upsert by name, trigger apply, poll status, fail-fast on errors. Mirror as CLI flags for local testing.
- [x] Unit tests for settings parse, `${KEY}` substitution (including unresolved-key failure), API client (`httptest`), upsert (POST when missing, PATCH when present), apply trigger, status polling
- [x] `test/e2e/` harness running real Authentik (containerised) or a recorded mock; gated behind Go build tag `e2e` and called from `release.yml` between build-candidate and release
- [ ] Once PR is green and reviewed, merge to main
- [ ] Cut `v0.1.0` from main via Actions -> Release -> Run workflow; verify `ghcr.io/vcheesbrough/woodpecker-plugin-authentik-blueprint:v0.1.0` and `:latest` appear and the GitHub release is created

## Goal

Each app project owns its Authentik blueprint and applies it to Authentik as a deploy-time step. mini-config's authentik-stack stops carrying per-app blueprints and per-app `AUTHENTIK_*_CLIENT_SECRET` env vars. OpenBao (via Woodpecker secrets) is the single source of truth for the values.

## Architecture (target)

```mermaid
flowchart LR
  openbao["OpenBao"] --> wp["Woodpecker secrets"]
  wp --> deployStep["deploy step in app repo"]
  deployStep -->|"render blueprint, POST/PATCH BlueprintInstance"| akApi["Authentik admin API"]
  akApi --> akWorker["authentik-worker (auto-applies instance)"]
  akWorker --> akDB["Authentik DB"]
  deployStep --> compose["docker compose up app"]
  app["app container"] -->|"validate JWT"| akDB
  miniCfg["mini-config (no per-app blueprints, no per-app secrets)"] --> akWorker
```

Application mechanism: `POST/PATCH /api/v3/managed/blueprints/` with `name` as the upsert key and `content` set to the rendered YAML. Authentik's worker discovers the instance and applies it; the tool polls `last_applied_status` to fail the deploy on apply errors.

## New tool: Woodpecker plugin `woodpecker-plugin-authentik-blueprint`

Built as a Woodpecker plugin (Docker image whose ENTRYPOINT is the binary; inputs come in as `PLUGIN_*` env vars derived from the step's `settings:` block). The plugin shape was chosen over "custom image + commands" because it gives a typed, declarative call site, lets secrets flow via `from_secret` inside `settings:`, and prevents downstream repos from bolting extra commands onto the apply step.

- Standalone repo `vcheesbrough/woodpecker-plugin-authentik-blueprint`
- Go binary, built into a multi-arch Docker image
- Settings:
  - `api_url` -> `PLUGIN_API_URL`
  - `api_token` -> `PLUGIN_API_TOKEN`
  - `file` -> `PLUGIN_FILE`
  - `instance_name` -> `PLUGIN_INSTANCE_NAME`
  - `vars` -> `PLUGIN_VARS` (JSON encoded map)
- Behaviour:
  1. Read YAML at `PLUGIN_FILE`
  2. Substitute `${KEY}` placeholders from `PLUGIN_VARS` only
  3. Upsert BlueprintInstance by `name`
  4. Trigger apply action
  5. Poll `last_applied_status` until terminal state
- Local CLI flags: `--file`, `--instance-name`, `--api-url`, `--api-token-env`, `--var KEY=VALUE`

## Scope of this iteration

Tool only. Ship `v0.1.0` of the plugin to GHCR. Consumer migration (`bored`) and mini-config cleanup are follow-up.

## Order of work

1. Establish trunk on `main` with scaffold-only commit
2. Create `feat/bootstrap-plugin` and add module skeleton, Dockerfile, docs, and Woodpecker review workflow
3. Add GitHub workflows (`ci`, `release`, `e2e`)
4. Open PR and verify green CI
5. Implement plugin binary and unit tests
6. Add e2e test harness
7. Merge PR
8. Run release workflow for `v0.1.0`
