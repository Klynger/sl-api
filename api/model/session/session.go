package sessionModel

import (
	"time"

	"github.com/google/uuid"
)

// Session is one login of one user. It has no DTO on purpose: nothing in it is
// meant to leave the server. TokenHash is the hash of the token the browser
// holds, never the token itself.
type Session struct {
	ID        uuid.UUID `gorm:"primarykey"`
	TokenHash string
	UserID    uuid.UUID
	CreatedAt time.Time
	ExpiresAt time.Time
}

func (Session) TableName() string {
	return "sessions"
}
