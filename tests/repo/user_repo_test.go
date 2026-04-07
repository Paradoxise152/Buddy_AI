package repo_test

import (
	"regexp"
	"testing"
	"time"

	"ASP/internal/model/manage"
	"ASP/internal/repo"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func newMockDBUser(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, *gorm.DB, sqlmock.Sqlmock, func()) {
	// ASP DB
	db1, mock1, err := sqlmock.New()
	require.NoError(t, err)

	dialector1 := mysql.New(mysql.Config{
		Conn:                      db1,
		SkipInitializeWithVersion: true,
	})
	gdb1, err := gorm.Open(dialector1, &gorm.Config{})
	require.NoError(t, err)

	// XiaoZhi DB
	db2, mock2, err := sqlmock.New()
	require.NoError(t, err)

	dialector2 := mysql.New(mysql.Config{
		Conn:                      db2,
		SkipInitializeWithVersion: true,
	})
	gdb2, err := gorm.Open(dialector2, &gorm.Config{})
	require.NoError(t, err)

	cleanup := func() {
		_ = db1.Close()
		_ = db2.Close()
	}
	return gdb1, mock1, gdb2, mock2, cleanup
}

func TestUserRepo_Create(t *testing.T) {
	gdb, mock, xgdb, xmock, cleanup := newMockDBUser(t)
	defer cleanup()
	r := repo.NewUserRepo(gdb, xgdb)

	// Expect ASP Transaction
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_users`")).
		WillReturnResult(sqlmock.NewResult(100, 1)) // Return ID 100
	mock.ExpectCommit()

	// Expect XiaoZhi Transaction
	xmock.ExpectBegin()
	// Loose matching for arguments as GORM field order is not guaranteed
	xmock.ExpectExec(regexp.QuoteMeta("INSERT INTO `sys_user`")).
		WillReturnResult(sqlmock.NewResult(100, 1))
	xmock.ExpectCommit()

	u := &manage.User{
		Username: "testuser",
		Password: "hashedpassword",
		Email:    "test@example.com",
	}
	err := r.Create(t.Context(), u)
	assert.NoError(t, err)
	assert.Equal(t, uint(100), u.ID)

	assert.NoError(t, mock.ExpectationsWereMet())
	assert.NoError(t, xmock.ExpectationsWereMet())
}

func TestUserRepo_Update(t *testing.T) {
	gdb, mock, xgdb, xmock, cleanup := newMockDBUser(t)
	defer cleanup()
	r := repo.NewUserRepo(gdb, xgdb)

	u := &manage.User{
		Model:    gorm.Model{ID: 100, CreatedAt: time.Now()},
		Username: "newuser",
		Password: "newpassword",
		Email:    "new@example.com",
	}

	// Expect ASP Transaction
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_users`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	// Expect XiaoZhi Transaction
	xmock.ExpectBegin()
	xmock.ExpectExec(regexp.QuoteMeta("UPDATE `sys_user`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	xmock.ExpectCommit()

	err := r.Update(t.Context(), u)
	assert.NoError(t, err)

	assert.NoError(t, mock.ExpectationsWereMet())
	assert.NoError(t, xmock.ExpectationsWereMet())
}

func TestUserRepo_Delete(t *testing.T) {
	gdb, mock, xgdb, xmock, cleanup := newMockDBUser(t)
	defer cleanup()
	r := repo.NewUserRepo(gdb, xgdb)

	// Expect ASP Transaction (Soft Delete)
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_users` SET `deleted_at`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	// Expect XiaoZhi Transaction (Status = 0)
	xmock.ExpectBegin()
	// Update includes update_date now
	xmock.ExpectExec(regexp.QuoteMeta("UPDATE `sys_user` SET")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	xmock.ExpectCommit()

	err := r.Delete(t.Context(), 100)
	assert.NoError(t, err)

	assert.NoError(t, mock.ExpectationsWereMet())
	assert.NoError(t, xmock.ExpectationsWereMet())
}

func TestUserRepo_GetByID(t *testing.T) {
	gdb, mock, _, _, cleanup := newMockDBUser(t) // XiaoZhi DB not used for read
	defer cleanup()
	r := repo.NewUserRepo(gdb, nil)

	rows := sqlmock.NewRows([]string{"id", "username", "email", "password"}).
		AddRow(100, "testuser", "test@example.com", "pass")

	// GORM adds LIMIT 1
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_users`")).
		WithArgs(100, 1).
		WillReturnRows(rows)

	u, err := r.GetByID(t.Context(), 100)
	assert.NoError(t, err)
	if assert.NotNil(t, u) {
		assert.Equal(t, "testuser", u.Username)
	}
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepo_GetByUsername(t *testing.T) {
	gdb, mock, _, _, cleanup := newMockDBUser(t)
	defer cleanup()
	r := repo.NewUserRepo(gdb, nil)

	rows := sqlmock.NewRows([]string{"id", "username", "email", "password"}).
		AddRow(100, "testuser", "test@example.com", "pass")

	// GORM adds LIMIT 1
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_users`")).
		WithArgs("testuser", 1).
		WillReturnRows(rows)

	u, err := r.GetByUsername(t.Context(), "testuser")
	assert.NoError(t, err)
	if assert.NotNil(t, u) {
		assert.Equal(t, uint(100), u.ID)
	}
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUserRepo_UpdatePassword(t *testing.T) {
	gdb, mock, xgdb, xmock, cleanup := newMockDBUser(t)
	defer cleanup()
	r := repo.NewUserRepo(gdb, xgdb)

	// Expect ASP Transaction
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_users` SET `password`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	// Expect XiaoZhi Transaction
	xmock.ExpectBegin()
	xmock.ExpectExec(regexp.QuoteMeta("UPDATE `sys_user` SET")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	xmock.ExpectCommit()

	err := r.UpdatePassword(t.Context(), 100, "newpass")
	assert.NoError(t, err)

	assert.NoError(t, mock.ExpectationsWereMet())
	assert.NoError(t, xmock.ExpectationsWereMet())
}
