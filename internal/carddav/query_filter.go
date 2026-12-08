package carddav

import (
	"strings"

	"github.com/emersion/go-vcard"
	"github.com/gumeniukcom/go-webdav/carddav"
)

// Server-side evaluation of an addressbook-query filter (RFC 6352 §10.5).
//
// go-webdav v0.7.0 exposes carddav.Filter for exactly this, but the request handler never calls
// it — it returns whatever the backend hands back and applies nothing. The backend used to
// return the whole collection, so a query whose filter matched nothing answered with every
// contact: the response shape was right and its content was a lie, which is the worst
// combination for a client that believes it. The filter is applied here, on the parsed card.
// The collection is still listed in full first — see Known Divergences in spec 004 for why
// nothing has been pushed into SQL yet.

// matchQuery evaluates one card against an AddressBookQuery's prop-filters.
//
// Per §10.5.1, prop-filters combine with OR when the query's test is "anyof" (the element's
// default) and with AND when it is "allof".
func matchQuery(card vcard.Card, query *carddav.AddressBookQuery) bool {
	if len(query.PropFilters) == 0 {
		return true
	}
	anyOf := query.FilterTest != carddav.FilterAllOf
	for _, pf := range query.PropFilters {
		if matchPropFilter(card, pf) {
			if anyOf {
				return true
			}
		} else if !anyOf {
			return false
		}
	}
	return !anyOf
}

// matchPropFilter evaluates one prop-filter: "is-not-defined" when the property must be absent,
// a bare "the property exists" when neither text-matches nor param-filters are given, and
// otherwise the prop-filter's own test (§10.5.2 — its text-matches and param-filters combine
// "anyof" by default, "allof" when it says so).
func matchPropFilter(card vcard.Card, pf carddav.PropFilter) bool {
	fields := card[pf.Name]

	if pf.IsNotDefined {
		return len(fields) == 0
	}
	if len(fields) == 0 {
		return false
	}
	if len(pf.TextMatches) == 0 && len(pf.Params) == 0 {
		return true
	}

	anyOf := pf.Test != carddav.FilterAllOf
	for _, tm := range pf.TextMatches {
		if matchTextFields(fields, tm) {
			if anyOf {
				return true
			}
		} else if !anyOf {
			return false
		}
	}
	for _, param := range pf.Params {
		if matchParamFilter(fields, param) {
			if anyOf {
				return true
			}
		} else if !anyOf {
			return false
		}
	}
	return !anyOf
}

// matchTextFields reports whether any field of the property satisfies the text-match.
//
// A structured value (N, ADR) is compared component-wise as well as whole, so "Lovelace"
// matches N:Lovelace;Ada and "London" matches an ADR whose city is London — §10.5.5 matches
// against the value, and a component a client would see as "the address" is part of it.
func matchTextFields(fields []*vcard.Field, tm carddav.TextMatch) bool {
	for _, f := range fields {
		if matchText(f.Value, tm) {
			return true
		}
		for _, comp := range strings.Split(f.Value, ";") {
			if matchText(comp, tm) {
				return true
			}
		}
	}
	return false
}

// matchParamFilter evaluates a param-filter (§10.5.3): the named parameter must be present with
// a matching value, or absent entirely when is-not-defined is set.
func matchParamFilter(fields []*vcard.Field, param carddav.ParamFilter) bool {
	for _, f := range fields {
		for name, values := range f.Params {
			if !strings.EqualFold(name, param.Name) {
				continue
			}
			for _, pv := range values {
				if param.IsNotDefined {
					return false
				}
				if param.TextMatch == nil || matchText(pv, *param.TextMatch) {
					return true
				}
			}
		}
	}
	return param.IsNotDefined
}

// matchText applies one text-match (§10.5.4) to a value.
//
// Collation is TODO upstream in go-webdav v0.7.0 and the wire attribute does not survive
// decoding into carddav.TextMatch, so every comparison is case-insensitive — the behaviour of
// both collations the RFC requires implementations to support (i;ascii-casemap,
// i;unicode-casemap). An absent match-type means "contains", per §10.5.4.
func matchText(value string, tm carddav.TextMatch) bool {
	v, needle := strings.ToLower(value), strings.ToLower(tm.Text)

	var matched bool
	switch tm.MatchType {
	case carddav.MatchEquals:
		matched = v == needle
	case carddav.MatchStartsWith:
		matched = strings.HasPrefix(v, needle)
	case carddav.MatchEndsWith:
		matched = strings.HasSuffix(v, needle)
	default:
		matched = strings.Contains(v, needle)
	}
	return matched != tm.NegateCondition
}
