package sensor_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-119/internal/forecast"
	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/sensor"
)

func TestSnowDepthDecoderPreservesUnsignedRange(t *testing.T) {
	frame, err := sensor.DecodeDepth("depth-north", []byte{0xFF, 0x20, 100})
	if err != nil {
		t.Fatal(err)
	}
	if frame.Raw != 0xFF20 || frame.DepthCM != 6531.2 {
		t.Fatalf("decoded frame = raw:%#x depth:%.1f", frame.Raw, frame.DepthCM)
	}
	window := forecast.NewWindow(4)
	observation := model.Observation{
		ID: "high-snow", SensorID: "depth-north", ZoneID: "north", CalibrationRevision: 9,
		RawDepth: float64(frame.Raw), Depth: frame.DepthCM, WindLoad: 90, ObservedAt: time.Now().UTC(),
	}
	state, err := window.Apply(observation)
	if err != nil {
		t.Fatal(err)
	}
	if state.Load <= 0 || state.Risk != model.RiskRed {
		t.Fatalf("unsigned high sample produced load/risk %.2f/%s", state.Load, state.Risk)
	}
}
