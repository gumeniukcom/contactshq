package domain

import (
	"time"

	"github.com/uptrace/bun"
)

type User struct {
	bun.BaseModel `bun:"table:users,alias:u"`

	ID           string    `bun:",pk,type:text" json:"id"`
	Email        string    `bun:",unique,notnull" json:"email"`
	PasswordHash string    `bun:",notnull" json:"-"`
	DisplayName  string    `bun:",default:''" json:"display_name"`
	Role         string    `bun:",notnull,default:'user'" json:"role"`

	// HasPassword is computed at load, not stored: an empty hash is the marker of a
	// provisioned account with no password (spec 011, FR-025). The API reports it so
	// the UI can offer "set a password" rather than "change password", and the
	// last-identity unlink guard can pre-warn.
	HasPassword bool `bun:"-" json:"has_password"`

	CreatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time `bun:",nullzero,notnull,default:current_timestamp" json:"updated_at"`
}

// ComputeHasPassword derives HasPassword from the stored hash. Call it wherever a User
// leaves the repository toward an API response.
func (u *User) ComputeHasPassword() {
	u.HasPassword = u.PasswordHash != ""
}
