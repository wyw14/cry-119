package zone

import (
	"errors"
	"sort"
	"sync"

	"github.com/wyw14/cry-119/internal/model"
)

type Catalog struct {
	mu       sync.RWMutex
	zones    map[string]Zone
	segments map[string]model.Segment
}

type Zone struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Revision int64           `json:"revision"`
	Risk     model.RiskLevel `json:"risk"`
	Segments []string        `json:"segments"`
}

func NewCatalog() *Catalog {
	return &Catalog{zones: make(map[string]Zone), segments: make(map[string]model.Segment)}
}

func (catalog *Catalog) Register(zone Zone, segments []model.Segment) error {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	if zone.ID == "" || zone.Name == "" || zone.Revision < 1 {
		return errors.New("zone identity and revision are required")
	}
	if _, exists := catalog.zones[zone.ID]; exists {
		return errors.New("zone is already registered")
	}
	zone.Segments = make([]string, 0, len(segments))
	for _, segment := range segments {
		if segment.ID == "" || segment.ZoneID != zone.ID {
			return errors.New("segment does not belong to zone")
		}
		if _, exists := catalog.segments[segment.ID]; exists {
			return errors.New("segment is already registered")
		}
		catalog.segments[segment.ID] = segment
		zone.Segments = append(zone.Segments, segment.ID)
	}
	catalog.zones[zone.ID] = zone
	return nil
}

func (catalog *Catalog) Get(zoneID string) (Zone, bool) {
	catalog.mu.RLock()
	defer catalog.mu.RUnlock()
	zone, ok := catalog.zones[zoneID]
	zone.Segments = append([]string(nil), zone.Segments...)
	return zone, ok
}

func (catalog *Catalog) Segment(segmentID string) (model.Segment, bool) {
	catalog.mu.RLock()
	defer catalog.mu.RUnlock()
	segment, ok := catalog.segments[segmentID]
	return segment, ok
}

func (catalog *Catalog) Segments(zoneID string) []model.Segment {
	catalog.mu.RLock()
	defer catalog.mu.RUnlock()
	values := make([]model.Segment, 0)
	for _, segment := range catalog.segments {
		if segment.ZoneID == zoneID {
			values = append(values, segment)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}

func (catalog *Catalog) List() []Zone {
	catalog.mu.RLock()
	defer catalog.mu.RUnlock()
	values := make([]Zone, 0, len(catalog.zones))
	for _, zone := range catalog.zones {
		zone.Segments = append([]string(nil), zone.Segments...)
		values = append(values, zone)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}

func (catalog *Catalog) SetRisk(zoneID string, risk model.RiskLevel) (Zone, error) {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	zone, ok := catalog.zones[zoneID]
	if !ok {
		return Zone{}, errors.New("zone is not registered")
	}
	zone.Risk = risk
	zone.Revision++
	catalog.zones[zoneID] = zone
	return zone, nil
}
