package permit

import (
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-119/internal/model"
)

type Decision struct {
	ZoneID    string    `json:"zone_id"`
	HazardID  string    `json:"hazard_id"`
	Allowed   bool      `json:"allowed"`
	Reasons   []string  `json:"reasons"`
	Revision  int64     `json:"revision"`
	DecidedAt time.Time `json:"decided_at"`
}

type Evaluator struct {
	mu     sync.RWMutex
	latest map[string]Decision
}

func NewEvaluator() *Evaluator {
	return &Evaluator{latest: make(map[string]Decision)}
}

func (evaluator *Evaluator) Decide(cycle model.HazardCycle, evidence model.PatrolEvidence, observationRevision int64, evacuationPending int, owners []model.OwnerClaim, now time.Time) Decision {
	reasons := make([]string, 0)
	if evidence.HazardID != cycle.ID || evidence.ZoneID != cycle.ZoneID {
		reasons = append(reasons, "patrol-evidence-hazard-mismatch")
	}
	if !evidence.AllClear || !evidence.Sealed {
		reasons = append(reasons, "patrol-evidence-not-sealed-clear")
	}
	if evidence.Revision != observationRevision {
		reasons = append(reasons, "observation-revision-changed")
	}
	if evacuationPending != 0 {
		reasons = append(reasons, "evacuation-still-pending")
	}
	for _, owner := range owners {
		if owner.Kind == model.OwnerRescue {
			reasons = append(reasons, "rescue-owner-active")
		}
	}
	sort.Strings(reasons)
	decision := Decision{ZoneID: cycle.ZoneID, HazardID: cycle.ID, Allowed: len(reasons) == 0, Reasons: reasons, Revision: observationRevision, DecidedAt: now.UTC()}
	evaluator.mu.Lock()
	evaluator.latest[cycle.ZoneID] = decision
	evaluator.mu.Unlock()
	return decision
}

func (evaluator *Evaluator) Latest(zoneID string) (Decision, bool) {
	evaluator.mu.RLock()
	defer evaluator.mu.RUnlock()
	decision, ok := evaluator.latest[zoneID]
	decision.Reasons = append([]string(nil), decision.Reasons...)
	return decision, ok
}

func (decision Decision) BlockingReason() string {
	if len(decision.Reasons) == 0 {
		return ""
	}
	return decision.Reasons[0]
}
