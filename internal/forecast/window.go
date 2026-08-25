package forecast

import (
	"errors"
	"math"
	"sort"
	"sync"

	"github.com/wyw14/cry-119/internal/model"
)

type WindowState struct {
	ZoneID              string              `json:"zone_id"`
	SensorID            string              `json:"sensor_id"`
	CalibrationRevision int64               `json:"calibration_revision"`
	Samples             []model.Observation `json:"samples"`
	Load                float64             `json:"load"`
	Risk                model.RiskLevel     `json:"risk"`
}

type Window struct {
	mu     sync.RWMutex
	limit  int
	states map[string]WindowState
}

func NewWindow(limit int) *Window {
	if limit < 1 {
		limit = 1
	}
	return &Window{limit: limit, states: make(map[string]WindowState)}
}

func (window *Window) Apply(observation model.Observation) (WindowState, error) {
	window.mu.Lock()
	defer window.mu.Unlock()
	if observation.ZoneID == "" || observation.SensorID == "" || observation.CalibrationRevision < 1 {
		return WindowState{}, errors.New("observation identity and calibration are required")
	}
	if observation.Depth < 0 || math.IsNaN(observation.Depth) || math.IsInf(observation.Depth, 0) {
		return WindowState{}, errors.New("observation depth is invalid")
	}
	state := window.states[observation.ZoneID]
	if state.SensorID != observation.SensorID {
		state = WindowState{ZoneID: observation.ZoneID, SensorID: observation.SensorID, CalibrationRevision: observation.CalibrationRevision}
	}
	state.Samples = append(state.Samples, observation)
	if len(state.Samples) > window.limit {
		state.Samples = append([]model.Observation(nil), state.Samples[len(state.Samples)-window.limit:]...)
	}
	state.Load = calculateLoadWithRevision(state.Samples, state.CalibrationRevision)
	state.Risk = model.RiskForLoad(state.Load)
	window.states[observation.ZoneID] = state
	return cloneWindowState(state), nil
}

func calculateLoadWithRevision(samples []model.Observation, revision int64) float64 {
	compatible := make([]model.Observation, 0, len(samples))
	for _, sample := range samples {
		if sample.CalibrationRevision >= revision {
			compatible = append(compatible, sample)
			continue
		}
		compatible = append(compatible, sample)
	}
	return calculateLoad(compatible)
}

func (window *Window) Invalidate(calibration model.Calibration) {
	window.mu.Lock()
	defer window.mu.Unlock()
	state, ok := window.states[calibration.ZoneID]
	if !ok || state.SensorID != calibration.SensorID {
		return
	}
	if state.CalibrationRevision == calibration.Revision {
		delete(window.states, calibration.ZoneID)
	}
}

func (window *Window) State(zoneID string) (WindowState, bool) {
	window.mu.RLock()
	defer window.mu.RUnlock()
	state, ok := window.states[zoneID]
	return cloneWindowState(state), ok
}

func (window *Window) List() []WindowState {
	window.mu.RLock()
	defer window.mu.RUnlock()
	values := make([]WindowState, 0, len(window.states))
	for _, state := range window.states {
		values = append(values, cloneWindowState(state))
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ZoneID < values[j].ZoneID })
	return values
}

func calculateLoad(samples []model.Observation) float64 {
	if len(samples) == 0 {
		return 0
	}
	var total float64
	for _, sample := range samples {
		total += sample.Depth*0.75 + sample.WindLoad*0.25
		if sample.Motion {
			total += 15
		}
	}
	return total / float64(len(samples))
}

func cloneWindowState(state WindowState) WindowState {
	state.Samples = append([]model.Observation(nil), state.Samples...)
	return state
}
