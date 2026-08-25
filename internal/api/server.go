package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-119/internal/alert"
	"github.com/wyw14/cry-119/internal/closure"
	"github.com/wyw14/cry-119/internal/forecast"
	"github.com/wyw14/cry-119/internal/interlock"
	"github.com/wyw14/cry-119/internal/journal"
	"github.com/wyw14/cry-119/internal/model"
	"github.com/wyw14/cry-119/internal/patrol"
	"github.com/wyw14/cry-119/internal/permit"
	"github.com/wyw14/cry-119/internal/release"
	"github.com/wyw14/cry-119/internal/rescue"
	"github.com/wyw14/cry-119/internal/sensor"
	"github.com/wyw14/cry-119/internal/traffic"
	"github.com/wyw14/cry-119/internal/zone"
)

type Runtime struct {
	Catalog        *zone.Catalog
	Hazards        *zone.Hazards
	Ownership      *zone.Ownership
	Calibrations   *sensor.CalibrationRegistry
	Receiver       *sensor.Receiver
	Radar          *sensor.RadarService
	RadarMemory    *sensor.MemoryRadar
	Events         *forecast.EventMonitor
	Risk           *forecast.Evaluator
	Warnings       *forecast.WarningService
	Traffic        *traffic.Controller
	Detours        *traffic.Detours
	Occupancy      *traffic.Occupancy
	Recovery       *traffic.Recovery
	Closures       *closure.Coordinator
	ClosureState   *closure.State
	Reopener       *closure.Reopener
	Releases       *release.Coordinator
	ReleaseTasks   *release.Tasks
	Igniter        *release.MemoryIgniter
	Teams          *patrol.Teams
	Assignments    *patrol.Assigner
	PatrolResults  *patrol.Results
	Rescue         *rescue.Coordinator
	RescueSessions *rescue.Sessions
	Permits        *permit.Evaluator
	ReopenGate     *permit.ReopenGate
	Alerts         *alert.Service
	AlertSink      *alert.MemorySink
	Interlock      *interlock.Arbiter
	Facts          *interlock.FactStore
	Journal        *journal.Store
	Clock          func() time.Time
}

type Server struct {
	runtime *Runtime
	router  chi.Router
}

func NewRuntime(dataDir string) (*Runtime, error) {
	if dataDir == "" {
		return nil, errors.New("data directory is required")
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	store, err := journal.NewStore(filepath.Join(dataDir, "journal"))
	if err != nil {
		return nil, err
	}
	acks, err := journal.NewAckStore(store.Root())
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	segments := []model.Segment{
		{ID: "east-outdoor", ZoneID: "east-gully", Name: "East Gully Open Cut", Kind: model.SegmentOutdoor, GateID: "gate-east", Open: true, Revision: 1},
		{ID: "east-tunnel", ZoneID: "east-gully", Name: "East Gully Tunnel", Kind: model.SegmentTunnel, GateID: "gate-tunnel", Open: true, Revision: 1},
		{ID: "north-pass", ZoneID: "north-slope", Name: "North Pass", Kind: model.SegmentOutdoor, GateID: "gate-north", Open: true, Revision: 1},
	}
	catalog := zone.NewCatalog()
	if err := catalog.Register(zone.Zone{ID: "east-gully", Name: "East Gully", Revision: 1, Risk: model.RiskWatch}, segments[:2]); err != nil {
		return nil, err
	}
	if err := catalog.Register(zone.Zone{ID: "north-slope", Name: "North Slope", Revision: 1, Risk: model.RiskWatch}, segments[2:]); err != nil {
		return nil, err
	}
	hazards := zone.NewHazards()
	eastCycle, err := hazards.Begin("east-gully", 1, now)
	if err != nil {
		return nil, err
	}
	northCycle, err := hazards.Begin("north-slope", 1, now)
	if err != nil {
		return nil, err
	}
	ownership := zone.NewOwnership()
	if err := ownership.Acquire(model.OwnerClaim{Kind: model.OwnerHazard, OwnerID: eastCycle.ID, HazardID: eastCycle.ID, ZoneID: eastCycle.ZoneID, CreatedAt: now}); err != nil {
		return nil, err
	}
	calibrations := sensor.NewCalibrationRegistry()
	window := forecast.NewWindow(8)
	calibrations.Subscribe(window.Invalidate)
	if err := calibrations.Put(sensor.DefaultCalibration("depth-east", "east-gully", now)); err != nil {
		return nil, err
	}
	if err := calibrations.Put(sensor.DefaultCalibration("radar-north", "north-slope", now)); err != nil {
		return nil, err
	}
	receiver := sensor.NewReceiver(calibrations)
	risk := forecast.NewEvaluator(window, hazards, store)
	payload, err := sensor.EncodeDepth(480, 100)
	if err != nil {
		return nil, err
	}
	frames, err := sensor.DecodeBatch("depth-east", [][]byte{payload})
	if err != nil {
		return nil, err
	}
	averageDepth, err := sensor.AverageDepth(frames)
	if err != nil {
		return nil, err
	}
	observation, _, err := receiver.Accept(sensor.Sample{SensorID: "depth-east", ZoneID: "east-gully", Depth: averageDepth, WindLoad: 52, At: now})
	if err != nil {
		return nil, err
	}
	evaluatedCycle, err := risk.Evaluate(observation, now)
	if err != nil {
		return nil, err
	}
	if _, err := catalog.SetRisk("east-gully", evaluatedCycle.Risk); err != nil {
		return nil, err
	}
	radarMemory := sensor.NewMemoryRadar()
	radarMemory.Set(sensor.Detection{ZoneID: "north-slope", Motion: false, Confidence: 0.99, At: now})
	radar := sensor.NewRadarService(radarMemory)
	events := forecast.NewEventMonitor(sensor.NewEventDetector(0.8))
	detection, err := radar.Poll(context.Background(), "north-slope")
	if err != nil {
		return nil, err
	}
	if _, err := events.Apply(northCycle.ID, detection, nil); err != nil {
		return nil, err
	}
	warnings := forecast.NewWarningService(store)
	if _, err := warnings.Issue("north-slope", northCycle.ID, 20*time.Minute, now); err != nil {
		return nil, err
	}
	controller := traffic.NewController(segments)
	controller.SetFailure("gate-east", nil)
	detours := traffic.NewDetours()
	closureState := closure.NewState()
	alertSink := alert.NewMemorySink()
	alerts := alert.NewService(alertSink, store)
	closures := closure.NewCoordinator(controller, detours, closureState, store, alerts)
	reopener := closure.NewReopener(controller, closureState, alerts)
	occupancy := traffic.NewOccupancy(segments)
	if err := occupancy.Enter(traffic.NewVehicle("east-tunnel", now)); err != nil {
		return nil, err
	}
	recovery := traffic.NewRecovery(store)
	facts := interlock.NewFactStore()
	if err := facts.Put(interlock.Facts{ZoneID: "east-gully", ClosureActive: false, EvacuationClear: false, WindSafe: true, DeviceReady: true, Revision: 1, UpdatedAt: now}); err != nil {
		return nil, err
	}
	arbiter := interlock.NewArbiter(facts)
	igniterDevice := release.NewMemoryIgniter()
	ignition := release.NewIgnition(igniterDevice, acks)
	releaseTasks := release.NewTasks()
	releases := release.NewCoordinator(releaseTasks, ignition, arbiter, store)
	teams := patrol.NewTeams([]patrol.Team{{ID: "P1", Name: "Ridge Patrol", Skills: []string{"debris", "avalanche"}, Revision: 1}, {ID: "P2", Name: "Pass Patrol", Skills: []string{"tunnel", "medical"}, Revision: 1}})
	assignments := patrol.NewAssigner(hazards, teams)
	sealer := permit.NewFileSealer(filepath.Join(dataDir, "patrol-evidence"))
	patrolResults := patrol.NewResults(sealer)
	assignment, err := assignments.Assign("north-slope", now)
	if err != nil {
		return nil, err
	}
	if err := teams.Heartbeat(assignment.TeamID, now); err != nil {
		return nil, err
	}
	patrolEvidence, err := patrolResults.Complete(assignment, true, "north pass is clear", now)
	if err != nil || !sealer.Exists(patrolEvidence.DebrisScan) {
		return nil, errors.New("initial patrol evidence was not sealed")
	}
	reopenGate := permit.NewReopenGate()
	if err := reopenGate.Apply(patrolEvidence); err != nil {
		return nil, err
	}
	permits := permit.NewEvaluator()
	permits.Decide(northCycle, patrolEvidence, patrolEvidence.Revision, 0, ownership.Claims("north-slope"), now)
	rescueSessions := rescue.NewSessions(ownership)
	rescueCoordinator := rescue.NewCoordinator(rescueSessions, occupancy, recovery, store)
	if _, _, err := rescueCoordinator.Takeover(eastCycle, true, now); err != nil {
		return nil, err
	}
	return &Runtime{
		Catalog: catalog, Hazards: hazards, Ownership: ownership, Calibrations: calibrations,
		Receiver: receiver, Radar: radar, RadarMemory: radarMemory, Events: events, Risk: risk,
		Warnings: warnings, Traffic: controller, Detours: detours,
		Occupancy: occupancy, Recovery: recovery, Closures: closures, ClosureState: closureState,
		Reopener: reopener, Releases: releases, ReleaseTasks: releaseTasks, Igniter: igniterDevice,
		Teams: teams, Assignments: assignments, PatrolResults: patrolResults,
		Rescue: rescueCoordinator, RescueSessions: rescueSessions, Permits: permits,
		ReopenGate: reopenGate, Alerts: alerts, AlertSink: alertSink,
		Interlock: arbiter, Facts: facts, Journal: store, Clock: func() time.Time { return time.Now().UTC() },
	}, nil
}

func NewServer(runtime *Runtime) *Server {
	server := &Server{runtime: runtime, router: chi.NewRouter()}
	server.routes()
	return server
}

func (server *Server) routes() {
	server.router.Get("/healthz", server.health)
	server.router.Route("/api", func(router chi.Router) {
		router.Get("/zones", server.listZones)
		router.Get("/closures", server.listClosures)
		router.Post("/closures", server.createClosure)
		router.Post("/closures/reopen", server.reopenClosure)
		router.Get("/releases", server.listReleases)
		router.Post("/releases", server.createRelease)
		router.Post("/releases/{taskID}/retry", server.retryRelease)
	})
}

func (server *Server) Handler() http.Handler {
	return server.router
}

func (server *Server) Runtime() *Runtime {
	return server.runtime
}
