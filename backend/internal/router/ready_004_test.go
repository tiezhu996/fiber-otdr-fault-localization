package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"fiber-otdr-fault-localization/backend/internal/handler"
	"fiber-otdr-fault-localization/backend/internal/repository"
	"fiber-otdr-fault-localization/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newValidator() *validator.Validate {
	return validator.New(validator.WithRequiredStructEnabled())
}

func openRouterStore004(t *testing.T) *repository.Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:router004-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return repository.NewStore(db)
}

func TestReadyDoesNotReuseStaleContext(t *testing.T) {
	store := openRouterStore004(t)
	svc := service.NewAuditService(store)
	stale, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	time.Sleep(15 * time.Millisecond)
	if err := svc.Ready(stale); err == nil {
		t.Fatalf("stale deadline should surface as an error")
	}
	cancel()
	if err := svc.Ready(context.Background()); err != nil {
		t.Fatalf("fresh readiness must not be blocked by the earlier stale context: %v", err)
	}
}

func TestReadyHonorsPassedCanceledContext(t *testing.T) {
	store := openRouterStore004(t)
	svc := service.NewAuditService(store)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := svc.Ready(ctx); err == nil {
		t.Fatalf("canceled context must make readiness fail")
	}
}

func TestReadyHandlerHonorsRequestCancel(t *testing.T) {
	store := openRouterStore004(t)
	validate := newValidator()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	deps := Dependencies{
		AuditHandler: handler.NewAuditHandler(service.NewAuditService(store)),
		AuthHandler:  handler.NewAuthHandler(nil, validate),
		RouteHandler: handler.NewFiberRouteHandler(nil, validate),
		TraceHandler: handler.NewTraceHandler(nil, validate),
		EventHandler: handler.NewEventHandler(nil, validate),
		CaseHandler:  handler.NewCaseHandler(nil, validate),
	}
	Register(engine, deps)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("canceled request should get 503, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestReadyzRejectsDatabaseDown(t *testing.T) {
	store := openRouterStore004(t)
	// Close the underlying connection pool to simulate database unavailability.
	sqlDB, err := store.DB.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	_ = sqlDB.Close()
	validate := newValidator()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	deps := Dependencies{
		AuditHandler: handler.NewAuditHandler(service.NewAuditService(store)),
		AuthHandler:  handler.NewAuthHandler(nil, validate),
		RouteHandler: handler.NewFiberRouteHandler(nil, validate),
		TraceHandler: handler.NewTraceHandler(nil, validate),
		EventHandler: handler.NewEventHandler(nil, validate),
		CaseHandler:  handler.NewCaseHandler(nil, validate),
	}
	Register(engine, deps)
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable database should get 503, got %d body=%s", rec.Code, rec.Body.String())
	}
}
