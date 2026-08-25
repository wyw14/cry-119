package traffic

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-119/internal/journal"
	"github.com/wyw14/cry-119/internal/model"
)

type Recovery struct {
	store *journal.Store
	mu    sync.RWMutex
	plans map[string]model.EvacuationPlan
}

func NewRecovery(store *journal.Store) *Recovery {
	return &Recovery{store: store, plans: make(map[string]model.EvacuationPlan)}
}

func (recovery *Recovery) Checkpoint(plan model.EvacuationPlan) error {
	snapshot, err := journal.BuildEvacuationSnapshot(plan)
	if err != nil {
		return err
	}
	if err := recovery.store.SaveEvacuation(snapshot); err != nil {
		return err
	}
	recovery.mu.Lock()
	recovery.plans[plan.ZoneID] = plan
	recovery.mu.Unlock()
	return nil
}

func (recovery *Recovery) Restore(zoneID string) (model.EvacuationPlan, error) {
	snapshot, err := recovery.store.LoadEvacuation(zoneID)
	if err != nil {
		return model.EvacuationPlan{}, err
	}
	if err := snapshot.Validate(); err != nil {
		return model.EvacuationPlan{}, err
	}
	plan := snapshot.Restore()
	if plan.Pending() != len(plan.AllVehicles()) {
		return model.EvacuationPlan{}, errors.New("evacuation plan count is inconsistent")
	}
	recovery.mu.Lock()
	recovery.plans[zoneID] = plan
	recovery.mu.Unlock()
	return plan, nil
}

func (recovery *Recovery) Current(zoneID string) (model.EvacuationPlan, bool) {
	recovery.mu.RLock()
	defer recovery.mu.RUnlock()
	plan, ok := recovery.plans[zoneID]
	return plan, ok
}

func (recovery *Recovery) Complete(zoneID, vehicleID string) (model.EvacuationPlan, error) {
	recovery.mu.Lock()
	defer recovery.mu.Unlock()
	plan, ok := recovery.plans[zoneID]
	if !ok {
		return model.EvacuationPlan{}, errors.New("zone has no evacuation plan")
	}
	delete(plan.Outdoor, vehicleID)
	delete(plan.Tunnel, vehicleID)
	recovery.plans[zoneID] = plan
	return plan, nil
}
