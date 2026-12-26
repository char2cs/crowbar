package payload

import (
	"slices"
	"sync"
)

const (
	taskKeyID     = "id"
	TaskTypeShell = "shell"
	taskStatus    = "running"
)

type Background struct {
	mutex sync.Mutex
	tasks []Payload
}

func (b *Background) Start(
	id string,
	kind string,
	description string,
	extra Payload,
) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	task := Payload{taskKeyID: id, "type": kind, "status": taskStatus, "description": description}
	b.tasks = append(b.tasks, task.With(extra))
}

func (b *Background) Finish(
	id string,
) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.tasks = slices.DeleteFunc(b.tasks, func(task Payload) bool {
		return task[taskKeyID] == id
	})
}

func (b *Background) Running() []Payload {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return slices.Clone(b.tasks)
}
