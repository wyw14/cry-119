package rescue

import (
	"errors"

	"github.com/wyw14/cry-119/internal/model"
)

type EntryPermit struct {
	ZoneID   string   `json:"zone_id"`
	HazardID string   `json:"hazard_id"`
	Allowed  bool     `json:"allowed"`
	Pending  int      `json:"pending"`
	Reasons  []string `json:"reasons"`
}

func EvaluateEntry(plan model.EvacuationPlan, closureActive bool) EntryPermit {
	permit := EntryPermit{ZoneID: plan.ZoneID, HazardID: plan.HazardID, Pending: plan.Pending()}
	if !closureActive {
		permit.Reasons = append(permit.Reasons, "road-closure-not-active")
	}
	if plan.Pending() > 0 {
		permit.Reasons = append(permit.Reasons, "vehicles-remain-in-hazard-zone")
	}
	permit.Allowed = len(permit.Reasons) == 0
	return permit
}

func (permit EntryPermit) Require() error {
	if permit.Allowed {
		return nil
	}
	if len(permit.Reasons) == 0 {
		return errors.New("rescue entry permit was denied")
	}
	return errors.New(permit.Reasons[0])
}

func (permit EntryPermit) Complete() bool {
	return permit.Allowed && permit.Pending == 0
}
