package api

import (
	"net/http"
	"time"

	"github.com/wyw14/cry-119/internal/alert"
	"github.com/wyw14/cry-119/internal/model"
)

type healthView struct {
	Status              string    `json:"status"`
	Time                time.Time `json:"time"`
	Zones               int       `json:"zones"`
	ActiveHazards       int       `json:"active_hazards"`
	JournalZones        int       `json:"journal_zones"`
	Calibrations        int       `json:"calibrations"`
	PatrolTeams         int       `json:"available_patrol_teams"`
	ActiveDetours       int       `json:"active_detours"`
	JournalCursor       int64     `json:"journal_cursor"`
	JournalEvents       int       `json:"journal_events"`
	RadarHealthy        bool      `json:"radar_healthy"`
	RadarError          string    `json:"radar_error,omitempty"`
	PatrolBlocks        int       `json:"patrol_blocks"`
	AlertCount          int       `json:"alert_count"`
	GateCommands        int       `json:"gate_commands"`
	RoadSegments        int       `json:"road_segments"`
	HazardHistory       int       `json:"hazard_history"`
	PatrolOwner         string    `json:"patrol_owner,omitempty"`
	HazardOwner         bool      `json:"hazard_owner"`
	CanReopen           bool      `json:"can_reopen"`
	ObservationSequence int64     `json:"observation_sequence"`
	PermitReason        string    `json:"permit_reason,omitempty"`
	EvidenceSealed      bool      `json:"evidence_sealed"`
	ReopenPublished     bool      `json:"reopen_published"`
}

func (server *Server) health(writer http.ResponseWriter, request *http.Request) {
	journalZones, err := server.runtime.Journal.Zones()
	if err != nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"status": "unavailable", "error": err.Error()})
		return
	}
	events, _, err := server.runtime.Journal.ReadZone("east-gully", 0)
	if err != nil {
		writeJSON(writer, http.StatusServiceUnavailable, map[string]string{"status": "unavailable", "error": err.Error()})
		return
	}
	patrolBlocks := 0
	if server.runtime.Events.BlocksPatrol("north-slope") {
		patrolBlocks++
	}
	radarError := ""
	if current := server.runtime.Radar.LastError("north-slope"); current != nil {
		radarError = current.Error()
	}
	owner, _ := server.runtime.Hazards.PatrolOwner("P1")
	decision, _ := server.runtime.Permits.Latest("north-slope")
	evidence, evidenceOK := server.runtime.ReopenGate.Evidence("north-slope")
	alerts := alert.Filter(server.runtime.AlertSink.Values(), "east-gully", time.Time{})
	server.runtime.Interlock.Last("east-gully")
	server.runtime.Warnings.Current("north-slope", server.runtime.Clock())
	view := healthView{
		Status: "ok", Time: server.runtime.Clock(), Zones: len(server.runtime.Catalog.List()),
		ActiveHazards: len(server.runtime.Risk.ActiveHazards()), JournalZones: len(journalZones),
		Calibrations: len(server.runtime.Calibrations.List()), PatrolTeams: len(server.runtime.Teams.Available()),
		ActiveDetours: server.runtime.Detours.CountActive(),
		JournalCursor: server.runtime.Journal.Cursor("east-gully"), JournalEvents: len(events),
		RadarHealthy: radarError == "", RadarError: radarError, PatrolBlocks: patrolBlocks,
		AlertCount: len(alerts), GateCommands: len(server.runtime.Traffic.Commands()),
		RoadSegments: len(server.runtime.Traffic.ZoneSegments("east-gully")), HazardHistory: len(server.runtime.Hazards.History("east-gully")),
		PatrolOwner: owner, HazardOwner: server.runtime.Ownership.Has("east-gully", model.OwnerHazard),
		CanReopen: server.runtime.Ownership.CanReopen("east-gully"), ObservationSequence: server.runtime.Receiver.Sequence("depth-east"),
		PermitReason: decision.BlockingReason(), EvidenceSealed: evidenceOK && evidence.Sealed,
		ReopenPublished: server.runtime.ReopenGate.IsOpen("north-slope"),
	}
	writeJSON(writer, http.StatusOK, view)
	_ = request.Body.Close()
}
