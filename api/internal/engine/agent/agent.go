package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Agent struct {
	records *thread.RecordStore
	stages  *stages
	threads *Threads
}

func New(
	ctx context.Context,
	ports Ports,
) (
	agent *Agent,
	err error,
) {
	records, err := thread.NewRecordStore(ctx, ports.DB, ports.Events, ports.Snapshots, ports.Emitter)
	if err != nil {
		return nil, fmt.Errorf("agent: new: %w", err)
	}
	stage := newStages(ports)
	aggregate := thread.New(thread.CreateDeps{
		Records:   records,
		Running:   thread.NewLiveRunning(),
		Placement: ports.Placement,
		Ledger:    ports.Ledger,
		Footers:   ports.PlacementFolders,
		Roots:     ports.PlacementFolders,
		Permissions: permissionSettings{
			defaults:    stage.provider.defaults,
			descriptors: stage.descriptors,
			levels:      stage.levels,
		},
		Subtree: ports.PlacementTree,
		Now:     ports.Now,
	})
	return &Agent{
		records: records,
		stages:  stage,
		threads: &Threads{thread: aggregate, records: records},
	}, nil
}

func (a *Agent) Threads() *Threads {
	return a.threads
}

func (a *Agent) Shutdown(
	ctx context.Context,
) error {
	a.stages.discovery.live.Close()
	return a.records.Shutdown(ctx)
}
