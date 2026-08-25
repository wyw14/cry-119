package api

import (
	"net/http"
)

type closureRequest struct {
	ZoneID string `json:"zone_id"`
	GateID string `json:"gate_id"`
	Route  string `json:"route"`
}

type closureView struct {
	ID           string `json:"id"`
	ZoneID       string `json:"zone_id"`
	HazardID     string `json:"hazard_id"`
	Status       string `json:"status"`
	DetourID     string `json:"detour_id,omitempty"`
	Failure      string `json:"failure,omitempty"`
	DetourActive bool   `json:"detour_active"`
	Route        string `json:"route,omitempty"`
}

func (server *Server) listClosures(writer http.ResponseWriter, request *http.Request) {
	records := server.runtime.ClosureState.List()
	values := make([]closureView, 0, len(records))
	for _, record := range records {
		view := closureView{ID: record.ID, ZoneID: record.ZoneID, HazardID: record.HazardID, Status: string(record.Status), DetourID: record.DetourID, Failure: record.Failure}
		if detour, ok := server.runtime.Detours.Attempt(record.ID); ok {
			view.DetourActive = detour.Active
			view.Route = detour.Route
		}
		values = append(values, view)
	}
	writeJSON(writer, http.StatusOK, map[string]any{"closures": values, "active_detours": server.runtime.Detours.CountActive()})
	_ = request.Body.Close()
}

type reopenRequest struct {
	ZoneID string `json:"zone_id"`
	GateID string `json:"gate_id"`
}

func (server *Server) reopenClosure(writer http.ResponseWriter, request *http.Request) {
	var input reopenRequest
	if err := decodeJSON(request, &input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if !server.runtime.Reopener.CanRequest(input.ZoneID) {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "zone has no active closure"})
		return
	}
	cycle, cycleOK := server.runtime.Hazards.Current(input.ZoneID)
	decision, decisionOK := server.runtime.Permits.Latest(input.ZoneID)
	if !cycleOK || !decisionOK || !decision.Allowed {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": decision.BlockingReason()})
		return
	}
	record, err := server.runtime.Reopener.Reopen(cycle, input.GateID, decision.Allowed, server.runtime.Clock())
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	server.runtime.PatrolResults.Clear(input.ZoneID, cycle.ID)
	server.runtime.ReopenGate.Reset(input.ZoneID)
	writeJSON(writer, http.StatusOK, record)
}

func (server *Server) createClosure(writer http.ResponseWriter, request *http.Request) {
	var input closureRequest
	if err := decodeJSON(request, &input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cycle, ok := server.runtime.Hazards.Current(input.ZoneID)
	if !ok {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "zone has no hazard cycle"})
		return
	}
	record, err := server.runtime.Closures.Close(cycle, input.GateID, input.Route, server.runtime.Clock())
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]any{"error": err.Error(), "closure": record})
		return
	}
	writeJSON(writer, http.StatusCreated, record)
}
