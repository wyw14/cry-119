package api

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

type releaseRequest struct {
	ZoneID   string `json:"zone_id"`
	ChargeID string `json:"charge_id"`
}

func (server *Server) retryRelease(writer http.ResponseWriter, request *http.Request) {
	taskID := chi.URLParam(request, "taskID")
	ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
	defer cancel()
	task, err := server.runtime.Releases.Retry(ctx, taskID, server.runtime.Clock())
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]any{"error": err.Error(), "release": task})
		return
	}
	writeJSON(writer, http.StatusOK, task)
}

func (server *Server) listReleases(writer http.ResponseWriter, request *http.Request) {
	zoneID := request.URL.Query().Get("zone_id")
	if zoneID == "" {
		writeJSON(writer, http.StatusOK, map[string]any{"releases": server.runtime.ReleaseTasks.All()})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"releases": server.runtime.Releases.List(zoneID), "zone_id": zoneID})
}

func (server *Server) createRelease(writer http.ResponseWriter, request *http.Request) {
	var input releaseRequest
	if err := decodeJSON(request, &input); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	cycle, ok := server.runtime.Hazards.Current(input.ZoneID)
	if !ok {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "zone has no hazard cycle"})
		return
	}
	ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
	defer cancel()
	task, err := server.runtime.Releases.Start(ctx, cycle, input.ChargeID, server.runtime.Clock())
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]any{"error": err.Error(), "release": task})
		return
	}
	writeJSON(writer, http.StatusCreated, task)
}
