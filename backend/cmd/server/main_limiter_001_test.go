package main

import (
	"testing"
	"time"

	"fiber-otdr-fault-localization/backend/internal/config"
)

func TestLimitersAreScopeIsolated(t *testing.T) {
	cfg := config.Config{LoginRateLimit: 5, ImportRateLimit: 8, AnalyzeRateLimit: 12}
	login, importLimit, analyze := newLimiters(cfg)
	now := time.Now()
	for i := 0; i < 6; i++ {
		login.Allow("tenant-a", now)
	}
	// Login quota exhausted; import scope must still have its own budget.
	if ok, _ := importLimit.Allow("tenant-a", now); !ok {
		t.Fatalf("import scope must not share login quota")
	}
	if ok, _ := analyze.Allow("tenant-a", now); !ok {
		t.Fatalf("analyze scope must not share login quota")
	}
}
