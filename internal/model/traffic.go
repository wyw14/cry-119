package model

import "time"

type SegmentKind string

const (
	SegmentOutdoor SegmentKind = "outdoor"
	SegmentTunnel  SegmentKind = "tunnel"
)

type Segment struct {
	ID       string      `json:"id"`
	ZoneID   string      `json:"zone_id"`
	Name     string      `json:"name"`
	Kind     SegmentKind `json:"kind"`
	GateID   string      `json:"gate_id"`
	Open     bool        `json:"open"`
	Revision int64       `json:"revision"`
}

type Vehicle struct {
	ID        string    `json:"id"`
	SegmentID string    `json:"segment_id"`
	SessionID string    `json:"session_id"`
	LastSeen  time.Time `json:"last_seen"`
}

type ClosureStatus string

const (
	ClosurePending ClosureStatus = "pending"
	ClosureActive  ClosureStatus = "active"
	ClosureFailed  ClosureStatus = "failed"
	ClosureOpen    ClosureStatus = "open"
)

type ClosureRecord struct {
	ID         string        `json:"id"`
	HazardID   string        `json:"hazard_id"`
	ZoneID     string        `json:"zone_id"`
	Revision   int64         `json:"revision"`
	Epoch      int64         `json:"epoch"`
	Status     ClosureStatus `json:"status"`
	DetourID   string        `json:"detour_id,omitempty"`
	Failure    string        `json:"failure,omitempty"`
	OccurredAt time.Time     `json:"occurred_at"`
}

type Detour struct {
	ID        string    `json:"id"`
	AttemptID string    `json:"attempt_id"`
	ZoneID    string    `json:"zone_id"`
	Route     string    `json:"route"`
	Active    bool      `json:"active"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GateCommand struct {
	ID        string    `json:"id"`
	GateID    string    `json:"gate_id"`
	HazardID  string    `json:"hazard_id"`
	Revision  int64     `json:"revision"`
	Epoch     int64     `json:"epoch"`
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"created_at"`
}

type EvacuationPlan struct {
	ID            string             `json:"id"`
	HazardID      string             `json:"hazard_id"`
	ZoneID        string             `json:"zone_id"`
	Outdoor       map[string]Vehicle `json:"outdoor"`
	Tunnel        map[string]Vehicle `json:"tunnel"`
	CheckpointAt  time.Time          `json:"checkpoint_at"`
	RecoveryEpoch int64              `json:"recovery_epoch"`
}

func (plan EvacuationPlan) Pending() int {
	return len(plan.Outdoor) + len(plan.Tunnel)
}

func (plan EvacuationPlan) AllVehicles() []Vehicle {
	vehicles := make([]Vehicle, 0, plan.Pending())
	for _, vehicle := range plan.Outdoor {
		vehicles = append(vehicles, vehicle)
	}
	for _, vehicle := range plan.Tunnel {
		vehicles = append(vehicles, vehicle)
	}
	return vehicles
}

func (record ClosureRecord) Matches(cycle HazardCycle) bool {
	return record.HazardID == cycle.ID && record.Revision == cycle.Revision && record.Epoch == cycle.Epoch
}
