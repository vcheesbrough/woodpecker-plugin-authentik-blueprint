# Releasing

This repository releases through GitHub Actions.

## Planned release flow

1. Go to Actions and run the release workflow.
2. Provide a version string without a leading `v` (example: `0.1.0`).
3. Workflow builds a candidate image, runs e2e checks, then promotes tags to:
   - `ghcr.io/vcheesbrough/woodpecker-plugin-authentik-blueprint:v<version>`
   - `ghcr.io/vcheesbrough/woodpecker-plugin-authentik-blueprint:latest`
4. Workflow creates a GitHub release.

The full release workflow files are added in the next todo (`gh-actions`).
