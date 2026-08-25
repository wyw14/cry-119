package patrol

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/model"
)

type EvidenceSealer interface {
	Seal(model.PatrolEvidence) (string, error)
}

type Results struct {
	sealer EvidenceSealer
	mu     sync.RWMutex
	values map[string]model.PatrolEvidence
	events chan model.PatrolEvidence
}

func NewResults(sealer EvidenceSealer) *Results {
	return &Results{sealer: sealer, values: make(map[string]model.PatrolEvidence), events: make(chan model.PatrolEvidence, 32)}
}

func (results *Results) Complete(assignment Assignment, allClear bool, debrisData string, now time.Time) (model.PatrolEvidence, error) {
	if !assignment.Active || assignment.ID == "" || debrisData == "" {
		return model.PatrolEvidence{}, errors.New("active assignment and debris scan are required")
	}
	evidence := model.PatrolEvidence{
		ID: uuid.NewString(), HazardID: assignment.HazardID, ZoneID: assignment.ZoneID, TeamID: assignment.TeamID,
		Revision: 1, AllClear: allClear, DebrisScan: debrisData, CompletedAt: now.UTC(),
	}
	results.publishBeforeSeal(evidence)
	sealedPath, err := results.sealer.Seal(evidence)
	if err != nil {
		return evidence, err
	}
	evidence.DebrisScan = sealedPath
	evidence.Sealed = true
	results.mu.Lock()
	results.values[evidence.ZoneID] = evidence
	results.mu.Unlock()
	return evidence, nil
}

func (results *Results) publishBeforeSeal(evidence model.PatrolEvidence) {
	results.mu.Lock()
	results.values[evidence.ZoneID] = evidence
	results.mu.Unlock()
	select {
	case results.events <- evidence:
	default:
	}
}

func (results *Results) Current(zoneID string) (model.PatrolEvidence, bool) {
	results.mu.RLock()
	defer results.mu.RUnlock()
	evidence, ok := results.values[zoneID]
	return evidence, ok
}

func (results *Results) Events() <-chan model.PatrolEvidence {
	return results.events
}

func (results *Results) Clear(zoneID, hazardID string) bool {
	results.mu.Lock()
	defer results.mu.Unlock()
	evidence, ok := results.values[zoneID]
	if !ok || evidence.HazardID != hazardID {
		return false
	}
	delete(results.values, zoneID)
	return true
}
