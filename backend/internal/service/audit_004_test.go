package service

import (
	"context"
	"testing"
	"time"

	"fiber-otdr-fault-localization/backend/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openAuditStore004(t *testing.T) *repository.Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:audit004-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return repository.NewStore(db)
}

func TestReadyDoesNotReuseStaleContext(t *testing.T) {
	store := openAuditStore004(t)
	svc := NewAuditService(store)
	stale, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	time.Sleep(15 * time.Millisecond)
	if err := svc.Ready(stale); err == nil {
		t.Fatalf("stale deadline should surface as an error")
	}
	cancel()
	fresh := context.Background()
	if err := svc.Ready(fresh); err != nil {
		t.Fatalf("fresh readiness must not be blocked by the earlier stale context: %v", err)
	}
}

func TestReadyCanceledRequestFails(t *testing.T) {
	store := openAuditStore004(t)
	svc := NewAuditService(store)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := svc.Ready(ctx); err == nil {
		t.Fatalf("canceled request context must fail readiness")
	}
}
