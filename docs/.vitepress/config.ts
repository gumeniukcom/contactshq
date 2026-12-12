// The published documentation site: the pages in docs/ rendered by VitePress and
// deployed to GitHub Pages (.github/workflows/docs.yml) on every push to master
// that touches docs/.
//
// The site is a rendering, never a second home for a fact — every statement lives
// in docs/*.md, and the site adds only navigation, search, dark mode and
// machine-consumer metadata around them (constitution, "Where a fact lives").
// srcDir is docs/ itself: each existing page becomes a route, and README.md is
// rewritten to the index.
//
// The .md twin of every page, llms.txt and llms-full.txt are produced after the
// build by scripts/postbuild.mjs — the sources are already Markdown, so the
// twins are copies, not a second rendering to keep true.
import { defineConfig } from 'vitepress'

const site = 'https://gumeniukcom.github.io'
const base = '/contactshq/'
const siteRoot = site + base
const socialCard = siteRoot + 'social-card.png'

// Per-page keywords for <meta name="keywords"> and JSON-LD. Machine-consumer
// taxonomies, stated here rather than in the pages: the pages are human prose.
const keywords: Record<string, string> = {
  'index.md': 'contactshq, contacts, carddav, documentation, self-hosted',
  'installation.md': 'installation, docker compose, binary, upgrade, self-hosted',
  'configuration.md': 'configuration, environment variables, yaml, limits, oidc, single sign-on',
  'reverse-proxy.md': 'https, reverse proxy, caddy, nginx, tls, carddav',
  'sync.md': 'sync, pipelines, carddav, google contacts, conflicts, incremental sync',
  'carddav-clients.md': 'carddav, ios, macos, thunderbird, app passwords, sync-collection',
  'duplicates.md': 'duplicates, merge, deduplication, undo, contacts',
  'backups.md': 'backup, restore, gzip, retention, schedules',
  'mcp.md': 'mcp, model context protocol, ai assistant, tools, claude',
  'administration.md': 'administration, users, roles, cli, logs, health, maintenance',
  'api.md': 'rest api, http, json, jwt, authentication, endpoints, v1',
  'authentication.md': 'authentication, jwt, oidc, single sign-on, app passwords, rate limits',
  'errors.md': 'errors, http status codes, error handling, troubleshooting, reference',
  'glossary.md': 'glossary, terminology, definitions, carddav, sync',
  'license.md': 'license, elastic license 2.0, cc by 4.0, ai scraping, attribution',
}

function pageUrl(relativePath: string): string {
  // After the README.md → index.md rewrite, the home page's relativePath is
  // 'index.md' — its canonical URL is the site root, not /index.
  if (relativePath === 'index.md' || relativePath === 'README.md') return '/'
  return '/' + relativePath.replace(/\.md$/, '')
}

export default defineConfig({
  lang: 'en-US',
  title: 'ContactsHQ',
  description:
    'Self-hosted contact management hub: a CardDAV server, a multi-provider sync engine and a modern web UI in one binary.',
  base,
  // Served at /contactshq/llms.txt and referenced from robots.txt; the postbuild
  // script also emits llms-full.txt and the .md twin of every page.
  rewrites: {
    'README.md': 'index.md',
  },
  sitemap: {
    hostname: siteRoot,
  },
  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: `${base}favicon.svg` }],
    ['meta', { name: 'theme-color', content: '#4f46e5' }],
  ],
  lastUpdated: true,
  transformPageData(pageData) {
    const relativePath = pageData.relativePath
    const url = pageUrl(relativePath)
    const canonical = siteRoot.slice(0, -1) + url
    const mdTwin = siteRoot + (relativePath === 'README.md' ? 'index.md' : relativePath)
    const title = pageData.title
    const description =
      pageData.description ||
      'Self-hosted contact management hub: a CardDAV server, a multi-provider sync engine and a modern web UI in one binary.'
    const pageKeywords = keywords[relativePath] ?? 'contactshq, documentation'

    const heads: any[] = [
      ['link', { rel: 'canonical', href: canonical }],
      ['link', { rel: 'alternate', type: 'text/markdown', href: mdTwin }],
      ['meta', { property: 'og:title', content: title }],
      ['meta', { property: 'og:description', content: description }],
      ['meta', { property: 'og:type', content: 'website' }],
      ['meta', { property: 'og:url', content: canonical }],
      ['meta', { property: 'og:image', content: socialCard }],
      ['meta', { property: 'og:site_name', content: 'ContactsHQ' }],
      ['meta', { name: 'keywords', content: pageKeywords }],
    ]

    // JSON-LD: the homepage describes the application, every other page is a
    // dated TechArticle. Both carry the keyword taxonomy. The homepage is
    // 'index.md' after the README.md rewrite.
    const isHome = relativePath === 'index.md' || relativePath === 'README.md'
    const jsonLd = isHome
        ? {
            '@context': 'https://schema.org',
            '@type': 'WebApplication',
            name: 'ContactsHQ',
            url: siteRoot,
            applicationCategory: 'BusinessApplication',
            operatingSystem: 'Any',
            description,
            keywords: pageKeywords,
          }
        : {
            '@context': 'https://schema.org',
            '@type': 'TechArticle',
            headline: title,
            url: canonical,
            description,
            keywords: pageKeywords,
            ...(pageData.lastUpdated
              ? { dateModified: new Date(pageData.lastUpdated).toISOString() }
              : {}),
          }
    heads.push(['script', { type: 'application/ld+json' }, JSON.stringify(jsonLd)])

    pageData.frontmatter.head = [...(pageData.frontmatter.head ?? []), ...heads]
  },
  themeConfig: {
    siteTitle: 'ContactsHQ',
    nav: [
      { text: 'Install', link: '/installation' },
      { text: 'Configure', link: '/configuration' },
      { text: 'Sync', link: '/sync' },
      { text: 'CardDAV', link: '/carddav-clients' },
      {
        text: 'Reference',
        items: [
          { text: 'REST API', link: '/api' },
          { text: 'Authentication', link: '/authentication' },
          { text: 'Errors', link: '/errors' },
          { text: 'Glossary', link: '/glossary' },
          { text: 'License', link: '/license' },
          { text: 'Administration', link: '/administration' },
        ],
      },
    ],
    sidebar: [
      {
        text: 'Getting Started',
        items: [
          { text: 'Overview', link: '/' },
          { text: 'Installation', link: '/installation' },
          { text: 'Configuration', link: '/configuration' },
          { text: 'Reverse Proxy (HTTPS)', link: '/reverse-proxy' },
        ],
      },
      {
        text: 'Features',
        items: [
          { text: 'Sync Engine', link: '/sync' },
          { text: 'CardDAV Clients', link: '/carddav-clients' },
          { text: 'Duplicates & Merging', link: '/duplicates' },
          { text: 'Backups & Restore', link: '/backups' },
          { text: 'AI Assistants (MCP)', link: '/mcp' },
        ],
      },
      {
        text: 'Reference',
        items: [
          { text: 'REST API', link: '/api' },
          { text: 'Authentication & Rate Limits', link: '/authentication' },
          { text: 'Error Reference', link: '/errors' },
          { text: 'Glossary', link: '/glossary' },
          { text: 'License', link: '/license' },
          { text: 'Administration', link: '/administration' },
        ],
      },
    ],
    socialLinks: [
      { icon: 'github', link: 'https://github.com/gumeniukcom/contactshq' },
    ],
    search: {
      // Local (MiniSearch) — no third-party index, nothing leaves the page.
      provider: 'local',
    },
    footer: {
      message: 'Released under the Elastic License 2.0. Docs: CC BY 4.0.',
      copyright: 'Copyright © 2026 Stanislav Gumeniuk',
    },
    editLink: {
      pattern: 'https://github.com/gumeniukcom/contactshq/edit/master/docs/:path',
      text: 'Edit this page on GitHub',
    },
    lastUpdated: {
      text: 'Last updated',
    },
    docFooter: {
      prev: 'Previous',
      next: 'Next',
    },
  },
})
