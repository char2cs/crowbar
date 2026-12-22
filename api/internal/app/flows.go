package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
)

const newthreadSubscriber = "newthread-start"

type Flows struct {
	Structure structureFlows
	Newthread newthreadFlows
	Extension extensionFlows
	Reconcile reconcile.Flows

	stop    context.CancelFunc
	running sync.WaitGroup
}

func newFlows(
	in Inputs,
) (
	flows *Flows,
) {
	flows = &Flows{}
	flows.Extension = newExtensionFlows(in)
	flows.Structure = newStructure(in)
	flows.Newthread = newNewthread(in, &flows.running)
	flows.Reconcile = newReconcile(in, flows.Structure.space, flows.Structure.folderRe)
	return flows
}

func (f *Flows) start(
	ctx context.Context,
	in Inputs,
) error {
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	f.stop = stop
	follow := f.Extension.life.Drain.Open(background)
	err := errors.Join(
		f.Extension.delivery.Start(ctx),
		f.Extension.relay.Start(ctx),
		f.Extension.presence.Start(ctx),
		f.Reconcile.Follow.Start(ctx),
		f.Structure.due.Start(ctx),
		in.Engines.Bus.Follow(ctx, newthreadSubscriber, f.Newthread.flows.Start.Heard),
	)
	if err != nil {
		return fmt.Errorf("app: start flows: %w", err)
	}
	f.running.Go(func() {
		if watchErr := follow(); watchErr != nil {
			slog.Warn("app: extension queue", "err", watchErr)
		}
	})
	return nil
}

func (f *Flows) close() {
	if f.stop != nil {
		f.stop()
	}
	f.running.Wait()
}
