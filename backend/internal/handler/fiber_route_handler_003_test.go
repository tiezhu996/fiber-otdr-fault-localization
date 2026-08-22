package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"fiber-otdr-fault-localization/backend/internal/dto"
	"fiber-otdr-fault-localization/backend/internal/repository"
	"fiber-otdr-fault-localization/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestRouteUpdateHandlerPartialPatchStatus(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:handler003-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	store := repository.NewStore(db)
	routeSvc := service.NewRouteService(store)
	validate := validator.New(validator.WithRequiredStructEnabled())
	created, err := routeSvc.Create(dto.CreateRouteRequest{
		RouteCode: "RT-H003", Name: "Trunk H", LengthM: 9000,
		RefractiveIndex: 1.468, LaunchConnector: "SC/APC", RouteStatus: "active",
	}, service.Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.PATCH("/api/v1/routes/:id", func(c *gin.Context) {
		c.Set("user_id", uint(1))
		c.Set("username", "analyst")
		c.Set("role", "analyst")
		c.Set("request_id", "req-1")
		NewFiberRouteHandler(routeSvc, validate).Update(c)
	})
	body, _ := json.Marshal(map[string]string{"name": "Trunk H Renamed"})
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/routes/"+itoa(created.ID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Data struct {
			ID              uint    `json:"id"`
			Name            string  `json:"name"`
			LengthM         float64 `json:"length_m"`
			RefractiveIndex float64 `json:"refractive_index"`
			RouteStatus     string  `json:"route_status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Data.Name != "Trunk H Renamed" {
		t.Fatalf("name not updated: %+v", payload.Data)
	}
	if payload.Data.LengthM != 9000 || payload.Data.RefractiveIndex != 1.468 || payload.Data.RouteStatus != "active" {
		t.Fatalf("unset fields clobbered: %+v", payload.Data)
	}
}

func itoa(v uint) string {
	return fmt.Sprintf("%d", v)
}
