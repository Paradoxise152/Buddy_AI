package repo_test

import (
	"regexp"
	"testing"
	"time"

	"ASP/internal/model/manage"
	"ASP/internal/repo"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func newMockDBUserQuota(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	dialector := mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	})
	gdb, err := gorm.Open(dialector, &gorm.Config{})
	assert.NoError(t, err)
	cleanup := func() {
		_ = db.Close()
	}
	return gdb, mock, cleanup
}

func TestUserQuotaRepo_Create(t *testing.T) {
	gdb, mock, cleanup := newMockDBUserQuota(t)
	defer cleanup()
	r := repo.NewUserQuotaRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `user_quota`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	uq := &manage.UserQuota{
		UserID:        1,
		Quota:         100,
		NextResetTime: time.Now().Unix(),
		RemainQuota:   100,
	}
	assert.NoError(t, r.Create(t.Context(), uq))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserQuotaRepo_UpdateQuota(t *testing.T) {
	gdb, mock, cleanup := newMockDBUserQuota(t)
	defer cleanup()
	r := repo.NewUserQuotaRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec("^UPDATE `user_quota` SET `quota`=\\?,`updated_at`=.+ WHERE user_id = \\? AND `user_quota`\\.`deleted_at` IS NULL$").
		WithArgs(200, sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	assert.NoError(t, r.UpdateQuota(t.Context(), 1, 200))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserQuotaRepo_UpdateNextResetTime(t *testing.T) {
	gdb, mock, cleanup := newMockDBUserQuota(t)
	defer cleanup()
	r := repo.NewUserQuotaRepo(gdb)

	next := time.Now().Add(24 * time.Hour).Unix()

	mock.ExpectBegin()
	mock.ExpectExec("^UPDATE `user_quota` SET `next_reset_time`=\\?,`updated_at`=.+ WHERE user_id = \\? AND `user_quota`\\.`deleted_at` IS NULL$").
		WithArgs(next, sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	assert.NoError(t, r.UpdateNextResetTime(t.Context(), 1, next))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserQuotaRepo_UpdateRemainQuota(t *testing.T) {
	gdb, mock, cleanup := newMockDBUserQuota(t)
	defer cleanup()
	r := repo.NewUserQuotaRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec("^UPDATE `user_quota` SET `remain_quota`=\\?,`updated_at`=.+ WHERE user_id = \\? AND `user_quota`\\.`deleted_at` IS NULL$").
		WithArgs(180, sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	assert.NoError(t, r.UpdateRemainQuota(t.Context(), 1, 180))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserQuotaRepo_HasRemainQuota_Positive(t *testing.T) {
	gdb, mock, cleanup := newMockDBUserQuota(t)
	defer cleanup()
	r := repo.NewUserQuotaRepo(gdb)

	rows := sqlmock.NewRows([]string{"remain_quota"}).AddRow(5)
	mock.ExpectQuery("^SELECT `remain_quota` FROM `user_quota` WHERE user_id = \\? AND `user_quota`\\.`deleted_at` IS NULL ORDER BY `user_quota`\\.`id` LIMIT \\?").
		WithArgs(1, 1).
		WillReturnRows(rows)

	ok, err := r.HasRemainQuota(t.Context(), 1)
	assert.NoError(t, err)
	assert.True(t, ok)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserQuotaRepo_HasRemainQuota_NotFound(t *testing.T) {
	gdb, mock, cleanup := newMockDBUserQuota(t)
	defer cleanup()
	r := repo.NewUserQuotaRepo(gdb)

	rows := sqlmock.NewRows([]string{"remain_quota"})
	mock.ExpectQuery("^SELECT `remain_quota` FROM `user_quota` WHERE user_id = \\? AND `user_quota`\\.`deleted_at` IS NULL ORDER BY `user_quota`\\.`id` LIMIT \\?").
		WithArgs(2, 1).
		WillReturnRows(rows)

	ok, err := r.HasRemainQuota(t.Context(), 2)
	assert.NoError(t, err)
	assert.False(t, ok)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserQuotaRepo_DeleteByUserID(t *testing.T) {
	gdb, mock, cleanup := newMockDBUserQuota(t)
	defer cleanup()
	r := repo.NewUserQuotaRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec("^UPDATE `user_quota` SET `deleted_at`=\\? WHERE user_id = \\? AND `user_quota`\\.`deleted_at` IS NULL$").
		WithArgs(sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	assert.NoError(t, r.DeleteByUserID(t.Context(), 1))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserQuotaRepo_GetByUserID(t *testing.T) {
	gdb, mock, cleanup := newMockDBUserQuota(t)
	defer cleanup()
	r := repo.NewUserQuotaRepo(gdb)

	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "user_id", "quota", "next_reset_time", "remain_quota"}).
		AddRow(1, nil, nil, nil, 1, 100, time.Now().Unix(), 95)
	mock.ExpectQuery("^SELECT (.+) FROM `user_quota` WHERE user_id = \\? AND `user_quota`\\.`deleted_at` IS NULL ORDER BY `user_quota`\\.`id` LIMIT \\?").
		WithArgs(1, 1).
		WillReturnRows(rows)

	uq, err := r.GetByUserID(t.Context(), 1)
	assert.NoError(t, err)
	assert.NotNil(t, uq)
	assert.Equal(t, uint(1), uq.UserID)
	assert.NoError(t, mock.ExpectationsWereMet())
}
