package journal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type WarningSnapshot struct {
	ZoneID   string        `json:"zone_id"`
	HazardID string        `json:"hazard_id"`
	Active   bool          `json:"active"`
	Duration time.Duration `json:"duration"`
	Deadline time.Time     `json:"deadline"`
	SavedAt  time.Time     `json:"saved_at"`
	Revision int64         `json:"revision"`
}

func (store *Store) SaveWarning(snapshot WarningSnapshot) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if snapshot.ZoneID == "" || snapshot.HazardID == "" {
		return errors.New("warning snapshot identity is incomplete")
	}
	if snapshot.Active && snapshot.Deadline.IsZero() {
		return errors.New("active warning needs an absolute deadline")
	}
	snapshot.SavedAt = snapshot.SavedAt.UTC()
	snapshot.Deadline = snapshot.Deadline.UTC()
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	return store.writeAtomic(filepath.Join("snapshots", "warning-"+snapshot.ZoneID+".json"), data)
}

func (store *Store) LoadWarning(zoneID string) (WarningSnapshot, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	data, err := os.ReadFile(filepath.Join(store.root, "snapshots", "warning-"+zoneID+".json"))
	if err != nil {
		return WarningSnapshot{}, err
	}
	var snapshot WarningSnapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return WarningSnapshot{}, err
	}
	if snapshot.Active && snapshot.Deadline.IsZero() {
		return WarningSnapshot{}, errors.New("stored warning has no deadline")
	}
	return snapshot, nil
}

func (store *Store) SaveJSON(name string, value any) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return store.writeAtomic(filepath.Join("snapshots", name+".json"), data)
}

func (store *Store) LoadJSON(name string, value any) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	data, err := os.ReadFile(filepath.Join(store.root, "snapshots", name+".json"))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func (store *Store) writeAtomic(relative string, data []byte) error {
	path := filepath.Join(store.root, relative)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o644); err != nil {
		return err
	}
	file, err := os.OpenFile(temporary, os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}
