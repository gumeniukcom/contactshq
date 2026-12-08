package carddav

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/emersion/go-vcard"
	"github.com/google/uuid"
	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/gumeniukcom/contactshq/internal/repository"
	chqvcard "github.com/gumeniukcom/contactshq/internal/vcard"
	"github.com/gumeniukcom/go-webdav"
	"github.com/gumeniukcom/go-webdav/carddav"
)

// contextKey is used for passing auth info through context.
type contextKey string

const userIDKey contextKey = "userID"
const userEmailKey contextKey = "userEmail"

func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

func GetUserID(ctx context.Context) string {
	v, _ := ctx.Value(userIDKey).(string)
	return v
}

func WithUserEmail(ctx context.Context, email string) context.Context {
	return context.WithValue(ctx, userEmailKey, email)
}

func GetUserEmail(ctx context.Context) string {
	v, _ := ctx.Value(userEmailKey).(string)
	return v
}

// go-webdav resolves the kind of resource a request targets purely from the number of
// path segments below the prefix: 1 = user principal, 2 = address book home set,
// 3 = address book, 4 = address object. The layout below must keep those depths, or
// the handler misroutes — a collection PROPFIND lists nothing and DELETE of a contact
// is dispatched to DeleteAddressBook.
//
//	/dav/{email}/                            principal
//	/dav/{email}/addressbooks/               home set
//	/dav/{email}/addressbooks/contacts/      address book
//	/dav/{email}/addressbooks/contacts/{uid}.vcf   address object
const (
	homeSetSegment     = "addressbooks"
	addressBookSegment = "contacts"
)

// PrincipalPath is the CardDAV principal URL for a user, the value iOS configuration
// profiles point at.
func PrincipalPath(prefix, email string) string {
	return prefix + "/" + email + "/"
}

// HomeSetPath is the address book home set URL for a user.
func HomeSetPath(prefix, email string) string {
	return PrincipalPath(prefix, email) + homeSetSegment + "/"
}

// AddressBookPath is the collection URL clients sync contacts from.
func AddressBookPath(prefix, email string) string {
	return HomeSetPath(prefix, email) + addressBookSegment + "/"
}

// AddressObjectPath is the URL of a single contact within the address book.
func AddressObjectPath(prefix, email, uid string) string {
	return AddressBookPath(prefix, email) + uid + ".vcf"
}

// errNotFound marks a backend miss that go-webdav must answer as 404 rather than its default
// 500 with the internal message. It is deliberately not a plain fmt.Errorf: go-webdav maps any
// non-HTTPError to 500 and puts err.Error() into the body, which is the opposite of what the
// API's central error handler promises (constitution Principle III).
var errNotFound = webdav.NewHTTPError(http.StatusNotFound, nil)

// errMethodNotAllowed marks an operation the single-address-book product does not offer.
// 403, not 500: the request is valid and understood, and the answer is a policy, not a failure.
var errMethodNotAllowed = webdav.NewHTTPError(http.StatusForbidden, nil)

type Backend struct {
	userRepo    repository.UserRepository
	abRepo      repository.AddressBookRepository
	contactRepo repository.ContactRepository
	prefix      string
	// maxResourceSize is advertised to clients as CARDDAV:max-resource-size and enforced on
	// PUT. Zero means the property is omitted and nothing is checked, which is how go-webdav
	// behaved before; config refuses a non-positive value, so the server never runs that way.
	maxResourceSize int64
}

func NewBackend(userRepo repository.UserRepository, abRepo repository.AddressBookRepository, contactRepo repository.ContactRepository, prefix string) *Backend {
	return &Backend{
		userRepo:    userRepo,
		abRepo:      abRepo,
		contactRepo: contactRepo,
		prefix:      prefix,
	}
}

// WithMaxResourceSize advertises a per-card size limit to clients and enforces it on PUT.
func (b *Backend) WithMaxResourceSize(bytes int64) *Backend {
	b.maxResourceSize = bytes
	return b
}

func (b *Backend) CurrentUserPrincipal(ctx context.Context) (string, error) {
	email := GetUserEmail(ctx)
	if email == "" {
		return "", fmt.Errorf("no authenticated user")
	}
	return PrincipalPath(b.prefix, email), nil
}

func (b *Backend) AddressBookHomeSetPath(ctx context.Context) (string, error) {
	email := GetUserEmail(ctx)
	if email == "" {
		return "", fmt.Errorf("no authenticated user")
	}
	return HomeSetPath(b.prefix, email), nil
}

func (b *Backend) ListAddressBooks(ctx context.Context) ([]carddav.AddressBook, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return nil, fmt.Errorf("no authenticated user")
	}

	ab, err := b.abRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if ab == nil {
		return nil, nil
	}

	email := GetUserEmail(ctx)
	return []carddav.AddressBook{
		{
			Path:        AddressBookPath(b.prefix, email),
			Name:        ab.Name,
			Description: ab.Description,
			// Announced so a client learns the limit before uploading rather than by being
			// refused afterwards; go-webdav renders it as CARDDAV:max-resource-size.
			MaxResourceSize: b.maxResourceSize,
		},
	}, nil
}

func (b *Backend) GetAddressBook(ctx context.Context, path string) (*carddav.AddressBook, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return nil, fmt.Errorf("no authenticated user")
	}

	ab, err := b.abRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if ab == nil {
		return nil, fmt.Errorf("address book not found")
	}

	email := GetUserEmail(ctx)
	return &carddav.AddressBook{
		Path:            AddressBookPath(b.prefix, email),
		Name:            ab.Name,
		Description:     ab.Description,
		MaxResourceSize: b.maxResourceSize,
	}, nil
}

func (b *Backend) CreateAddressBook(ctx context.Context, addressBook *carddav.AddressBook) error {
	return errMethodNotAllowed
}

func (b *Backend) DeleteAddressBook(ctx context.Context, path string) error {
	return errMethodNotAllowed
}

func (b *Backend) GetAddressObject(ctx context.Context, path string, req *carddav.AddressDataRequest) (*carddav.AddressObject, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return nil, fmt.Errorf("no authenticated user")
	}

	ab, err := b.abRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if ab == nil {
		return nil, fmt.Errorf("address book not found")
	}

	uid := extractUIDFromPath(path)
	if uid == "" {
		return nil, errNotFound
	}

	contact, err := b.contactRepo.GetByUID(ctx, ab.ID, uid)
	if err != nil {
		return nil, err
	}
	if contact == nil {
		return nil, errNotFound
	}

	return contactToAddressObject(contact, path)
}

func (b *Backend) ListAddressObjects(ctx context.Context, path string, req *carddav.AddressDataRequest) ([]carddav.AddressObject, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return nil, fmt.Errorf("no authenticated user")
	}

	ab, err := b.abRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if ab == nil {
		return nil, nil
	}

	contacts, err := b.contactRepo.ListAll(ctx, ab.ID)
	if err != nil {
		return nil, err
	}

	email := GetUserEmail(ctx)
	objects := make([]carddav.AddressObject, 0, len(contacts))
	for _, c := range contacts {
		objPath := AddressObjectPath(b.prefix, email, c.UID)
		obj, err := contactToAddressObject(c, objPath)
		if err != nil {
			continue
		}
		objects = append(objects, *obj)
	}

	return objects, nil
}

func (b *Backend) QueryAddressObjects(ctx context.Context, path string, query *carddav.AddressBookQuery) ([]carddav.AddressObject, error) {
	objects, err := b.ListAddressObjects(ctx, path, &query.DataRequest)
	if err != nil {
		return nil, err
	}
	if query == nil || len(query.PropFilters) == 0 {
		return objects, nil
	}

	out := make([]carddav.AddressObject, 0, len(objects))
	for _, obj := range objects {
		if matchQuery(obj.Card, query) {
			out = append(out, obj)
		}
	}
	return out, nil
}

func (b *Backend) PutAddressObject(ctx context.Context, path string, card vcard.Card, opts *carddav.PutAddressObjectOptions) (*carddav.AddressObject, error) {
	userID := GetUserID(ctx)
	if userID == "" {
		return nil, fmt.Errorf("no authenticated user")
	}

	ab, err := b.abRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if ab == nil {
		return nil, fmt.Errorf("address book not found")
	}

	uid := extractUIDFromPath(path)
	if uid == "" {
		// Try getting UID from card
		if uidField := card.Get(vcard.FieldUID); uidField != nil {
			uid = uidField.Value
		}
		if uid == "" {
			uid = uuid.New().String()
		}
	}

	// The contact is keyed on the UID in the path, so the stored card must carry the same one.
	// Storing the client's bytes unchanged left a card claiming a different UID, and that card
	// is what export and sync push onward.
	vcardData := chqvcard.InjectUID(cardToString(card), uid)

	// Policy, not protection: go-webdav has already read and decoded the body (its own
	// max-resource-size check is a TODO at carddav/server.go:671), and the only limit that
	// bounds memory is Fiber's global server.max_body_bytes, under which /dav is mounted.
	// What this buys is that a card the collection advertised as too large does not reach
	// the database, and the client is told why instead of being quietly obeyed.
	if b.maxResourceSize > 0 && int64(len(vcardData)) > b.maxResourceSize {
		return nil, webdav.NewHTTPError(http.StatusRequestEntityTooLarge,
			fmt.Errorf("card is %d bytes, above the advertised maximum of %d",
				len(vcardData), b.maxResourceSize))
	}

	h := sha256.Sum256([]byte(vcardData))
	etag := hex.EncodeToString(h[:8])

	now := time.Now()

	parsed, parseErr := chqvcard.ParseVCard(vcardData)
	if parseErr != nil {
		parsed = &chqvcard.ParsedContact{}
	}

	existing, err := b.contactRepo.GetByUID(ctx, ab.ID, uid)
	if err != nil {
		return nil, err
	}

	if err := checkPreconditions(opts, existing); err != nil {
		return nil, err
	}

	contact := existing
	if contact == nil {
		contact = &domain.Contact{
			ID:            uuid.New().String(),
			AddressBookID: ab.ID,
			UID:           uid,
			CreatedAt:     now,
		}
	}
	contact.VCardData = vcardData
	contact.ETag = etag
	contact.UpdatedAt = now
	chqvcard.ApplyToContact(contact, parsed)

	if err := b.contactRepo.Save(ctx, contact, chqvcard.ChildRecordsFor(contact.ID, parsed)); err != nil {
		return nil, err
	}

	return &carddav.AddressObject{
		Path:    path,
		ModTime: now,
		// Unquoted: go-webdav quotes the value when it writes the ETag header. Quoting
		// it here produced a doubly-quoted, malformed header.
		ETag: etag,
		Card: card,
	}, nil
}

// checkPreconditions enforces the If-Match and If-None-Match headers a CardDAV client
// sends to guard against lost updates. Ignoring them meant two devices editing the same
// contact would each overwrite the other without noticing.
func checkPreconditions(opts *carddav.PutAddressObjectOptions, existing *domain.Contact) error {
	if opts == nil {
		return nil
	}

	// "If-None-Match: *" means create only — fail if the contact is already there.
	if opts.IfNoneMatch.IsSet() {
		if existing != nil {
			return webdav.NewHTTPError(http.StatusPreconditionFailed,
				fmt.Errorf("contact %s already exists", existing.UID))
		}
		return nil
	}

	if !opts.IfMatch.IsSet() {
		return nil
	}

	// "If-Match" means update only, and only if the client saw the current version.
	if existing == nil {
		return webdav.NewHTTPError(http.StatusPreconditionFailed,
			fmt.Errorf("contact does not exist"))
	}
	match, err := opts.IfMatch.MatchETag(existing.ETag)
	if err != nil {
		return webdav.NewHTTPError(http.StatusBadRequest, err)
	}
	if !match {
		return webdav.NewHTTPError(http.StatusPreconditionFailed,
			fmt.Errorf("contact %s was modified by someone else", existing.UID))
	}
	return nil
}

func (b *Backend) DeleteAddressObject(ctx context.Context, path string) error {
	userID := GetUserID(ctx)
	if userID == "" {
		return fmt.Errorf("no authenticated user")
	}

	ab, err := b.abRepo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if ab == nil {
		return fmt.Errorf("address book not found")
	}

	uid := extractUIDFromPath(path)
	if uid == "" {
		return errNotFound
	}

	contact, err := b.contactRepo.GetByUID(ctx, ab.ID, uid)
	if err != nil {
		return err
	}
	if contact == nil {
		return errNotFound
	}

	return b.contactRepo.Delete(ctx, contact.ID)
}

func extractUIDFromPath(path string) string {
	// Path format: /dav/{email}/addressbooks/contacts/{uid}.vcf
	parts := strings.Split(strings.TrimSuffix(path, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	last := parts[len(parts)-1]
	return strings.TrimSuffix(last, ".vcf")
}

// contactToAddressObject builds the go-webdav view of one stored contact.
//
// Data carries the stored bytes verbatim: every read surface — GET bodies, whole-card
// address-data, the derived content length — comes from them, so what a device reads is
// exactly what this hub stored, never a re-encoding (the vanilla encoder escapes every
// value uniformly, corrupting PHOTO/URL/CATEGORIES; that is why internal/vcard exists).
// A card that fails to decode is served as stored; the Card is the minimal fallback the
// query filter and prop-subset emission structurally need. ContentLength is deliberately
// not set: the fork derives it from Data, and two owners of one length is how the
// truncation bug was born.
func contactToAddressObject(contact *domain.Contact, path string) (*carddav.AddressObject, error) {
	card, err := vcard.NewDecoder(strings.NewReader(contact.VCardData)).Decode()
	if err != nil {
		// If we can't parse, hand the filter and the subset emission a minimal card;
		// the stored bytes still leave verbatim through Data.
		card = make(vcard.Card)
		card.SetValue(vcard.FieldUID, contact.UID)
		card.SetValue(vcard.FieldVersion, "3.0")
		card.SetValue(vcard.FieldFormattedName, contact.FirstName+" "+contact.LastName)
	}

	return &carddav.AddressObject{
		Path:    path,
		ModTime: contact.UpdatedAt,
		ETag:    contact.ETag,
		Card:    card,
		Data:    []byte(contact.VCardData),
	}, nil
}

// cardToString delegates to the shared encoder; see the note in internal/vcard/encoder.go.
func cardToString(card vcard.Card) string {
	return chqvcard.CardToString(card)
}
