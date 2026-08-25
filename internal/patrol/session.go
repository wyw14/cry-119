package patrol

import (
	"errors"
	"sort"
	"sync"
	"time"
)

type Team struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Skills   []string `json:"skills"`
	ZoneID   string   `json:"zone_id,omitempty"`
	Revision int64    `json:"revision"`
}

type Teams struct {
	mu     sync.RWMutex
	values map[string]Team
}

func NewTeams(values []Team) *Teams {
	teams := &Teams{values: make(map[string]Team)}
	for _, team := range values {
		team.Skills = append([]string(nil), team.Skills...)
		teams.values[team.ID] = team
	}
	return teams
}

func (teams *Teams) Available() []Team {
	teams.mu.RLock()
	defer teams.mu.RUnlock()
	values := make([]Team, 0)
	for _, team := range teams.values {
		if team.ZoneID == "" {
			team.Skills = append([]string(nil), team.Skills...)
			values = append(values, team)
		}
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}

func (teams *Teams) Reserve(teamID, zoneID string) bool {
	teams.mu.Lock()
	defer teams.mu.Unlock()
	team, ok := teams.values[teamID]
	if !ok || team.ZoneID != "" || zoneID == "" {
		return false
	}
	team.ZoneID = zoneID
	team.Revision++
	teams.values[teamID] = team
	return true
}

func (teams *Teams) Release(teamID, zoneID string) bool {
	teams.mu.Lock()
	defer teams.mu.Unlock()
	team, ok := teams.values[teamID]
	if !ok || team.ZoneID != zoneID {
		return false
	}
	team.ZoneID = ""
	team.Revision++
	teams.values[teamID] = team
	return true
}

func (teams *Teams) Heartbeat(teamID string, at time.Time) error {
	teams.mu.Lock()
	defer teams.mu.Unlock()
	team, ok := teams.values[teamID]
	if !ok {
		return errors.New("patrol team is not registered")
	}
	if at.IsZero() {
		return errors.New("patrol heartbeat time is required")
	}
	team.Revision++
	teams.values[teamID] = team
	return nil
}

func (teams *Teams) Get(teamID string) (Team, bool) {
	teams.mu.RLock()
	defer teams.mu.RUnlock()
	team, ok := teams.values[teamID]
	team.Skills = append([]string(nil), team.Skills...)
	return team, ok
}
