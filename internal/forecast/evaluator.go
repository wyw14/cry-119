package forecast

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/journal"
	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/zone"
)

type Evaluator struct {
	window  *Window
	hazards *zone.Hazards
	journal *journal.Store
	mu      sync.Mutex
}

func NewEvaluator(window *Window, hazards *zone.Hazards, store *journal.Store) *Evaluator {
	return &Evaluator{window: window, hazards: hazards, journal: store}
}

func (evaluator *Evaluator) Evaluate(observation model.Observation, now time.Time) (model.HazardCycle, error) {
	evaluator.mu.Lock()
	defer evaluator.mu.Unlock()
	state, err := evaluator.window.Apply(observation)
	if err != nil {
		return model.HazardCycle{}, err
	}
	cycle, ok := evaluator.hazards.Current(observation.ZoneID)
	if !ok {
		cycle, err = evaluator.hazards.Begin(observation.ZoneID, observation.CalibrationRevision, now)
		if err != nil {
			return model.HazardCycle{}, err
		}
	}
	cycle, err = evaluator.hazards.UpdateRisk(observation.ZoneID, state.Risk, now)
	if err != nil {
		return model.HazardCycle{}, err
	}
	event := model.Event{
		ID: uuid.NewString(), ZoneID: observation.ZoneID, HazardID: cycle.ID, Kind: "risk-evaluated", CreatedAt: now.UTC(),
		Payload: map[string]any{"risk": state.Risk, "load": state.Load, "calibration_revision": state.CalibrationRevision},
	}
	if _, err := evaluator.journal.Append(event); err != nil {
		return model.HazardCycle{}, err
	}
	return cycle, nil
}

func (evaluator *Evaluator) Window(zoneID string) (WindowState, error) {
	state, ok := evaluator.window.State(zoneID)
	if !ok {
		return WindowState{}, errors.New("zone has no risk window")
	}
	return state, nil
}

func (evaluator *Evaluator) ActiveHazards() []model.HazardCycle {
	return evaluator.hazards.Active()
}
