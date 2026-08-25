package model

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type RiskLevel string

const (
	RiskNormal  RiskLevel = "normal"
	RiskWatch   RiskLevel = "watch"
	RiskWarning RiskLevel = "warning"
	RiskRed     RiskLevel = "red"
)

type HazardPhase string

const (
	PhaseObserving  HazardPhase = "observing"
	PhaseWarning    HazardPhase = "warning"
	PhaseClosing    HazardPhase = "closing"
	PhaseClosed     HazardPhase = "closed"
	PhaseMitigation HazardPhase = "mitigation"
	PhaseInspecting HazardPhase = "inspecting"
	PhaseReopened   HazardPhase = "reopened"
	PhaseRescue     HazardPhase = "rescue"
)

type HazardCycle struct {
	ID        string      `json:"id"`
	ZoneID    string      `json:"zone_id"`
	Revision  int64       `json:"revision"`
	Epoch     int64       `json:"epoch"`
	Risk      RiskLevel   `json:"risk"`
	Phase     HazardPhase `json:"phase"`
	StartedAt time.Time   `json:"started_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

func NewHazardCycle(zoneID string, revision int64, now time.Time) HazardCycle {
	return HazardCycle{
		ID:        uuid.NewString(),
		ZoneID:    zoneID,
		Revision:  revision,
		Epoch:     1,
		Risk:      RiskWatch,
		Phase:     PhaseObserving,
		StartedAt: now.UTC(),
		UpdatedAt: now.UTC(),
	}
}

func (cycle HazardCycle) CommandIdentity(kind string) string {
	return fmt.Sprintf("%s:%s:%d:%d", cycle.ID, kind, cycle.Revision, cycle.Epoch)
}

func (cycle HazardCycle) Active() bool {
	return cycle.Phase != PhaseReopened
}

func (cycle HazardCycle) CanAdvance(next HazardPhase) bool {
	if next == PhaseRescue && cycle.Active() {
		return true
	}
	allowed := map[HazardPhase]HazardPhase{
		PhaseObserving:  PhaseWarning,
		PhaseWarning:    PhaseClosing,
		PhaseClosing:    PhaseClosed,
		PhaseClosed:     PhaseMitigation,
		PhaseMitigation: PhaseInspecting,
		PhaseInspecting: PhaseReopened,
	}
	return allowed[cycle.Phase] == next
}

func (cycle HazardCycle) Advance(next HazardPhase, now time.Time) (HazardCycle, error) {
	if !cycle.CanAdvance(next) {
		return HazardCycle{}, fmt.Errorf("phase transition %s to %s is not allowed", cycle.Phase, next)
	}
	cycle.Phase = next
	cycle.Epoch++
	cycle.UpdatedAt = now.UTC()
	return cycle, nil
}

func (cycle HazardCycle) Validate() error {
	if cycle.ID == "" || cycle.ZoneID == "" {
		return errors.New("hazard identity is incomplete")
	}
	if cycle.Revision < 1 || cycle.Epoch < 1 {
		return errors.New("hazard revision and epoch must be positive")
	}
	if cycle.StartedAt.IsZero() || cycle.UpdatedAt.Before(cycle.StartedAt) {
		return errors.New("hazard timestamps are inconsistent")
	}
	return nil
}

func RiskForLoad(load float64) RiskLevel {
	switch {
	case load >= 85:
		return RiskRed
	case load >= 60:
		return RiskWarning
	case load >= 35:
		return RiskWatch
	default:
		return RiskNormal
	}
}

func HigherRisk(left, right RiskLevel) RiskLevel {
	rank := map[RiskLevel]int{RiskNormal: 0, RiskWatch: 1, RiskWarning: 2, RiskRed: 3}
	if rank[right] > rank[left] {
		return right
	}
	return left
}
