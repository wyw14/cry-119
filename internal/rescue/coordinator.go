package rescue

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/journal"
	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/traffic"
)

type Coordinator struct {
	sessions  *Sessions
	occupancy *traffic.Occupancy
	recovery  *traffic.Recovery
	journal   *journal.Store
}

func NewCoordinator(sessions *Sessions, occupancy *traffic.Occupancy, recovery *traffic.Recovery, store *journal.Store) *Coordinator {
	return &Coordinator{sessions: sessions, occupancy: occupancy, recovery: recovery, journal: store}
}

func (coordinator *Coordinator) Takeover(cycle model.HazardCycle, closureActive bool, now time.Time) (Session, EntryPermit, error) {
	plan, err := coordinator.occupancy.Plan(cycle.ID, cycle.ZoneID, now)
	if err != nil {
		return Session{}, EntryPermit{}, err
	}
	if err := coordinator.recovery.Checkpoint(plan); err != nil {
		return Session{}, EntryPermit{}, err
	}
	permit := EvaluateEntry(plan, closureActive)
	session, err := coordinator.sessions.Start(cycle, now)
	if err != nil {
		return Session{}, permit, err
	}
	_, err = coordinator.journal.Append(model.Event{
		ID: uuid.NewString(), ZoneID: cycle.ZoneID, HazardID: cycle.ID, Kind: "rescue-takeover",
		Payload: map[string]any{"session_id": session.ID, "pending": permit.Pending}, CreatedAt: now.UTC(),
	})
	if err != nil {
		return Session{}, permit, err
	}
	return session, permit, nil
}

func (coordinator *Coordinator) Release(sessionID string, now time.Time) (Session, error) {
	session, ok := coordinator.sessions.Get(sessionID)
	if !ok {
		return Session{}, errors.New("rescue session is not registered")
	}
	plan, ok := coordinator.recovery.Current(session.ZoneID)
	if !ok || plan.Pending() != 0 {
		return Session{}, errors.New("evacuation is not complete")
	}
	ended, err := coordinator.sessions.End(sessionID, now)
	if err != nil {
		return Session{}, err
	}
	_, err = coordinator.journal.Append(model.Event{ID: uuid.NewString(), ZoneID: ended.ZoneID, HazardID: ended.HazardID, Kind: "rescue-released", Payload: map[string]any{"session_id": ended.ID}, CreatedAt: now.UTC()})
	return ended, err
}

func (coordinator *Coordinator) Sessions(zoneID string) []Session {
	return coordinator.sessions.Active(zoneID)
}
