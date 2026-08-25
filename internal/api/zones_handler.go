package api

import (
	"encoding/json"
	"net/http"
)

type zoneView struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Revision         int64  `json:"revision"`
	Risk             string `json:"risk"`
	HazardID         string `json:"hazard_id,omitempty"`
	HazardPhase      string `json:"hazard_phase,omitempty"`
	SegmentCount     int    `json:"segment_count"`
	OwnerCount       int    `json:"owner_count"`
	CalibrationCount int    `json:"calibration_count"`
}

func (server *Server) listZones(writer http.ResponseWriter, request *http.Request) {
	values := make([]zoneView, 0)
	calibrations := server.runtime.Calibrations.List()
	for _, current := range server.runtime.Catalog.List() {
		view := zoneView{ID: current.ID, Name: current.Name, Revision: current.Revision, Risk: string(current.Risk), SegmentCount: len(current.Segments), OwnerCount: len(server.runtime.Ownership.Claims(current.ID))}
		if cycle, ok := server.runtime.Hazards.Current(current.ID); ok {
			view.HazardID = cycle.ID
			view.HazardPhase = string(cycle.Phase)
		}
		for _, calibration := range calibrations {
			if calibration.ZoneID == current.ID {
				view.CalibrationCount++
			}
		}
		values = append(values, view)
	}
	writeJSON(writer, http.StatusOK, map[string]any{"zones": values, "count": len(values)})
	_ = request.Body.Close()
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		return
	}
}

func decodeJSON(request *http.Request, value any) error {
	defer request.Body.Close()
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(value)
}
