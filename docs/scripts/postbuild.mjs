// Runs after `vitepress build` (see docs/package.json). The build output is
// static HTML for humans; this script adds the machine-consumer surfaces on
// top of the SAME source files — nothing here states a fact docs/ does not:
//
//   1. llms.txt      — the llmstxt.org index: H1, H2 sections, bullet links
//                      to the Markdown twins.
//   2. llms-full.txt — every page concatenated, section-delimited, with the
//                      source URL of each.
//   3. *.md twins    — the docs/*.md sources copied next to their .html twins
//                      (README.md → index.md), so an agent can pull just the
//                      prose. Screenshots are copied unhashed so relative
//                      image links in the twins resolve.
//   4. <article>     — the theme renders page prose inside <div class="vp-doc">;
//                      this rewrites that div (and only that div, by bracket
//                      counting, not by regex on structure) to <article>, so
//                      semantic-HTML consumers find the primary content.
//
// Run from docs/: node scripts/postbuild.mjs
import { readFileSync, writeFileSync, copyFileSync, mkdirSync, readdirSync, existsSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const docsDir = dirname(dirname(fileURLToPath(import.meta.url)))
const distDir = join(docsDir, '.vitepress', 'dist')
const siteRoot = 'https://gumeniukcom.github.io/contactshq/'

if (!existsSync(distDir)) {
  console.error('postbuild: no .vitepress/dist — run `vitepress build` first')
  process.exit(1)
}

// Page order and one-line descriptions for llms.txt. Keys must match files in
// docs/; the script fails on a missing file so the index cannot lie.
const sections = [
  {
    section: 'Getting Started',
    pages: [
      ['README.md', 'Overview', 'What ContactsHQ is, the documentation index, screenshots.'],
      ['installation.md', 'Installation', 'Docker Compose, the release binary, source builds, upgrading.'],
      ['configuration.md', 'Configuration', 'Every setting: YAML, environment variables, limits, sign-up policy, single sign-on.'],
      ['reverse-proxy.md', 'Reverse Proxy (HTTPS)', 'TLS termination with Caddy or nginx; required for mobile CardDAV.'],
    ],
  },
  {
    section: 'Features',
    pages: [
      ['sync.md', 'Sync Engine', 'Pipelines, conflicts, incremental sync, provider endpoint safeguards.'],
      ['carddav-clients.md', 'CardDAV Clients', 'Connecting iPhone, macOS and Thunderbird; app passwords; the iOS profile.'],
      ['duplicates.md', 'Duplicates & Merging', 'Detection, the value-by-value merge, the 30-day undo history.'],
      ['backups.md', 'Backups & Restore', 'Schedules, restore modes, retention, how to know backups work.'],
      ['mcp.md', 'AI Assistants (MCP)', 'The Model Context Protocol endpoint: what it exposes and what it trusts.'],
    ],
  },
  {
    section: 'Reference',
    pages: [
      ['api.md', 'REST API', 'The HTTP surface under /api/v1/.'],
      ['authentication.md', 'Authentication & Rate Limits', 'JWT pairs, OpenID Connect sign-in, app passwords, per-IP rate limits.'],
      ['errors.md', 'Error Reference', 'Every HTTP status the API returns, what it means, what to do.'],
      ['glossary.md', 'Glossary', 'The vocabulary of the address book, CardDAV and the sync engine.'],
      ['license.md', 'License', 'Elastic License 2.0 for the code, CC BY 4.0 for the documentation.'],
      ['administration.md', 'Administration', 'Users, passwords, sessions, CLI subcommands, logs.'],
    ],
  },
]

const allPages = sections.flatMap((s) => s.pages)
for (const [file] of allPages) {
  if (!existsSync(join(docsDir, file))) {
    console.error(`postbuild: ${file} is in the index but not in docs/ — fix scripts/postbuild.mjs`)
    process.exit(1)
  }
}
// And the reverse: a page that exists but is not indexed is a page agents cannot find.
for (const f of readdirSync(docsDir)) {
  if (f.endsWith('.md') && !allPages.some(([file]) => file === f)) {
    console.error(`postbuild: ${f} exists in docs/ but is not in the llms.txt index`)
    process.exit(1)
  }
}

// --- 1+3: the .md twins and the unhashed screenshots ----------------------
const twinOf = (file) => (file === 'README.md' ? 'index.md' : file)
for (const [file] of allPages) {
  copyFileSync(join(docsDir, file), join(distDir, twinOf(file)))
}
mkdirSync(join(distDir, 'screenshots'), { recursive: true })
for (const shot of readdirSync(join(docsDir, 'screenshots'))) {
  copyFileSync(join(docsDir, 'screenshots', shot), join(distDir, 'screenshots', shot))
}

// --- 2: llms.txt -----------------------------------------------------------
const llmsIndex = [
  '# ContactsHQ',
  '',
  '> Self-hosted contact management hub: a CardDAV server, a multi-provider sync engine and a modern web UI in one Go binary. This is the documentation site; the code lives at https://github.com/gumeniukcom/contactshq.',
  '',
  `Docs: ${siteRoot}`,
  'Code: https://github.com/gumeniukcom/contactshq',
  'Changelog: https://github.com/gumeniukcom/contactshq/blob/master/CHANGELOG.md',
  'License: Elastic License 2.0 (code), CC BY 4.0 (this documentation)',
  '',
]
for (const { section, pages } of sections) {
  llmsIndex.push(`## ${section}`, '')
  for (const [file, , desc] of pages) {
    llmsIndex.push(`- [${siteRoot}${twinOf(file)}]: ${desc}`)
  }
  llmsIndex.push('')
}
llmsIndex.push(
  '## Agent surface',
  '',
  `- [${siteRoot}mcp.md]: The product itself exposes a Model Context Protocol endpoint (off by default, app-password authenticated) so AI assistants can search and edit contacts on a live instance.`,
  `- [${siteRoot}llms-full.txt]: Every page above concatenated into one file.`,
  '',
)
writeFileSync(join(distDir, 'llms.txt'), llmsIndex.join('\n'))

// --- 3: llms-full.txt ------------------------------------------------------
const full = [
  '# ContactsHQ — full documentation',
  '',
  `> All pages of ${siteRoot} concatenated, newest source of each. Sections are delimited by ---; each begins with its source URL.`,
  '',
]
for (const [file, title] of allPages) {
  const content = readFileSync(join(docsDir, file), 'utf8')
  full.push('---', '', `# ${title}`, '', `Source: ${siteRoot}${twinOf(file)}`, '', content, '')
}
writeFileSync(join(distDir, 'llms-full.txt'), full.join('\n'))

// --- 4: <div … class="vp-doc…"> → <article> --------------------------------
// The theme renders the page prose in a div whose class starts with "vp-doc"
// (with a style attribute and a page suffix before and after it), so the probe
// finds the class attribute and then the opening <div of the tag that owns it.
// The closing tag is found by counting <div …> / </div> pairs from that opening
// tag, not by pattern-matching the markup around it — that is the part a regex
// would get wrong the day the theme changes.
const CLASS = 'class="vp-doc'
let articleCount = 0
for (const f of readdirSync(distDir)) {
  if (!f.endsWith('.html')) continue
  const path = join(distDir, f)
  let html = readFileSync(path, 'utf8')
  const attr = html.indexOf(CLASS)
  if (attr === -1) continue
  const start = html.lastIndexOf('<div', attr)
  if (start === -1 || html.slice(start, attr).includes('>')) {
    console.error(`postbuild: vp-doc class in ${f} is not on a div — skipping the article rewrite`)
    continue
  }
  const tagRegex = /<\/?div\b/g
  // NB: the \b after "div" is a boundary, not a character — a closing match is
  // "</div" WITHOUT the '>', while the literal in the markup is "</div>".
  // Compare by the second character, and slice by the real markup length.
  tagRegex.lastIndex = start + 4
  let depth = 1
  let close = -1
  let match
  while ((match = tagRegex.exec(html)) !== null) {
    if (match[0][1] === '/') {
      depth--
      if (depth === 0) {
        close = match.index
        break
      }
    } else {
      depth++
    }
  }
  if (close === -1) {
    console.error(`postbuild: unbalanced div in ${f} — skipping the article rewrite`)
    continue
  }
  html =
    html.slice(0, start) +
    '<article' +
    html.slice(start + 4, close) +
    '</article>' +
    html.slice(close + '</div>'.length)
  writeFileSync(path, html)
  articleCount++
}

console.log(
  `postbuild: ${allPages.length} md twins, ${llmsIndex.length} line llms.txt, ` +
    `${(full.join('\n').length / 1024).toFixed(1)} KiB llms-full.txt, ${articleCount} pages wrapped in <article>`,
)
