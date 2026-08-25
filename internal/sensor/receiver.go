package sensor

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/model"
)

type Sample struct {
	SensorID string
	ZoneID   string
	Depth    float64
	WindLoad float64
	Motion   bool
	At       time.Time
}

type Receiver struct {
	calibrations *CalibrationRegistry
	mu           sync.Mutex
	sequences    map[string]int64
	latest       map[string]model.Observation
}

func NewReceiver(calibrations *CalibrationRegistry) *Receiver {
	return &Receiver{calibrations: calibrations, sequences: make(map[string]int64), latest: make(map[string]model.Observation)}
}

func (receiver *Receiver) Accept(sample Sample) (model.Observation, int64, error) {
	if sample.SensorID == "" || sample.ZoneID == "" || sample.At.IsZero() {
		return model.Observation{}, 0, errors.New("sample identity and timestamp are required")
	}
	calibration, ok := receiver.calibrations.Current(sample.SensorID)
	if !ok || calibration.ZoneID != sample.ZoneID {
		return model.Observation{}, 0, errors.New("sensor has no applicable calibration")
	}
	observation := model.Observation{
		ID:                  uuid.NewString(),
		SensorID:            sample.SensorID,
		ZoneID:              sample.ZoneID,
		CalibrationRevision: calibration.Revision,
		RawDepth:            sample.Depth,
		Depth:               calibration.Convert(sample.Depth),
		WindLoad:            sample.WindLoad,
		Motion:              sample.Motion,
		ObservedAt:          sample.At.UTC(),
	}
	receiver.mu.Lock()
	defer receiver.mu.Unlock()
	if previous, exists := receiver.latest[sample.SensorID]; exists && !observation.ObservedAt.After(previous.ObservedAt) {
		return model.Observation{}, receiver.sequences[sample.SensorID], errors.New("sample timestamp did not advance")
	}
	receiver.sequences[sample.SensorID]++
	receiver.latest[sample.SensorID] = observation
	return observation, receiver.sequences[sample.SensorID], nil
}

func (receiver *Receiver) Latest(sensorID string) (model.Observation, bool) {
	receiver.mu.Lock()
	defer receiver.mu.Unlock()
	observation, ok := receiver.latest[sensorID]
	return observation, ok
}

func (receiver *Receiver) Sequence(sensorID string) int64 {
	receiver.mu.Lock()
	defer receiver.mu.Unlock()
	return receiver.sequences[sensorID]
}
