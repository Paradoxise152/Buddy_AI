package repo_test

import (
	"regexp"
	"testing"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/repo"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func newMockDBDeviceModel(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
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

func TestDeviceModelRepo_Create(t *testing.T) {
	gdb, mock, cleanup := newMockDBDeviceModel(t)
	defer cleanup()
	r := repo.NewDeviceModelRepo(gdb)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asp_device_models` WHERE name = ? AND `asp_device_models`.`deleted_at` IS NULL")).
		WithArgs("ModelA").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_device_models`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	m := &manage.DeviceModel{
		Name:    "ModelA",
		BrandID: 9,
		Status:  true,
	}
	assert.NoError(t, r.Create(t.Context(), m))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDeviceModelRepo_SoftDelete(t *testing.T) {
	gdb, mock, cleanup := newMockDBDeviceModel(t)
	defer cleanup()
	r := repo.NewDeviceModelRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_device_models` SET `deleted_at`=? WHERE `asp_device_models`.`id` = ? AND `asp_device_models`.`deleted_at` IS NULL")).
		WithArgs(sqlmock.AnyArg(), 7).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	assert.NoError(t, r.SoftDelete(t.Context(), 7))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDeviceModelRepo_EnableDisable(t *testing.T) {
	gdb, mock, cleanup := newMockDBDeviceModel(t)
	defer cleanup()
	r := repo.NewDeviceModelRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec("^UPDATE `asp_device_models` SET `status`=\\?,`updated_at`=.+ WHERE id = \\? AND `asp_device_models`\\.`deleted_at` IS NULL$").
		WithArgs(true, sqlmock.AnyArg(), 3).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	assert.NoError(t, r.Enable(t.Context(), 3))

	mock.ExpectBegin()
	mock.ExpectExec("^UPDATE `asp_device_models` SET `status`=\\?,`updated_at`=.+ WHERE id = \\? AND `asp_device_models`\\.`deleted_at` IS NULL$").
		WithArgs(false, sqlmock.AnyArg(), 3).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	assert.NoError(t, r.Disable(t.Context(), 3))

	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDeviceModelRepo_ListByBrandID(t *testing.T) {
	gdb, mock, cleanup := newMockDBDeviceModel(t)
	defer cleanup()
	r := repo.NewDeviceModelRepo(gdb)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asp_device_models` WHERE brand_id = ?")).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"count(*)"}).AddRow(2))
	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name", "brand_id", "board", "status", "default_agent_id", "client_benefit_id"}).
		AddRow(1, nil, nil, nil, "ModelA", 9, nil, true, nil, 0).
		AddRow(2, nil, nil, nil, "ModelB", 9, nil, false, nil, 0)
	mock.ExpectQuery("^SELECT (.+) FROM `asp_device_models` WHERE brand_id = \\? AND `asp_device_models`\\.`deleted_at` IS NULL LIMIT \\?").
		WithArgs(9, 10).
		WillReturnRows(rows)

	list, total, err := r.ListByBrandID(t.Context(), 9, common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, list, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDeviceModelRepo_ListByBoard(t *testing.T) {
	gdb, mock, cleanup := newMockDBDeviceModel(t)
	defer cleanup()
	r := repo.NewDeviceModelRepo(gdb)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asp_device_models` WHERE board = ?")).
		WithArgs("ESP32S3").
		WillReturnRows(sqlmock.NewRows([]string{"count(*)"}).AddRow(1))
	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name", "brand_id", "board", "status", "default_agent_id", "client_benefit_id"}).
		AddRow(1, nil, nil, nil, "ModelA", 9, "ESP32S3", true, nil, 0)
	mock.ExpectQuery("^SELECT (.+) FROM `asp_device_models` WHERE board = \\? AND `asp_device_models`\\.`deleted_at` IS NULL LIMIT \\?").
		WithArgs("ESP32S3", 10).
		WillReturnRows(rows)

	list, total, err := r.ListByBoard(t.Context(), "ESP32S3", common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, list, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestDeviceModelRepo_ListByClient(t *testing.T) {
	gdb, mock, cleanup := newMockDBDeviceModel(t)
	defer cleanup()
	r := repo.NewDeviceModelRepo(gdb)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asp_device_models` JOIN asp_brands b ON b.id = asp_device_models.brand_id WHERE b.client_id = ?")).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"count(*)"}).AddRow(2))
	rows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "name", "brand_id", "board", "status", "default_agent_id", "client_benefit_id"}).
		AddRow(1, nil, nil, nil, "ModelA", 9, nil, true, nil, 0).
		AddRow(2, nil, nil, nil, "ModelB", 9, nil, false, nil, 0)
	mock.ExpectQuery("^SELECT (.+) FROM `asp_device_models` JOIN asp_brands b ON b\\.id = asp_device_models\\.brand_id WHERE b\\.client_id = \\? AND `asp_device_models`\\.`deleted_at` IS NULL LIMIT \\?").
		WithArgs(5, 10).
		WillReturnRows(rows)

	list, total, err := r.ListByClientID(t.Context(), 5, common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, list, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}
