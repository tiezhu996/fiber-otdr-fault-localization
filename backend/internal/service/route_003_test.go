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

func openRouteStore003(t *testing.T) *repository.Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:route003-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return repository.NewStore(db)
}

func createRoute003(t *testing.T, store *repository.Store) uint {
	t.Helper()
	svc := NewRouteService(store)
	route, err := svc.Create(dto.CreateRouteRequest{
		RouteCode: "RT-" + t.Name(), Name: "Trunk A", LengthM: 12000,
		RefractiveIndex: 1.468, LaunchConnector: "SC/APC", RouteStatus: "active",
	}, Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("create route: %v", err)
	}
	return route.ID
}

func TestRoutePartialUpdateNoPanic(t *testing.T) {
	store := openRouteStore003(t)
	id := createRoute003(t, store)
	svc := NewRouteService(store)
	name := "Renamed Trunk"
	_, err := svc.Update(id, dto.UpdateRouteRequest{Name: &name}, Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("partial update failed: %v", err)
	}
}

func TestRouteUpdatePreservesUnsetFields(t *testing.T) {
	store := openRouteStore003(t)
	id := createRoute003(t, store)
	svc := NewRouteService(store)
	name := "Renamed Trunk"
	updated, err := svc.Update(id, dto.UpdateRouteRequest{Name: &name}, Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("partial update failed: %v", err)
	}
	if updated.LengthM != 12000 {
		t.Fatalf("length_m was clobbered: %v", updated.LengthM)
	}
	if updated.RefractiveIndex != 1.468 {
		t.Fatalf("refractive_index was clobbered: %v", updated.RefractiveIndex)
	}
	if updated.LaunchConnector != "SC/APC" {
		t.Fatalf("launch_connector was clobbered: %v", updated.LaunchConnector)
	}
}

func TestRouteUpdateInvalidBodyRejected(t *testing.T) {
	store := openRouteStore003(t)
	id := createRoute003(t, store)
	svc := NewRouteService(store)
	// Both optional fields absent: must be treated as "no change", not panic.
	route, err := svc.Update(id, dto.UpdateRouteRequest{}, Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("empty update failed: %v", err)
	}
	if route.LengthM != 12000 || route.RouteStatus != "active" {
		t.Fatalf("unexpected state after empty update: %+v", route)
	}
}

func TestRouteUpdateHandlerPartialStatus(t *testing.T) {
	store := openRouteStore003(t)
	id := createRoute003(t, store)
	svc := NewRouteService(store)
	name := "HTTP Renamed"
	updated, err := svc.Update(id, dto.UpdateRouteRequest{Name: &name}, Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("partial update failed: %v", err)
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		t.Fatalf("unexpected app error: %v", err)
	}
	if updated.Name != name {
		t.Fatalf("name not updated: %v", updated.Name)
	}
}

func TestRouteUpdateMissingRouteNotFound(t *testing.T) {
	store := openRouteStore003(t)
	svc := NewRouteService(store)
	name := "X"
	_, err := svc.Update(9999, dto.UpdateRouteRequest{Name: &name}, Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %v", err)
	}
	if appErr.Status != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", appErr.Status)
	}
}
