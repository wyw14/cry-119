package rescue

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/zone"
)

type Session struct {
	ID        string    `json:"id"`
	HazardID  string    `json:"hazard_id"`
	ZoneID    string    `json:"zone_id"`
	Active    bool      `json:"active"`
	StartedAt time.Time `json:"started_at"`
	EndedAt   time.Time `json:"ended_at,omitempty"`
}

type Sessions struct {
	ownership *zone.Ownership
	mu        sync.RWMutex
	values    map[string]Session
}

func NewSessions(ownership *zone.Ownership) *Sessions {
	return &Sessions{ownership: ownership, values: make(map[string]Session)}
}

func (sessions *Sessions) Start(cycle model.HazardCycle, now time.Time) (Session, error) {
	if err := cycle.Validate(); err != nil {
		return Session{}, err
	}
	session := Session{ID: uuid.NewString(), HazardID: cycle.ID, ZoneID: cycle.ZoneID, Active: true, StartedAt: now.UTC()}
	claim := rescueClaim(session, now)
	if err := sessions.ownership.Acquire(claim); err != nil {
		return Session{}, err
	}
	sessions.mu.Lock()
	sessions.values[session.ID] = session
	sessions.mu.Unlock()
	return session, nil
}

func rescueClaim(session Session, now time.Time) model.OwnerClaim {
	return model.OwnerClaim{
		Kind: model.OwnerRescue, OwnerID: session.ID, HazardID: session.HazardID,
		ZoneID: session.ZoneID, CreatedAt: now.UTC(),
	}
}

func (sessions *Sessions) End(sessionID string, now time.Time) (Session, error) {
	sessions.mu.Lock()
	defer sessions.mu.Unlock()
	session, ok := sessions.values[sessionID]
	if !ok || !session.Active {
		return Session{}, errors.New("rescue session is not active")
	}
	if err := sessions.ownership.Release(session.ZoneID, model.OwnerRescue, session.ID); err != nil {
		return Session{}, err
	}
	session.Active = false
	session.EndedAt = now.UTC()
	sessions.values[session.ID] = session
	return session, nil
}

func (sessions *Sessions) Get(sessionID string) (Session, bool) {
	sessions.mu.RLock()
	defer sessions.mu.RUnlock()
	session, ok := sessions.values[sessionID]
	return session, ok
}

func (sessions *Sessions) Active(zoneID string) []Session {
	sessions.mu.RLock()
	defer sessions.mu.RUnlock()
	values := make([]Session, 0)
	for _, session := range sessions.values {
		if session.ZoneID == zoneID && session.Active {
			values = append(values, session)
		}
	}
	return values
}
