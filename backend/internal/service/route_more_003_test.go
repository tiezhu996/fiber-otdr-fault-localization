package service

import (
	"testing"

	"fiber-otdr-fault-localization/backend/internal/dto"
)

func TestRoutePartialUpdateNoLaunchConnector(t *testing.T) {
	store := openRouteStore003(t)
	id := createRoute003(t, store)
	svc := NewRouteService(store)
	name, length, refractive := "Renamed", 15000.0, 1.5
	_, err := svc.Update(id, dto.UpdateRouteRequest{Name: &name, LengthM: &length, RefractiveIndex: &refractive},
		Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("update without connector/status failed: %v", err)
	}
}

func TestRoutePartialUpdateStatusOnly(t *testing.T) {
	store := openRouteStore003(t)
	id := createRoute003(t, store)
	svc := NewRouteService(store)
	status := "maintenance"
	updated, err := svc.Update(id, dto.UpdateRouteRequest{RouteStatus: &status},
		Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("status-only update failed: %v", err)
	}
	if updated.RouteStatus != "maintenance" {
		t.Fatalf("status not updated: %v", updated.RouteStatus)
	}
	if updated.Name != "Trunk A" || updated.LengthM != 12000 {
		t.Fatalf("unrelated fields clobbered: %+v", updated)
	}
}
