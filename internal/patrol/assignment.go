package patrol

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/zone"
)

type Assignment struct {
	ID         string    `json:"id"`
	TeamID     string    `json:"team_id"`
	ZoneID     string    `json:"zone_id"`
	HazardID   string    `json:"hazard_id"`
	AssignedAt time.Time `json:"assigned_at"`
	Active     bool      `json:"active"`
}

type Assigner struct {
	hazards *zone.Hazards
	teams   *Teams
	mu      sync.Mutex
	values  map[string]Assignment
}

func NewAssigner(hazards *zone.Hazards, teams *Teams) *Assigner {
	return &Assigner{hazards: hazards, teams: teams, values: make(map[string]Assignment)}
}

func (assigner *Assigner) Assign(zoneID string, now time.Time) (Assignment, error) {
	assigner.mu.Lock()
	defer assigner.mu.Unlock()
	cycle, ok := assigner.hazards.Current(zoneID)
	if !ok || !cycle.Active() {
		return Assignment{}, errors.New("zone has no active hazard cycle")
	}
	for _, team := range assigner.teams.Available() {
		if !assigner.hazards.CompareReservePatrol(team.ID, zoneID) {
			continue
		}
		if !assigner.teams.Reserve(team.ID, zoneID) {
			assigner.hazards.ReleasePatrol(team.ID, zoneID)
			continue
		}
		assignment := Assignment{ID: uuid.NewString(), TeamID: team.ID, ZoneID: zoneID, HazardID: cycle.ID, AssignedAt: now.UTC(), Active: true}
		assigner.values[assignment.ID] = assignment
		return assignment, nil
	}
	return Assignment{}, errors.New("no patrol team is available")
}

func (assigner *Assigner) Release(assignmentID string) error {
	assigner.mu.Lock()
	defer assigner.mu.Unlock()
	assignment, ok := assigner.values[assignmentID]
	if !ok || !assignment.Active {
		return errors.New("patrol assignment is not active")
	}
	if !assigner.teams.Release(assignment.TeamID, assignment.ZoneID) {
		return errors.New("patrol team owner changed")
	}
	if !assigner.hazards.ReleasePatrol(assignment.TeamID, assignment.ZoneID) {
		return errors.New("hazard patrol owner changed")
	}
	assignment.Active = false
	assigner.values[assignmentID] = assignment
	return nil
}

func (assigner *Assigner) Active() []Assignment {
	assigner.mu.Lock()
	defer assigner.mu.Unlock()
	values := make([]Assignment, 0)
	for _, assignment := range assigner.values {
		if assignment.Active {
			values = append(values, assignment)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].AssignedAt.Before(values[j].AssignedAt) })
	return values
}
