package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Catalogue struct {
	Revision   uint64
	Interfaces []Provision
}

func (r *holdings) Catalogue() Catalogue {
	return Catalogue{Revision: r.catalog.Snapshot().Revision, Interfaces: r.declarations.Routing.Provisions()}
}

func (r *holdings) Contributions() Snapshot {
	return r.catalog.Snapshot()
}

func (r *holdings) Find(
	ctx context.Context,
	id extension.ID,
) (
	*Record,
	error,
) {
	return r.records.Finding.Find(ctx, id)
}

func (r *holdings) List(
	ctx context.Context,
) (
	[]*Record,
	error,
) {
	return r.records.Finding.List(ctx)
}

func (r *holdings) IdentifyAll(
	ctx context.Context,
) error {
	return r.records.Marking.IdentifyAll(ctx)
}

func (r *holdings) Fail(
	ctx context.Context,
	id extension.ID,
	reason string,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.records.Marking.Fail(ctx, id, reason)
}

func (r *holdings) Grants() Grants {
	return r.grants
}

func (r *holdings) Hosts(
	ctx context.Context,
	id extension.ID,
) (
	[]string,
	error,
) {
	return r.grants.Checking.Hosts(ctx, id)
}

func (r *holdings) Tools(
	id extension.ID,
) []ToolDefinition {
	return r.tools.Tools(id.String())
}

func (r *holdings) Hermes(
	order []string,
) ToolSelection {
	return r.tools.Hermes(order)
}

func (r *holdings) Decide(
	ctx context.Context,
	offered Candidate,
) (
	Outcome,
	error,
) {
	return r.records.Finding.Decide(ctx, offered)
}

func (r *holdings) Stage(
	ctx context.Context,
	offered Candidate,
) error {
	return r.records.Writing.Change(ctx, offered.ID, func(held *Record) error {
		return held.Stage(offered)
	})
}

func (r *holdings) Accept(
	ctx context.Context,
	id extension.ID,
	storageVersion int,
) error {
	return r.records.Writing.Change(ctx, id, func(held *Record) error {
		if err := held.Accept(); err != nil {
			return err
		}
		held.Migrated(storageVersion)
		return nil
	})
}

func (r *holdings) Unstage(
	ctx context.Context,
	id extension.ID,
) error {
	return r.records.Writing.Change(ctx, id, func(held *Record) error {
		held.Staged = nil
		return nil
	})
}
