package alert

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/model"
)

type MemorySink struct {
	mu     sync.RWMutex
	values []model.Alert
}

func NewMemorySink() *MemorySink {
	return &MemorySink{}
}

func (sink *MemorySink) Publish(value model.Alert) error {
	sink.mu.Lock()
	defer sink.mu.Unlock()
	sink.values = append(sink.values, value)
	return nil
}

func (sink *MemorySink) Values() []model.Alert {
	sink.mu.RLock()
	defer sink.mu.RUnlock()
	return append([]model.Alert(nil), sink.values...)
}

func NewAlert(zoneID, hazardID, kind, message string, severity model.RiskLevel, now time.Time) model.Alert {
	return model.Alert{ID: uuid.NewString(), ZoneID: zoneID, HazardID: hazardID, Kind: kind, Severity: severity, Message: message, CreatedAt: now.UTC()}
}

func Filter(values []model.Alert, zoneID string, after time.Time) []model.Alert {
	result := make([]model.Alert, 0)
	for _, value := range values {
		if value.ZoneID == zoneID && value.CreatedAt.After(after) {
			result = append(result, value)
		}
	}
	return result
}
