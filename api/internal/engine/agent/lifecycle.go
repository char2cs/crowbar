package agent

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	providers "github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/provider"
)

type lifecycle struct {
	stage     *graph.Built
	providers providers.Provider
	warm      sync.WaitGroup
	warmStop  context.CancelFunc
	stop      context.CancelFunc
	shutdown  sync.Once
	failed    error
}

func (a *lifecycle) WarmCatalog(
	ctx context.Context,
) {
	warm, stop := context.WithCancel(context.WithoutCancel(ctx))
	a.warmStop = stop
	a.warm.Go(func() { a.stage.Descriptors.LogAll(warm) })
	a.warm.Go(func() {
		if _, err := a.providers.List(warm); err != nil && warm.Err() == nil {
			slog.WarnContext(warm, "agent: model discovery warmup", "err", err)
		}
	})
}

func (a *lifecycle) Shutdown(
	ctx context.Context,
) error {
	a.shutdown.Do(func() { a.failed = a.release(ctx) })
	return a.failed
}

func (a *lifecycle) release(
	ctx context.Context,
) error {
	a.stop()
	a.warmStop()
	a.warm.Wait()
	a.stage.Live.Table.ExitAll(model.AgentExitDaemonRestart)
	a.stage.Live.Background.Stop()
	a.stage.Live.Conns.CloseAll()
	a.stage.Discovery.Live.Close()
	return a.stage.Records.Shutdown(ctx)
}
