package service

import "errors"

// ClientMessage maps a service error to the exact text the HTTP API has always answered
// with for it. It exists so every surface that reports a service failure to a caller —
// the HTTP handlers, the MCP tools — returns one string per failure, from one place,
// instead of repeating the mapping per handler and letting the copies drift.
//
// A false return means the error is not a client-safe sentinel: the caller logs the cause
// and answers with a fixed generic message (constitution III).
func ClientMessage(err error) (string, bool) {
	switch {
	case errors.Is(err, ErrContactNotFound):
		return "contact not found", true
	case errors.Is(err, ErrAddressBookNotFound):
		return "address book not found", true
	case errors.Is(err, ErrTooManyIDs):
		return err.Error(), true // carries a count, never contact data
	}
	return "", false
}
