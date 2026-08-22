package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fiber-otdr-fault-localization/backend/internal/algorithm"
	"fiber-otdr-fault-localization/backend/internal/config"
	"fiber-otdr-fault-localization/backend/internal/constants"
	"fiber-otdr-fault-localization/backend/internal/dto"
	"fiber-otdr-fault-localization/backend/internal/handler"
	appmw "fiber-otdr-fault-localization/backend/internal/middleware"
	"fiber-otdr-fault-localization/backend/internal/model"
	"fiber-otdr-fault-localization/backend/internal/repository"
	"fiber-otdr-fault-localization/backend/internal/router"
	"fiber-otdr-fault-localization/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/datatypes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestCompareDisappearedIDsRemainDistinct(t *testing.T) {
	baseline := []algorithm.ComparableEvent{
		{ID: 1, DistanceM: 10, InsertionLossDB: 0.2, Confidence: 0.9},
		{ID: 2, DistanceM: 20, InsertionLossDB: 0.3, Confidence: 0.8},
	}
	diffs, err := algorithm.CompareBaseline(baseline, nil, 5, 0.5)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	if len(diffs) != 2 {
		t.Fatalf("expected 2 disappeared, got %d", len(diffs))
	}
	if *diffs[0].BaselineEventID == *diffs[1].BaselineEventID {
		t.Fatalf("disappeared events must keep distinct ids, both got %d", *diffs[0].BaselineEventID)
	}
}

func TestCompareNewIDsRemainDistinct(t *testing.T) {
	current := []algorithm.ComparableEvent{
		{ID: 10, DistanceM: 5, InsertionLossDB: 0.1, Confidence: 0.7},
		{ID: 11, DistanceM: 15, InsertionLossDB: 0.2, Confidence: 0.8},
	}
	diffs, err := algorithm.CompareBaseline(nil, current, 5, 0.5)
	if err != nil {
		t.Fatalf("compare: %v", err)
	}
	if len(diffs) != 2 {
		t.Fatalf("expected 2 new, got %d", len(diffs))
	}
	if *diffs[0].CurrentEventID == *diffs[1].CurrentEventID {
		t.Fatalf("new events must keep distinct ids, both got %d", *diffs[0].CurrentEventID)
	}
}

func TestEventListHonorsReviewedFilter(t *testing.T) {
	engine, store := reviewEngine013(t)
	events := seedEvents013(t, store)
	if !events[1].Reviewed {
		t.Fatalf("seed invariant: event %d must be reviewed", events[1].ID)
	}
	rec := get013(engine, reviewerToken013(t, store), "/api/v1/events?reviewed=true")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Data []model.EventMarker `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(payload.Data) == 0 {
		t.Fatalf("expected at least one reviewed event")
	}
	for _, item := range payload.Data {
		if !item.Reviewed {
			t.Fatalf("reviewed=true must not return unreviewed event %d", item.ID)
		}
	}
}

func TestReviewEventRejectsNegativeDistance(t *testing.T) {
	engine, store := reviewEngine013(t)
	events := seedEvents013(t, store)
	body, _ := json.Marshal(map[string]any{"event_type": "splice", "distance_m": -5, "review_note": "checked at site"})
	rec := patch013(engine, reviewerToken013(t, store), "/api/v1/events/"+fmtUint013(events[0].ID)+"/review", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for negative distance, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestReviewEventRejectsShortNote(t *testing.T) {
	engine, store := reviewEngine013(t)
	events := seedEvents013(t, store)
	body, _ := json.Marshal(map[string]any{"event_type": "splice", "distance_m": 12, "review_note": "ab"})
	rec := patch013(engine, reviewerToken013(t, store), "/api/v1/events/"+fmtUint013(events[0].ID)+"/review", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short review note, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func fmtUint013(v uint) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

func openStore013(t *testing.T) *repository.Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:review013-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return repository.NewStore(db)
}

func seedEvents013(t *testing.T, store *repository.Store) []model.EventMarker {
	t.Helper()
	route := model.FiberRoute{RouteCode: "R-013", Name: "review test route", LengthM: 1000, RefractiveIndex: 1.468, LaunchConnector: "SC", RouteStatus: "active"}
	if err := store.Routes.Create(&route); err != nil {
		t.Fatalf("create route: %v", err)
	}
	trace := model.TraceCapture{RouteID: route.ID, WavelengthNM: 1550, PulseWidthNS: 10, SampleIntervalNS: 0.1, RawPointsJSON: datatypes.JSON([]byte("[1,2,3]")), NoiseFloorDB: 0.1, CapturedAt: time.Now(), UploadedBy: 1}
	if err := store.Traces.Create(&trace); err != nil {
		t.Fatalf("create trace: %v", err)
	}
	now := time.Now()
	events := []model.EventMarker{
		{TraceID: trace.ID, DistanceM: 10, EventType: constants.EventConnector, InsertionLossDB: 0.5, ReflectanceDB: -50, Confidence: 0.9, AlgorithmEventType: constants.EventConnector, AlgorithmDistanceM: 10, AlgorithmInsertionLossDB: 0.5},
		{TraceID: trace.ID, DistanceM: 20, EventType: constants.EventSplice, InsertionLossDB: 0.8, ReflectanceDB: -55, Confidence: 0.8, AlgorithmEventType: constants.EventSplice, AlgorithmDistanceM: 20, AlgorithmInsertionLossDB: 0.8, Reviewed: true, ReviewNote: "ok", ReviewedAt: &now},
		{TraceID: trace.ID, DistanceM: 30, EventType: constants.EventConnector, InsertionLossDB: 0.4, ReflectanceDB: -48, Confidence: 0.7, AlgorithmEventType: constants.EventConnector, AlgorithmDistanceM: 30, AlgorithmInsertionLossDB: 0.4},
	}
	if err := store.Events.ReplaceForTrace(trace.ID, events); err != nil {
		t.Fatalf("seed events: %v", err)
	}
	seeded, err := store.Events.ForTrace(trace.ID)
	if err != nil {
		t.Fatalf("load seeded events: %v", err)
	}
	return seeded
}

func token013(t *testing.T, store *repository.Store, username string) string {
	t.Helper()
	auth := service.NewAuthService(store, config.Config{JWTSecret: "test-secret-at-least-32-bytes-long", AccessTokenTTL: time.Hour})
	resp, err := auth.Login(dto.LoginRequest{Username: username, Password: "DemoPass123!"})
	if err != nil {
		t.Fatalf("%s login: %v", username, err)
	}
	return resp.Token
}

func reviewerToken013(t *testing.T, store *repository.Store) string {
	return token013(t, store, "reviewer")
}

func reviewEngine013(t *testing.T) (*gin.Engine, *repository.Store) {
	t.Helper()
	store := openStore013(t)
	auth := service.NewAuthService(store, config.Config{JWTSecret: "test-secret-at-least-32-bytes-long", AccessTokenTTL: time.Hour})
	validate := validator.New(validator.WithRequiredStructEnabled())
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(appmw.RequestIDMiddleware())
	deps := router.Dependencies{
		AuthHandler:    handler.NewAuthHandler(auth, validate),
		RouteHandler:   handler.NewFiberRouteHandler(service.NewRouteService(store), validate),
		TraceHandler:   handler.NewTraceHandler(service.NewTraceService(store, 100000), validate),
		EventHandler:   handler.NewEventHandler(service.NewEventService(store), validate),
		CaseHandler:    handler.NewCaseHandler(service.NewCaseService(store), validate),
		AuditHandler:   handler.NewAuditHandler(service.NewAuditService(store)),
		AuthService:    auth,
		LoginLimiter:   appmw.NewRateLimiter(1000, 60),
		ImportLimiter:  appmw.NewRateLimiter(1000, 60),
		AnalyzeLimiter: appmw.NewRateLimiter(1000, 60),
	}
	router.Register(engine, deps)
	return engine, store
}

func get013(engine *gin.Engine, token, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func patch013(engine *gin.Engine, token, path string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}
