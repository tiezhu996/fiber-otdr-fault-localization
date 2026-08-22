package repository

import (
	"errors"
	"testing"

	"fiber-otdr-fault-localization/backend/internal/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestTraceRepoMissingReturnsSentinel(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:repo002?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&model.TraceCapture{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	repo := &TraceRepository{db: db}
	_, err = repo.Get(9999)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound sentinel, got %v", err)
	}
}
