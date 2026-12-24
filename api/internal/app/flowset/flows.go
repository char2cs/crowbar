package flowset

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/dependency"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

type Flows struct {
	Lifecycle interface {
		Boot(
			ctx context.Context,
		) error
		Start(
			ctx context.Context,
		) error
		Close()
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
	life := &lifecycle{inputs: in}
	flows = &Flows{Lifecycle: life}
	life.flows = flows
	flows.Extension = newExtension(in)
	flows.Structure = newStructure(in)
	flows.Newthread = newNewthread(in, &life.running)
	flows.Reconcile = newReconcile(in, flows.Structure, flows.Newthread.Reprovision)
	return flows
}
