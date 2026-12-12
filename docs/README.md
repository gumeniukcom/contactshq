# ContactsHQ documentation

Deep, self-contained pages for operators and integrators. The [README](../README.md) is the
front door — installation in three commands, a feature tour, screenshots. This directory is
where the details live.

| Page | What it covers |
|---|---|
| [installation.md](installation.md) | Docker Compose, the release binary, building from source, upgrading |
| [configuration.md](configuration.md) | Every setting: YAML, environment variables, limits, sign-up policy, single sign-on |
| [carddav-clients.md](carddav-clients.md) | Connecting iPhone, macOS and Thunderbird; app passwords; the iOS profile |
| [sync.md](sync.md) | How the sync engine works: pipelines, conflicts, incremental sync, safeguards |
| [backups.md](backups.md) | Backup schedules, restore modes, retention, how to know backups work |
| [duplicates.md](duplicates.md) | Duplicate detection, the value-by-value merge, the 30-day undo history |
| [mcp.md](mcp.md) | The MCP endpoint for AI assistants: what it exposes and what it trusts |
| [administration.md](administration.md) | Running an instance: users, passwords, sessions, CLI subcommands, logs |
| [api.md](api.md) | The REST surface under `/api/v1/` |
| [reverse-proxy.md](reverse-proxy.md) | TLS termination with Caddy or nginx |

The screenshots in [screenshots/](screenshots/) are generated from a throwaway instance with
seeded demo contacts — never from real data — by `node scripts/screenshots.mjs` from `web/`.
