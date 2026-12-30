package flowset

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/rowwork"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/flowset/internal/provisioning"
)

type Flows struct {
	Lifecycle interface {
		Boot(
			ctx context.Context,
		) error
		Start(
			ctx context.Context,
		) error
		Cancel()
		Close(
			ctx context.Context,
		)
	}
	Structure structure.Flows
	Newthread Newthread
	Extension Extension
	Reconcile reconcile.Flows
}

func New(
	in dependency.Inputs,
) (
	flows *Flows,
) {
	work := rowwork.Nobody()
	life := &lifecycle{inputs: in, work: work, background: provisioning.NewBackground(in.Engines.Bus.Track)}
	flows = &Flows{Lifecycle: life}
	life.flows = flows
	flows.Extension = newExtension(in)
	flows.Structure = newStructure(in, work)
	flows.Newthread = newNewthread(in, life.background)
	flows.Reconcile = newReconcile(in, flows.Structure, flows.Newthread)
	return flows
}
