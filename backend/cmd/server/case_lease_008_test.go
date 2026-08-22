package main_test

import (
	"sync"
	"testing"
	"time"

	"errors"

	"fiber-otdr-fault-localization/backend/internal/constants"
	"fiber-otdr-fault-localization/backend/internal/dto"
	"fiber-otdr-fault-localization/backend/internal/model"
	"fiber-otdr-fault-localization/backend/internal/repository"
	"fiber-otdr-fault-localization/backend/internal/service"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openCaseRepo008(t *testing.T) *repository.Store {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:lease008-"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := repository.MigrateAndSeed(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return repository.NewStore(db)
}

func seedAnalyzingCase008(t *testing.T, store *repository.Store, updatedAgo time.Duration) uint {
	t.Helper()
	item := model.LocalizationCase{RouteID: 1, BaselineTraceID: 1, CurrentTraceID: 2, CaseStatus: constants.CaseAnalyzing, ParametersJSON: []byte(`{}`), DifferencesJSON: []byte(`[]`), Version: 2, CreatedBy: 1}
	if err := store.DB.Create(&item).Error; err != nil {
		t.Fatalf("create case: %v", err)
	}
	if err := store.DB.Model(&item).Update("updated_at", time.Now().Add(-updatedAgo)).Error; err != nil {
		t.Fatalf("backdate updated_at: %v", err)
	}
	return item.ID
}

func TestStaleRecoveryDoesNotKillFresh(t *testing.T) {
	store := openCaseRepo008(t)
	id := seedAnalyzingCase008(t, store, time.Minute) // fresh: updated 1 minute ago
	start := make(chan struct{})
	var wg sync.WaitGroup
	var recovered bool
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		var err error
		recovered, err = store.Cases.RecoverStaleAnalysis(id, time.Now().Add(-10*time.Minute))
		if err != nil {
			t.Errorf("recover: %v", err)
		}
	}()
	close(start)
	wg.Wait()
	if recovered {
		t.Fatalf("a fresh analysis lease (1 minute old) must not be recovered with a 10-minute cutoff")
	}
	var reloaded model.LocalizationCase
	if err := store.DB.First(&reloaded, id).Error; err != nil {
		t.Fatalf("reload: %v", err)
	}
	if reloaded.CaseStatus != constants.CaseAnalyzing {
		t.Fatalf("fresh case must stay analyzing, got %s", reloaded.CaseStatus)
	}
}

func TestConcurrentTransitionSingleWinner(t *testing.T) {
	store := openCaseRepo008(t)
	item := model.LocalizationCase{RouteID: 1, BaselineTraceID: 1, CurrentTraceID: 2, CaseStatus: constants.CaseDraft, ParametersJSON: []byte(`{}`), DifferencesJSON: []byte(`[]`), Version: 1, CreatedBy: 1}
	if err := store.DB.Create(&item).Error; err != nil {
		t.Fatalf("create case: %v", err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	winners := 0
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := store.Cases.Transition(item.ID, 1, constants.CaseDraft, constants.CaseAnalyzing, map[string]any{"analysis_error": ""})
			if err == nil {
				mu.Lock()
				winners++
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	if winners != 1 {
		t.Fatalf("concurrent transitions on the same version must yield exactly one winner, got %d", winners)
	}
}

func TestSaveAnalysisRequiresAnalyzingState(t *testing.T) {
	store := openCaseRepo008(t)
	item := model.LocalizationCase{RouteID: 1, BaselineTraceID: 1, CurrentTraceID: 2, CaseStatus: constants.CaseDraft, ParametersJSON: []byte(`{}`), DifferencesJSON: []byte(`[]`), Version: 1, CreatedBy: 1}
	if err := store.DB.Create(&item).Error; err != nil {
		t.Fatalf("create case: %v", err)
	}
	err := store.Cases.SaveAnalysis(item.ID, constants.CasePendingReview, map[string]any{"analysis_error": ""})
	if err == nil {
		t.Fatalf("saving analysis onto a non-analyzing case must fail")
	}
}

func TestAnalyzeRecoveredCaseProceeds(t *testing.T) {
	store := openCaseRepo008(t)
	id := seedAnalyzingCase008(t, store, 20*time.Minute) // stale
	svc := service.NewCaseService(store)
	_, err := svc.Analyze(id, dto.AnalyzeCaseRequest{}, service.Actor{ID: 1, Username: "analyst", Role: "analyst", RequestID: "r1"})
	var appErr *service.AppError
	if errors.As(err, &appErr) && appErr.Code == service.CodeConflict {
		t.Fatalf("recovered stale case must not surface a state conflict, got %v", err)
	}
}
