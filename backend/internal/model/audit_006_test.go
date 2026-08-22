package model_test

import (
	"testing"

	"fiber-otdr-fault-localization/backend/internal/model"
	"fiber-otdr-fault-localization/backend/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestAuditCreatePropagatesDatabaseError(t *testing.T) {
	// No migration: the audit table does not exist, so Create must fail.
	db, err := gorm.Open(sqlite.Open("file:audit006-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	store := repository.NewStore(db)
	err = store.Audits.Create(&model.AuditLog{ActorID: 1, ActorName: "analyst", Action: "test", ResourceType: "Route", ResourceID: 1, RequestID: "req-1", Before: "{}", After: "{}"})
	if err == nil {
		t.Fatalf("database write failure must not be swallowed")
	}
}
