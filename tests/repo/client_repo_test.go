package repo_test

import (
	"database/sql"
	"regexp"
	"testing"
	"time"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/repo"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func expectTxUpdate(mock sqlmock.Sqlmock, setColumn string) {
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_clients` SET `" + setColumn + "`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
}

func newMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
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

func TestClientRepo_Create(t *testing.T) {
	gdb, mock, cleanup := newMockDB(t)
	defer cleanup()

	r := repo.NewClientRepo(gdb, nil)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_clients`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	client := &manage.Client{
		ClientUsername: "alice",
		ClientPassword: "hashed",
		ClientEmail:    "alice@example.com",
		XiaozhiUserID:  123,
	}
	err := r.Create(t.Context(), client)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestClientRepo_Create_WithXiaozhi(t *testing.T) {
	gdb, mock, cleanup := newMockDB(t)
	defer cleanup()

	xdb, xmock, xcleanup := newMockDB(t)
	defer xcleanup()

	r := repo.NewClientRepo(gdb, xdb)

	// Expectations for XiaozhiDB
	xmock.ExpectBegin()
	// Insert SysUser
	xmock.ExpectExec(regexp.QuoteMeta("INSERT INTO `sys_user`")).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Expectations for ASPDB
	mock.ExpectBegin()
	// Insert Client
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_clients`")).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Commit Expectations
	xmock.ExpectCommit()
	mock.ExpectCommit()

	client := &manage.Client{
		ClientUsername: "alice_dual",
		ClientPassword: "hashed",
		ClientEmail:    "alice_dual@example.com",
	}
	err := r.Create(t.Context(), client)
	assert.NoError(t, err)
	assert.NotZero(t, client.XiaozhiUserID)

	assert.NoError(t, mock.ExpectationsWereMet())
	assert.NoError(t, xmock.ExpectationsWereMet())
}

func TestClientRepo_GetByClientID(t *testing.T) {
	gdb, mock, cleanup := newMockDB(t)
	defer cleanup()
	r := repo.NewClientRepo(gdb, nil)

	rows := sqlmock.NewRows([]string{
		"id", "client_username", "client_password", "client_email",
		"default_benefit_id", "benefit_expire_at", "xiaozhi_user_id",
		"created_at", "updated_at", "deleted_at", "status",
	}).AddRow(1, "alice", "hashed", "alice@example.com", 1, time.Now(), 123, time.Now(), time.Now(), sql.NullTime{}, 1)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_clients` WHERE client_id = ? AND `asp_clients`.`deleted_at` IS NULL ORDER BY `asp_clients`.`id` LIMIT ?")).
		WithArgs("CID-001", 1).
		WillReturnRows(rows)

	cli, err := r.GetByClientID(t.Context(), "CID-001")
	assert.NoError(t, err)
	assert.NotNil(t, cli)
	assert.Equal(t, "alice", cli.ClientUsername)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestClientRepo_GetByUsername(t *testing.T) {
	gdb, mock, cleanup := newMockDB(t)
	defer cleanup()
	r := repo.NewClientRepo(gdb, nil)

	rows := sqlmock.NewRows([]string{"id", "client_username", "client_password", "client_email", "default_benefit_id", "benefit_expire_at", "xiaozhi_user_id", "created_at", "updated_at", "deleted_at", "status"}).
		AddRow(1, "bob", "hashed", "bob@example.com", 1, time.Now(), 111, time.Now(), time.Now(), sql.NullTime{}, 1)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_clients` WHERE client_username = ? AND `asp_clients`.`deleted_at` IS NULL ORDER BY `asp_clients`.`id` LIMIT ?")).
		WithArgs("bob", 1).
		WillReturnRows(rows)

	cli, err := r.GetByUsername(t.Context(), "bob")
	assert.NoError(t, err)
	assert.NotNil(t, cli)
	assert.Equal(t, "bob", cli.ClientUsername)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestClientRepo_GetByEmail(t *testing.T) {
	gdb, mock, cleanup := newMockDB(t)
	defer cleanup()
	r := repo.NewClientRepo(gdb, nil)

	rows := sqlmock.NewRows([]string{"id", "client_username", "client_password", "client_email", "default_benefit_id", "benefit_expire_at", "xiaozhi_user_id", "created_at", "updated_at", "deleted_at", "status"}).
		AddRow(1, "carol", "hashed", "carol@example.com", 2, time.Now(), 222, time.Now(), time.Now(), sql.NullTime{}, 1)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_clients` WHERE client_email = ? AND `asp_clients`.`deleted_at` IS NULL ORDER BY `asp_clients`.`id` LIMIT ?")).
		WithArgs("carol@example.com", 1).
		WillReturnRows(rows)

	cli, err := r.GetByEmail(t.Context(), "carol@example.com")
	assert.NoError(t, err)
	assert.NotNil(t, cli)
	assert.Equal(t, "carol@example.com", cli.ClientEmail)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestClientRepo_List(t *testing.T) {
	gdb, mock, cleanup := newMockDB(t)
	defer cleanup()
	r := repo.NewClientRepo(gdb, nil)

	countRows := sqlmock.NewRows([]string{"count(*)"}).AddRow(2)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asp_clients` WHERE `asp_clients`.`deleted_at` IS NULL")).
		WillReturnRows(countRows)

	listRows := sqlmock.NewRows([]string{"id", "client_username", "client_password", "client_email", "default_benefit_id", "benefit_expire_at", "xiaozhi_user_id", "created_at", "updated_at", "deleted_at", "status"}).
		AddRow(1, "alice", "h1", "alice@example.com", 1, time.Now(), 123, time.Now(), time.Now(), sql.NullTime{}, 1).
		AddRow(2, "bob", "h2", "bob@example.com", 2, time.Now(), 111, time.Now(), time.Now(), sql.NullTime{}, 1)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_clients` WHERE `asp_clients`.`deleted_at` IS NULL")).
		WillReturnRows(listRows)

	res, total, err := r.List(t.Context(), common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, res, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestClientRepo_EnableDisable(t *testing.T) {
	gdb, mock, cleanup := newMockDB(t)
	defer cleanup()
	r := repo.NewClientRepo(gdb, nil)

	// Enable
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_clients` WHERE `asp_clients`.`id` = ? AND `asp_clients`.`deleted_at` IS NULL ORDER BY `asp_clients`.`id` LIMIT ?")).
		WithArgs(7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "status"}).AddRow(7, 2))

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_clients` SET `status`=?,`updated_at`=? WHERE `asp_clients`.`deleted_at` IS NULL AND `id` = ?")).
		WithArgs(1, sqlmock.AnyArg(), 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	assert.NoError(t, r.Enable(t.Context(), 7))

	// Disable
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_clients` WHERE `asp_clients`.`id` = ? AND `asp_clients`.`deleted_at` IS NULL ORDER BY `asp_clients`.`id` LIMIT ?")).
		WithArgs(7, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "status"}).AddRow(7, 1))

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_clients` SET `status`=?,`updated_at`=? WHERE `asp_clients`.`deleted_at` IS NULL AND `id` = ?")).
		WithArgs(2, sqlmock.AnyArg(), 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	assert.NoError(t, r.Disable(t.Context(), 7))

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestClientRepo_Enable_SoftDeleted_CheckSQL(t *testing.T) {
	gdb, mock, cleanup := newMockDB(t)
	defer cleanup()
	r := repo.NewClientRepo(gdb, nil)

	// Expect Select to fail (return empty rows)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_clients` WHERE `asp_clients`.`id` = ? AND `asp_clients`.`deleted_at` IS NULL")).
		WithArgs(99, 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "status"}))

	// Should not execute Update
	err := r.Enable(t.Context(), 99)
	assert.Error(t, err)
	assert.Equal(t, gorm.ErrRecordNotFound, err)
}
