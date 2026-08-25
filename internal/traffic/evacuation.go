package traffic

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/model"
)

type Occupancy struct {
	mu       sync.RWMutex
	segments map[string]model.Segment
	vehicles map[string]model.Vehicle
}

func NewOccupancy(segments []model.Segment) *Occupancy {
	occupancy := &Occupancy{segments: make(map[string]model.Segment), vehicles: make(map[string]model.Vehicle)}
	for _, segment := range segments {
		occupancy.segments[segment.ID] = segment
	}
	return occupancy
}

func (occupancy *Occupancy) Enter(vehicle model.Vehicle) error {
	occupancy.mu.Lock()
	defer occupancy.mu.Unlock()
	if vehicle.ID == "" || vehicle.SessionID == "" || vehicle.LastSeen.IsZero() {
		return errors.New("vehicle identity and heartbeat are required")
	}
	if _, ok := occupancy.segments[vehicle.SegmentID]; !ok {
		return errors.New("vehicle segment is not registered")
	}
	occupancy.vehicles[vehicle.ID] = vehicle
	return nil
}

func (occupancy *Occupancy) Vehicles(zoneID string) []model.Vehicle {
	occupancy.mu.RLock()
	defer occupancy.mu.RUnlock()
	values := make([]model.Vehicle, 0)
	for _, vehicle := range occupancy.vehicles {
		segment := occupancy.segments[vehicle.SegmentID]
		if segment.ZoneID == zoneID {
			values = append(values, vehicle)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}

func (occupancy *Occupancy) Plan(hazardID, zoneID string, now time.Time) (model.EvacuationPlan, error) {
	if hazardID == "" || zoneID == "" {
		return model.EvacuationPlan{}, errors.New("evacuation hazard and zone are required")
	}
	plan := model.EvacuationPlan{ID: uuid.NewString(), HazardID: hazardID, ZoneID: zoneID, Outdoor: make(map[string]model.Vehicle), Tunnel: make(map[string]model.Vehicle), CheckpointAt: now.UTC()}
	for _, vehicle := range occupancy.Vehicles(zoneID) {
		segment := occupancy.segments[vehicle.SegmentID]
		if segment.Kind == model.SegmentTunnel {
			plan.Tunnel[vehicle.ID] = vehicle
		} else {
			plan.Outdoor[vehicle.ID] = vehicle
		}
	}
	return plan, nil
}

func NewVehicle(segmentID string, now time.Time) model.Vehicle {
	return model.Vehicle{ID: uuid.NewString(), SegmentID: segmentID, SessionID: uuid.NewString(), LastSeen: now.UTC()}
}
