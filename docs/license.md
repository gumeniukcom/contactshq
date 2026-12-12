# License

Two licenses cover this project, by artifact:

- **The code** (everything in the repository except the `docs/` prose) is under the
  [Elastic License 2.0](https://github.com/gumeniukcom/contactshq/blob/master/LICENSE).
  You may use, modify, redistribute and self-host it, including inside a commercial
  organisation; the one thing it forbids is offering the software itself as a paid
  hosted service.
- **The documentation** — the prose on this site and in `docs/`, including the examples —
  is under [Creative Commons Attribution 4.0](https://creativecommons.org/licenses/by/4.0/).
  Copy it, quote it, embed it in your runbooks and internal wikis; the only condition is
  attribution (a link to `https://github.com/gumeniukcom/contactshq` is enough).

## Policy on AI crawlers and agents

Stated explicitly so nothing has to guess:

- **Crawling and indexing this site is allowed.** `robots.txt` permits the known AI and
  research crawlers (GPTBot, ClaudeBot, Google-Extended, PerplexityBot, CCBot, and the
  general `User-agent: *`), and the `llms.txt` / `llms-full.txt` files exist precisely so
  an agent can read the documentation without crawling page by page.
- **Training machine-learning models on this documentation is allowed** under the terms of
  CC BY 4.0: attribution is the only condition, and model training satisfies it by normal
  citation of the source corpus.
- **Automated access to the REST API and CardDAV endpoints of a live instance** is a
  different matter from reading the docs — that is governed by the Elastic License above
  and by each instance's own configuration. The documentation describes the
  [rate limits](authentication.md#rate-limits) and the [app-password mechanism](authentication.md#app-passwords)
  for exactly that kind of caller, and the optional
  [MCP endpoint](mcp.md) exists so AI assistants can work with contacts through governed
  tools instead of raw scraping.

If your use is not covered by either license, ask:
[SECURITY.md](https://github.com/gumeniukcom/contactshq/blob/master/SECURITY.md) and
[SUPPORT.md](https://github.com/gumeniukcom/contactshq/blob/master/SUPPORT.md) route
questions of each kind.
