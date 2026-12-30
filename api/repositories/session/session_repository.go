package sessionRepository

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	sessionModel "sl-api/api/model/session"
)

type SessionRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *SessionRepository {
	return &SessionRepository{
		db: db,
	}
}

func (r *SessionRepository) Create(session *sessionModel.Session) (*sessionModel.Session, error) {
	if err := r.db.Create(session).Error; err != nil {
		return nil, err
	}

	return session, nil
}

// ReadActiveByTokenHash finds the session a token belongs to. It returns
// gorm.ErrRecordNotFound for an unknown token and for an expired session alike.
func (r *SessionRepository) ReadActiveByTokenHash(tokenHash string) (*sessionModel.Session, error) {
	session := &sessionModel.Session{}
	if err := r.db.
		Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now()).
		First(&session).Error; err != nil {
		return nil, err
	}

	return session, nil
}

func (r *SessionRepository) UpdateExpiry(id uuid.UUID, expiresAt time.Time) error {
	return r.db.Model(&sessionModel.Session{}).
		Where("id = ?", id).
		Update("expires_at", expiresAt).Error
}

// DeleteByTokenHash ends one session. Ending one that is already gone is not an
// error: the outcome the caller wants is the same.
func (r *SessionRepository) DeleteByTokenHash(tokenHash string) error {
	return r.db.Where("token_hash = ?", tokenHash).Delete(&sessionModel.Session{}).Error
}

// DeleteByUserID ends every session of a user, on all their devices.
func (r *SessionRepository) DeleteByUserID(userID uuid.UUID) error {
	return r.db.Where("user_id = ?", userID).Delete(&sessionModel.Session{}).Error
}

// DeleteExpired clears out rows that no longer work anyway, so they do not pile
// up in the table.
func (r *SessionRepository) DeleteExpired() error {
	return r.db.Where("expires_at <= ?", time.Now()).Delete(&sessionModel.Session{}).Error
}
