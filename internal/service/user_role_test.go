package service

import (
	"context"
	"errors"
	"testing"

	"github.com/gumeniukcom/contactshq/internal/domain"
)

func adminWithID(id string) *domain.User {
	return &domain.User{ID: id, Email: id + "@example.com", Role: RoleAdmin}
}

func memberWithID(id string) *domain.User {
	return &domain.User{ID: id, Email: id + "@example.com", Role: RoleUser}
}

// An instance with no administrator cannot appoint one: registration gives the role to the first
// account only, and every later appointment needs the admin API. These tests hold the line where
// the last one would otherwise be lost.

func TestDelete_RefusesToRemoveTheLastAdmin(t *testing.T) {
	only := adminWithID("only")
	svc, _ := newUserServiceWith(t, only)

	err := svc.Delete(context.Background(), only.ID)

	if !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("Delete of the only administrator returned %v, want ErrLastAdmin", err)
	}
}

func TestDelete_AllowsAnAdminWhenAnotherRemains(t *testing.T) {
	first, second := adminWithID("first"), adminWithID("second")
	svc, _ := newUserServiceWith(t, first, second)

	if err := svc.Delete(context.Background(), first.ID); err != nil {
		t.Fatalf("Delete with a second administrator in place: %v", err)
	}
}

func TestDelete_LeavesAnOrdinaryUserUnaffected(t *testing.T) {
	svc, _ := newUserServiceWith(t, adminWithID("admin"), memberWithID("member"))

	if err := svc.Delete(context.Background(), "member"); err != nil {
		t.Fatalf("Delete of an ordinary user: %v", err)
	}
}

func TestUpdateRole_RefusesToDemoteTheLastAdmin(t *testing.T) {
	only := adminWithID("only")
	svc, _ := newUserServiceWith(t, only)

	err := svc.UpdateRole(context.Background(), only.ID, RoleUser)

	if !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("demoting the only administrator returned %v, want ErrLastAdmin", err)
	}
	if only.Role != RoleAdmin {
		t.Fatalf("a refused demotion still changed the role to %q", only.Role)
	}
}

func TestUpdateRole_AllowsDemotionWhenAnotherAdminRemains(t *testing.T) {
	first, second := adminWithID("first"), adminWithID("second")
	svc, _ := newUserServiceWith(t, first, second)

	if err := svc.UpdateRole(context.Background(), first.ID, RoleUser); err != nil {
		t.Fatalf("demotion with a second administrator in place: %v", err)
	}
	if first.Role != RoleUser {
		t.Fatalf("role after an allowed demotion is %q, want %q", first.Role, RoleUser)
	}
	if second.Role != RoleAdmin {
		t.Fatalf("demoting one administrator changed another's role to %q", second.Role)
	}
}

func TestUpdateRole_RejectsAnUnknownRole(t *testing.T) {
	member := memberWithID("member")
	svc, _ := newUserServiceWith(t, member)

	err := svc.UpdateRole(context.Background(), member.ID, "root")

	if !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("an unknown role returned %v, want ErrInvalidRole", err)
	}
	if member.Role != RoleUser {
		t.Fatalf("a rejected role still changed the stored role to %q", member.Role)
	}
}

func TestSetRole_AddressesTheUserByEmail(t *testing.T) {
	member := memberWithID("member")
	svc, _ := newUserServiceWith(t, adminWithID("admin"), member)

	if err := svc.SetRole(context.Background(), "member@example.com", RoleAdmin); err != nil {
		t.Fatalf("SetRole by email: %v", err)
	}
	if member.Role != RoleAdmin {
		t.Fatalf("role after promotion is %q, want %q", member.Role, RoleAdmin)
	}

	if err := svc.SetRole(context.Background(), "nobody@example.com", RoleAdmin); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("an unknown email returned %v, want ErrUserNotFound", err)
	}
}
