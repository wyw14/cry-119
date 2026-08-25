package model

import "time"

type Calibration struct {
	SensorID string    `json:"sensor_id"`
	ZoneID   string    `json:"zone_id"`
	Revision int64     `json:"revision"`
	Scale    float64   `json:"scale"`
	Offset   float64   `json:"offset"`
	Applied  time.Time `json:"applied"`
}

func (cal Calibration) Convert(raw float64) float64 {
	return raw*cal.Scale + cal.Offset
}

type Observation struct {
	ID                  string    `json:"id"`
	SensorID            string    `json:"sensor_id"`
	ZoneID              string    `json:"zone_id"`
	CalibrationRevision int64     `json:"calibration_revision"`
	RawDepth            float64   `json:"raw_depth"`
	Depth               float64   `json:"depth"`
	WindLoad            float64   `json:"wind_load"`
	Motion              bool      `json:"motion"`
	ObservedAt          time.Time `json:"observed_at"`
}

type AvalancheEvent struct {
	ZoneID     string    `json:"zone_id"`
	HazardID   string    `json:"hazard_id"`
	Active     bool      `json:"active"`
	Confidence float64   `json:"confidence"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type PatrolEvidence struct {
	ID          string    `json:"id"`
	HazardID    string    `json:"hazard_id"`
	ZoneID      string    `json:"zone_id"`
	TeamID      string    `json:"team_id"`
	Revision    int64     `json:"revision"`
	AllClear    bool      `json:"all_clear"`
	DebrisScan  string    `json:"debris_scan"`
	Sealed      bool      `json:"sealed"`
	CompletedAt time.Time `json:"completed_at"`
}

type ReleaseTask struct {
	ID        string    `json:"id"`
	HazardID  string    `json:"hazard_id"`
	ZoneID    string    `json:"zone_id"`
	ChargeID  string    `json:"charge_id"`
	CommandID string    `json:"command_id"`
	Status    string    `json:"status"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DeviceAck struct {
	CommandID string    `json:"command_id"`
	DeviceID  string    `json:"device_id"`
	Accepted  bool      `json:"accepted"`
	Message   string    `json:"message"`
	At        time.Time `json:"at"`
}

type OwnerKind string

const (
	OwnerHazard OwnerKind = "hazard"
	OwnerRescue OwnerKind = "rescue"
	OwnerPatrol OwnerKind = "patrol"
)

type OwnerClaim struct {
	Kind      OwnerKind `json:"kind"`
	OwnerID   string    `json:"owner_id"`
	HazardID  string    `json:"hazard_id"`
	ZoneID    string    `json:"zone_id"`
	CreatedAt time.Time `json:"created_at"`
}

type Alert struct {
	ID        string         `json:"id"`
	ZoneID    string         `json:"zone_id"`
	HazardID  string         `json:"hazard_id"`
	Kind      string         `json:"kind"`
	Severity  RiskLevel      `json:"severity"`
	Message   string         `json:"message"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

type Event struct {
	ID        string         `json:"id"`
	ZoneID    string         `json:"zone_id"`
	HazardID  string         `json:"hazard_id,omitempty"`
	Kind      string         `json:"kind"`
	Payload   map[string]any `json:"payload"`
	CreatedAt time.Time      `json:"created_at"`
}
