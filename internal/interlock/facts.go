package interlock

import (
	"errors"
	"sync"
	"time"
)

type Facts struct {
	ZoneID          string    `json:"zone_id"`
	ClosureActive   bool      `json:"closure_active"`
	EvacuationClear bool      `json:"evacuation_clear"`
	WindSafe        bool      `json:"wind_safe"`
	DeviceReady     bool      `json:"device_ready"`
	Revision        int64     `json:"revision"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type FactStore struct {
	mu     sync.RWMutex
	values map[string]Facts
}

func NewFactStore() *FactStore {
	return &FactStore{values: make(map[string]Facts)}
}

func (store *FactStore) Put(facts Facts) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if facts.ZoneID == "" || facts.Revision < 1 || facts.UpdatedAt.IsZero() {
		return errors.New("interlock facts identity is incomplete")
	}
	current, ok := store.values[facts.ZoneID]
	if ok && facts.Revision <= current.Revision {
		return errors.New("interlock fact revision must advance")
	}
	store.values[facts.ZoneID] = facts
	return nil
}

func (store *FactStore) Get(zoneID string) (Facts, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	facts, ok := store.values[zoneID]
	return facts, ok
}

func (facts Facts) ReadyForRelease() bool {
	return facts.ClosureActive && facts.EvacuationClear && facts.WindSafe && facts.DeviceReady
}

func (facts Facts) Failures() []string {
	values := make([]string, 0)
	if !facts.ClosureActive {
		values = append(values, "closure-not-active")
	}
	if !facts.EvacuationClear {
		values = append(values, "evacuation-not-clear")
	}
	if !facts.WindSafe {
		values = append(values, "wind-not-safe")
	}
	if !facts.DeviceReady {
		values = append(values, "device-not-ready")
	}
	return values
}
