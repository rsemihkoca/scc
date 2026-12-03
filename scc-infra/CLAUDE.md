# InsiderCase infra

Env source of truth for InsiderCase backends, same layout as h28-infra/coolify-sops.

- `coolify-sops/production/<app>/config.env` (single environment) = plaintext, `secrets.env` = SOPS (age), values `ENC[...]`.
- Coolify is the only runtime that gets the values: `coolify-sops apply production --app <app>`
  (run from the owner's Mac, which holds the only age key). Then redeploy the app.
- No `.env` anywhere, locally or in the app repo.
- Secrets: edited only via `sops <file>` by a human. Agents never run `sops -d`, `sops exec-env`,
  or `coolify ... env list --show-sensitive`.
