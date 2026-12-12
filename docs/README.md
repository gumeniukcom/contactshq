# ContactsHQ documentation

Deep, self-contained pages for operators and integrators. The [README](https://github.com/gumeniukcom/contactshq#readme)
is the front door — installation in three commands, a feature tour, screenshots. This directory is
where the details live; it is also published as a searchable site —
<https://gumeniukcom.github.io/contactshq/> — rebuilt on every push that touches it.

| Dashboard | Contacts |
|---|---|
| ![Dashboard, light theme](screenshots/dashboard-light.png) | ![Contacts list, light theme](screenshots/contacts-light.png) |
| ![Dashboard, dark theme](screenshots/dashboard-dark.png) | ![Contacts list, dark theme](screenshots/contacts-dark.png) |

| Page | What it covers |
|---|---|
| [installation.md](installation.md) | Docker Compose, the release binary, building from source, upgrading |
| [configuration.md](configuration.md) | Every setting: YAML, environment variables, limits, sign-up policy, single sign-on |
| [authentication.md](authentication.md) | The three credential mechanisms: JWT pairs, OIDC sign-in, app passwords; rate limits |
| [errors.md](errors.md) | Every HTTP status the API returns and what to do about it; the OIDC error codes |
| [glossary.md](glossary.md) | The vocabulary of the address book, CardDAV and the sync engine |
| [carddav-clients.md](carddav-clients.md) | Connecting iPhone, macOS and Thunderbird; app passwords; the iOS profile |
| [sync.md](sync.md) | How the sync engine works: pipelines, conflicts, incremental sync, safeguards |
| [backups.md](backups.md) | Backup schedules, restore modes, retention, how to know backups work |
| [duplicates.md](duplicates.md) | Duplicate detection, the value-by-value merge, the 30-day undo history |
| [mcp.md](mcp.md) | The MCP endpoint for AI assistants: what it exposes and what it trusts |
| [administration.md](administration.md) | Running an instance: users, passwords, sessions, CLI subcommands, logs |
| [api.md](api.md) | The REST surface under `/api/v1/` |
| [reverse-proxy.md](reverse-proxy.md) | TLS termination with Caddy or nginx |

The screenshots in [screenshots/](https://github.com/gumeniukcom/contactshq/tree/master/docs/screenshots)
are generated from a throwaway instance with
seeded demo contacts — never from real data — by `node scripts/screenshots.mjs` from `web/`.
