package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gumeniukcom/contactshq/internal/repository"
	"github.com/gumeniukcom/contactshq/internal/service"
)

type ContactHandler struct {
	contactService *service.ContactService
}

func NewContactHandler(contactService *service.ContactService) *ContactHandler {
	return &ContactHandler{contactService: contactService}
}

func (h *ContactHandler) List(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	query := c.Query("q")

	if limit <= 0 || limit > 200 {
		limit = 50
	}

	filters := repository.ListFilters{
		SortBy:  c.Query("sort_by", "name"),
		SortDir: c.Query("sort_dir", "asc"),
		Org:     c.Query("org"),
	}
	if cat := c.Query("category"); cat != "" {
		filters.Category = strings.Split(cat, ",")
	}
	if v := c.Query("has_email"); v != "" {
		b := v == "true" || v == "1"
		filters.HasEmail = &b
	}
	if v := c.Query("has_phone"); v != "" {
		b := v == "true" || v == "1"
		filters.HasPhone = &b
	}

	var contacts interface{}
	var total int
	var err error

	if query != "" {
		contacts, total, err = h.contactService.Search(c.Context(), userID, query, limit, offset, filters)
	} else {
		contacts, total, err = h.contactService.List(c.Context(), userID, limit, offset, filters)
	}

	if err != nil {
		if errors.Is(err, service.ErrAddressBookNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "address book not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list contacts"})
	}

	return c.JSON(fiber.Map{
		"contacts": contacts,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

func (h *ContactHandler) Facets(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	facets, err := h.contactService.Facets(c.Context(), userID)
	if err != nil {
		if errors.Is(err, service.ErrAddressBookNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "address book not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get facets"})
	}

	return c.JSON(facets)
}

func (h *ContactHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	var input service.CreateContactInput
	if err := decodeContactBody(c, &input); err != nil {
		return rejectContactBody(c, err)
	}

	contact, err := h.contactService.Create(c.Context(), userID, input)
	if err != nil {
		if errors.Is(err, service.ErrAddressBookNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "address book not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create contact"})
	}

	return c.Status(fiber.StatusCreated).JSON(contact)
}

func (h *ContactHandler) Get(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	contactID := c.Params("id")

	contact, err := h.contactService.GetByID(c.Context(), userID, contactID)
	if err != nil {
		if errors.Is(err, service.ErrContactNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "contact not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get contact"})
	}

	return c.JSON(contact)
}

func (h *ContactHandler) Update(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	contactID := c.Params("id")

	var input service.UpdateContactInput
	if err := decodeContactBody(c, &input); err != nil {
		return rejectContactBody(c, err)
	}

	contact, err := h.contactService.Update(c.Context(), userID, contactID, input)
	if err != nil {
		if errors.Is(err, service.ErrContactNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "contact not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update contact"})
	}

	return c.JSON(contact)
}

func (h *ContactHandler) Delete(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	contactID := c.Params("id")

	err := h.contactService.Delete(c.Context(), userID, contactID)
	if err != nil {
		if errors.Is(err, service.ErrContactNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "contact not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete contact"})
	}

	return c.JSON(fiber.Map{"message": "contact deleted"})
}

// errTrailingJSON reports a body that holds something after its first JSON value.
var errTrailingJSON = errors.New("body must hold a single JSON value")

// decodeContactBody decodes the body of a contact create or update into out.
//
// A JSON body is decoded strictly: a key that out does not declare is an error rather than
// something to drop. These endpoints take multi-valued data only inside "fields", and a caller
// that sent it at the top level used to get a 201 and a contact that did not contain it. A body
// in any other content type goes through the framework's parser, as every other endpoint does.
func decodeContactBody(c *fiber.Ctx, out any) error {
	if !c.Is("json") {
		return c.BodyParser(out)
	}

	dec := json.NewDecoder(bytes.NewReader(c.Body()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return err
	}
	if dec.More() {
		return errTrailingJSON
	}
	return nil
}

// rejectContactBody answers a body that could not be decoded.
//
// An unknown key is named, with the hint that matters for these two endpoints: multi-valued and
// structured properties have their own keys, but only inside "fields". Every other decoding
// failure keeps the same message as before, because its text is about Go types and not for a
// client.
func rejectContactBody(c *fiber.Ctx, err error) error {
	key := unknownJSONKey(err)
	if key == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	path := unknownJSONPath(c.Body(), key)
	message := fmt.Sprintf("unknown field %q", path)
	if path == key {
		message += ": multi-valued and structured properties go inside \"fields\""
	}
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": message})
}

// unknownJSONKey returns the key the decoder refused for being unknown, or "" when err is some
// other decoding error. The standard library reports it in the error's text and in no other way.
func unknownJSONKey(err error) string {
	const prefix = "json: unknown field "
	msg := err.Error()
	if !strings.HasPrefix(msg, prefix) {
		return ""
	}
	key, unquoteErr := strconv.Unquote(strings.TrimPrefix(msg, prefix))
	if unquoteErr != nil {
		return ""
	}
	return key
}

// unknownJSONPath says where in the body the unknown key was: at the top level, or inside
// "fields", which is the only nested object these endpoints accept. The decoder names the key
// but not its parent, and "photo" alone would send a caller looking in the wrong place.
func unknownJSONPath(body []byte, key string) string {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(body, &top); err != nil {
		return key
	}
	if _, ok := top[key]; ok {
		return key
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(top["fields"], &fields); err == nil {
		if _, ok := fields[key]; ok {
			return "fields." + key
		}
	}
	return key
}

type bulkDeleteRequest struct {
	IDs []string `json:"ids"`
}

// BulkDelete removes several contacts in one request, reporting how many existed.
func (h *ContactHandler) BulkDelete(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	var req bulkDeleteRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	if len(req.IDs) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "ids is required"})
	}

	deleted, err := h.contactService.DeleteMany(c.Context(), userID, req.IDs)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrTooManyIDs):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		case errors.Is(err, service.ErrAddressBookNotFound):
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "address book not found"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete contacts"})
		}
	}

	return c.JSON(fiber.Map{"deleted": deleted, "requested": len(req.IDs)})
}

func (h *ContactHandler) DeleteAll(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	if err := h.contactService.DeleteAll(c.Context(), userID); err != nil {
		if errors.Is(err, service.ErrAddressBookNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "address book not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete contacts"})
	}

	return c.JSON(fiber.Map{"message": "all contacts deleted"})
}

func (h *ContactHandler) GetVCard(c *fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	contactID := c.Params("id")

	contact, err := h.contactService.GetByID(c.Context(), userID, contactID)
	if err != nil {
		if errors.Is(err, service.ErrContactNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "contact not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to get contact"})
	}

	c.Set("Content-Type", "text/vcard; charset=utf-8")
	c.Set("Content-Disposition", "attachment; filename=\""+contact.UID+".vcf\"")
	return c.SendString(contact.VCardData)
}
