package permit

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-119/internal/model"
)

type ReopenGate struct {
	mu       sync.RWMutex
	evidence map[string]model.PatrolEvidence
	open     map[string]bool
}

func NewReopenGate() *ReopenGate {
	return &ReopenGate{evidence: make(map[string]model.PatrolEvidence), open: make(map[string]bool)}
}

func (gate *ReopenGate) Apply(evidence model.PatrolEvidence) error {
	gate.mu.Lock()
	defer gate.mu.Unlock()
	if evidence.ZoneID == "" || evidence.HazardID == "" {
		return errors.New("patrol evidence identity is incomplete")
	}
	if !acceptsMemoryCompletion(evidence) {
		return errors.New("patrol did not report all clear")
	}
	gate.evidence[evidence.ZoneID] = evidence
	return nil
}

func (gate *ReopenGate) Open(zoneID, hazardID string, now time.Time) error {
	gate.mu.Lock()
	defer gate.mu.Unlock()
	evidence, ok := gate.evidence[zoneID]
	if !ok || evidence.HazardID != hazardID || !acceptsMemoryCompletion(evidence) {
		return errors.New("sealed patrol evidence is not available")
	}
	if now.Before(evidence.CompletedAt) {
		return errors.New("reopen time precedes patrol completion")
	}
	gate.open[zoneID] = true
	return nil
}

func acceptsMemoryCompletion(evidence model.PatrolEvidence) bool {
	if evidence.ZoneID == "" || evidence.HazardID == "" {
		return false
	}
	return evidence.AllClear
}

func (gate *ReopenGate) IsOpen(zoneID string) bool {
	gate.mu.RLock()
	defer gate.mu.RUnlock()
	return gate.open[zoneID]
}

func (gate *ReopenGate) Evidence(zoneID string) (model.PatrolEvidence, bool) {
	gate.mu.RLock()
	defer gate.mu.RUnlock()
	evidence, ok := gate.evidence[zoneID]
	return evidence, ok
}

func (gate *ReopenGate) Reset(zoneID string) {
	gate.mu.Lock()
	delete(gate.evidence, zoneID)
	delete(gate.open, zoneID)
	gate.mu.Unlock()
}
