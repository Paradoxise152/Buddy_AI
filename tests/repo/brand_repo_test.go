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

func newMockDBBrand(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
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

func expectBrandTxUpdate(mock sqlmock.Sqlmock, setColumn string) {
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_brands` SET `" + setColumn + "`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
}

func TestBrandRepo_Create(t *testing.T) {
	gdb, mock, cleanup := newMockDBBrand(t)
	defer cleanup()
	r := repo.NewBrandRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_brands`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	b := &manage.Brand{
		BrandName:        "Acme",
		BrandDescription: "Top brand",
		ClientID:         123,
	}
	err := r.Create(t.Context(), b)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBrandRepo_GetById(t *testing.T) {
	gdb, mock, cleanup := newMockDBBrand(t)
	defer cleanup()
	r := repo.NewBrandRepo(gdb)

	rows := sqlmock.NewRows([]string{
		"id", "brand_name", "brand_description", "client_id",
		"created_at", "updated_at", "deleted_at",
	}).AddRow(7, "Acme", "Top brand", 123, time.Now(), time.Now(), sql.NullTime{})

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_brands` WHERE `asp_brands`.`id` = ? AND `asp_brands`.`deleted_at` IS NULL ORDER BY `asp_brands`.`id` LIMIT ?")).
		WithArgs(7, 1).
		WillReturnRows(rows)

	br, err := r.GetById(t.Context(), 7)
	assert.NoError(t, err)
	assert.NotNil(t, br)
	assert.Equal(t, "Acme", br.BrandName)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBrandRepo_List(t *testing.T) {
	gdb, mock, cleanup := newMockDBBrand(t)
	defer cleanup()
	r := repo.NewBrandRepo(gdb)

	countRows := sqlmock.NewRows([]string{"count(*)"}).AddRow(2)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asp_brands` WHERE `asp_brands`.`deleted_at` IS NULL")).
		WillReturnRows(countRows)

	listRows := sqlmock.NewRows([]string{"id", "brand_name", "brand_description", "client_id", "created_at", "updated_at", "deleted_at"}).
		AddRow(1, "Acme", "Top", 100, time.Now(), time.Now(), sql.NullTime{}).
		AddRow(2, "Bravo", "Desc", 101, time.Now(), time.Now(), sql.NullTime{})

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_brands` WHERE `asp_brands`.`deleted_at` IS NULL")).
		WillReturnRows(listRows)

	res, total, err := r.List(t.Context(), common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, res, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBrandRepo_ListByClientID(t *testing.T) {
	gdb, mock, cleanup := newMockDBBrand(t)
	defer cleanup()
	r := repo.NewBrandRepo(gdb)

	countRows := sqlmock.NewRows([]string{"count(*)"}).AddRow(1)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asp_brands` WHERE client_id = ? AND `asp_brands`.`deleted_at` IS NULL")).
		WithArgs(100).
		WillReturnRows(countRows)

	listRows := sqlmock.NewRows([]string{"id", "brand_name", "brand_description", "client_id", "created_at", "updated_at", "deleted_at"}).
		AddRow(3, "Acme", "Top", 100, time.Now(), time.Now(), sql.NullTime{})

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_brands` WHERE client_id = ? AND `asp_brands`.`deleted_at` IS NULL LIMIT ?")).
		WithArgs(100, 10).
		WillReturnRows(listRows)

	res, total, err := r.ListByClientID(t.Context(), 100, common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, res, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBrandRepo_UpdateName(t *testing.T) {
	gdb, mock, cleanup := newMockDBBrand(t)
	defer cleanup()
	r := repo.NewBrandRepo(gdb)

	expectBrandTxUpdate(mock, "brand_name")
	assert.NoError(t, r.UpdateName(t.Context(), 9, "NewName"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBrandRepo_UpdateDescription(t *testing.T) {
	gdb, mock, cleanup := newMockDBBrand(t)
	defer cleanup()
	r := repo.NewBrandRepo(gdb)

	expectBrandTxUpdate(mock, "brand_description")
	assert.NoError(t, r.UpdateDescription(t.Context(), 9, "NewDesc"))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestBrandRepo_SoftDelete(t *testing.T) {
	gdb, mock, cleanup := newMockDBBrand(t)
	defer cleanup()
	r := repo.NewBrandRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_brands` SET `deleted_at`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	assert.NoError(t, r.SoftDelete(t.Context(), 9))
	assert.NoError(t, mock.ExpectationsWereMet())
}
