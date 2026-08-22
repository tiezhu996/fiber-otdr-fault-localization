package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fiber-otdr-fault-localization/backend/internal/repository"
	"fiber-otdr-fault-localization/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestTraceHandlerGetMissingTraceStatus(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:handler002?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	store := repository.NewStore(db)
	traceSvc := service.NewTraceService(store, 20000)
	validate := validator.New(validator.WithRequiredStructEnabled())
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/api/v1/traces/:id", func(c *gin.Context) {
		c.Set("user_id", uint(1))
		c.Set("username", "analyst")
		c.Set("role", "analyst")
		c.Set("request_id", "req-1")
		NewTraceHandler(traceSvc, validate).Get(c)
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/traces/9999", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"NOT_FOUND"`) {
		t.Fatalf("expected NOT_FOUND error code, got %s", rec.Body.String())
	}
}
