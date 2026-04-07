package repo_test

import (
	"regexp"
	"testing"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"ASP/internal/repo"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func newMockDBAgent(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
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

func TestAgentRepo_Create(t *testing.T) {
	gdb, mock, cleanup := newMockDBAgent(t)
	defer cleanup()
	r := repo.NewAgentRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `ai_agent`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_agent_extras`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	a := &manage.Agent{
		AiAgent: xiaozhi.AiAgent{ID: "aid1"},
		AgentExtra: manage.AgentExtra{
			Extra: "x",
		},
	}
	err := r.Create(t.Context(), a)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAgentRepo_GetByID(t *testing.T) {
	gdb, mock, cleanup := newMockDBAgent(t)
	defer cleanup()
	r := repo.NewAgentRepo(gdb)

	rowsAgent := sqlmock.NewRows([]string{"id", "user_id"}).
		AddRow("aid1", 100)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `ai_agent` WHERE id = ? ORDER BY `ai_agent`.`id` LIMIT ?")).
		WithArgs("aid1", 1).
		WillReturnRows(rowsAgent)

	rowsExtra := sqlmock.NewRows([]string{"id", "agent_id", "extra"}).
		AddRow(1, "aid1", "hello")
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_agent_extras` WHERE agent_id = ? AND `asp_agent_extras`.`deleted_at` IS NULL ORDER BY `asp_agent_extras`.`id` LIMIT ?")).
		WithArgs("aid1", 1).
		WillReturnRows(rowsExtra)

	got, err := r.GetByID(t.Context(), "aid1")
	assert.NoError(t, err)
	if assert.NotNil(t, got) {
		assert.Equal(t, "aid1", got.AiAgent.ID)
		assert.Equal(t, "hello", got.AgentExtra.Extra)
	}
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAgentRepo_List(t *testing.T) {
	gdb, mock, cleanup := newMockDBAgent(t)
	defer cleanup()
	r := repo.NewAgentRepo(gdb)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `ai_agent`")).
		WillReturnRows(sqlmock.NewRows([]string{"count(*)"}).AddRow(2))

	rowsAgents := sqlmock.NewRows([]string{"id", "user_id"}).
		AddRow("aid1", 100).
		AddRow("aid2", 200)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `ai_agent` LIMIT ?")).
		WithArgs(10).
		WillReturnRows(rowsAgents)

	rowsExtras := sqlmock.NewRows([]string{"id", "agent_id", "extra"}).
		AddRow(1, "aid1", "ex1").
		AddRow(2, "aid2", "ex2")
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_agent_extras` WHERE agent_id IN (?,?) AND `asp_agent_extras`.`deleted_at` IS NULL")).
		WithArgs("aid1", "aid2").
		WillReturnRows(rowsExtras)

	list, total, err := r.List(t.Context(), common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	if assert.Len(t, list, 2) {
		assert.Equal(t, "ex1", list[0].AgentExtra.Extra)
		assert.Equal(t, "ex2", list[1].AgentExtra.Extra)
	}
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAgentRepo_ListByUserID(t *testing.T) {
	gdb, mock, cleanup := newMockDBAgent(t)
	defer cleanup()
	r := repo.NewAgentRepo(gdb)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `ai_agent` WHERE user_id = ?")).
		WithArgs(100).
		WillReturnRows(sqlmock.NewRows([]string{"count(*)"}).AddRow(2))

	rowsAgents := sqlmock.NewRows([]string{"id", "user_id"}).
		AddRow("aid1", 100).
		AddRow("aid2", 100)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `ai_agent` WHERE user_id = ? LIMIT ?")).
		WithArgs(100, 10).
		WillReturnRows(rowsAgents)

	rowsExtras := sqlmock.NewRows([]string{"id", "agent_id", "extra"}).
		AddRow(1, "aid1", "ex1").
		AddRow(2, "aid2", "ex2")
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_agent_extras` WHERE agent_id IN (?,?) AND `asp_agent_extras`.`deleted_at` IS NULL")).
		WithArgs("aid1", "aid2").
		WillReturnRows(rowsExtras)

	list, total, err := r.ListByUserID(t.Context(), 100, common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	if assert.Len(t, list, 2) {
		assert.Equal(t, "ex1", list[0].AgentExtra.Extra)
		assert.Equal(t, "ex2", list[1].AgentExtra.Extra)
	}
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAgentRepo_Update_UpsertExtra(t *testing.T) {
	gdb, mock, cleanup := newMockDBAgent(t)
	defer cleanup()
	r := repo.NewAgentRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `ai_agent`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_agent_extras` WHERE agent_id = ? AND `asp_agent_extras`.`deleted_at` IS NULL ORDER BY `asp_agent_extras`.`id` LIMIT ?")).
		WithArgs("aid1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_agent_extras`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	a := &manage.Agent{
		AiAgent:    xiaozhi.AiAgent{ID: "aid1"},
		AgentExtra: manage.AgentExtra{Extra: "newx"},
	}
	err := r.Update(t.Context(), a)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAgentRepo_Update_UpdateExtra(t *testing.T) {
	gdb, mock, cleanup := newMockDBAgent(t)
	defer cleanup()
	r := repo.NewAgentRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `ai_agent`")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	rows := sqlmock.NewRows([]string{"id", "agent_id", "extra", "avatar_url"}).
		AddRow(1, "aid1", "oldx", "")
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_agent_extras` WHERE agent_id = ? AND `asp_agent_extras`.`deleted_at` IS NULL ORDER BY `asp_agent_extras`.`id` LIMIT ?")).
		WithArgs("aid1", 1).
		WillReturnRows(rows)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_agent_extras` SET")).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	a := &manage.Agent{
		AiAgent:    xiaozhi.AiAgent{ID: "aid1"},
		AgentExtra: manage.AgentExtra{Extra: "newx"},
	}
	err := r.Update(t.Context(), a)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAgentRepo_Delete(t *testing.T) {
	gdb, mock, cleanup := newMockDBAgent(t)
	defer cleanup()
	r := repo.NewAgentRepo(gdb)

	// Case 1: Exists
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `ai_agent` WHERE id = ?")).
		WithArgs("aid1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `asp_agent_extras` WHERE agent_id = ?")).
		WithArgs("aid1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `ai_agent` WHERE id = ?")).
		WithArgs("aid1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := r.Delete(t.Context(), "aid1")
	assert.NoError(t, err)

	// Case 2: Not Found
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `ai_agent` WHERE id = ?")).
		WithArgs("aid2").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	err = r.Delete(t.Context(), "aid2")
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)

	assert.NoError(t, mock.ExpectationsWereMet())
}
