package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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

func TestRouteGetUnknownIs404(t *testing.T) {
	engine, store := routeEngine012(t)
	rec := get012(engine, analystToken012(t, store), "/api/v1/routes/999999")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing route, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRouteUpdatePersistsStatus(t *testing.T) {
	engine, store := routeEngine012(t)
	routes := seedRoutes012(t, store)
	body, _ := json.Marshal(map[string]any{"route_status": "retired"})
	rec := patch012(engine, analystToken012(t, store), "/api/v1/routes/"+fmtUint012(routes[0].ID), body)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := getRoute012(t, engine, analystToken012(t, store), routes[0].ID).RouteStatus; got != "retired" {
		t.Fatalf("route_status must persist as retired, got %q", got)
	}
}

func TestRouteUpdatePersistsLength(t *testing.T) {
	engine, store := routeEngine012(t)
	routes := seedRoutes012(t, store)
	body, _ := json.Marshal(map[string]any{"length_m": 9999})
	rec := patch012(engine, analystToken012(t, store), "/api/v1/routes/"+fmtUint012(routes[0].ID), body)
	if rec.Code != http.StatusOK {
		t.Fatalf("update length = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := getRoute012(t, engine, analystToken012(t, store), routes[0].ID).LengthM; got != 9999 {
		t.Fatalf("length_m must persist as 9999, got %v", got)
	}
}

func TestRouteUpdatePersistsRefractiveIndex(t *testing.T) {
	engine, store := routeEngine012(t)
	routes := seedRoutes012(t, store)
	body, _ := json.Marshal(map[string]any{"refractive_index": 1.5})
	rec := patch012(engine, analystToken012(t, store), "/api/v1/routes/"+fmtUint012(routes[0].ID), body)
	if rec.Code != http.StatusOK {
		t.Fatalf("update refractive_index = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := getRoute012(t, engine, analystToken012(t, store), routes[0].ID).RefractiveIndex; got != 1.5 {
		t.Fatalf("refractive_index must persist as 1.5, got %v", got)
	}
}

func TestSetBaselineScopedToRoute(t *testing.T) {
	engine, store := routeEngine012(t)
	routes := seedRoutes012(t, store)
	trace := seedTrace012(t, store, routes[0].ID)
	body, _ := json.Marshal(map[string]any{"trace_id": trace.ID})
	rec := post012(engine, reviewerToken012(t, store), "/api/v1/routes/"+fmtUint012(routes[0].ID)+"/baseline", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("set baseline = %d body=%s", rec.Code, rec.Body.String())
	}
	first := getRoute012(t, engine, analystToken012(t, store), routes[0].ID)
	if first.BaselineTraceID == nil || *first.BaselineTraceID != trace.ID {
		t.Fatalf("route %d must hold baseline %d, got %v", routes[0].ID, trace.ID, first.BaselineTraceID)
	}
	second := getRoute012(t, engine, analystToken012(t, store), routes[1].ID)
	if second.BaselineTraceID != nil {
		t.Fatalf("baseline must be scoped to one route, route %d also got %d", routes[1].ID, *second.BaselineTraceID)
	}
}

func TestSetBaselineMissingReturnsNotFound(t *testing.T) {
	_, store := routeEngine012(t)
	err := store.Routes.SetBaseline(999999, 1)
	if err == nil {
		t.Fatalf("setting baseline on a missing route must fail")
	}
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestReviewAcceptsConnectorType(t *testing.T) {
	engine, store := routeEngine012(t)
	event := seedEvent012(t, store)
	body, _ := json.Marshal(map[string]any{"event_type": "connector", "distance_m": 12, "review_note": "checked at site"})
	rec := patch012(engine, reviewerToken012(t, store), "/api/v1/events/"+fmtUint012(event.ID)+"/review", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("connector type review must succeed, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func fmtUint012(v uint) string {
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

func openStore012(t *testing.T) *repository.Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:review012-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return repository.NewStore(db)
}

func seedRoutes012(t *testing.T, store *repository.Store) []model.FiberRoute {
	t.Helper()
	routes := []model.FiberRoute{
		{RouteCode: "R-A-012", Name: "alpha link", LengthM: 1000, RefractiveIndex: 1.468, LaunchConnector: "SC", RouteStatus: "active"},
		{RouteCode: "R-B-012", Name: "beta link", LengthM: 2000, RefractiveIndex: 1.468, LaunchConnector: "SC", RouteStatus: "active"},
	}
	for i := range routes {
		if err := store.Routes.Create(&routes[i]); err != nil {
			t.Fatalf("create route %d: %v", i, err)
		}
	}
	return routes
}

func seedTrace012(t *testing.T, store *repository.Store, routeID uint) model.TraceCapture {
	t.Helper()
	trace := model.TraceCapture{RouteID: routeID, WavelengthNM: 1550, PulseWidthNS: 10, SampleIntervalNS: 0.1, RawPointsJSON: datatypes.JSON([]byte("[1,2,3]")), NoiseFloorDB: 0.1, CapturedAt: time.Now(), UploadedBy: 1}
	if err := store.Traces.Create(&trace); err != nil {
		t.Fatalf("create trace: %v", err)
	}
	return trace
}

func seedEvent012(t *testing.T, store *repository.Store) model.EventMarker {
	t.Helper()
	route := model.FiberRoute{RouteCode: "R-EVT-012", Name: "event route", LengthM: 1000, RefractiveIndex: 1.468, LaunchConnector: "SC", RouteStatus: "active"}
	if err := store.Routes.Create(&route); err != nil {
		t.Fatalf("create route: %v", err)
	}
	trace := seedTrace012(t, store, route.ID)
	events := []model.EventMarker{
		{TraceID: trace.ID, DistanceM: 10, EventType: constants.EventConnector, InsertionLossDB: 0.5, ReflectanceDB: -50, Confidence: 0.9, AlgorithmEventType: constants.EventConnector, AlgorithmDistanceM: 10, AlgorithmInsertionLossDB: 0.5},
	}
	if err := store.Events.ReplaceForTrace(trace.ID, events); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	seeded, err := store.Events.ForTrace(trace.ID)
	if err != nil || len(seeded) == 0 {
		t.Fatalf("load seeded event: %v (n=%d)", err, len(seeded))
	}
	return seeded[0]
}

func token012(t *testing.T, store *repository.Store, username string) string {
	t.Helper()
	auth := service.NewAuthService(store, config.Config{JWTSecret: "test-secret-at-least-32-bytes-long", AccessTokenTTL: time.Hour})
	resp, err := auth.Login(dto.LoginRequest{Username: username, Password: "DemoPass123!"})
	if err != nil {
		t.Fatalf("%s login: %v", username, err)
	}
	return resp.Token
}

func analystToken012(t *testing.T, store *repository.Store) string {
	return token012(t, store, "analyst")
}

func reviewerToken012(t *testing.T, store *repository.Store) string {
	return token012(t, store, "reviewer")
}

func routeEngine012(t *testing.T) (*gin.Engine, *repository.Store) {
	t.Helper()
	store := openStore012(t)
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

func getRoute012(t *testing.T, engine *gin.Engine, token string, id uint) model.FiberRoute {
	t.Helper()
	rec := get012(engine, token, "/api/v1/routes/"+fmtUint012(id))
	if rec.Code != http.StatusOK {
		t.Fatalf("get route %d = %d body=%s", id, rec.Code, rec.Body.String())
	}
	var payload struct {
		Data struct {
			Route model.FiberRoute `json:"route"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode route: %v", err)
	}
	return payload.Data.Route
}

func get012(engine *gin.Engine, token, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func post012(engine *gin.Engine, token, path string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

func patch012(engine *gin.Engine, token, path string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPatch, path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}
