package forecast_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-119/internal/forecast"
	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/sensor"
)

func TestSensorCalibrationChangeRebuildsHazardWindow(t *testing.T) {
	now := time.Date(2026, 2, 3, 7, 0, 0, 0, time.UTC)
	registry := sensor.NewCalibrationRegistry()
	window := forecast.NewWindow(6)
	registry.Subscribe(window.Invalidate)
	oldCalibration := model.Calibration{SensorID: "radar-north", ZoneID: "north", Revision: 14, Scale: 1, Applied: now}
	if err := registry.Put(oldCalibration); err != nil {
		t.Fatal(err)
	}
	oldObservation := model.Observation{ID: "old", SensorID: "radar-north", ZoneID: "north", CalibrationRevision: 14, RawDepth: 30, Depth: oldCalibration.Convert(30), WindLoad: 20, ObservedAt: now}
	if _, err := window.Apply(oldObservation); err != nil {
		t.Fatal(err)
	}
	current := model.Calibration{SensorID: "radar-north", ZoneID: "north", Revision: 15, Scale: 2.5, Applied: now.Add(time.Minute)}
	if err := registry.Put(current); err != nil {
		t.Fatal(err)
	}
	newObservation := model.Observation{ID: "new", SensorID: "radar-north", ZoneID: "north", CalibrationRevision: 15, RawDepth: 42, Depth: current.Convert(42), WindLoad: 30, ObservedAt: now.Add(2 * time.Minute)}
	state, err := window.Apply(newObservation)
	if err != nil {
		t.Fatal(err)
	}
	if state.CalibrationRevision != 15 {
		t.Fatalf("calibration revision = %d, want 15", state.CalibrationRevision)
	}
	if len(state.Samples) != 1 || state.Samples[0].ID != "new" {
		t.Fatalf("window kept maintenance-era samples: %+v", state.Samples)
	}
	if state.Load < 80 || state.Risk != model.RiskRed {
		t.Fatalf("load/risk = %.2f/%s, want current high-risk calibration", state.Load, state.Risk)
	}
}
