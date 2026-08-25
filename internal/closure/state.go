package closure

import (
	"errors"
	"sort"
	"sync"

	"github.com/wyw14/cry-119/internal/model"
)

type State struct {
	mu      sync.RWMutex
	records map[string]model.ClosureRecord
	byZone  map[string]string
}

func NewState() *State {
	return &State{records: make(map[string]model.ClosureRecord), byZone: make(map[string]string)}
}

func (state *State) Put(record model.ClosureRecord) error {
	state.mu.Lock()
	defer state.mu.Unlock()
	if record.ID == "" || record.ZoneID == "" || record.HazardID == "" {
		return errors.New("closure identity is incomplete")
	}
	if currentID := state.byZone[record.ZoneID]; currentID != "" {
		current := state.records[currentID]
		if current.HazardID != record.HazardID && current.Status == model.ClosureActive {
			return errors.New("zone already has an active closure")
		}
	}
	state.records[record.ID] = record
	state.byZone[record.ZoneID] = record.ID
	return nil
}

func (state *State) Get(id string) (model.ClosureRecord, bool) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	record, ok := state.records[id]
	return record, ok
}

func (state *State) Zone(zoneID string) (model.ClosureRecord, bool) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	record, ok := state.records[state.byZone[zoneID]]
	return record, ok
}

func (state *State) List() []model.ClosureRecord {
	state.mu.RLock()
	defer state.mu.RUnlock()
	values := make([]model.ClosureRecord, 0, len(state.records))
	for _, record := range state.records {
		values = append(values, record)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].OccurredAt.Before(values[j].OccurredAt) })
	return values
}

func (state *State) Active(zoneID string) bool {
	record, ok := state.Zone(zoneID)
	return ok && record.Status == model.ClosureActive
}
