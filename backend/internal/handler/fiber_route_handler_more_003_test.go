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

func setupRouteEngine003(t *testing.T) (*gin.Engine, *service.RouteService) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:handler003b-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	store := repository.NewStore(db)
	routeSvc := service.NewRouteService(store)
	validate := validator.New(validator.WithRequiredStructEnabled())
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	h := NewFiberRouteHandler(routeSvc, validate)
	engine.POST("/api/v1/routes", func(c *gin.Context) {
		c.Set("user_id", uint(1))
		c.Set("username", "analyst")
		c.Set("role", "analyst")
		c.Set("request_id", "req-1")
		h.Create(c)
	})
	engine.PATCH("/api/v1/routes/:id", func(c *gin.Context) {
		c.Set("user_id", uint(1))
		c.Set("username", "analyst")
		c.Set("role", "analyst")
		c.Set("request_id", "req-1")
		h.Update(c)
	})
	return engine, routeSvc
}

func TestRouteCreateHandlerRejectsInvalidBody(t *testing.T) {
	engine, _ := setupRouteEngine003(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/routes", strings.NewReader("{not-json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid body, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRouteUpdateHandlerRejectsInvalidBody(t *testing.T) {
	engine, _ := setupRouteEngine003(t)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/routes/1", strings.NewReader("{not-json"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid body, got %d body=%s", rec.Code, rec.Body.String())
	}
}
