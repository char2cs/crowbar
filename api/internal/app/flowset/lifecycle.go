package flowset

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/rowwork"
	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/provisioning"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

const newthreadSubscriber = "newthread-start"

type lifecycle struct {
	flows      *Flows
	inputs     dependency.Inputs
	stop       context.CancelFunc
	background *provisioning.Background
	work       rowwork.Source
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
		l.inputs.Engines.Bus.Follow(ctx, newthreadSubscriber, l.heard),
	)
	if err != nil {
		return fmt.Errorf("app: start flows: %w", err)
	}
	l.background.Serve(ctx, func(ctx context.Context) {
		rowwork.Announce(ctx, l.work.Changed(), l.inputs.Engines.Bus, l.inputs.Identifiers)
	})
	l.background.Serve(ctx, func(context.Context) {
		follow(func(failure error) { slog.Warn("app: extension queue", "err", failure) })
	})
	return nil
}

func (l *lifecycle) heard(
	ctx context.Context,
	fact event.Fact,
) error {
	started := l.flows.Newthread.Flows.Start.Heard(ctx, fact)
	subject, recovered, err := l.flows.Newthread.Flows.Reprovision.Recovered(ctx, fact)
	if err != nil || !recovered {
		return errors.Join(started, err)
	}
	return errors.Join(started, l.flows.Newthread.Reprovision.Retry(ctx, subject))
}

func (l *lifecycle) Cancel() {
	l.background.Cancel()
	if l.stop != nil {
		l.stop()
	}
}

func (l *lifecycle) Close(
	ctx context.Context,
) {
	l.Cancel()
	l.background.Wait(ctx)
}
