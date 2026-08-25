package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/wyw14/cry-119/internal/model"
)

type Store struct {
	root    string
	mu      sync.Mutex
	cursors map[string]int64
}

func NewStore(root string) (*Store, error) {
	if root == "" {
		return nil, errors.New("journal root is required")
	}
	if err := os.MkdirAll(filepath.Join(root, "events"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "snapshots"), 0o755); err != nil {
		return nil, err
	}
	return &Store{root: root, cursors: make(map[string]int64)}, nil
}

func (store *Store) Root() string {
	return store.root
}

func (store *Store) Append(event model.Event) (int64, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if event.ZoneID == "" || event.ID == "" || event.Kind == "" {
		return 0, errors.New("event identity is incomplete")
	}
	path := filepath.Join(store.root, "events", event.ZoneID+".jsonl")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, err
	}
	encoder := json.NewEncoder(file)
	if err := encoder.Encode(event); err != nil {
		file.Close()
		return 0, err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return 0, err
	}
	if err := file.Close(); err != nil {
		return 0, err
	}
	store.cursors[event.ZoneID]++
	return store.cursors[event.ZoneID], nil
}

func (store *Store) ReadZone(zoneID string, after int64) ([]model.Event, int64, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	path := filepath.Join(store.root, "events", zoneID+".jsonl")
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	events := make([]model.Event, 0)
	scanner := bufio.NewScanner(file)
	var cursor int64
	for scanner.Scan() {
		cursor++
		if cursor <= after {
			continue
		}
		var event model.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, cursor, fmt.Errorf("decode event %d: %w", cursor, err)
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, cursor, err
	}
	store.cursors[zoneID] = cursor
	return events, cursor, nil
}

func (store *Store) Zones() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(store.root, "events"))
	if err != nil {
		return nil, err
	}
	zones := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".jsonl" {
			continue
		}
		zones = append(zones, entry.Name()[:len(entry.Name())-len(".jsonl")])
	}
	sort.Strings(zones)
	return zones, nil
}

func (store *Store) Cursor(zoneID string) int64 {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.cursors[zoneID]
}
