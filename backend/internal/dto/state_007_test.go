package dto_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"fiber-otdr-fault-localization/backend/internal/constants"
	"fiber-otdr-fault-localization/backend/internal/handler"
	"fiber-otdr-fault-localization/backend/internal/model"
	"fiber-otdr-fault-localization/backend/internal/repository"
	"fiber-otdr-fault-localization/backend/internal/service"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestCanTransitionReviewingToConfirmed(t *testing.T) {
	if !constants.CanTransition(constants.CasePendingReview, constants.CaseReviewing) {
		t.Fatalf("pending_review must be able to enter reviewing")
	}
	if !constants.CanTransition(constants.CaseReviewing, constants.CaseConfirmed) {
		t.Fatalf("reviewing must be able to move to confirmed")
	}
	if constants.CanTransition(constants.CaseReviewing, constants.CaseDraft) {
		t.Fatalf("reviewing must not regress to draft")
	}
}

func TestCaseStatusReviewingValid(t *testing.T) {
	if !constants.CaseReviewing.Valid() {
		t.Fatalf("reviewing must be a valid case status")
	}
	if !constants.CaseConfirmed.Valid() || !constants.CaseClosed.Valid() {
		t.Fatalf("existing terminal statuses must stay valid")
	}
}

func TestCaseIsReviewingMatchesState(t *testing.T) {
	item := &model.LocalizationCase{CaseStatus: constants.CaseReviewing}
	if !item.IsReviewing() {
		t.Fatalf("case in reviewing state must report IsReviewing=true")
	}
	item.CaseStatus = constants.CasePendingReview
	if item.IsReviewing() {
		t.Fatalf("case in pending_review must not report IsReviewing=true")
	}
	item.CaseStatus = constants.CaseConfirmed
	if item.IsReviewing() {
		t.Fatalf("confirmed case must not report IsReviewing=true")
	}
}

func TestCaseListHonorsStatusFilter(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:case007-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&model.LocalizationCase{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	draft := model.LocalizationCase{RouteID: 1, BaselineTraceID: 1, CurrentTraceID: 2, CaseStatus: constants.CaseDraft, ParametersJSON: []byte("{}"), DifferencesJSON: []byte("[]"), Version: 1, CreatedBy: 1}
	closed := model.LocalizationCase{RouteID: 1, BaselineTraceID: 1, CurrentTraceID: 2, CaseStatus: constants.CaseClosed, ParametersJSON: []byte("{}"), DifferencesJSON: []byte("[]"), Version: 1, CreatedBy: 1}
	if err := db.Create(&draft).Error; err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if err := db.Create(&closed).Error; err != nil {
		t.Fatalf("create closed: %v", err)
	}
	store := repository.NewStore(db)
	h := handler.NewCaseHandler(service.NewCaseService(store), nil)
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/api/v1/cases", func(c *gin.Context) {
		c.Set("user_id", uint(1))
		c.Set("username", "reviewer")
		c.Set("role", "reviewer")
		c.Set("request_id", "req-1")
		h.List(c)
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cases?status=draft", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var payload struct {
		Data []model.LocalizationCase `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(payload.Data) != 1 {
		t.Fatalf("status=draft must return exactly 1 case, got %d", len(payload.Data))
	}
	if payload.Data[0].CaseStatus != constants.CaseDraft {
		t.Fatalf("returned case must be draft, got %s", payload.Data[0].CaseStatus)
	}
}
