package flowset

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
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
	life := &lifecycle{inputs: in, background: provisioning.NewBackground(in.Engines.Bus.Track)}
	flows = &Flows{Lifecycle: life}
	life.flows = flows
	flows.Extension = newExtension(in)
	flows.Structure = newStructure(in, life.background)
	flows.Newthread = newNewthread(in, life.background)
	flows.Reconcile = newReconcile(in, flows.Structure, flows.Newthread, life.background)
	return flows
}
