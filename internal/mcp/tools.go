package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"

	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/gumeniukcom/contactshq/internal/service"
)

const (
	// defaultPageSize and maxPageSize mirror the HTTP contact listing: default 50, values
	// out of range reset to 50 — never a different ceiling for a different transport.
	defaultPageSize = 50
	maxPageSize     = 200
)

// errResultTooLarge is the static answer for the one case the result bound can hit: a
// stored card so big (a photo-laden import, say) that its projection alone exceeds the
// budget. Named by id, never truncated (spec 009 FR-011).
var errResultTooLarge = errors.New("the contact is too large to return through MCP; use the HTTP API or the vCard export for it")

// errStaleETag is the conflict answer for a mutation gated on an etag the caller read
// too long ago. Static, actionable, never carries contact content.
var errStaleETag = errors.New("the contact changed since it was read; call get_contact and retry")

type toolDeps struct {
	contacts       *service.ContactService
	logger         *zap.Logger
	maxResultBytes int
}

// audit writes the one structured line every tools/call produces (spec 009 FR-009.1):
// who, with which credential, what tool, how long, and — for mutations — which contact.
// Argument and result content never appears: they are contact data.
func (d toolDeps) audit(ctx context.Context, tool string, mutating bool, ident Identity, target string, isErr bool, started time.Time) {
	if d.logger == nil {
		return
	}
	fields := []zap.Field{
		zap.String("request_id", requestIDFrom(ctx)),
		zap.String("tool", tool),
		zap.String("user_id", ident.UserID),
		zap.String("email", ident.Email),
		zap.String("credential", ident.Credential),
		zap.Bool("is_error", isErr),
		zap.Duration("duration", time.Since(started)),
	}
	if ident.AppPasswordID != "" {
		fields = append(fields, zap.String("app_password_id", ident.AppPasswordID))
	}
	if mutating {
		fields = append(fields, zap.String("target_contact_id", target))
	}
	d.logger.Info("mcp tool call", fields...)
}

// toolError classifies a service error before it becomes a tool result, because the
// SDK's typed handlers publish a returned error's text verbatim (spec 009 FR-010):
// sentinel errors map to the same client-safe messages the HTTP API answers with;
// everything else is logged with its cause and answered with the fixed generic text.
func (d toolDeps) toolError(err error) error {
	if msg, ok := service.ClientMessage(err); ok {
		return errors.New(msg)
	}
	if d.logger != nil {
		d.logger.Error("mcp tool call failed", zap.Error(err))
	}
	return errors.New("internal server error")
}

func newRequestID() string {
	return uuid.NewString()
}

// --- list_contacts ---

type listContactsInput struct {
	Query    string   `json:"query,omitempty"`
	Limit    int      `json:"limit,omitempty"`
	Offset   int      `json:"offset,omitempty"`
	Category []string `json:"category,omitempty"`
	Org      string   `json:"org,omitempty"`
	HasEmail *bool    `json:"has_email,omitempty"`
	HasPhone *bool    `json:"has_phone,omitempty"`
	SortBy   string   `json:"sort_by,omitempty"`
	SortDir  string   `json:"sort_dir,omitempty"`
}

type contactSummary struct {
	ID        string    `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Org       string    `json:"org,omitempty"`
	Title     string    `json:"title,omitempty"`
	Email     string    `json:"email,omitempty"`
	Phone     string    `json:"phone,omitempty"`
	ETag      string    `json:"etag"`
	UpdatedAt time.Time `json:"updated_at"`
}

type listContactsOutput struct {
	Contacts []contactSummary `json:"contacts"`
	Total    int              `json:"total"`
	Limit    int              `json:"limit"`
	Offset   int              `json:"offset"`
}

func addListContactsTool(server *sdkmcp.Server, deps toolDeps) {
	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name: "list_contacts",
		Description: "List or search the signed-in user's contacts, newest page first by name. " +
			"Pass query to search names, emails, phones, orgs and notes; omit it to page through everything. " +
			"filters: category (matches any of), org (exact), has_email, has_phone; " +
			"sort_by one of name, email, org, created_at, updated_at; sort_dir asc or desc. " +
			"Each contact carries id and etag — keep the etag if you plan to update or delete that contact later. " +
			"For bulk extraction use the instance's export endpoints instead of paging to the end.",
	}, func(ctx context.Context, req *sdkmcp.CallToolRequest, in listContactsInput) (*sdkmcp.CallToolResult, listContactsOutput, error) {
		started := time.Now()
		ident := identityFrom(ctx)

		limit, offset := normalizePaging(in.Limit, in.Offset)
		filters := repository.ListFilters{
			SortBy:   in.SortBy,
			SortDir:  in.SortDir,
			Category: in.Category,
			Org:      in.Org,
			HasEmail: in.HasEmail,
			HasPhone: in.HasPhone,
		}

		var (
			contacts []*domain.Contact
			total    int
			err      error
		)
		if in.Query != "" {
			contacts, total, err = deps.contacts.Search(ctx, ident.UserID, in.Query, limit, offset, filters)
		} else {
			contacts, total, err = deps.contacts.List(ctx, ident.UserID, limit, offset, filters)
		}

		deps.audit(ctx, "list_contacts", false, ident, "", err != nil, started)
		if err != nil {
			return nil, listContactsOutput{}, deps.toolError(err)
		}

		out := listContactsOutput{
			Contacts: make([]contactSummary, 0, len(contacts)), // [] never null (the nil-slice trap)
			Total:    total,
			Limit:    limit,
			Offset:   offset,
		}
		for _, c := range contacts {
			out.Contacts = append(out.Contacts, summarizeContact(c))
		}
		return nil, out, nil
	})
}

// normalizePaging is the HTTP handler's rule exactly: default 50, values ≤ 0 or above the
// ceiling reset to 50 (spec 009 FR-004.1).
func normalizePaging(limit, offset int) (int, int) {
	if limit <= 0 || limit > maxPageSize {
		limit = defaultPageSize
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// --- get_contact ---

type getContactInput struct {
	ID string `json:"id"`
}

func addGetContactTool(server *sdkmcp.Server, deps toolDeps) {
	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name: "get_contact",
		Description: "Fetch one contact in full: every structured property (emails, phones, addresses, urls, ims, " +
			"categories, notes and the rest) plus its id and etag, exactly in the shape update_contact's fields object accepts — " +
			"read, modify, submit the whole object back. Photos and the raw vCard are omitted; a contact too large to return " +
			"names itself and points at the HTTP API.",
	}, func(ctx context.Context, req *sdkmcp.CallToolRequest, in getContactInput) (*sdkmcp.CallToolResult, fullContact, error) {
		started := time.Now()
		ident := identityFrom(ctx)

		contact, err := deps.contacts.GetByID(ctx, ident.UserID, in.ID)

		deps.audit(ctx, "get_contact", false, ident, in.ID, err != nil, started)
		if err != nil {
			return nil, fullContact{}, deps.toolError(err)
		}

		full := projectContact(contact)
		if err := deps.checkResultSize(full); err != nil {
			return nil, fullContact{}, err
		}
		return nil, full, nil
	})
}

// --- create_contact ---

type createContactInput struct {
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Org       string `json:"org,omitempty"`
	Title     string `json:"title,omitempty"`
	Note      string `json:"note,omitempty"`
	// Fields is the structured form, the same object update_contact accepts; when present
	// it takes precedence over the flat fields.
	Fields *service.ContactFields `json:"fields,omitempty"`
}

func addCreateContactTool(server *sdkmcp.Server, deps toolDeps) {
	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name: "create_contact",
		Description: "Create a contact. The flat fields (first_name, last_name, email, phone, org, title, note) cover the " +
			"common case; multi-valued and structured properties — several emails or phones, addresses, categories — go in the " +
			"fields object, which takes precedence over the flat fields when both are present. Returns the created contact " +
			"with its id and etag.",
	}, func(ctx context.Context, req *sdkmcp.CallToolRequest, in createContactInput) (*sdkmcp.CallToolResult, fullContact, error) {
		started := time.Now()
		ident := identityFrom(ctx)

		contact, err := deps.contacts.Create(ctx, ident.UserID, service.CreateContactInput{
			FirstName: in.FirstName,
			LastName:  in.LastName,
			Email:     in.Email,
			Phone:     in.Phone,
			Org:       in.Org,
			Title:     in.Title,
			Note:      in.Note,
			Fields:    in.Fields,
		})

		target := ""
		if contact != nil {
			target = contact.ID
		}
		deps.audit(ctx, "create_contact", true, ident, target, err != nil, started)
		if err != nil {
			return nil, fullContact{}, deps.toolError(err)
		}

		full := projectContact(contact)
		if err := deps.checkResultSize(full); err != nil {
			return nil, fullContact{}, err
		}
		return nil, full, nil
	})
}

// --- update_contact ---

type updateContactInput struct {
	ID   string `json:"id"`
	ETag string `json:"etag"`
	// Flat partial updates: only the keys you send change; everything else stays.
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
	Email     *string `json:"email,omitempty"`
	Phone     *string `json:"phone,omitempty"`
	Org       *string `json:"org,omitempty"`
	Title     *string `json:"title,omitempty"`
	Note      *string `json:"note,omitempty"`
	// Fields REPLACES every property it covers — keys you omit are cleared. Get the
	// contact first, modify, and submit the complete object.
	Fields *service.ContactFields `json:"fields,omitempty"`
}

func addUpdateContactTool(server *sdkmcp.Server, deps toolDeps) {
	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name: "update_contact",
		Description: "Update a contact, gated by the etag you got from list_contacts or get_contact: if the contact changed " +
			"since you read it, the call fails with a conflict and nothing is written — get it again and retry. " +
			"Flat keys (first_name, last_name, email, phone, org, title, note) change only what you send. " +
			"The fields object REPLACES every property it covers: keys you omit are CLEARED — call get_contact first and submit " +
			"the complete object back, not a fragment. Returns the updated contact with its new etag.",
	}, func(ctx context.Context, req *sdkmcp.CallToolRequest, in updateContactInput) (*sdkmcp.CallToolResult, fullContact, error) {
		started := time.Now()
		ident := identityFrom(ctx)

		contact, err := deps.contacts.GetByID(ctx, ident.UserID, in.ID)
		if err != nil {
			deps.audit(ctx, "update_contact", true, ident, in.ID, true, started)
			return nil, fullContact{}, deps.toolError(err)
		}
		if contact.ETag != in.ETag {
			deps.audit(ctx, "update_contact", true, ident, in.ID, true, started)
			return nil, fullContact{}, errStaleETag
		}

		updated, err := deps.contacts.Update(ctx, ident.UserID, in.ID, service.UpdateContactInput{
			FirstName: in.FirstName,
			LastName:  in.LastName,
			Email:     in.Email,
			Phone:     in.Phone,
			Org:       in.Org,
			Title:     in.Title,
			Note:      in.Note,
			Fields:    in.Fields,
		})

		deps.audit(ctx, "update_contact", true, ident, in.ID, err != nil, started)
		if err != nil {
			return nil, fullContact{}, deps.toolError(err)
		}

		full := projectContact(updated)
		if err := deps.checkResultSize(full); err != nil {
			return nil, fullContact{}, err
		}
		return nil, full, nil
	})
}

// --- delete_contact ---

type deleteContactInput struct {
	ID   string `json:"id"`
	ETag string `json:"etag"`
}

type deleteContactOutput struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

func addDeleteContactTool(server *sdkmcp.Server, deps toolDeps) {
	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name: "delete_contact",
		Description: "Delete a contact permanently, gated by the etag you got from list_contacts or get_contact: if the contact " +
			"changed since you read it, the call fails with a conflict and nothing is deleted. Deletion is immediate, has no undo " +
			"and no server-side confirmation, propagates to connected sync providers (Google, CardDAV), and is recoverable only " +
			"from a backup. Confirm with the user before calling.",
	}, func(ctx context.Context, req *sdkmcp.CallToolRequest, in deleteContactInput) (*sdkmcp.CallToolResult, deleteContactOutput, error) {
		started := time.Now()
		ident := identityFrom(ctx)

		contact, err := deps.contacts.GetByID(ctx, ident.UserID, in.ID)
		if err != nil {
			deps.audit(ctx, "delete_contact", true, ident, in.ID, true, started)
			return nil, deleteContactOutput{}, deps.toolError(err)
		}
		if contact.ETag != in.ETag {
			deps.audit(ctx, "delete_contact", true, ident, in.ID, true, started)
			return nil, deleteContactOutput{}, errStaleETag
		}

		err = deps.contacts.Delete(ctx, ident.UserID, in.ID)

		deps.audit(ctx, "delete_contact", true, ident, in.ID, err != nil, started)
		if err != nil {
			return nil, deleteContactOutput{}, deps.toolError(err)
		}
		return nil, deleteContactOutput{ID: in.ID, Deleted: true}, nil
	})
}

// --- projections ---

// fullContact is the tool view of a contact: every property update_contact's fields
// object accepts, the flat display fields, id, etag and updated_at — with vcard_data and
// photo blobs omitted, so a read-modify-write round trip is lossless and a photo cannot
// blow the result budget (spec 009 FR-004.2).
type fullContact struct {
	ID        string    `json:"id"`
	ETag      string    `json:"etag"`
	UpdatedAt time.Time `json:"updated_at"`

	Email string `json:"email,omitempty"` // primary
	Phone string `json:"phone,omitempty"` // primary

	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name,omitempty"`
	LastName   string `json:"last_name"`
	NamePrefix string `json:"name_prefix,omitempty"`
	NameSuffix string `json:"name_suffix,omitempty"`
	Nickname   string `json:"nickname,omitempty"`

	Emails    []service.ContactFieldValue   `json:"emails"`
	Phones    []service.ContactFieldValue   `json:"phones"`
	URLs      []service.ContactFieldValue   `json:"urls"`
	IMs       []service.ContactFieldValue   `json:"ims"`
	Addresses []service.ContactAddressValue `json:"addresses"`

	Org        string `json:"org,omitempty"`
	Department string `json:"department,omitempty"`
	Title      string `json:"title,omitempty"`
	Role       string `json:"role,omitempty"`

	Note       string   `json:"note,omitempty"`
	Categories []string `json:"categories"`

	Birthday    string `json:"bday,omitempty"`
	Anniversary string `json:"anniversary,omitempty"`
	Gender      string `json:"gender,omitempty"`
	TZ          string `json:"tz,omitempty"`
	Geo         string `json:"geo,omitempty"`
}

func summarizeContact(c *domain.Contact) contactSummary {
	return contactSummary{
		ID:        c.ID,
		FirstName: c.FirstName,
		LastName:  c.LastName,
		Org:       c.Org,
		Title:     c.Title,
		Email:     c.Email,
		Phone:     c.Phone,
		ETag:      c.ETag,
		UpdatedAt: c.UpdatedAt,
	}
}

func projectContact(c *domain.Contact) fullContact {
	return fullContact{
		ID:        c.ID,
		ETag:      c.ETag,
		UpdatedAt: c.UpdatedAt,
		Email:     c.Email,
		Phone:     c.Phone,

		FirstName:  c.FirstName,
		MiddleName: c.MiddleName,
		LastName:   c.LastName,
		NamePrefix: c.NamePrefix,
		NameSuffix: c.NameSuffix,
		Nickname:   c.Nickname,

		Emails:    emailFields(c.Emails),
		Phones:    phoneFields(c.Phones),
		URLs:      urlFields(c.URLs),
		IMs:       imFields(c.IMs),
		Addresses: addressFields(c.Addresses),

		Org:        c.Org,
		Department: c.Department,
		Title:      c.Title,
		Role:       c.Role,

		Note:       c.Note,
		Categories: categoryValues(c.Categories),

		Birthday:    c.Bday,
		Anniversary: c.Anniversary,
		Gender:      c.Gender,
		TZ:          c.TZ,
		Geo:         c.Geo,
	}
}

// checkResultSize keeps a single oversized result from being written as a truncated or
// unbounded body: it marshals the projection and compares against the budget.
func (d toolDeps) checkResultSize(v any) error {
	if d.maxResultBytes <= 0 {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if len(b) > d.maxResultBytes {
		return errResultTooLarge
	}
	return nil
}

// The field mappers build the fields-object values, and never a nil slice: a nil slice
// marshals to null, and the consumer of these results is a model reading JSON.

func emailFields(in []*domain.ContactEmail) []service.ContactFieldValue {
	out := make([]service.ContactFieldValue, 0, len(in))
	for _, e := range in {
		out = append(out, service.ContactFieldValue{Value: e.Value, Type: e.Type, Label: e.Label, Pref: e.Pref})
	}
	return out
}

func phoneFields(in []*domain.ContactPhone) []service.ContactFieldValue {
	out := make([]service.ContactFieldValue, 0, len(in))
	for _, p := range in {
		out = append(out, service.ContactFieldValue{Value: p.Value, Type: p.Type, Label: p.Label, Pref: p.Pref})
	}
	return out
}

func urlFields(in []*domain.ContactURL) []service.ContactFieldValue {
	out := make([]service.ContactFieldValue, 0, len(in))
	for _, u := range in {
		out = append(out, service.ContactFieldValue{Value: u.Value, Type: u.Type, Pref: u.Pref})
	}
	return out
}

func imFields(in []*domain.ContactIM) []service.ContactFieldValue {
	out := make([]service.ContactFieldValue, 0, len(in))
	for _, m := range in {
		out = append(out, service.ContactFieldValue{Value: m.Value, Type: m.Type, Pref: m.Pref})
	}
	return out
}

func addressFields(in []*domain.ContactAddress) []service.ContactAddressValue {
	out := make([]service.ContactAddressValue, 0, len(in))
	for _, a := range in {
		out = append(out, service.ContactAddressValue{
			Type:       a.Type,
			Label:      a.Label,
			POBox:      a.POBox,
			Extended:   a.Extended,
			Street:     a.Street,
			City:       a.City,
			Region:     a.Region,
			PostalCode: a.PostalCode,
			Country:    a.Country,
			Pref:       a.Pref,
		})
	}
	return out
}

func categoryValues(in []*domain.ContactCategory) []string {
	out := make([]string, 0, len(in))
	for _, c := range in {
		out = append(out, c.Value)
	}
	return out
}
