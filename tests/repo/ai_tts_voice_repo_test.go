package repo_test

import (
	"regexp"
	"testing"
	"time"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"ASP/internal/repo"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func newMockDBAiTtsVoice(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	// Need to check if extra table model is registered? No GORM mock handles SQL directly.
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

func TestAiTtsVoiceRepo_Create(t *testing.T) {
	gdb, mock, cleanup := newMockDBAiTtsVoice(t)
	defer cleanup()
	r := repo.NewAiTtsVoiceRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `ai_tts_voice`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `asp_tts_voice_extra`")).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	now := time.Now()
	name := "Voice A"
	voiceCode := "VOICE_A"

	v := &manage.AiTtsVoice{
		AiTtsVoice: xiaozhi.AiTtsVoice{
			ID:         "voice_1",
			Name:       &name,
			TtsVoice:   &voiceCode,
			CreateDate: &now,
		},
		TtsVoiceExtra: manage.TtsVoiceExtra{
			PreviewAudio: "/preview.mp3",
			Status:       1,
		},
	}
	err := r.Create(t.Context(), v)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAiTtsVoiceRepo_GetByID(t *testing.T) {
	gdb, mock, cleanup := newMockDBAiTtsVoice(t)
	defer cleanup()
	r := repo.NewAiTtsVoiceRepo(gdb)

	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"id", "tts_model_id", "name", "tts_voice", "languages", "voice_demo",
		"remark", "reference_audio", "reference_text", "sort", "creator",
		"create_date", "updater", "update_date",
	}).AddRow(
		"voice_1", "model_1", "Voice A", "VOICE_A", "zh-CN", "/demo.mp3",
		"remark", "/ref.mp3", "hello", 1, int64(100),
		now, int64(101), now,
	)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `ai_tts_voice` WHERE id = ? ORDER BY `ai_tts_voice`.`id` LIMIT ?")).
		WithArgs("voice_1", 1).
		WillReturnRows(rows)

	extraRows := sqlmock.NewRows([]string{
		"id", "created_at", "updated_at", "deleted_at", "voice_id", "preview_audio",
	}).AddRow(
		1, now, now, nil, "voice_1", "/preview.mp3",
	)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_tts_voice_extra` WHERE voice_id = ? AND `asp_tts_voice_extra`.`deleted_at` IS NULL ORDER BY `asp_tts_voice_extra`.`id` LIMIT ?")).
		WithArgs("voice_1", 1).
		WillReturnRows(extraRows)

	got, err := r.GetByID(t.Context(), "voice_1")
	assert.NoError(t, err)
	if assert.NotNil(t, got) {
		assert.Equal(t, "voice_1", got.ID)
		assert.Equal(t, "/preview.mp3", got.PreviewAudio)
	}
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAiTtsVoiceRepo_List(t *testing.T) {
	gdb, mock, cleanup := newMockDBAiTtsVoice(t)
	defer cleanup()
	r := repo.NewAiTtsVoiceRepo(gdb)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `ai_tts_voice`")).
		WillReturnRows(sqlmock.NewRows([]string{"count(*)"}).AddRow(2))

	rows := sqlmock.NewRows([]string{
		"id", "tts_model_id", "name", "tts_voice", "languages", "voice_demo",
		"remark", "reference_audio", "reference_text", "sort", "creator",
		"create_date", "updater", "update_date",
	}).AddRow(
		"voice_1", "model_1", "Voice A", "VOICE_A", "zh-CN", "/demo1.mp3",
		nil, nil, nil, 1, int64(100), time.Now(), nil, nil,
	).AddRow(
		"voice_2", "model_2", "Voice B", "VOICE_B", "en-US", "/demo2.mp3",
		nil, nil, nil, 2, int64(101), time.Now(), nil, nil,
	)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `ai_tts_voice` LIMIT ?")).
		WithArgs(10).
		WillReturnRows(rows)

	extraRows := sqlmock.NewRows([]string{
		"id", "created_at", "updated_at", "deleted_at", "voice_id", "preview_audio",
	}).AddRow(
		1, time.Now(), time.Now(), nil, "voice_1", "/preview1.mp3",
	).AddRow(
		2, time.Now(), time.Now(), nil, "voice_2", "/preview2.mp3",
	)

	// Since we query by ID IN ?, the args might be voice_1, voice_2
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_tts_voice_extra` WHERE voice_id IN (?,?) AND `asp_tts_voice_extra`.`deleted_at` IS NULL")).
		WithArgs("voice_1", "voice_2").
		WillReturnRows(extraRows)

	list, total, err := r.List(t.Context(), common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Len(t, list, 2)
	assert.Equal(t, "/preview1.mp3", list[0].PreviewAudio)
	assert.Equal(t, "/preview2.mp3", list[1].PreviewAudio)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAiTtsVoiceRepo_ListByModelID(t *testing.T) {
	gdb, mock, cleanup := newMockDBAiTtsVoice(t)
	defer cleanup()
	r := repo.NewAiTtsVoiceRepo(gdb)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `ai_tts_voice` WHERE tts_model_id = ?")).
		WithArgs("model_1").
		WillReturnRows(sqlmock.NewRows([]string{"count(*)"}).AddRow(1))

	rows := sqlmock.NewRows([]string{
		"id", "tts_model_id", "name", "tts_voice", "languages", "voice_demo",
		"remark", "reference_audio", "reference_text", "sort", "creator",
		"create_date", "updater", "update_date",
	}).AddRow(
		"voice_1", "model_1", "Voice A", "VOICE_A", "zh-CN", "/demo1.mp3",
		nil, nil, nil, 1, int64(100), time.Now(), nil, nil,
	)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `ai_tts_voice` WHERE tts_model_id = ? LIMIT ?")).
		WithArgs("model_1", 10).
		WillReturnRows(rows)

	extraRows := sqlmock.NewRows([]string{
		"id", "created_at", "updated_at", "deleted_at", "voice_id", "preview_audio",
	}).AddRow(
		1, time.Now(), time.Now(), nil, "voice_1", "/preview1.mp3",
	)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_tts_voice_extra` WHERE voice_id IN (?) AND `asp_tts_voice_extra`.`deleted_at` IS NULL")).
		WithArgs("voice_1").
		WillReturnRows(extraRows)

	list, total, err := r.ListByModelID(t.Context(), "model_1", common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	if assert.Len(t, list, 1) {
		assert.Equal(t, "voice_1", list[0].ID)
		assert.Equal(t, "/preview1.mp3", list[0].PreviewAudio)
	}
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAiTtsVoiceRepo_Update(t *testing.T) {
	gdb, mock, cleanup := newMockDBAiTtsVoice(t)
	defer cleanup()
	r := repo.NewAiTtsVoiceRepo(gdb)

	mock.ExpectBegin()

	// Count check
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `ai_tts_voice` WHERE id = ?")).
		WithArgs("voice_1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	// Update Core
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `ai_tts_voice` SET")).
		WillReturnResult(sqlmock.NewResult(0, 1))

	// Upsert Extra
	// First lookup
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_tts_voice_extra` WHERE voice_id = ? AND `asp_tts_voice_extra`.`deleted_at` IS NULL ORDER BY `asp_tts_voice_extra`.`id` LIMIT ?")).
		WithArgs("voice_1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "voice_id", "preview_audio"}).AddRow(1, "voice_1", "old_preview"))

	// Save (Update)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_tts_voice_extra` SET")).
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit()

	name := "Voice A Updated"
	v := &manage.AiTtsVoice{
		AiTtsVoice: xiaozhi.AiTtsVoice{
			ID:   "voice_1",
			Name: &name,
		},
		TtsVoiceExtra: manage.TtsVoiceExtra{
			VoiceID:      "voice_1",
			PreviewAudio: "new_preview",
		},
	}
	err := r.Update(t.Context(), v)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAiTtsVoiceRepo_Delete(t *testing.T) {
	gdb, mock, cleanup := newMockDBAiTtsVoice(t)
	defer cleanup()
	r := repo.NewAiTtsVoiceRepo(gdb)

	mock.ExpectBegin()
	// Delete Extra
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_tts_voice_extra` SET `deleted_at`=? WHERE voice_id = ? AND `asp_tts_voice_extra`.`deleted_at` IS NULL")).
		WithArgs(sqlmock.AnyArg(), "voice_1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	// Delete Core
	mock.ExpectExec(regexp.QuoteMeta("DELETE FROM `ai_tts_voice` WHERE id = ?")).
		WithArgs("voice_1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	mock.ExpectCommit()

	err := r.Delete(t.Context(), "voice_1")
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAiTtsVoiceRepo_UpdateStatus(t *testing.T) {
	gdb, mock, cleanup := newMockDBAiTtsVoice(t)
	defer cleanup()
	r := repo.NewAiTtsVoiceRepo(gdb)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE `asp_tts_voice_extra` SET `status`=?,`updated_at`=? WHERE voice_id = ? AND `asp_tts_voice_extra`.`deleted_at` IS NULL")).
		WithArgs(2, sqlmock.AnyArg(), "voice_1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := r.UpdateStatus(t.Context(), "voice_1", 2)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestAiTtsVoiceRepo_ListEnabled(t *testing.T) {
	gdb, mock, cleanup := newMockDBAiTtsVoice(t)
	defer cleanup()
	r := repo.NewAiTtsVoiceRepo(gdb)

	// Count (Where id IN ...)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT count(*) FROM `ai_tts_voice` WHERE id IN (SELECT voice_id FROM asp_tts_voice_extra WHERE status = ?)")).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	// Find (Where id IN ...)
	rows := sqlmock.NewRows([]string{
		"id", "name",
	}).AddRow("voice_1", "Voice A")

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `ai_tts_voice` WHERE id IN (SELECT voice_id FROM asp_tts_voice_extra WHERE status = ?) LIMIT ?")).
		WithArgs(1, 10).
		WillReturnRows(rows)

	// Fetch Extras
	extraRows := sqlmock.NewRows([]string{"id", "voice_id", "status"}).AddRow(1, "voice_1", 1)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `asp_tts_voice_extra` WHERE voice_id IN (?)")).
		WithArgs("voice_1").
		WillReturnRows(extraRows)

	list, total, err := r.ListEnabled(t.Context(), common.Page{Page: 1, PageSize: 10})
	assert.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, list, 1)
	assert.Equal(t, 1, list[0].Status)
	assert.NoError(t, mock.ExpectationsWereMet())
}
