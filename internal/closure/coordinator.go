package closure

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/alert"
	"github.com/wyw14/cry-119/internal/journal"
	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/traffic"
)

type Coordinator struct {
	traffic *traffic.Controller
	detours *traffic.Detours
	state   *State
	journal *journal.Store
	alerts  *alert.Service
}

func NewCoordinator(controller *traffic.Controller, detours *traffic.Detours, state *State, store *journal.Store, alerts *alert.Service) *Coordinator {
	return &Coordinator{traffic: controller, detours: detours, state: state, journal: store, alerts: alerts}
}

func (coordinator *Coordinator) Close(cycle model.HazardCycle, gateID, route string, now time.Time) (model.ClosureRecord, error) {
	if err := cycle.Validate(); err != nil {
		return model.ClosureRecord{}, err
	}
	if gateID == "" || route == "" {
		return model.ClosureRecord{}, errors.New("closure gate and detour route are required")
	}
	attemptID := uuid.NewString()
	detour, err := coordinator.detours.Publish(attemptID, cycle.ZoneID, route, now)
	if err != nil {
		return model.ClosureRecord{}, err
	}
	record := model.ClosureRecord{
		ID: attemptID, HazardID: cycle.ID, ZoneID: cycle.ZoneID, Revision: cycle.Revision,
		Epoch: cycle.Epoch, Status: model.ClosurePending, DetourID: detour.ID, OccurredAt: now.UTC(),
	}
	command := traffic.NewGateCommand(cycle, gateID, "close", now)
	if err := coordinator.traffic.Execute(command); err != nil {
		withdrawn, withdrawErr := coordinator.detours.WithdrawAttempt(attemptID, now)
		record.Status = model.ClosureFailed
		record.Failure = err.Error()
		if withdrawErr != nil || withdrawn.Active {
			return model.ClosureRecord{}, fmt.Errorf("gate failed and detour rollback failed: %v / %v", err, withdrawErr)
		}
		if stateErr := coordinator.state.Put(record); stateErr != nil {
			return model.ClosureRecord{}, stateErr
		}
		if alertErr := coordinator.alerts.ClosureFailed(cycle, err.Error(), now); alertErr != nil {
			return model.ClosureRecord{}, alertErr
		}
		coordinator.recordEvent(record, "closure-failed", now)
		return record, err
	}
	record.Status = model.ClosureActive
	if err := coordinator.state.Put(record); err != nil {
		coordinator.detours.WithdrawAttempt(attemptID, now)
		return model.ClosureRecord{}, err
	}
	if err := coordinator.recordEvent(record, "closure-active", now); err != nil {
		return model.ClosureRecord{}, err
	}
	return record, nil
}

func (coordinator *Coordinator) recordEvent(record model.ClosureRecord, kind string, now time.Time) error {
	_, err := coordinator.journal.Append(model.Event{
		ID: uuid.NewString(), ZoneID: record.ZoneID, HazardID: record.HazardID, Kind: kind, CreatedAt: now.UTC(),
		Payload: map[string]any{"closure_id": record.ID, "status": record.Status, "detour_id": record.DetourID, "failure": record.Failure},
	})
	return err
}

func (coordinator *Coordinator) State() *State {
	return coordinator.state
}
