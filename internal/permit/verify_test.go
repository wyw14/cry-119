package permit_test

import (
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-119/internal/patrol"
	"github.com/wyw14/cry-119/internal/permit"
)

func TestReopenWaitsForSealedDebrisScan(t *testing.T) {
	now := time.Date(2026, 2, 17, 15, 0, 0, 0, time.UTC)
	sealer := permit.FailingSealer{Err: errors.New("seal debris scan failed")}
	results := patrol.NewResults(sealer)
	assignment := patrol.Assignment{ID: "assignment-1", TeamID: "P2", ZoneID: "pass", HazardID: "hazard-pass", AssignedAt: now.Add(-time.Hour), Active: true}
	evidence, err := results.Complete(assignment, true, "all clear scan", now)
	if err == nil {
		t.Fatal("patrol completion succeeded without durable scan evidence")
	}
	select {
	case published := <-results.Events():
		t.Fatalf("unsealed all-clear was published: %+v", published)
	default:
	}
	if _, ok := results.Current("pass"); ok {
		t.Fatal("unsealed result entered current patrol state")
	}
	gate := permit.NewReopenGate()
	if applyErr := gate.Apply(evidence); applyErr == nil {
		t.Fatal("reopen gate accepted unsealed evidence")
	}
	if openErr := gate.Open("pass", "hazard-pass", now.Add(time.Minute)); openErr == nil {
		t.Fatal("road opened without sealed evidence")
	}
	if gate.IsOpen("pass") {
		t.Fatal("road state became open after seal failure")
	}
}
