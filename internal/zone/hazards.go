package zone

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-119/internal/model"
)

type Hazards struct {
	mu           sync.RWMutex
	current      map[string]model.HazardCycle
	history      map[string][]model.HazardCycle
	patrolOwners map[string]string
}

func NewHazards() *Hazards {
	return &Hazards{current: make(map[string]model.HazardCycle), history: make(map[string][]model.HazardCycle), patrolOwners: make(map[string]string)}
}

func (hazards *Hazards) CompareReservePatrol(teamID, zoneID string) bool {
	hazards.mu.Lock()
	defer hazards.mu.Unlock()
	if teamID == "" || zoneID == "" {
		return false
	}
	if owner := hazards.patrolOwners[teamID]; owner != "" && owner != zoneID {
		return false
	}
	cycle, ok := hazards.current[zoneID]
	if !ok || !cycle.Active() {
		return false
	}
	hazards.patrolOwners[teamID] = zoneID
	return true
}

func (hazards *Hazards) ReleasePatrol(teamID, zoneID string) bool {
	hazards.mu.Lock()
	defer hazards.mu.Unlock()
	if hazards.patrolOwners[teamID] != zoneID {
		return false
	}
	delete(hazards.patrolOwners, teamID)
	return true
}

func (hazards *Hazards) PatrolOwner(teamID string) (string, bool) {
	hazards.mu.RLock()
	defer hazards.mu.RUnlock()
	owner, ok := hazards.patrolOwners[teamID]
	return owner, ok
}

func (hazards *Hazards) Begin(zoneID string, revision int64, now time.Time) (model.HazardCycle, error) {
	hazards.mu.Lock()
	defer hazards.mu.Unlock()
	if existing, ok := hazards.current[zoneID]; ok && existing.Active() {
		return model.HazardCycle{}, errors.New("zone already has an active hazard cycle")
	}
	cycle := model.NewHazardCycle(zoneID, revision, now)
	hazards.current[zoneID] = cycle
	hazards.history[zoneID] = append(hazards.history[zoneID], cycle)
	return cycle, nil
}

func (hazards *Hazards) Current(zoneID string) (model.HazardCycle, bool) {
	hazards.mu.RLock()
	defer hazards.mu.RUnlock()
	cycle, ok := hazards.current[zoneID]
	return cycle, ok
}

func (hazards *Hazards) Advance(zoneID string, next model.HazardPhase, now time.Time) (model.HazardCycle, error) {
	hazards.mu.Lock()
	defer hazards.mu.Unlock()
	cycle, ok := hazards.current[zoneID]
	if !ok {
		return model.HazardCycle{}, errors.New("zone has no hazard cycle")
	}
	updated, err := cycle.Advance(next, now)
	if err != nil {
		return model.HazardCycle{}, err
	}
	hazards.current[zoneID] = updated
	hazards.history[zoneID] = append(hazards.history[zoneID], updated)
	return updated, nil
}

func (hazards *Hazards) UpdateRisk(zoneID string, risk model.RiskLevel, now time.Time) (model.HazardCycle, error) {
	hazards.mu.Lock()
	defer hazards.mu.Unlock()
	cycle, ok := hazards.current[zoneID]
	if !ok {
		return model.HazardCycle{}, errors.New("zone has no hazard cycle")
	}
	cycle.Risk = model.HigherRisk(cycle.Risk, risk)
	cycle.UpdatedAt = now.UTC()
	hazards.current[zoneID] = cycle
	hazards.history[zoneID] = append(hazards.history[zoneID], cycle)
	return cycle, nil
}

func (hazards *Hazards) History(zoneID string) []model.HazardCycle {
	hazards.mu.RLock()
	defer hazards.mu.RUnlock()
	return append([]model.HazardCycle(nil), hazards.history[zoneID]...)
}

func (hazards *Hazards) Active() []model.HazardCycle {
	hazards.mu.RLock()
	defer hazards.mu.RUnlock()
	values := make([]model.HazardCycle, 0)
	for _, cycle := range hazards.current {
		if cycle.Active() {
			values = append(values, cycle)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ZoneID < values[j].ZoneID })
	return values
}
