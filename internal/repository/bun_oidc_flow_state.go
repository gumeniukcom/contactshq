package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gumeniukcom/contactshq/internal/domain"
	"github.com/uptrace/bun"
)

type BunOIDCFlowStateRepository struct {
	db *bun.DB
}

func NewBunOIDCFlowStateRepository(db *bun.DB) *BunOIDCFlowStateRepository {
	return &BunOIDCFlowStateRepository{db: db}
}

func (r *BunOIDCFlowStateRepository) Create(ctx context.Context, s *domain.OIDCFlowState) error {
	_, err := r.db.NewInsert().Model(s).Exec(ctx)
	return err
}

func (r *BunOIDCFlowStateRepository) Get(ctx context.Context, id string) (*domain.OIDCFlowState, error) {
	s := new(domain.OIDCFlowState)
	err := r.db.NewSelect().Model(s).Where("ofs.id = ?", id).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return s, nil
}

func (r *BunOIDCFlowStateRepository) GetByExchangeCode(ctx context.Context, codeHash string) (*domain.OIDCFlowState, error) {
	s := new(domain.OIDCFlowState)
	err := r.db.NewSelect().Model(s).Where("ofs.exchange_code = ?", codeHash).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return s, nil
}

// TransitionToExchange moves a login flow into its 120-second exchange window — the
// phase-2 write. The WHERE exchange_code IS NULL clause is the state's single-use gate:
// only the first caller wins, the bool says which. Rows affected, not intent.
func (r *BunOIDCFlowStateRepository) TransitionToExchange(ctx context.Context, id, codeHash, userID string, expiresAt time.Time) (bool, error) {
	res, err := r.db.NewUpdate().
		Model((*domain.OIDCFlowState)(nil)).
		Set("exchange_code = ?", codeHash).
		Set("user_id = ?", userID).
		Set("code_verifier = ''").
		Set("nonce = ''").
		Set("expires_at = ?", expiresAt).
		Where("id = ?", id).
		Where("exchange_code IS NULL").
		Exec(ctx)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

// DeleteCAS consumes a link flow: compare-and-swap on the verifier, so exactly one
// callback of the same row ever succeeds even if two run concurrently.
func (r *BunOIDCFlowStateRepository) DeleteCAS(ctx context.Context, id, codeVerifier string) (bool, error) {
	res, err := r.db.NewDelete().Model((*domain.OIDCFlowState)(nil)).
		Where("id = ?", id).
		Where("code_verifier = ?", codeVerifier).
		Exec(ctx)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

// DeleteByExchangeCode consumes the one-time code: the DELETE is the gate — the first
// caller to affect a row owns the exchange, everyone else finds nothing.
func (r *BunOIDCFlowStateRepository) DeleteByExchangeCode(ctx context.Context, codeHash string) (bool, error) {
	res, err := r.db.NewDelete().Model((*domain.OIDCFlowState)(nil)).
		Where("exchange_code = ?", codeHash).
		Exec(ctx)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}

// PurgeExpired drops abandoned flows. Called on every start, so the table's steady state
// is bounded by the rate limits without any background job.
func (r *BunOIDCFlowStateRepository) PurgeExpired(ctx context.Context, now time.Time) error {
	_, err := r.db.NewDelete().Model((*domain.OIDCFlowState)(nil)).
		Where("expires_at < ?", now).
		Exec(ctx)
	return err
}
