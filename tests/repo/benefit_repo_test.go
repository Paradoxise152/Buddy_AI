package repo_test

import (
	"database/sql"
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

func newMockDBBenefit(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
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

func expectClientBenefitTxUpdate(mock sqlmock.Sqlmock, setColumn string) {
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_client_benefits` SET `" + setColumn + "`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
}

func expectUserBenefitTxUpdate(mock sqlmock.Sqlmock, setColumn string) {
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_user_benefits` SET `" + setColumn + "`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
}

// ---------------------- Client Benefit Tests ----------------------

func TestBenefitRepo_CreateClientBenefit(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_client_benefits`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	b := &manage.ClientBenefit{
		BenefitName:        "Basic",
		BenefitDescription: "Basic Plan",
		BenefitQuota:       100,
		BenefitPrice:       9900,
	}
	err := r.CreateClientBenefit(t.Context(), b)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_GetClientBenefitByID(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	rows := sqlmock.NewRows([]string{
		"id", "benefit_name", "benefit_description", "benefit_quota", "benefit_price", "enabled",
		"created_at", "updated_at", "deleted_at",
	}).AddRow(1, "Basic", "Desc", 100, 9900, true, time.Now(), time.Now(), sql.NullTime{})

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_client_benefits` WHERE id = ? AND `asp_client_benefits`.`deleted_at` IS NULL ORDER BY `asp_client_benefits`.`id` LIMIT ?")).
		WithArgs(1, 1).
		WillReturnRows(rows)

	b, err := r.GetClientBenefitByID(t.Context(), 1)
	assert.NoError(t, err)
	assert.NotNil(t, b)
	assert.Equal(t, "Basic", b.BenefitName)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_ListClientBenefits(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	rows := sqlmock.NewRows([]string{
		"id", "benefit_name", "benefit_description", "benefit_quota", "benefit_price", "enabled",
		"created_at", "updated_at", "deleted_at",
	}).AddRow(1, "Basic", "Desc", 100, 9900, true, time.Now(), time.Now(), sql.NullTime{})

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_client_benefits` WHERE `asp_client_benefits`.`deleted_at` IS NULL")).
		WillReturnRows(rows)

	list, err := r.ListClientBenefits(t.Context())
	assert.NoError(t, err)
	assert.Len(t, list, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_EnableClientBenefit(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectClientBenefitTxUpdate(mock, "enabled")
	assert.NoError(t, r.EnableClientBenefit(t.Context(), 1))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_DisableClientBenefit(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectClientBenefitTxUpdate(mock, "enabled")
	assert.NoError(t, r.DisableClientBenefit(t.Context(), 1))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_UpdateClientBenefitName(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectClientBenefitTxUpdate(mock, "benefit_name")
	assert.NoError(t, r.UpdateClientBenefitName(t.Context(), 1, "NewName"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_UpdateClientBenefitDescription(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectClientBenefitTxUpdate(mock, "benefit_description")
	assert.NoError(t, r.UpdateClientBenefitDescription(t.Context(), 1, "NewDesc"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_UpdateClientBenefitQuota(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectClientBenefitTxUpdate(mock, "benefit_quota")
	assert.NoError(t, r.UpdateClientBenefitQuota(t.Context(), 1, 200))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_UpdateClientBenefitPrice(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectClientBenefitTxUpdate(mock, "benefit_price")
	assert.NoError(t, r.UpdateClientBenefitPrice(t.Context(), 1, 19900))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_SoftDeleteClientBenefit(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_client_benefits` SET `deleted_at`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	assert.NoError(t, r.SoftDeleteClientBenefit(t.Context(), 1))
	assert.NoError(t, mock.ExpectationsWereMet())
}

// ---------------------- User Benefit Tests ----------------------

func TestBenefitRepo_CreateUserBenefit(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_user_benefits`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	b := &manage.UserBenefit{
		BenefitName:        "UserBasic",
		BenefitDescription: "User Basic Plan",
		BenefitQuota:       50,
		BenefitPrice:       5000,
		BenefitValidDays:   30,
	}
	err := r.CreateUserBenefit(t.Context(), b)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_GetUserBenefitByID(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	rows := sqlmock.NewRows([]string{
		"id", "benefit_name", "benefit_description", "benefit_quota", "benefit_valid_days", "benefit_price", "enabled",
		"created_at", "updated_at", "deleted_at",
	}).AddRow(1, "UserBasic", "Desc", 50, 30, 5000, true, time.Now(), time.Now(), sql.NullTime{})

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_user_benefits` WHERE id = ? AND `asp_user_benefits`.`deleted_at` IS NULL ORDER BY `asp_user_benefits`.`id` LIMIT ?")).
		WithArgs(1, 1).
		WillReturnRows(rows)

	b, err := r.GetUserBenefitByID(t.Context(), 1)
	assert.NoError(t, err)
	assert.NotNil(t, b)
	assert.Equal(t, "UserBasic", b.BenefitName)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_ListUserBenefits(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	rows := sqlmock.NewRows([]string{
		"id", "benefit_name", "benefit_description", "benefit_quota", "benefit_valid_days", "benefit_price", "enabled",
		"created_at", "updated_at", "deleted_at",
	}).AddRow(1, "UserBasic", "Desc", 50, 30, 5000, true, time.Now(), time.Now(), sql.NullTime{})

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_user_benefits` WHERE `asp_user_benefits`.`deleted_at` IS NULL")).
		WillReturnRows(rows)

	list, err := r.ListUserBenefits(t.Context())
	assert.NoError(t, err)
	assert.Len(t, list, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_EnableUserBenefit(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectUserBenefitTxUpdate(mock, "enabled")
	assert.NoError(t, r.EnableUserBenefit(t.Context(), 1))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_DisableUserBenefit(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectUserBenefitTxUpdate(mock, "enabled")
	assert.NoError(t, r.DisableUserBenefit(t.Context(), 1))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_UpdateUserBenefitName(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectUserBenefitTxUpdate(mock, "benefit_name")
	assert.NoError(t, r.UpdateUserBenefitName(t.Context(), 1, "NewName"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_UpdateUserBenefitDescription(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectUserBenefitTxUpdate(mock, "benefit_description")
	assert.NoError(t, r.UpdateUserBenefitDescription(t.Context(), 1, "NewDesc"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_UpdateUserBenefitQuota(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectUserBenefitTxUpdate(mock, "benefit_quota")
	assert.NoError(t, r.UpdateUserBenefitQuota(t.Context(), 1, 200))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_UpdateUserBenefitValidDays(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectUserBenefitTxUpdate(mock, "benefit_valid_days")
	assert.NoError(t, r.UpdateUserBenefitValidDays(t.Context(), 1, 60))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_UpdateUserBenefitPrice(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	expectUserBenefitTxUpdate(mock, "benefit_price")
	assert.NoError(t, r.UpdateUserBenefitPrice(t.Context(), 1, 19900))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBenefitRepo_SoftDeleteUserBenefit(t *testing.T) {
	gdb, mock, cleanup := newMockDBBenefit(t)
	defer cleanup()
	r := repo.NewBenefitRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_user_benefits` SET `deleted_at`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	assert.NoError(t, r.SoftDeleteUserBenefit(t.Context(), 1))
	assert.NoError(t, mock.ExpectationsWereMet())
}
