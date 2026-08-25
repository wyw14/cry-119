package traffic

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-119/internal/model"
)

type Controller struct {
	mu       sync.RWMutex
	segments map[string]model.Segment
	failures map[string]error
	commands []model.GateCommand
}

func NewController(segments []model.Segment) *Controller {
	controller := &Controller{segments: make(map[string]model.Segment), failures: make(map[string]error)}
	for _, segment := range segments {
		controller.segments[segment.ID] = segment
	}
	return controller
}

func (controller *Controller) SetFailure(gateID string, err error) {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if err == nil {
		delete(controller.failures, gateID)
		return
	}
	controller.failures[gateID] = err
}

func (controller *Controller) Execute(command model.GateCommand) error {
	controller.mu.Lock()
	defer controller.mu.Unlock()
	if command.ID == "" || command.GateID == "" || command.HazardID == "" {
		return errors.New("gate command identity is incomplete")
	}
	if err := controller.failures[command.GateID]; err != nil {
		return err
	}
	var segmentID string
	var segment model.Segment
	for id, candidate := range controller.segments {
		if candidate.GateID == command.GateID {
			segmentID = id
			segment = candidate
			break
		}
	}
	if segmentID == "" {
		return errors.New("gate is not registered")
	}
	switch command.Action {
	case "close":
		segment.Open = false
	case "open":
		segment.Open = true
	default:
		return errors.New("gate action is not supported")
	}
	segment.Revision++
	controller.segments[segmentID] = segment
	controller.commands = append(controller.commands, command)
	return nil
}

func (controller *Controller) Segment(segmentID string) (model.Segment, bool) {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	segment, ok := controller.segments[segmentID]
	return segment, ok
}

func (controller *Controller) ZoneSegments(zoneID string) []model.Segment {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	segments := make([]model.Segment, 0)
	for _, segment := range controller.segments {
		if segment.ZoneID == zoneID {
			segments = append(segments, segment)
		}
	}
	sort.Slice(segments, func(i, j int) bool { return segments[i].ID < segments[j].ID })
	return segments
}

func (controller *Controller) Commands() []model.GateCommand {
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return append([]model.GateCommand(nil), controller.commands...)
}

func NewGateCommand(cycle model.HazardCycle, gateID, action string, now time.Time) model.GateCommand {
	return model.GateCommand{ID: cycle.CommandIdentity(action + ":" + gateID), GateID: gateID, HazardID: cycle.ID, Revision: cycle.Revision, Epoch: cycle.Epoch, Action: action, CreatedAt: now.UTC()}
}
