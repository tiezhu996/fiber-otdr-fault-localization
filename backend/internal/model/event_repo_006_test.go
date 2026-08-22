package model_test

import (
	"testing"

	"fiber-otdr-fault-localization/backend/internal/constants"
	"fiber-otdr-fault-localization/backend/internal/model"
	"fiber-otdr-fault-localization/backend/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestReplaceForTraceClearsOldEventsWhenEmpty(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:ev006-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&model.EventMarker{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	old := model.EventMarker{TraceID: 1, DistanceM: 100, EventType: constants.EventSplice, InsertionLossDB: 0.3, ReflectanceDB: -40, Confidence: 0.9, AlgorithmEventType: constants.EventSplice, AlgorithmDistanceM: 100, AlgorithmInsertionLossDB: 0.3}
	if err := db.Create(&old).Error; err != nil {
		t.Fatalf("seed old event: %v", err)
	}
	store := repository.NewStore(db)
	if err := store.Events.ReplaceForTrace(1, []model.EventMarker{}); err != nil {
		t.Fatalf("replace: %v", err)
	}
	var count int64
	if err := db.Model(&model.EventMarker{}).Where("trace_id = ?", 1).Count(&count).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected stale events to be cleared, got %d rows", count)
	}
}
