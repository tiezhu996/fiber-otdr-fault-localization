package router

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
	"fiber-otdr-fault-localization/backend/internal/repository"
	"fiber-otdr-fault-localization/backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newValidator009() *validator.Validate {
	return validator.New(validator.WithRequiredStructEnabled())
}

func dtoLogin(u, p string) dto.LoginRequest {
	return dto.LoginRequest{Username: u, Password: p}
}

func openLoginStore009(t *testing.T) *repository.Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:login009-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return repository.NewStore(db)
}

func newAuthService009(store *repository.Store) *service.AuthService {
	return service.NewAuthService(store, config.Config{JWTSecret: "test-secret-at-least-32-bytes-long", AccessTokenTTL: 60})
}

func TestLoginUnknownUserUnauthorized(t *testing.T) {
	store := openLoginStore009(t)
	svc := newAuthService009(store)
	_, err := svc.Login(dtoLogin("ghost-user", "whatever123"))
	if err == nil {
		t.Fatalf("unknown user login must fail")
	}
	var appErr *service.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T: %v", err, err)
	}
	if appErr.Status != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d (%s)", appErr.Status, appErr.Message)
	}
}

func TestLoginWrongPasswordUnauthorized(t *testing.T) {
	store := openLoginStore009(t)
	svc := newAuthService009(store)
	_, err := svc.Login(dtoLogin("analyst", "wrong-pass-123"))
	if err == nil {
		t.Fatalf("wrong password login must fail")
	}
	var appErr *service.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T: %v", err, err)
	}
	if appErr.Status != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d (%s)", appErr.Status, appErr.Message)
	}
}

func TestParseMissingAccountUnauthorized(t *testing.T) {
	store := openLoginStore009(t)
	svc := newAuthService009(store)
	now := time.Now()
	claims := service.Claims{
		UserID:   999999,
		Username: "ghost",
		Role:     constants.RoleAnalyst,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "999999",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test-secret-at-least-32-bytes-long"))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	_, err = svc.Parse(token)
	if err == nil {
		t.Fatalf("parse with missing account must fail")
	}
	var appErr *service.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T: %v", err, err)
	}
	if appErr.Status != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d (%s)", appErr.Status, appErr.Message)
	}
}

func TestLoginHttpUnknownUserStatus(t *testing.T) {
	engine := loginTestEngine(t)
	body, _ := json.Marshal(map[string]string{"username": "ghost-user", "password": "whatever123"})
	rec := loginPost(engine, body)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("AUTH_REQUIRED")) {
		t.Fatalf("expected AUTH_REQUIRED error code, got %s", rec.Body.String())
	}
}

func TestLoginHttpWrongPasswordStatus(t *testing.T) {
	engine := loginTestEngine(t)
	body, _ := json.Marshal(map[string]string{"username": "analyst", "password": "wrong-pass-123"})
	rec := loginPost(engine, body)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", rec.Code, rec.Body.String())
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("AUTH_REQUIRED")) {
		t.Fatalf("expected AUTH_REQUIRED error code, got %s", rec.Body.String())
	}
}

func loginTestEngine(t *testing.T) *gin.Engine {
	t.Helper()
	store := openLoginStore009(t)
	validate := newValidator009()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	deps := Dependencies{
		AuthHandler:  handler.NewAuthHandler(newAuthService009(store), validate),
		RouteHandler: handler.NewFiberRouteHandler(nil, validate),
		TraceHandler: handler.NewTraceHandler(nil, validate),
		EventHandler: handler.NewEventHandler(nil, validate),
		CaseHandler:  handler.NewCaseHandler(nil, validate),
		AuditHandler: handler.NewAuditHandler(service.NewAuditService(store)),
		LoginLimiter: appmw.NewRateLimiter(100, 60),
	}
	Register(engine, deps)
	return engine
}

func loginPost(engine *gin.Engine, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}
