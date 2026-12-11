---
name: Bug report
about: Something behaves wrong or breaks
labels: bug
---

**What happened**

A clear description of the wrong behaviour.

**What you expected**

What should have happened instead.

**Version and deployment**

- ContactsHQ version: (the `/health` endpoint reports it, together with the schema version)
- Deployment: Docker Compose / prebuilt binary / built from source
- Database: SQLite / PostgreSQL

**Steps to reproduce**

1. …

**Logs**

If the misbehaviour has a timestamp: the response carries an `X-Request-Id` header — grep
the server log for that id and paste the request's lines. Include the surrounding error
lines even if they look unrelated.
