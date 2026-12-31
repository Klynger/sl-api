package groupService_test

import (
	"testing"

	groupService "sl-api/api/services/group"
	mockDB "sl-api/mock/db"
	testUtil "sl-api/util/test"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestCreateGroup_StoresTheTimezone(t *testing.T) {
	t.Parallel()

	db, mock, err := mockDB.NewMockDB()
	testUtil.NoError(t, err)
	svc := groupService.New(db)

	mock.ExpectBegin()
	mock.ExpectExec(`INSERT INTO "groups" \("id","name","timezone"`).
		WithArgs(sqlmock.AnyArg(), "Home", "Europe/Lisbon", mockDB.AnyTime{}, mockDB.AnyTime{}, nil).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO "group_members"`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	_, err = svc.CreateGroup(ctxWithUser(uuid.New()), groupService.CreateGroupInput{
		Name:     "Home",
		Timezone: "Europe/Lisbon",
	})
	testUtil.NoError(t, err)
	testUtil.NoError(t, mock.ExpectationsWereMet())
}
