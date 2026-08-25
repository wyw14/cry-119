package zone_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/rescue"
	"github.com/wyw14/cry-119/internal/zone"
)

func TestRescueReleaseKeepsHazardClosureOwner(t *testing.T) {
	now := time.Date(2026, 2, 14, 12, 0, 0, 0, time.UTC)
	cycle := model.NewHazardCycle("east", 1, now)
	ownership := zone.NewOwnership()
	hazardClaim := model.OwnerClaim{Kind: model.OwnerHazard, OwnerID: cycle.ID, HazardID: cycle.ID, ZoneID: cycle.ZoneID, CreatedAt: now}
	if err := ownership.Acquire(hazardClaim); err != nil {
		t.Fatal(err)
	}
	sessions := rescue.NewSessions(ownership)
	session, err := sessions.Start(cycle, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if len(ownership.Claims("east")) != 2 {
		t.Fatalf("combined owner count = %d, want 2", len(ownership.Claims("east")))
	}
	if _, err := sessions.End(session.ID, now.Add(10*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if !ownership.Has("east", model.OwnerHazard) {
		t.Fatal("ending rescue removed the active hazard closure owner")
	}
	if ownership.Has("east", model.OwnerRescue) {
		t.Fatal("rescue owner remained after session ended")
	}
	if ownership.CanReopen("east") {
		t.Fatal("reopen became available while hazard owner remained active")
	}
}
