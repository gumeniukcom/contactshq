package carddav_test

import (
	"net/http"
	"strings"
	"testing"

	chqcarddav "github.com/gumeniukcom/contactshq/internal/carddav"
	"github.com/stretchr/testify/require"
)

// These tests pin the four compatibilities a real client meets first, all of which were wrong
// before 2026-12-07: a missing card answered 500 with the internal message, a deleted card in a
// multiget did the same, supported-report-set was only answered alongside getctag, and a
// query filter matched nothing because no filter was applied at all. See spec 004.

// --- 404 for a missing card, on every path that can name one ---

// GET of a card that is not there is a 404 with no internal text. It used to be 500
// "contact not found", which a syncing client retries forever instead of accepting the loss.
func TestGet_MissingCardIsA404(t *testing.T) {
	srv, _, _ := setupServer(t)

	resp := do(t, srv, http.MethodGet, objectPath(), "", nil)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
	// The library's ServeError writes the HTTPError's message; ours has none, so the body is
	// only the status line and carries nothing internal.
	require.Equal(t, "404 Not Found", strings.TrimSpace(readBody(t, resp)))
}

// A multiget that names a card deleted between the listing and the fetch reports it as a 404
// response inside the multistatus — the DAV way of saying "gone", which clients settle on.
func TestMultiget_MissingCardIsA404Response(t *testing.T) {
	srv, _, _ := setupServer(t)
	put := do(t, srv, http.MethodPut, objectPath(), sampleVCard,
		map[string]string{"Content-Type": "text/vcard"})
	require.Equal(t, http.StatusCreated, put.StatusCode)
	resp := do(t, srv, http.MethodDelete, objectPath(), "", nil)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)

	multiget := `<?xml version="1.0" encoding="utf-8"?>
<C:addressbook-multiget xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav">
  <D:prop><D:getetag/></D:prop>
  <D:href>` + objectPath() + `</D:href>
</C:addressbook-multiget>`

	resp = do(t, srv, "REPORT", bookPath(), multiget,
		map[string]string{"Content-Type": "application/xml", "Depth": "1"})
	body := readBody(t, resp)
	require.Equal(t, http.StatusMultiStatus, resp.StatusCode)
	require.Contains(t, body, objectPath())
	require.Contains(t, body, "HTTP/1.1 404 Not Found")
	require.NotContains(t, body, "contact not found", "the internal message must not reach the client")
}

// DELETE of a card that is already gone is likewise a 404, not 500 with the internal message.
func TestDelete_MissingCardIsA404(t *testing.T) {
	srv, _, _ := setupServer(t)

	resp := do(t, srv, http.MethodDelete, objectPath(), "", nil)
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
}

// MKCOL of a second address book is a policy refusal (403), not a 500. One book per user is the
// product's design; the status should say "not allowed", not "broken".
func TestMkcol_SecondAddressBookIsA403(t *testing.T) {
	srv, _, _ := setupServer(t)

	resp := do(t, srv, "MKCOL", chqcarddav.HomeSetPath(davPrefix, testEmail)+"other/", "", nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

// --- supported-report-set without getctag ---

// A client that asks only for supported-report-set — the way tsdav and DAVx5 probe for RFC 6578 —
// gets the report set, not a 404 property. Getting a 404 made those clients fall back to
// re-listing the whole collection on every poll, which is the cost the extension exists to avoid.
func TestPropfind_SupportedReportSetIsAnsweredAlone(t *testing.T) {
	srv, _, _ := setupServer(t)

	resp, body := propfind(t, srv, "0",
		`<?xml version="1.0"?><d:propfind xmlns:d="DAV:"><d:prop><d:displayname/><d:supported-report-set/></d:prop></d:propfind>`)
	require.Equal(t, http.StatusMultiStatus, resp.StatusCode)
	require.Contains(t, body, "<D:supported-report-set>")
	require.Contains(t, body, "<D:sync-collection/>")
	require.Contains(t, body, "addressbook-query")
	require.Contains(t, body, "addressbook-multiget")
}

// --- addressbook-query filters (RFC 6352 §8.6) ---

// addressbookQuery puts a card and queries for a value that is in it and one that is not.
// barePropFilter builds a prop-filter with no condition at all, which per §10.5.2 means "the
// property exists".
func addressbookQuery(t *testing.T, srv *chqcarddav.Server, matchType, text, prop string) []string {
	t.Helper()

	condition := ""
	if text != "" || matchType != "" {
		condition = `<C:text-match collation="i;unicode-casemap" match-type="` + matchType + `">` + text + `</C:text-match>`
	}
	q := `<?xml version="1.0" encoding="utf-8"?>
<C:addressbook-query xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav">
  <D:prop><D:getetag/></D:prop>
  <C:filter>
    <C:prop-filter name="` + prop + `">` + condition + `</C:prop-filter>
  </C:filter>
</C:addressbook-query>`

	resp := do(t, srv, "REPORT", bookPath(), q,
		map[string]string{"Content-Type": "application/xml", "Depth": "1"})
	require.Equal(t, http.StatusMultiStatus, resp.StatusCode)
	return hrefs(t, readBody(t, resp))
}

// putTwoCards seeds the collection with one Jane and one Zoë.
func putTwoCards(t *testing.T, srv *chqcarddav.Server) {
	t.Helper()

	put := do(t, srv, http.MethodPut, objectPath(), sampleVCard,
		map[string]string{"Content-Type": "text/vcard"})
	require.Equal(t, http.StatusCreated, put.StatusCode)

	zoe := "BEGIN:VCARD\r\nVERSION:4.0\r\nUID:zoe-1\r\nFN:Zoë Müller\r\nN:Müller;Zoë;;;\r\nEND:VCARD\r\n"
	zoePath := chqcarddav.AddressObjectPath(davPrefix, testEmail, "zoe-1")
	put = do(t, srv, http.MethodPut, zoePath, zoe,
		map[string]string{"Content-Type": "text/vcard"})
	require.Equal(t, http.StatusCreated, put.StatusCode)
}

// A filter that matches nothing returns no objects. Before 2026-12-07 the filter was ignored and
// every query answered with the whole collection — a response shaped like success.
func TestReportQuery_AMatchThatMatchesNothingReturnsNothing(t *testing.T) {
	srv, _, _ := setupServer(t)
	putTwoCards(t, srv)

	got := addressbookQuery(t, srv, "equals", "nobody@nowhere.example", "EMAIL")
	require.Empty(t, got, "a filter with no matches must return no objects")
}

// A "contains" match narrows the answer to the cards that match.
func TestReportQuery_ContainsNarrowsTheAnswer(t *testing.T) {
	srv, _, _ := setupServer(t)
	putTwoCards(t, srv)

	got := addressbookQuery(t, srv, "contains", "Jane", "FN")
	require.Equal(t, []string{objectPath()}, got)

	got = addressbookQuery(t, srv, "contains", "jane", "FN") // case-insensitive collation
	require.Equal(t, []string{objectPath()}, got)
}

// A match on a structured value's component (N) finds the card, and non-ASCII text matches too.
func TestReportQuery_MatchesANameComponent(t *testing.T) {
	srv, _, _ := setupServer(t)
	putTwoCards(t, srv)

	got := addressbookQuery(t, srv, "contains", "Müller", "N")
	require.Equal(t, []string{chqcarddav.AddressObjectPath(davPrefix, testEmail, "zoe-1")}, got)
}

// A bare prop-filter with no text-match means "the property exists".
func TestReportQuery_BarePropFilterMeansThePropertyExists(t *testing.T) {
	srv, _, _ := setupServer(t)
	putTwoCards(t, srv)

	got := addressbookQuery(t, srv, "", "", "EMAIL")
	require.Equal(t, []string{objectPath()}, got)
}

// is-not-defined matches the cards that lack the property.
func TestReportQuery_IsNotDefinedMatchesItsAbsence(t *testing.T) {
	srv, _, _ := setupServer(t)
	putTwoCards(t, srv)

	const q = `<?xml version="1.0" encoding="utf-8"?>
<C:addressbook-query xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav">
  <D:prop><D:getetag/></D:prop>
  <C:filter>
    <C:prop-filter name="EMAIL">
      <C:is-not-defined/>
    </C:prop-filter>
  </C:filter>
</C:addressbook-query>`

	resp := do(t, srv, "REPORT", bookPath(), q,
		map[string]string{"Content-Type": "application/xml", "Depth": "1"})
	require.Equal(t, http.StatusMultiStatus, resp.StatusCode)
	got := hrefs(t, readBody(t, resp))
	require.Equal(t, []string{chqcarddav.AddressObjectPath(davPrefix, testEmail, "zoe-1")}, got,
		"only the card without EMAIL matches is-not-defined")
}

// A filter on a TYPE parameter narrows by parameter value (§10.5.3).
func TestReportQuery_ParamFilterMatchesWorkEmailOnly(t *testing.T) {
	srv, _, _ := setupServer(t)
	// sampleVCard carries EMAIL;TYPE=work.
	put := do(t, srv, http.MethodPut, objectPath(), sampleVCard,
		map[string]string{"Content-Type": "text/vcard"})
	require.Equal(t, http.StatusCreated, put.StatusCode)
	home := strings.Replace(sampleVCard, "TYPE=work", "TYPE=home", 1)
	homePath := chqcarddav.AddressObjectPath(davPrefix, testEmail, "contact-2")
	put = do(t, srv, http.MethodPut, homePath, home,
		map[string]string{"Content-Type": "text/vcard"})
	require.Equal(t, http.StatusCreated, put.StatusCode)

	const q = `<?xml version="1.0" encoding="utf-8"?>
<C:addressbook-query xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav">
  <D:prop><D:getetag/></D:prop>
  <C:filter>
    <C:prop-filter name="EMAIL">
      <C:param-filter name="TYPE">
        <C:text-match collation="i;unicode-casemap">work</C:text-match>
      </C:param-filter>
    </C:prop-filter>
  </C:filter>
</C:addressbook-query>`

	resp := do(t, srv, "REPORT", bookPath(), q,
		map[string]string{"Content-Type": "application/xml", "Depth": "1"})
	require.Equal(t, http.StatusMultiStatus, resp.StatusCode)
	got := hrefs(t, readBody(t, resp))
	require.Equal(t, []string{objectPath()}, got)
}

// No filter at all returns everything, as before — the report a client uses as a listing.
func TestReportQuery_NoFilterReturnsEverything(t *testing.T) {
	srv, _, _ := setupServer(t)
	putTwoCards(t, srv)

	got := addressbookQuery(t, srv, "contains", "e", "FN")
	require.Len(t, got, 2)
}

// --- Allow ---

// OPTIONS reports the verbs this server actually answers, with GET and PUT among them. The
// library's own header listed neither for the collection and omitted REPORT for objects.
func TestOptions_AllowListsWhatTheServerAnswers(t *testing.T) {
	srv, _, _ := setupServer(t)

	resp := do(t, srv, http.MethodOptions, bookPath(), "", nil)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	allow := resp.Header.Get("Allow")
	for _, verb := range []string{http.MethodOptions, http.MethodGet, http.MethodPut, http.MethodDelete, "PROPFIND", "REPORT"} {
		require.Contains(t, allow, verb, "Allow must list %s", verb)
	}
	require.Contains(t, resp.Header.Get("DAV"), "addressbook")
}
