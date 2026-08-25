package sensor

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-119/internal/model"
)

type CalibrationRegistry struct {
	mu        sync.RWMutex
	values    map[string]model.Calibration
	listeners []func(model.Calibration)
}

func NewCalibrationRegistry() *CalibrationRegistry {
	return &CalibrationRegistry{values: make(map[string]model.Calibration)}
}

func (registry *CalibrationRegistry) Put(calibration model.Calibration) error {
	registry.mu.Lock()
	if calibration.SensorID == "" || calibration.ZoneID == "" || calibration.Revision < 1 {
		registry.mu.Unlock()
		return errors.New("calibration identity and revision are required")
	}
	if calibration.Scale <= 0 {
		registry.mu.Unlock()
		return errors.New("calibration scale must be positive")
	}
	existing, ok := registry.values[calibration.SensorID]
	if ok && calibration.Revision <= existing.Revision {
		registry.mu.Unlock()
		return errors.New("calibration revision must increase")
	}
	calibration.Applied = calibration.Applied.UTC()
	registry.values[calibration.SensorID] = calibration
	listeners := append([]func(model.Calibration){}, registry.listeners...)
	registry.mu.Unlock()
	for _, listener := range listeners {
		listener(calibration)
	}
	return nil
}

func (registry *CalibrationRegistry) Current(sensorID string) (model.Calibration, bool) {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	calibration, ok := registry.values[sensorID]
	return calibration, ok
}

func (registry *CalibrationRegistry) Subscribe(listener func(model.Calibration)) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if listener != nil {
		registry.listeners = append(registry.listeners, listener)
	}
}

func (registry *CalibrationRegistry) List() []model.Calibration {
	registry.mu.RLock()
	defer registry.mu.RUnlock()
	values := make([]model.Calibration, 0, len(registry.values))
	for _, calibration := range registry.values {
		values = append(values, calibration)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].SensorID < values[j].SensorID })
	return values
}

func DefaultCalibration(sensorID, zoneID string, now time.Time) model.Calibration {
	return model.Calibration{SensorID: sensorID, ZoneID: zoneID, Revision: 1, Scale: 1, Applied: now.UTC()}
}
