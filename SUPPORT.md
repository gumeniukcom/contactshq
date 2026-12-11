# Support

| I need… | Where to go |
|---|---|
| To report a bug | [GitHub Issues](https://github.com/gumeniukcom/contactshq/issues) — include the version, deployment mode (Compose / binary / source) and the request-id from the response header |
| To propose a feature | [GitHub Issues](https://github.com/gumeniukcom/contactshq/issues) — features are specced before they are built, see [CONTRIBUTING.md](CONTRIBUTING.md) |
| To report a security problem | [SECURITY.md](SECURITY.md) — private reporting or email, never a public issue |
| Help running an instance | [docs/](docs/) — the operator's guide is [docs/administration.md](docs/administration.md) |
| To understand the sync engine | [docs/sync.md](docs/sync.md) |
| To connect a device | [docs/carddav-clients.md](docs/carddav-clients.md) — iOS, macOS, Thunderbird |

Before opening an issue, check [CHANGELOG.md](CHANGELOG.md) — the "what to check before
upgrading" notes answer a surprising share of post-upgrade questions, and
`GET /health` on your instance reports the build version and applied schema version, which
an issue report should carry.
