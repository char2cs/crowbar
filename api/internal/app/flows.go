package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
)

const newthreadSubscriber = "newthread-start"

type Flows struct {
	Structure structureFlows
	Newthread newthreadFlows
	Extension extensionFlows
	Reconcile reconcileFlows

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
	flows.Newthread = newNewthread(in, flows.Extension.slots, &flows.running)
	flows.Reconcile = newReconcile(in, flows.Structure.space, flows.Structure.folderRe)
	return flows
}

func (f *Flows) start(
	ctx context.Context,
	in Inputs,
) error {
	background, stop := context.WithCancel(context.WithoutCancel(ctx))
	f.stop = stop
	err := errors.Join(
		f.Extension.delivery.Start(ctx),
		f.Extension.relay.Start(ctx),
		f.Extension.presence.Start(ctx),
		f.Reconcile.watch.Start(ctx),
		f.Structure.due.Start(ctx),
		in.Engines.Bus.Subscribe(ctx, newthreadSubscriber, map[string]int64{}, f.Newthread.start.Heard),
	)
	if err != nil {
		return fmt.Errorf("app: start flows: %w", err)
	}
	f.running.Go(func() {
		if watchErr := f.Extension.queue.Watch(background); watchErr != nil {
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
