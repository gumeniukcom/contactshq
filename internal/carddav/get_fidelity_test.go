package carddav_test

import (
	"context"
	"encoding/xml"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"

	chqcarddav "github.com/gumeniukcom/contactshq/internal/carddav"
)

// The byte-fidelity corpus: every value here is one the vanilla go-vcard encoder escapes
// differently from the stored encoding — a PHOTO data URI with commas (the exact value
// that corrupted photos on iOS), a CATEGORIES list, a URL with a comma. On a plain card
// the vanilla encoder is byte-identical to ours, which is how the re-encode bug survived
// every earlier test; these are the shapes that make it visible.
const fidelityCard = "BEGIN:VCARD\r\n" +
	"VERSION:3.0\r\n" +
	"UID:fiducia-1\r\n" +
	"FN:Fiducia Byte\r\n" +
	"N:Byte;Fiducia;;;\r\n" +
	"EMAIL;TYPE=home:fiducia@example.com\r\n" +
	"URL:https://example.com/a,b\r\n" +
	"CATEGORIES:work,friends\r\n" +
	"PHOTO:data:image/jpeg;base64,/9j/4AAQSkZJRg,ABAQAAAQ\r\n" +
	"NOTE:round trip\r\n" +
	"END:VCARD\r\n"

func fidelityObjectPath() string {
	return "/dav/" + testEmail + "/addressbooks/contacts/fiducia-1.vcf"
}

// storedVCard reads the card as it sits in the database — the oracle every fidelity
// assertion compares against.
func storedVCard(t *testing.T, db *bun.DB, uid string) string {
	t.Helper()
	var data string
	err := db.NewSelect().TableExpr("contacts").
		Column("vcard_data").
		Where("uid = ?", uid).
		Limit(1).
		Scan(context.Background(), &data)
	require.NoError(t, err)
	return data
}

func abIDOf(t *testing.T, db *bun.DB, userID string) string {
	t.Helper()
	var id string
	err := db.NewSelect().TableExpr("address_books").Column("id").
		Where("user_id = ?", userID).Limit(1).
		Scan(context.Background(), &id)
	require.NoError(t, err)
	return id
}

// TestGetReturnsStoredBytesVerbatim is FR-007's enforcer: GET answers the stored bytes,
// the Content-Length those bytes actually have, and the contact's ETag — never a
// re-encoding. The research round wrote this test first and watched it fail with 254
// vanilla-re-encoded bytes served under a 250-byte Content-Length, escaped commas in
// PHOTO and URL, and CATEGORIES merged into one value.
func TestGetReturnsStoredBytesVerbatim(t *testing.T) {
	srv, db, _ := setupServer(t)

	put := do(t, srv, "PUT", fidelityObjectPath(), fidelityCard,
		map[string]string{"Content-Type": "text/vcard"})
	require.Equal(t, 201, put.StatusCode, readBody(t, put))
	stored := storedVCard(t, db, "fiducia-1")

	got := do(t, srv, "GET", fidelityObjectPath(), "", nil)
	gotBody := readBody(t, got)

	require.Equal(t, 200, got.StatusCode)
	require.Equal(t, "text/vcard; charset=utf-8", got.Header.Get("Content-Type"))
	require.Equal(t, strconv.Itoa(len(stored)), got.Header.Get("Content-Length"),
		"Content-Length must be the body's actual length")
	require.NotEmpty(t, got.Header.Get("ETag"), "FR-007 requires the ETag on GET")
	require.Equal(t, stored, gotBody,
		"GET must answer the stored bytes verbatim: stored %d bytes, got %d", len(stored), len(gotBody))

	// HEAD carries the same header promises with no body.
	head := do(t, srv, "HEAD", fidelityObjectPath(), "", nil)
	require.Equal(t, 200, head.StatusCode)
	require.Equal(t, strconv.Itoa(len(stored)), head.Header.Get("Content-Length"))
}

// TestGetServesUndecodableCardsAsStored pins the one-rule design: Data is the raw
// vcard_data even when the server cannot decode it — the client sees what is stored,
// and the server does not rewrite bytes it cannot understand. Inserted through the
// repository's own columns because every write gate in front of the table refuses what
// it cannot parse — the row can only predate that gate or arrive beside it.
func TestGetServesUndecodableCardsAsStored(t *testing.T) {
	srv, db, userID := setupServer(t)

	undecodable := "BEGIN:VCARD\r\nVERSION:3.0\r\nUID:broken-1\r\nFN:Broken \x01Card\r\nEND:VCARD\r\n"
	_, err := db.Exec("INSERT INTO contacts (id, address_book_id, uid, etag, vcard_data, change_seq) VALUES (?, ?, ?, ?, ?, ?)",
		"broken-1", abIDOf(t, db, userID), "broken-1", "cafebabe", undecodable, 1)
	require.NoError(t, err)

	got := do(t, srv, "GET", "/dav/"+testEmail+"/addressbooks/contacts/broken-1.vcf", "", nil)
	gotBody := readBody(t, got)

	require.Equal(t, 200, got.StatusCode)
	require.Equal(t, undecodable, gotBody, "an undecodable card is served as stored, not rewritten")
}

// The three go-webdav surfaces (FR-041) must carry the stored bytes in address-data:
// addressbook-multiget (the bulk fetch), addressbook-query (the unfiltered full sync) and
// a PROPFIND that asks for address-data. All three share one emission site inside
// go-webdav; all three re-encoded before the fork. The corpus carries no XML-special
// characters on purpose, so the XML-escaped stored bytes are the stored bytes.
func TestMultigetCarriesStoredBytes(t *testing.T) {
	srv, db, _ := setupServer(t)
	stored := seedFidelityCard(t, srv, db)

	req := `<?xml version="1.0" encoding="utf-8"?>
<C:addressbook-multiget xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav">
  <D:prop><D:getetag/><C:address-data/></D:prop>
  <D:href>` + fidelityObjectPath() + `</D:href>
</C:addressbook-multiget>`
	resp := do(t, srv, "REPORT", bookPath(), req,
		map[string]string{"Content-Type": "application/xml", "Depth": "1"})
	body := readBody(t, resp)

	require.Equal(t, 207, resp.StatusCode)
	cards := addressDataOf(t, body)
	require.NotEmpty(t, cards)
	require.Equal(t, stored, cards[0], "multiget address-data must be the stored bytes")
	require.NotContains(t, cards[0], `base64\,`, "an escaped comma means a re-encoding happened")
}

func TestQueryReportCarriesStoredBytes(t *testing.T) {
	srv, db, _ := setupServer(t)
	stored := seedFidelityCard(t, srv, db)

	req := `<?xml version="1.0" encoding="utf-8"?>
<C:addressbook-query xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav">
  <D:prop><C:address-data/></D:prop>
  <C:filter/>
</C:addressbook-query>`
	resp := do(t, srv, "REPORT", bookPath(), req,
		map[string]string{"Content-Type": "application/xml", "Depth": "1"})
	body := readBody(t, resp)

	require.Equal(t, 207, resp.StatusCode)
	require.Contains(t, body, fidelityObjectPath())
	cards := addressDataOf(t, body)
	require.NotEmpty(t, cards)
	require.Equal(t, stored, cards[0], "addressbook-query address-data must be the stored bytes")
}

func TestPropfindAddressDataCarriesStoredBytes(t *testing.T) {
	srv, db, _ := setupServer(t)
	stored := seedFidelityCard(t, srv, db)

	req := `<?xml version="1.0" encoding="utf-8"?>
<D:propfind xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav">
  <D:prop><C:address-data/></D:prop>
</D:propfind>`
	resp := do(t, srv, "PROPFIND", fidelityObjectPath(), req,
		map[string]string{"Content-Type": "application/xml", "Depth": "0"})
	body := readBody(t, resp)

	require.Equal(t, 207, resp.StatusCode)
	cards := addressDataOf(t, body)
	require.NotEmpty(t, cards)
	require.Equal(t, stored, cards[0], "PROPFIND address-data must be the stored bytes")
}

// seedFidelityCard stores the corpus card through the /dav write path and returns the
// stored bytes as they landed in the database — the oracle every surface is compared to.
func seedFidelityCard(t *testing.T, srv *chqcarddav.Server, db *bun.DB) string {
	t.Helper()
	put := do(t, srv, "PUT", fidelityObjectPath(), fidelityCard,
		map[string]string{"Content-Type": "text/vcard"})
	require.Equal(t, 201, put.StatusCode, readBody(t, put))
	return storedVCard(t, db, "fiducia-1")
}

// addressDataOf decodes a multistatus body and returns the chardata of every
// address-data element, XML-unescaped — what a client's XML parser would hand the
// vCard layer. The wire form carries CRLF as &#xD;&#xA;; comparing the decoded value is
// the honest byte comparison.
func addressDataOf(t *testing.T, body string) []string {
	t.Helper()
	var ms struct {
		Responses []struct {
			PropStats []struct {
				Prop struct {
					AddressData string `xml:"address-data"`
				} `xml:"prop"`
			} `xml:"propstat"`
		} `xml:"response"`
	}
	require.NoError(t, xml.Unmarshal([]byte(body), &ms))
	var out []string
	for _, r := range ms.Responses {
		for _, ps := range r.PropStats {
			if ps.Prop.AddressData != "" {
				out = append(out, ps.Prop.AddressData)
			}
		}
	}
	return out
}

// xmlEscapeForCompare applies the escaping the multistatus writer applies to chardata:
// enough for a Contains assertion against a raw response body.
func xmlEscapeForCompare(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r", "&#xD;"), "\n", "&#xA;")
}
