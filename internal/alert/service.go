package alert

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/journal"
	"github.com/wyw14/cry-119/internal/model"
)

type Sink interface {
	Publish(model.Alert) error
}

type Service struct {
	sink    Sink
	journal *journal.Store
	mu      sync.RWMutex
	latest  map[string]model.Alert
}

func NewService(sink Sink, store *journal.Store) *Service {
	return &Service{sink: sink, journal: store, latest: make(map[string]model.Alert)}
}

func (service *Service) Emit(value model.Alert) error {
	if value.ID == "" || value.ZoneID == "" || value.Kind == "" {
		return errors.New("alert identity is incomplete")
	}
	if err := service.sink.Publish(value); err != nil {
		return err
	}
	_, err := service.journal.Append(model.Event{
		ID: uuid.NewString(), ZoneID: value.ZoneID, HazardID: value.HazardID, Kind: "alert-" + value.Kind,
		Payload: map[string]any{"severity": value.Severity, "message": value.Message}, CreatedAt: value.CreatedAt,
	})
	if err != nil {
		return err
	}
	service.mu.Lock()
	service.latest[value.ZoneID] = value
	service.mu.Unlock()
	return nil
}

func (service *Service) Latest(zoneID string) (model.Alert, bool) {
	service.mu.RLock()
	defer service.mu.RUnlock()
	value, ok := service.latest[zoneID]
	return value, ok
}

func (service *Service) ClosureFailed(cycle model.HazardCycle, reason string, now time.Time) error {
	value := NewAlert(cycle.ZoneID, cycle.ID, "closure-failed", reason, model.RiskRed, now)
	value.Metadata = map[string]any{"revision": cycle.Revision, "epoch": cycle.Epoch}
	return service.Emit(value)
}

func (service *Service) Reopened(cycle model.HazardCycle, now time.Time) error {
	value := NewAlert(cycle.ZoneID, cycle.ID, "road-reopened", "road reopened after sealed patrol evidence", model.RiskNormal, now)
	return service.Emit(value)
}
