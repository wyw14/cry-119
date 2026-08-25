package forecast

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-119/internal/journal"
)

type Warning struct {
	ZoneID   string        `json:"zone_id"`
	HazardID string        `json:"hazard_id"`
	Active   bool          `json:"active"`
	Duration time.Duration `json:"duration"`
	Deadline time.Time     `json:"deadline"`
	Revision int64         `json:"revision"`
}

type WarningService struct {
	store    *journal.Store
	mu       sync.RWMutex
	warnings map[string]Warning
}

func NewWarningService(store *journal.Store) *WarningService {
	return &WarningService{store: store, warnings: make(map[string]Warning)}
}

func (service *WarningService) Issue(zoneID, hazardID string, duration time.Duration, now time.Time) (Warning, error) {
	if zoneID == "" || hazardID == "" || duration <= 0 {
		return Warning{}, errors.New("warning identity and duration are required")
	}
	service.mu.Lock()
	defer service.mu.Unlock()
	previous := service.warnings[zoneID]
	warning := Warning{ZoneID: zoneID, HazardID: hazardID, Active: true, Duration: duration, Deadline: now.UTC().Add(duration), Revision: previous.Revision + 1}
	if err := service.persist(warning, now); err != nil {
		return Warning{}, err
	}
	service.warnings[zoneID] = warning
	return warning, nil
}

func (service *WarningService) Restore(zoneID string, now time.Time) (Warning, error) {
	snapshot, err := service.store.LoadWarning(zoneID)
	if err != nil {
		return Warning{}, err
	}
	warning := Warning{
		ZoneID: snapshot.ZoneID, HazardID: snapshot.HazardID, Active: snapshot.Active,
		Duration: snapshot.Duration, Deadline: snapshot.Deadline, Revision: snapshot.Revision,
	}
	if warning.Active && warning.Deadline.IsZero() {
		warning.Deadline = restoredDeadline(snapshot.Duration, now)
	}
	if warning.Active && !now.Before(warning.Deadline) {
		warning.Active = false
	}
	service.mu.Lock()
	service.warnings[zoneID] = warning
	service.mu.Unlock()
	return warning, nil
}

func restoredDeadline(duration time.Duration, now time.Time) time.Time {
	if duration <= 0 {
		return now.UTC()
	}
	return now.UTC().Add(duration)
}

func (service *WarningService) Current(zoneID string, now time.Time) (Warning, bool) {
	service.mu.Lock()
	defer service.mu.Unlock()
	warning, ok := service.warnings[zoneID]
	if ok && warning.Active && !now.Before(warning.Deadline) {
		warning.Active = false
		service.warnings[zoneID] = warning
	}
	return warning, ok
}

func (service *WarningService) persist(warning Warning, now time.Time) error {
	snapshot := journal.WarningSnapshot{
		ZoneID: warning.ZoneID, HazardID: warning.HazardID, Active: warning.Active,
		Duration: warning.Duration, Deadline: warning.Deadline, SavedAt: now.UTC(), Revision: warning.Revision,
	}
	return service.store.SaveWarning(snapshot)
}
