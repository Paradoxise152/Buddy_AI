package repo

import (
	"ASP/internal/model/xiaozhi"
	repo2 "ASP/internal/repo"
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestAiModelConfigRepo_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}

	repo := repo2.NewAiModelConfigRepo(gormDB)

	modelType := "TTS"
	now := time.Now()
	config := &xiaozhi.AiModelConfig{
		ID:         "1",
		ModelType:  &modelType,
		CreateDate: &now,
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO `ai_model_config`")).
		WithArgs("1", modelType, nil, nil, 0, 0, nil, nil, nil, 0, nil, now, nil, nil).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.Create(context.Background(), config)
	assert.NoError(t, err)
}

func TestAiModelConfigRepo_ListByModelType(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	gormDB, err := gorm.Open(mysql.New(mysql.Config{
		Conn:                      db,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm db: %v", err)
	}

	repo := repo2.NewAiModelConfigRepo(gormDB)

	rows := sqlmock.NewRows([]string{"id", "model_type"}).
		AddRow("1", "TTS").
		AddRow("2", "TTS")

	mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM `ai_model_config` WHERE model_type = ?")).
		WithArgs("TTS").
		WillReturnRows(rows)

	configs, err := repo.ListByModelType(context.Background(), "TTS")
	assert.NoError(t, err)
	assert.Len(t, configs, 2)
}
