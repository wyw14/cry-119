package release

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/interlock"
	"github.com/wyw14/cry-119/internal/journal"
	"github.com/wyw14/cry-119/internal/model"
)

type Coordinator struct {
	tasks     *Tasks
	ignition  *Ignition
	interlock *interlock.Arbiter
	journal   *journal.Store
}

func NewCoordinator(tasks *Tasks, ignition *Ignition, arbiter *interlock.Arbiter, store *journal.Store) *Coordinator {
	return &Coordinator{tasks: tasks, ignition: ignition, interlock: arbiter, journal: store}
}

func (coordinator *Coordinator) Start(ctx context.Context, cycle model.HazardCycle, chargeID string, now time.Time) (model.ReleaseTask, error) {
	if err := coordinator.interlock.Require(cycle); err != nil {
		return model.ReleaseTask{}, err
	}
	task, err := coordinator.tasks.Create(cycle, chargeID, now)
	if err != nil {
		return model.ReleaseTask{}, err
	}
	return coordinator.execute(ctx, task, now)
}

func (coordinator *Coordinator) Retry(ctx context.Context, taskID string, now time.Time) (model.ReleaseTask, error) {
	task, ok := coordinator.tasks.Get(taskID)
	if !ok {
		return model.ReleaseTask{}, errors.New("release task is not registered")
	}
	if task.Status == "rejected" {
		return model.ReleaseTask{}, errors.New("rejected release task cannot be retried")
	}
	return coordinator.execute(ctx, task, now)
}

func (coordinator *Coordinator) execute(ctx context.Context, task model.ReleaseTask, now time.Time) (model.ReleaseTask, error) {
	updated, fireErr := coordinator.ignition.Fire(ctx, task)
	updated.UpdatedAt = now.UTC()
	if err := coordinator.tasks.Update(updated); err != nil {
		return model.ReleaseTask{}, err
	}
	_, journalErr := coordinator.journal.Append(model.Event{
		ID: uuid.NewString(), ZoneID: updated.ZoneID, HazardID: updated.HazardID, Kind: "release-" + updated.Status,
		Payload: map[string]any{"task_id": updated.ID, "charge_id": updated.ChargeID, "command_id": updated.CommandID}, CreatedAt: now.UTC(),
	})
	if journalErr != nil {
		return model.ReleaseTask{}, journalErr
	}
	return updated, fireErr
}

func (coordinator *Coordinator) List(zoneID string) []model.ReleaseTask {
	return coordinator.tasks.List(zoneID)
}
