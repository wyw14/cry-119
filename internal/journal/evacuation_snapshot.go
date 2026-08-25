package journal

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/model"
)

type EvacuationSnapshot struct {
	PlanID       string                   `json:"plan_id"`
	HazardID     string                   `json:"hazard_id"`
	ZoneID       string                   `json:"zone_id"`
	Outdoor      map[string]model.Vehicle `json:"outdoor"`
	Tunnel       map[string]model.Vehicle `json:"tunnel"`
	CheckpointAt time.Time                `json:"checkpoint_at"`
	Digest       string                   `json:"digest"`
}

func BuildEvacuationSnapshot(plan model.EvacuationPlan) (EvacuationSnapshot, error) {
	if plan.ID == "" || plan.HazardID == "" || plan.ZoneID == "" {
		return EvacuationSnapshot{}, errors.New("evacuation plan identity is incomplete")
	}
	snapshot := EvacuationSnapshot{
		PlanID:       plan.ID,
		HazardID:     plan.HazardID,
		ZoneID:       plan.ZoneID,
		Outdoor:      cloneVehicles(plan.Outdoor),
		Tunnel:       cloneVehicles(plan.Tunnel),
		CheckpointAt: plan.CheckpointAt.UTC(),
	}
	snapshot.Digest = snapshotDigest(snapshot)
	return snapshot, nil
}

func (store *Store) SaveEvacuation(snapshot EvacuationSnapshot) error {
	if snapshot.Digest == "" || snapshot.Digest != snapshotDigest(snapshot) {
		return errors.New("evacuation snapshot digest is invalid")
	}
	return store.SaveJSON("evacuation-"+snapshot.ZoneID, snapshot)
}

func (store *Store) LoadEvacuation(zoneID string) (EvacuationSnapshot, error) {
	var snapshot EvacuationSnapshot
	if err := store.LoadJSON("evacuation-"+zoneID, &snapshot); err != nil {
		return EvacuationSnapshot{}, err
	}
	if snapshot.Digest != snapshotDigest(snapshot) {
		return EvacuationSnapshot{}, errors.New("evacuation snapshot failed integrity check")
	}
	return snapshot, nil
}

func (snapshot EvacuationSnapshot) Restore() model.EvacuationPlan {
	return model.EvacuationPlan{
		ID:            snapshot.PlanID,
		HazardID:      snapshot.HazardID,
		ZoneID:        snapshot.ZoneID,
		Outdoor:       cloneVehicles(snapshot.Outdoor),
		Tunnel:        cloneVehicles(snapshot.Tunnel),
		CheckpointAt:  snapshot.CheckpointAt,
		RecoveryEpoch: 1,
	}
}

func cloneVehicles(source map[string]model.Vehicle) map[string]model.Vehicle {
	result := make(map[string]model.Vehicle, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func snapshotDigest(snapshot EvacuationSnapshot) string {
	copy := snapshot
	copy.Digest = ""
	data, _ := json.Marshal(copy)
	return uuid.NewSHA1(uuid.NameSpaceOID, data).String()
}

func (snapshot EvacuationSnapshot) Validate() error {
	if snapshot.PlanID == "" || snapshot.HazardID == "" || snapshot.ZoneID == "" {
		return errors.New("evacuation snapshot identity is incomplete")
	}
	if snapshot.Digest != snapshotDigest(snapshot) {
		return fmt.Errorf("evacuation snapshot %s digest mismatch", snapshot.PlanID)
	}
	return nil
}
