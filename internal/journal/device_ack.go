package journal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/wyw14/cry-119/internal/model"
)

type AckStore struct {
	path string
	mu   sync.RWMutex
	acks map[string]model.DeviceAck
}

func NewAckStore(root string) (*AckStore, error) {
	path := filepath.Join(root, "snapshots", "device-acks.json")
	store := &AckStore{path: path, acks: make(map[string]model.DeviceAck)}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, err
	}
	var values []model.DeviceAck
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, err
	}
	for _, ack := range values {
		store.acks[ack.CommandID] = ack
	}
	return store, nil
}

func (store *AckStore) Record(ack model.DeviceAck) error {
	store.mu.Lock()
	defer store.mu.Unlock()
	if ack.CommandID == "" || ack.DeviceID == "" {
		return errors.New("device acknowledgement identity is incomplete")
	}
	if existing, ok := store.acks[ack.CommandID]; ok && existing.Accepted && !ack.Accepted {
		return errors.New("accepted command cannot be downgraded")
	}
	store.acks[ack.CommandID] = ack
	return store.persistLocked()
}

func (store *AckStore) Lookup(commandID string) (model.DeviceAck, bool) {
	store.mu.RLock()
	defer store.mu.RUnlock()
	ack, ok := store.acks[commandID]
	return ack, ok
}

func (store *AckStore) Accepted(commandID string) bool {
	ack, ok := store.Lookup(commandID)
	return ok && ack.Accepted
}

func (store *AckStore) List() []model.DeviceAck {
	store.mu.RLock()
	defer store.mu.RUnlock()
	values := make([]model.DeviceAck, 0, len(store.acks))
	for _, ack := range store.acks {
		values = append(values, ack)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].At.Before(values[j].At) })
	return values
}

func (store *AckStore) persistLocked() error {
	values := make([]model.DeviceAck, 0, len(store.acks))
	for _, ack := range store.acks {
		values = append(values, ack)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].CommandID < values[j].CommandID })
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(store.path), 0o755); err != nil {
		return err
	}
	temporary := store.path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, store.path)
}
