package release

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/model"
)

type Tasks struct {
	mu     sync.RWMutex
	values map[string]model.ReleaseTask
	byZone map[string][]string
}

func NewTasks() *Tasks {
	return &Tasks{values: make(map[string]model.ReleaseTask), byZone: make(map[string][]string)}
}

func (tasks *Tasks) Create(cycle model.HazardCycle, chargeID string, now time.Time) (model.ReleaseTask, error) {
	if err := cycle.Validate(); err != nil {
		return model.ReleaseTask{}, err
	}
	if chargeID == "" {
		return model.ReleaseTask{}, errors.New("release charge is required")
	}
	task := model.ReleaseTask{ID: uuid.NewString(), HazardID: cycle.ID, ZoneID: cycle.ZoneID, ChargeID: chargeID, Status: "pending", UpdatedAt: now.UTC()}
	tasks.mu.Lock()
	tasks.values[task.ID] = task
	tasks.byZone[task.ZoneID] = append(tasks.byZone[task.ZoneID], task.ID)
	tasks.mu.Unlock()
	return task, nil
}

func (tasks *Tasks) Update(task model.ReleaseTask) error {
	tasks.mu.Lock()
	defer tasks.mu.Unlock()
	current, ok := tasks.values[task.ID]
	if !ok {
		return errors.New("release task is not registered")
	}
	if current.HazardID != task.HazardID || current.ChargeID != task.ChargeID {
		return errors.New("release task identity changed")
	}
	tasks.values[task.ID] = task
	return nil
}

func (tasks *Tasks) Get(taskID string) (model.ReleaseTask, bool) {
	tasks.mu.RLock()
	defer tasks.mu.RUnlock()
	task, ok := tasks.values[taskID]
	return task, ok
}

func (tasks *Tasks) List(zoneID string) []model.ReleaseTask {
	tasks.mu.RLock()
	defer tasks.mu.RUnlock()
	values := make([]model.ReleaseTask, 0, len(tasks.byZone[zoneID]))
	for _, id := range tasks.byZone[zoneID] {
		values = append(values, tasks.values[id])
	}
	sort.Slice(values, func(i, j int) bool { return values[i].UpdatedAt.Before(values[j].UpdatedAt) })
	return values
}

func (tasks *Tasks) All() []model.ReleaseTask {
	tasks.mu.RLock()
	defer tasks.mu.RUnlock()
	values := make([]model.ReleaseTask, 0, len(tasks.values))
	for _, task := range tasks.values {
		values = append(values, task)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}
