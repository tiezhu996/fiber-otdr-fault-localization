package service

import (
	"errors"
	"net/http"
	"testing"

	"fiber-otdr-fault-localization/backend/internal/dto"
	"fiber-otdr-fault-localization/backend/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openTestStore002(t *testing.T) *repository.Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:trace002?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return repository.NewStore(db)
}

func TestTraceServiceGetMissingNotFound(t *testing.T) {
	store := openTestStore002(t)
	svc := NewTraceService(store, 20000)
	_, _, err := svc.Get(9999)
	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %v", err)
	}
	if appErr.Status != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (%s)", appErr.Status, appErr.Message)
	}
	if appErr.Code != CodeNotFound {
		t.Fatalf("expected NOT_FOUND code, got %s", appErr.Code)
	}
}

func TestTraceImportMissingRouteNotFound(t *testing.T) {
	store := openTestStore002(t)
	svc := NewTraceService(store, 20000)
	req := dto.ImportTraceRequest{
		RouteID:          9999,
		WavelengthNM:     1550,
		PulseWidthNS:     100,
		SampleIntervalNS: 10,
		Points:           make([]float64, 40),
	}
	_, err := svc.Import(req, Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %v", err)
	}
	if appErr.Status != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (%s)", appErr.Status, appErr.Message)
	}
}
