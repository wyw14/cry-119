package release

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-119/internal/journal"
	"github.com/wyw14/cry-119/internal/model"
)

type IgnitionDevice interface {
	Fire(context.Context, string, string) (model.DeviceAck, error)
}

type Ignition struct {
	device IgnitionDevice
	acks   *journal.AckStore
}

func NewIgnition(device IgnitionDevice, acks *journal.AckStore) *Ignition {
	return &Ignition{device: device, acks: acks}
}

func CommandID(hazardID, chargeID string) string {
	return uuid.NewSHA1(uuid.NameSpaceURL, []byte(hazardID+":"+chargeID+":fire")).String()
}

func (ignition *Ignition) Fire(ctx context.Context, task model.ReleaseTask) (model.ReleaseTask, error) {
	if task.HazardID == "" || task.ChargeID == "" {
		return model.ReleaseTask{}, errors.New("release task identity is incomplete")
	}
	commandID := CommandID(task.HazardID, task.ChargeID)
	task.CommandID = commandID
	if ignition.acks.Accepted(commandID) {
		task.Status = "accepted"
		task.UpdatedAt = time.Now().UTC()
		return task, nil
	}
	ack, err := ignition.device.Fire(ctx, task.ChargeID, commandID)
	if ack.CommandID != "" {
		if recordErr := ignition.acks.Record(ack); recordErr != nil {
			return model.ReleaseTask{}, recordErr
		}
	}
	if ack.Accepted {
		task.Status = "accepted"
	} else if err != nil {
		task.Status = "uncertain"
	} else {
		task.Status = "rejected"
	}
	task.UpdatedAt = time.Now().UTC()
	return task, err
}

type MemoryIgniter struct {
	mu       sync.Mutex
	accepted map[string]model.DeviceAck
}

func NewMemoryIgniter() *MemoryIgniter {
	return &MemoryIgniter{accepted: make(map[string]model.DeviceAck)}
}

func (device *MemoryIgniter) Fire(ctx context.Context, chargeID, commandID string) (model.DeviceAck, error) {
	device.mu.Lock()
	defer device.mu.Unlock()
	select {
	case <-ctx.Done():
		return model.DeviceAck{}, ctx.Err()
	default:
	}
	if ack, ok := device.accepted[commandID]; ok {
		return ack, nil
	}
	ack := model.DeviceAck{CommandID: commandID, DeviceID: chargeID, Accepted: true, Message: "fire accepted", At: time.Now().UTC()}
	device.accepted[commandID] = ack
	return ack, nil
}
