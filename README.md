# woodpecker-plugin-authentik-blueprint

Woodpecker CI plugin that applies an Authentik blueprint via the Authentik admin API.

Each project owns its blueprint and applies it as a deploy-time pipeline step, removing per-app coupling from the Authentik server's compose / `!Env` configuration.

Status: bootstrap. Implementation lands in the first feature PR.
