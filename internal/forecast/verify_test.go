package forecast_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-119/internal/forecast"
	"github.com/wyw14/cry-119/internal/journal"
)

func TestWarningRecoveryPreservesOriginalDeadline(t *testing.T) {
	start := time.Date(2026, 2, 12, 10, 0, 0, 0, time.UTC)
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	service := forecast.NewWarningService(store)
	issued, err := service.Issue("north", "hazard-north", 20*time.Minute, start)
	if err != nil {
		t.Fatal(err)
	}
	restartAt := start.Add(18 * time.Minute)
	restoredService := forecast.NewWarningService(store)
	restored, err := restoredService.Restore("north", restartAt)
	if err != nil {
		t.Fatal(err)
	}
	if !restored.Deadline.Equal(issued.Deadline) {
		t.Fatalf("deadline changed from %s to %s", issued.Deadline, restored.Deadline)
	}
	remaining := restored.Deadline.Sub(restartAt)
	if remaining != 2*time.Minute {
		t.Fatalf("remaining duration = %s, want 2m", remaining)
	}
	if !restored.Active {
		t.Fatal("warning expired before its original deadline")
	}
}
