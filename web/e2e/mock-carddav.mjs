// The mock CardDAV server for the conflict-resolution lock flow (spec 010's
// Enforced By: "a mock CardDAV provider with insecure endpoints allowed for the
// conflict flow, since only the sync engine records conflicts").
//
// It speaks the minimum the sync engine's client needs:
//   PROPFIND (discovery)      -> 404, so discovery falls through to the
//                                "the path you gave is the address book" strategy
//   REPORT  sync-collection   -> 403, so every run falls back to a full listing
//   REPORT  addressbook-query -> 207, one response per card with getetag and
//                                address-data
//   POST    /_control         -> swap a card's vCard and etag mid-test
//
// The sync job itself runs with ConflictSourceWins and never records a conflict,
// so the flow drives a pipeline with conflict_mode=manual instead.
import http from 'node:http'

const port = Number(process.env.CHQ_E2E_MOCK_PORT ?? 8091)

/** @type {Array<{ uid: string, etag: string, vcard: string }>} */
const cards = [
  {
    uid: 'conflict-carl',
    etag: '"v1"',
    vcard: [
      'BEGIN:VCARD',
      'VERSION:4.0',
      'UID:conflict-carl',
      'FN:Conflict Carl',
      'N:Carl;Conflict;;;',
      'EMAIL:carl@mock.test',
      'ORG:Mock Original',
      'NOTE:Remote note v1',
      'END:VCARD',
      '',
    ].join('\r\n'),
  },
]

function multistatus() {
  const responses = cards
    .map((card) => {
      const data = card.vcard.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;')
      return (
        `<D:response>` +
        `<D:href>/ab/${card.uid}.vcf</D:href>` +
        `<D:propstat><D:prop>` +
        `<D:getetag>${card.etag}</D:getetag>` +
        `<C:address-data xmlns:C="urn:ietf:params:xml:ns:carddav">${data}</C:address-data>` +
        `</D:prop><D:status>HTTP/1.1 200 OK</D:status></D:propstat>` +
        `</D:response>`
      )
    })
    .join('')
  return (
    `<?xml version="1.0" encoding="UTF-8"?>` + `<D:multistatus xmlns:D="DAV:">${responses}</D:multistatus>`
  )
}

const server = http.createServer((req, res) => {
  const chunks = []
  req.on('data', (chunk) => chunks.push(chunk))
  req.on('end', () => {
    const body = Buffer.concat(chunks).toString('utf8')

    if (req.method === 'POST' && req.url === '/_control') {
      const { uid, etag, vcard } = JSON.parse(body)
      const card = cards.find((c) => c.uid === uid)
      if (!card) {
        res.writeHead(404).end('no such card')
        return
      }
      card.etag = etag
      card.vcard = vcard
      console.log(`[mock-carddav] ${uid} -> ${etag}`)
      res.writeHead(204).end()
      return
    }

    if (req.method === 'GET' && (req.url === '/ab/' || req.url === '/ab')) {
      // Playwright's readiness probe GETs the URL; a real CardDAV client never
      // plain-GETs the collection itself.
      res.writeHead(200, { 'Content-Type': 'text/plain' })
      res.end('mock carddav\n')
      return
    }

    if (req.method === 'GET' && req.url?.startsWith('/ab/')) {
      const uid = req.url.replace('/ab/', '').replace(/\.vcf$/, '')
      const card = cards.find((c) => c.uid === uid)
      if (!card) {
        res.writeHead(404).end()
        return
      }
      res.writeHead(200, { 'Content-Type': 'text/vcard', ETag: card.etag })
      res.end(card.vcard)
      return
    }

    if (req.method === 'PROPFIND') {
      // Discovery fails on purpose: the engine then treats the endpoint's own
      // path (/ab/) as the address book.
      res.writeHead(404).end()
      return
    }

    if (req.method === 'REPORT') {
      if (body.includes('sync-collection')) {
        // Not supported: every sync falls back to the full listing.
        res.writeHead(403).end()
        return
      }
      res.writeHead(207, { 'Content-Type': 'application/xml; charset=utf-8' })
      res.end(multistatus())
      return
    }

    res.writeHead(405).end()
  })
})

server.listen(port, '127.0.0.1', () => {
  console.log(`[mock-carddav] listening on http://127.0.0.1:${port}/ab/`)
})
