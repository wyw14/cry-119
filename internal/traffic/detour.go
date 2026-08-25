package traffic

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/model"
)

type Detours struct {
	mu       sync.RWMutex
	values   map[string]model.Detour
	attempts map[string]string
}

func NewDetours() *Detours {
	return &Detours{values: make(map[string]model.Detour), attempts: make(map[string]string)}
}

func (detours *Detours) Publish(attemptID, zoneID, route string, now time.Time) (model.Detour, error) {
	detours.mu.Lock()
	defer detours.mu.Unlock()
	if attemptID == "" || zoneID == "" || route == "" {
		return model.Detour{}, errors.New("detour identity and route are required")
	}
	if id := detours.attempts[attemptID]; id != "" {
		return detours.values[id], nil
	}
	detour := model.Detour{ID: uuid.NewString(), AttemptID: attemptID, ZoneID: zoneID, Route: route, Active: true, UpdatedAt: now.UTC()}
	detours.values[detour.ID] = detour
	detours.attempts[attemptID] = detour.ID
	return detour, nil
}

func (detours *Detours) WithdrawAttempt(attemptID string, now time.Time) (model.Detour, error) {
	detours.mu.Lock()
	defer detours.mu.Unlock()
	id := detours.attempts[attemptID]
	if id == "" {
		return model.Detour{}, errors.New("closure attempt has no detour")
	}
	detour := detours.values[id]
	detour.Active = false
	detour.UpdatedAt = now.UTC()
	detours.values[id] = detour
	return detour, nil
}

func (detours *Detours) Active(zoneID string) []model.Detour {
	detours.mu.RLock()
	defer detours.mu.RUnlock()
	values := make([]model.Detour, 0)
	for _, detour := range detours.values {
		if detour.ZoneID == zoneID && detour.Active {
			values = append(values, detour)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].UpdatedAt.Before(values[j].UpdatedAt) })
	return values
}

func (detours *Detours) Get(id string) (model.Detour, bool) {
	detours.mu.RLock()
	defer detours.mu.RUnlock()
	detour, ok := detours.values[id]
	return detour, ok
}

func (detours *Detours) Attempt(attemptID string) (model.Detour, bool) {
	detours.mu.RLock()
	defer detours.mu.RUnlock()
	id := detours.attempts[attemptID]
	detour, ok := detours.values[id]
	return detour, ok
}

func (detours *Detours) CountActive() int {
	detours.mu.RLock()
	defer detours.mu.RUnlock()
	count := 0
	for _, detour := range detours.values {
		if detour.Active {
			count++
		}
	}
	return count
}
