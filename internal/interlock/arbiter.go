package interlock

import (
	"errors"
	"fmt"
	"sync"

	"github.com/wyw14/cry-119/internal/model"
)

type Decision struct {
	Allowed  bool     `json:"allowed"`
	ZoneID   string   `json:"zone_id"`
	HazardID string   `json:"hazard_id"`
	Revision int64    `json:"revision"`
	Failures []string `json:"failures"`
}

type Arbiter struct {
	facts *FactStore
	mu    sync.Mutex
	last  map[string]Decision
}

func NewArbiter(facts *FactStore) *Arbiter {
	return &Arbiter{facts: facts, last: make(map[string]Decision)}
}

func (arbiter *Arbiter) Decide(cycle model.HazardCycle) (Decision, error) {
	if err := cycle.Validate(); err != nil {
		return Decision{}, err
	}
	facts, ok := arbiter.facts.Get(cycle.ZoneID)
	if !ok {
		return Decision{}, errors.New("zone has no interlock facts")
	}
	if facts.Revision != cycle.Revision {
		return Decision{}, fmt.Errorf("interlock revision %d does not match hazard revision %d", facts.Revision, cycle.Revision)
	}
	decision := Decision{Allowed: facts.ReadyForRelease(), ZoneID: cycle.ZoneID, HazardID: cycle.ID, Revision: facts.Revision, Failures: facts.Failures()}
	arbiter.mu.Lock()
	arbiter.last[cycle.ZoneID] = decision
	arbiter.mu.Unlock()
	return decision, nil
}

func (arbiter *Arbiter) Last(zoneID string) (Decision, bool) {
	arbiter.mu.Lock()
	defer arbiter.mu.Unlock()
	decision, ok := arbiter.last[zoneID]
	decision.Failures = append([]string(nil), decision.Failures...)
	return decision, ok
}

func (arbiter *Arbiter) Require(cycle model.HazardCycle) error {
	decision, err := arbiter.Decide(cycle)
	if err != nil {
		return err
	}
	if !decision.Allowed {
		return fmt.Errorf("release interlock rejected: %v", decision.Failures)
	}
	return nil
}
