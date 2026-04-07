package repo_test

import (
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

func newMockDBUsageLog(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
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

func TestUsageLogRepo_Create(t *testing.T) {
	gdb, mock, cleanup := newMockDBUsageLog(t)
	defer cleanup()
	r := repo.NewUsageLogRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_usage_logs`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	l := &manage.UsageLog{
		UserID: 1, SN: "SN1", Time: time.Now(), AgentID: "A1", Usage: 2,
	}
	assert.NoError(t, r.Create(t.Context(), l))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepo_CreateBatch(t *testing.T) {
	gdb, mock, cleanup := newMockDBUsageLog(t)
	defer cleanup()
	r := repo.NewUsageLogRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_usage_logs`")).
		WillReturnResult(sqlmock.NewResult(1, 2))
	mock.ExpectCommit()

	now := time.Now()
	ll := []*manage.UsageLog{
		{UserID: 1, SN: "SN1", Time: now, AgentID: "A1", Usage: 2},
		{UserID: 1, SN: "SN1", Time: now.Add(time.Hour), AgentID: "A1", Usage: 3},
	}
	assert.NoError(t, r.CreateBatch(t.Context(), ll))
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepo_ListByUser(t *testing.T) {
	gdb, mock, cleanup := newMockDBUsageLog(t)
	defer cleanup()
	r := repo.NewUsageLogRepo(gdb)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `asp_usage_logs` WHERE user_id = ?")).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"count(*)"}).AddRow(2))
	rows := sqlmock.NewRows([]string{"id", "user_id", "sn", "time", "agent_id", "usage"}).
		AddRow(1, 7, "SN1", time.Now(), "A1", 2).
		AddRow(2, 7, "SN1", time.Now(), "A1", 3)
	mock.ExpectQuery("^SELECT (.+) FROM `asp_usage_logs` WHERE user_id = \\? AND `asp_usage_logs`\\.`deleted_at` IS NULL LIMIT \\?").
		WithArgs(7, 10).
		WillReturnRows(rows)

	list, total, err := r.ListByUser(t.Context(), 7, common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, list, 2)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepo_SumUsageByUser(t *testing.T) {
	gdb, mock, cleanup := newMockDBUsageLog(t)
	defer cleanup()
	r := repo.NewUsageLogRepo(gdb)

	mock.ExpectQuery("^SELECT COALESCE\\(SUM\\(usage\\),0\\) FROM `asp_usage_logs` WHERE \\(user_id = \\? AND time BETWEEN \\? AND \\?\\) AND `asp_usage_logs`\\.`deleted_at` IS NULL$").
		WithArgs(7, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"COALESCE(SUM(usage),0)"}).AddRow(5))

	total, err := r.SumUsageByUser(t.Context(), 7, time.Now().Add(-24*time.Hour), time.Now())
	assert.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUsageLogRepo_DailyUsageByUser(t *testing.T) {
	gdb, mock, cleanup := newMockDBUsageLog(t)
	defer cleanup()
	r := repo.NewUsageLogRepo(gdb)

	rows := sqlmock.NewRows([]string{"day", "total"}).
		AddRow("2026-01-05", 3).
		AddRow("2026-01-06", 2)
	mock.ExpectQuery("^SELECT DATE\\(time\\) as day, SUM\\(usage\\) as total FROM `asp_usage_logs` WHERE \\(user_id = \\? AND time BETWEEN \\? AND \\?\\) AND `asp_usage_logs`\\.`deleted_at` IS NULL GROUP BY `day` ORDER BY day ASC$").
		WithArgs(7, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(rows)

	stats, err := r.DailyUsageByUser(t.Context(), 7, time.Now().Add(-48*time.Hour), time.Now())
	assert.NoError(t, err)
	assert.Len(t, stats, 2)
	assert.Equal(t, int64(3), stats[0].Total)
	assert.Equal(t, "2026-01-05", stats[0].Day)
	assert.NoError(t, mock.ExpectationsWereMet())
}
