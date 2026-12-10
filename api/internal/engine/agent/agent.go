package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Agent struct {
	stages  *stages
	threads *Threads
	stop    context.CancelFunc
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
	stage := newStages(ctx, ports, records)
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	stage.termwait.Run(background)
	return &Agent{
		stages:  stage,
		threads: &Threads{thread: stage.thread, records: records},
		stop:    stop,
	}, nil
}

func (a *Agent) Threads() *Threads {
	return a.threads
}

func (a *Agent) Shutdown(
	ctx context.Context,
) error {
	a.stop()
	a.stages.live.table.ExitAll(model.AgentExitDaemonRestart)
	a.stages.live.background.Stop()
	a.stages.live.conns.CloseAll()
	a.stages.discovery.live.Close()
	return a.stages.records.Shutdown(ctx)
}
