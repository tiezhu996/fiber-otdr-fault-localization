package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"fiber-otdr-fault-localization/backend/internal/repository"
	"fiber-otdr-fault-localization/backend/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestReadyHandlerHonorsRequestCancel(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:audith004-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	store := repository.NewStore(db)
	h := NewAuditHandler(service.NewAuditService(store))
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/readyz", h.Ready)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/readyz", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("canceled request should get 503, got %d body=%s", rec.Code, rec.Body.String())
	}
}
