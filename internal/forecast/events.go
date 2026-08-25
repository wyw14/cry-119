package forecast

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/sensor"
)

type EventMonitor struct {
	detector *sensor.EventDetector
	mu       sync.Mutex
	states   map[string]model.AvalancheEvent
}

func NewEventMonitor(detector *sensor.EventDetector) *EventMonitor {
	return &EventMonitor{detector: detector, states: make(map[string]model.AvalancheEvent)}
}

func (monitor *EventMonitor) Apply(hazardID string, detection sensor.Detection, readErr error) (model.AvalancheEvent, error) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	if readErr != nil {
		current := monitor.states[detection.ZoneID]
		if detection.ZoneID == "" {
			return model.AvalancheEvent{}, readErr
		}
		if current.Active {
			preserved := monitor.detector.Preserve(detection.ZoneID, time.Now())
			monitor.states[detection.ZoneID] = preserved
			return preserved, readErr
		}
		return current, readErr
	}
	if detection.ZoneID == "" {
		return model.AvalancheEvent{}, errors.New("detection zone is required")
	}
	event, err := monitor.detector.Observe(hazardID, detection)
	if err != nil {
		return model.AvalancheEvent{}, err
	}
	monitor.states[detection.ZoneID] = event
	return event, nil
}

func (monitor *EventMonitor) Current(zoneID string) (model.AvalancheEvent, bool) {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	event, ok := monitor.states[zoneID]
	return event, ok
}

func (monitor *EventMonitor) BlocksPatrol(zoneID string) bool {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	return monitor.states[zoneID].Active
}

func (monitor *EventMonitor) Zones() []string {
	monitor.mu.Lock()
	defer monitor.mu.Unlock()
	zones := make([]string, 0, len(monitor.states))
	for zoneID := range monitor.states {
		zones = append(zones, zoneID)
	}
	return zones
}
