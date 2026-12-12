// The published documentation site: the pages in docs/ rendered by VitePress and
// deployed to GitHub Pages (.github/workflows/docs.yml) on every push to master
// that touches docs/.
//
// The site is a rendering, never a second home for a fact — every statement lives
// in docs/*.md, and the site adds only navigation, search and dark mode around
// them (constitution, "Where a fact lives"). srcDir is docs/ itself: each
// existing page becomes a route, and README.md is rewritten to the index.
import { defineConfig } from 'vitepress'

const base = '/contactshq/'

export default defineConfig({
  lang: 'en-US',
  title: 'ContactsHQ',
  description:
    'Self-hosted contact management hub: a CardDAV server, a multi-provider sync engine and a modern web UI in one binary.',
  base,
  rewrites: {
    'README.md': 'index.md',
  },
  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: `${base}favicon.svg` }],
    ['meta', { name: 'theme-color', content: '#4f46e5' }],
  ],
  lastUpdated: true,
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
      message: 'Released under the Elastic License 2.0.',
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
