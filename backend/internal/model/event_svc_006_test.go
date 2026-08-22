package model_test

import (
	"testing"
	"time"

	"fiber-otdr-fault-localization/backend/internal/dto"
	"fiber-otdr-fault-localization/backend/internal/repository"
	"fiber-otdr-fault-localization/backend/internal/service"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openEventStore006(t *testing.T) *repository.Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:evsvc006-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return repository.NewStore(db)
}

func seedDetectableTrace006(t *testing.T, store *repository.Store) uint {
	t.Helper()
	routeSvc := service.NewRouteService(store)
	route, err := routeSvc.Create(dto.CreateRouteRequest{RouteCode: "RT-E006-" + t.Name(), Name: "Trace Host", LengthM: 800, RefractiveIndex: 1.468, LaunchConnector: "SC/APC", RouteStatus: "active"}, service.Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("create route: %v", err)
	}
	traceSvc := service.NewTraceService(store, 20000)
	points := make([]float64, 200)
	for i := range points {
		points[i] = -30
	}
	for i := 98; i <= 103; i++ {
		points[i] = -12
	}
	trace, err := traceSvc.Import(dto.ImportTraceRequest{RouteID: route.ID, WavelengthNM: 1550, PulseWidthNS: 100, SampleIntervalNS: 5, Points: points, CapturedAt: time.Now().UTC()}, service.Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("import trace: %v", err)
	}
	return trace.ID
}

func TestDetectAuditFailureSurfacesError(t *testing.T) {
	store := openEventStore006(t)
	traceID := seedDetectableTrace006(t, store)
	svc := service.NewEventService(store)
	_, err := svc.Detect(traceID, dto.DetectEventsRequest{}, service.Actor{ID: 2, Username: "analyst", Role: "analyst", RequestID: ""})
	if err == nil {
		t.Fatalf("detection with failing audit write must return an error")
	}
}

func TestDetectFailureDoesNotCommitDirtyEvents(t *testing.T) {
	store := openEventStore006(t)
	traceID := seedDetectableTrace006(t, store)
	svc := service.NewEventService(store)
	sum1, err1 := svc.Detect(traceID, dto.DetectEventsRequest{}, service.Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err1 != nil || sum1.DetectedCount == 0 {
		t.Fatalf("first detection should succeed with events, err=%v count=%d", err1, sum1.DetectedCount)
	}
	_, err2 := svc.Detect(traceID, dto.DetectEventsRequest{}, service.Actor{ID: 2, Username: "analyst", Role: "analyst", RequestID: ""})
	if err2 == nil {
		t.Fatalf("second detection must fail")
	}
	events, err := store.Events.ForTrace(traceID)
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if len(events) == 0 {
		t.Fatalf("existing detected events must not be wiped by a failed re-detection")
	}
}
