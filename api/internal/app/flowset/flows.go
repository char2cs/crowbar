package flowset

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

const newthreadSubscriber = "newthread-start"

type Lifecycle interface {
	Boot(
		ctx context.Context,
	) error
	Start(
		ctx context.Context,
	) error
	Close()
}

type Flows struct {
	Lifecycle

	Structure structure.Flows
	Newthread Newthread
	Extension Extension
	Reconcile reconcile.Flows
}

type lifecycle struct {
	flows   *Flows
	inputs  dependency.Inputs
	stop    context.CancelFunc
	running sync.WaitGroup
}

func New(
	in dependency.Inputs,
) (
	flows *Flows,
) {
	life := &lifecycle{inputs: in}
	flows = &Flows{Lifecycle: life}
	life.flows = flows
	flows.Extension = newExtension(in)
	flows.Structure = newStructure(in)
	flows.Newthread = newNewthread(in, &life.running)
	flows.Reconcile = newReconcile(in, flows.Structure)
	return flows
}

func (l *lifecycle) Boot(
	ctx context.Context,
) error {
	if err := l.flows.Reconcile.Boot.Run(ctx); err != nil {
		return fmt.Errorf("app: boot: %w", err)
	}
	if err := l.flows.Extension.Life.Sync.Reconcile(ctx); err != nil {
		return fmt.Errorf("app: boot: extensions: %w", err)
	}
	return nil
}

func (l *lifecycle) Start(
	ctx context.Context,
) error {
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	l.stop = stop
	follow := l.flows.Extension.Life.Drain.Open(background)
	err := errors.Join(
		l.flows.Extension.delivery.Start(ctx),
		l.flows.Extension.relay.Start(ctx),
		l.flows.Extension.presence.Start(ctx),
		l.flows.Reconcile.Follow.Start(ctx),
		l.flows.Structure.Due.Start(ctx),
		l.inputs.Engines.Bus.Follow(ctx, newthreadSubscriber, l.flows.Newthread.Flows.Start.Heard),
	)
	if err != nil {
		return fmt.Errorf("app: start flows: %w", err)
	}
	l.running.Go(func() {
		if watchErr := follow(); watchErr != nil {
			slog.Warn("app: extension queue", "err", watchErr)
		}
	})
	return nil
}

func (l *lifecycle) Close() {
	if l.stop != nil {
		l.stop()
	}
	l.running.Wait()
}
