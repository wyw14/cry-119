package closure

import (
	"errors"
	"time"

	"github.com/wyw14/cry-119/internal/alert"
	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/traffic"
)

type Reopener struct {
	controller *traffic.Controller
	state      *State
	alerts     *alert.Service
}

func NewReopener(controller *traffic.Controller, state *State, alerts *alert.Service) *Reopener {
	return &Reopener{controller: controller, state: state, alerts: alerts}
}

func (reopener *Reopener) Reopen(cycle model.HazardCycle, gateID string, permitted bool, now time.Time) (model.ClosureRecord, error) {
	if !permitted {
		return model.ClosureRecord{}, errors.New("reopen permit is not satisfied")
	}
	record, ok := reopener.state.Zone(cycle.ZoneID)
	if !ok || record.Status != model.ClosureActive {
		return model.ClosureRecord{}, errors.New("zone has no active closure")
	}
	if !record.Matches(cycle) {
		return model.ClosureRecord{}, errors.New("closure belongs to another hazard epoch")
	}
	command := traffic.NewGateCommand(cycle, gateID, "open", now)
	if err := reopener.controller.Execute(command); err != nil {
		return model.ClosureRecord{}, err
	}
	record.Status = model.ClosureOpen
	record.OccurredAt = now.UTC()
	if err := reopener.state.Put(record); err != nil {
		return model.ClosureRecord{}, err
	}
	if err := reopener.alerts.Reopened(cycle, now); err != nil {
		return model.ClosureRecord{}, err
	}
	return record, nil
}

func (reopener *Reopener) CanRequest(zoneID string) bool {
	record, ok := reopener.state.Zone(zoneID)
	return ok && record.Status == model.ClosureActive
}
