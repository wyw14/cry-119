package sensor

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-119/internal/model"
)

type EventDetector struct {
	mu         sync.Mutex
	active     map[string]model.AvalancheEvent
	threshold  float64
	clearCount map[string]int
}

func NewEventDetector(threshold float64) *EventDetector {
	return &EventDetector{active: make(map[string]model.AvalancheEvent), threshold: threshold, clearCount: make(map[string]int)}
}

func (detector *EventDetector) Observe(hazardID string, detection Detection) (model.AvalancheEvent, error) {
	detector.mu.Lock()
	defer detector.mu.Unlock()
	if hazardID == "" || detection.ZoneID == "" || detection.At.IsZero() {
		return model.AvalancheEvent{}, errors.New("event observation identity is incomplete")
	}
	event := detector.active[detection.ZoneID]
	if detection.Motion && detection.Confidence >= detector.threshold {
		event = model.AvalancheEvent{ZoneID: detection.ZoneID, HazardID: hazardID, Active: true, Confidence: detection.Confidence, UpdatedAt: detection.At.UTC()}
		detector.active[detection.ZoneID] = event
		detector.clearCount[detection.ZoneID] = 0
		return event, nil
	}
	if event.Active {
		detector.clearCount[detection.ZoneID]++
		if detector.clearCount[detection.ZoneID] < 3 {
			event.UpdatedAt = detection.At.UTC()
			return event, nil
		}
		event.Active = false
		event.Confidence = detection.Confidence
		event.UpdatedAt = detection.At.UTC()
		detector.active[detection.ZoneID] = event
	}
	return event, nil
}

func (detector *EventDetector) Preserve(zoneID string, at time.Time) model.AvalancheEvent {
	detector.mu.Lock()
	defer detector.mu.Unlock()
	event := detector.active[zoneID]
	if event.Active {
		event.UpdatedAt = at.UTC()
		detector.active[zoneID] = event
	}
	return event
}

func (detector *EventDetector) Current(zoneID string) (model.AvalancheEvent, bool) {
	detector.mu.Lock()
	defer detector.mu.Unlock()
	event, ok := detector.active[zoneID]
	return event, ok
}
