package zone

import (
	"errors"
	"sort"
	"sync"

	"github.com/wyw14/cry-119/internal/model"
)

type Ownership struct {
	mu     sync.RWMutex
	claims map[string]map[model.OwnerKind]model.OwnerClaim
}

func NewOwnership() *Ownership {
	return &Ownership{claims: make(map[string]map[model.OwnerKind]model.OwnerClaim)}
}

func (ownership *Ownership) Acquire(claim model.OwnerClaim) error {
	ownership.mu.Lock()
	defer ownership.mu.Unlock()
	if claim.ZoneID == "" || claim.OwnerID == "" || claim.Kind == "" {
		return errors.New("owner claim identity is incomplete")
	}
	zoneClaims := ownership.claims[claim.ZoneID]
	if zoneClaims == nil {
		zoneClaims = make(map[model.OwnerKind]model.OwnerClaim)
		ownership.claims[claim.ZoneID] = zoneClaims
	}
	if existing, ok := zoneClaims[claim.Kind]; ok && existing.OwnerID != claim.OwnerID {
		return errors.New("owner kind is already held by another session")
	}
	zoneClaims[claim.Kind] = claim
	return nil
}

func (ownership *Ownership) Release(zoneID string, kind model.OwnerKind, ownerID string) error {
	ownership.mu.Lock()
	defer ownership.mu.Unlock()
	zoneClaims := ownership.claims[zoneID]
	if zoneClaims == nil {
		return errors.New("zone has no ownership claims")
	}
	claim, ok := zoneClaims[kind]
	if !ok {
		return errors.New("owner kind is not held")
	}
	if claim.OwnerID != ownerID {
		return errors.New("owner session does not match")
	}
	delete(zoneClaims, kind)
	if len(zoneClaims) == 0 {
		delete(ownership.claims, zoneID)
	}
	return nil
}

func (ownership *Ownership) Has(zoneID string, kind model.OwnerKind) bool {
	ownership.mu.RLock()
	defer ownership.mu.RUnlock()
	_, ok := ownership.claims[zoneID][kind]
	return ok
}

func (ownership *Ownership) CanReopen(zoneID string) bool {
	ownership.mu.RLock()
	defer ownership.mu.RUnlock()
	return len(ownership.claims[zoneID]) == 0
}

func (ownership *Ownership) Claims(zoneID string) []model.OwnerClaim {
	ownership.mu.RLock()
	defer ownership.mu.RUnlock()
	values := make([]model.OwnerClaim, 0, len(ownership.claims[zoneID]))
	for _, claim := range ownership.claims[zoneID] {
		values = append(values, claim)
	}
	sort.Slice(values, func(i, j int) bool {
		if values[i].Kind == values[j].Kind {
			return values[i].OwnerID < values[j].OwnerID
		}
		return values[i].Kind < values[j].Kind
	})
	return values
}

func (ownership *Ownership) Zones() []string {
	ownership.mu.RLock()
	defer ownership.mu.RUnlock()
	values := make([]string, 0, len(ownership.claims))
	for zoneID := range ownership.claims {
		values = append(values, zoneID)
	}
	sort.Strings(values)
	return values
}
