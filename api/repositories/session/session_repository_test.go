package sessionRepository_test

import (
	"errors"
	"regexp"
	"testing"
	"time"

	sessionModel "sl-api/api/model/session"
	sessionRepository "sl-api/api/repositories/session"
	mockDB "sl-api/mock/db"
	testUtil "sl-api/util/test"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestRepository_Create(t *testing.T) {
	t.Parallel()

	repo, mock := newRepository(t)
	session := &sessionModel.Session{
		ID:        uuid.New(),
		TokenHash: "hash",
		UserID:    uuid.New(),
		ExpiresAt: time.Now().Add(time.Hour),
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO "sessions" ("id","token_hash","user_id","created_at","expires_at")`)).
		WithArgs(session.ID, "hash", session.UserID, mockDB.AnyTime{}, session.ExpiresAt).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	_, err := repo.Create(session)
	testUtil.NoError(t, err)
	testUtil.NoError(t, mock.ExpectationsWereMet())
}

func TestRepository_ReadActiveByTokenHash(t *testing.T) {
	t.Parallel()

	repo, mock := newRepository(t)
	userID := uuid.New()

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "sessions" WHERE token_hash = $1 AND expires_at > $2`)).
		WithArgs("hash", mockDB.AnyTime{}, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}).AddRow(uuid.New(), userID))

	session, err := repo.ReadActiveByTokenHash("hash")
	testUtil.NoError(t, err)
	testUtil.Equal(t, session.UserID, userID)
}

func TestRepository_ReadActiveByTokenHash_NotFound(t *testing.T) {
	t.Parallel()

	repo, mock := newRepository(t)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "sessions"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}))

	_, err := repo.ReadActiveByTokenHash("hash")
	testUtil.Equal(t, errors.Is(err, gorm.ErrRecordNotFound), true)
}

func TestRepository_UpdateExpiry(t *testing.T) {
	t.Parallel()

	repo, mock := newRepository(t)
	id := uuid.New()
	expiresAt := time.Now().Add(time.Hour)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "sessions" SET "expires_at"=$1 WHERE id = $2`)).
		WithArgs(expiresAt, id).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	testUtil.NoError(t, repo.UpdateExpiry(id, expiresAt))
	testUtil.NoError(t, mock.ExpectationsWereMet())
}

func TestRepository_DeleteByTokenHash(t *testing.T) {
	t.Parallel()

	repo, mock := newRepository(t)
	expectDelete(mock, `DELETE FROM "sessions" WHERE token_hash = $1`).WithArgs("hash")
	mock.ExpectCommit()

	testUtil.NoError(t, repo.DeleteByTokenHash("hash"))
	testUtil.NoError(t, mock.ExpectationsWereMet())
}

func TestRepository_DeleteByUserID(t *testing.T) {
	t.Parallel()

	repo, mock := newRepository(t)
	userID := uuid.New()
	expectDelete(mock, `DELETE FROM "sessions" WHERE user_id = $1`).WithArgs(userID)
	mock.ExpectCommit()

	testUtil.NoError(t, repo.DeleteByUserID(userID))
	testUtil.NoError(t, mock.ExpectationsWereMet())
}

func TestRepository_DeleteExpired(t *testing.T) {
	t.Parallel()

	repo, mock := newRepository(t)
	expectDelete(mock, `DELETE FROM "sessions" WHERE expires_at <= $1`).WithArgs(mockDB.AnyTime{})
	mock.ExpectCommit()

	testUtil.NoError(t, repo.DeleteExpired())
	testUtil.NoError(t, mock.ExpectationsWereMet())
}

func newRepository(t *testing.T) (*sessionRepository.SessionRepository, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := mockDB.NewMockDB()
	testUtil.NoError(t, err)

	return sessionRepository.New(db), mock
}

func expectDelete(mock sqlmock.Sqlmock, query string) *sqlmock.ExpectedExec {
	mock.ExpectBegin()

	return mock.ExpectExec(regexp.QuoteMeta(query)).WillReturnResult(sqlmock.NewResult(0, 1))
}
