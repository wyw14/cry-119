package sensor

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Detection struct {
	ZoneID     string
	Motion     bool
	Velocity   float64
	Confidence float64
	At         time.Time
}

type Radar interface {
	Read(context.Context, string) (Detection, error)
}

type RadarService struct {
	device Radar
	mu     sync.RWMutex
	latest map[string]Detection
	errors map[string]error
}

func NewRadarService(device Radar) *RadarService {
	return &RadarService{device: device, latest: make(map[string]Detection), errors: make(map[string]error)}
}

func (service *RadarService) Poll(ctx context.Context, zoneID string) (Detection, error) {
	if zoneID == "" {
		return Detection{}, errors.New("zone is required")
	}
	detection, err := service.device.Read(ctx, zoneID)
	service.mu.Lock()
	defer service.mu.Unlock()
	if err != nil {
		service.errors[zoneID] = err
		return Detection{}, err
	}
	if detection.ZoneID != zoneID || detection.At.IsZero() {
		return Detection{}, errors.New("radar returned an invalid detection")
	}
	delete(service.errors, zoneID)
	service.latest[zoneID] = detection
	return detection, nil
}

func (service *RadarService) Latest(zoneID string) (Detection, bool) {
	service.mu.RLock()
	defer service.mu.RUnlock()
	detection, ok := service.latest[zoneID]
	return detection, ok
}

func (service *RadarService) LastError(zoneID string) error {
	service.mu.RLock()
	defer service.mu.RUnlock()
	return service.errors[zoneID]
}

type MemoryRadar struct {
	mu         sync.Mutex
	detections map[string]Detection
}

func NewMemoryRadar() *MemoryRadar {
	return &MemoryRadar{detections: make(map[string]Detection)}
}

func (radar *MemoryRadar) Set(detection Detection) {
	radar.mu.Lock()
	defer radar.mu.Unlock()
	radar.detections[detection.ZoneID] = detection
}

func (radar *MemoryRadar) Read(ctx context.Context, zoneID string) (Detection, error) {
	select {
	case <-ctx.Done():
		return Detection{}, ctx.Err()
	default:
	}
	radar.mu.Lock()
	defer radar.mu.Unlock()
	detection, ok := radar.detections[zoneID]
	if !ok {
		return Detection{}, errors.New("radar has no sample")
	}
	return detection, nil
}
