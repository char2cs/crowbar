package queue

import "github.com/char2cs/crowbar/api/internal/app/flow/extensionlife/internal/queue/port"

type queue struct {
	files     port.QueueFiles
	settler   port.QueueSettler
	installer port.QueueInstaller
	records   port.QueueRecords
	failures  port.QueueFailures
	changes   port.QueueChanges
}

func New(
	files port.QueueFiles,
	settler port.QueueSettler,
	installer port.QueueInstaller,
	records port.QueueRecords,
	failures port.QueueFailures,
	changes port.QueueChanges,
) Drainer {
	return &queue{
		files:     files,
		settler:   settler,
		installer: installer,
		records:   records,
		failures:  failures,
		changes:   changes,
	}
}
