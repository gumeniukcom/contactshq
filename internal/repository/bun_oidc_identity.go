package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/driver/pgdriver"
)

// ErrIdentityConflict flags an insert whose (issuer, subject) pair is already linked to
// an account. The database unique constraint is the source of truth; this error is how
// the service learns of it without string-matching driver errors at the call site.
var ErrIdentityConflict = errors.New("identity already linked to another account")

type BunOIDCIdentityRepository struct {
	db *bun.DB
}

func NewBunOIDCIdentityRepository(db *bun.DB) *BunOIDCIdentityRepository {
	return &BunOIDCIdentityRepository{db: db}
}

func (r *BunOIDCIdentityRepository) Create(ctx context.Context, i *domain.OIDCIdentity) error {
	_, err := r.db.NewInsert().Model(i).Exec(ctx)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrIdentityConflict
		}
	}
	return err
}

func (r *BunOIDCIdentityRepository) GetByIssuerSubject(ctx context.Context, issuer, subject string) (*domain.OIDCIdentity, error) {
	i := new(domain.OIDCIdentity)
	err := r.db.NewSelect().Model(i).
		Where("oi.issuer = ?", issuer).
		Where("oi.subject = ?", subject).
		Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return i, nil
}

func (r *BunOIDCIdentityRepository) GetByID(ctx context.Context, id string) (*domain.OIDCIdentity, error) {
	i := new(domain.OIDCIdentity)
	err := r.db.NewSelect().Model(i).Where("oi.id = ?", id).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return i, nil
}

func (r *BunOIDCIdentityRepository) ListByUser(ctx context.Context, userID string) ([]*domain.OIDCIdentity, error) {
	var list []*domain.OIDCIdentity
	err := r.db.NewSelect().Model(&list).
		Where("oi.user_id = ?", userID).
		OrderExpr("oi.created_at ASC").
		Scan(ctx)
	return list, err
}

// Delete removes the caller's own identity only: the user_id in the WHERE is the guard,
// so another user's identity id reads as "not found" rather than "forbidden" — the same
// shape the API contract fixes at 404.
func (r *BunOIDCIdentityRepository) Delete(ctx context.Context, id, userID string) error {
	res, err := r.db.NewDelete().Model((*domain.OIDCIdentity)(nil)).
		Where("id = ?", id).
		Where("user_id = ?", userID).
		Exec(ctx)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// CountPasswordlessOnly counts users whose only credential is an OIDC identity: they
// have an identity row, an empty password hash and no app password. This powers the
// startup lockout warning — disabling SSO strands exactly these accounts.
func (r *BunOIDCIdentityRepository) CountPasswordlessOnly(ctx context.Context) (int, error) {
	var count int
	err := r.db.NewSelect().
		TableExpr("oidc_identities AS oi").
		ColumnExpr("COUNT(DISTINCT oi.user_id)").
		Join("JOIN users AS u ON u.id = oi.user_id").
		Where("u.password_hash = ''").
		Where("NOT EXISTS (SELECT 1 FROM app_passwords ap WHERE ap.user_id = oi.user_id)").
		Scan(ctx, &count)
	return count, err
}

// isUniqueViolation recognises the constraint-violation shape of both drivers: pgdriver
// exposes the SQLSTATE, SQLite reports a message. Anything else is not a conflict.
func isUniqueViolation(err error) bool {
	var pgErr *pgdriver.Error
	if errors.As(err, &pgErr) && pgErr.Field('C') == "23505" {
		return true
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}
