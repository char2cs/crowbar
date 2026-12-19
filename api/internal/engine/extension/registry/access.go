package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Catalogue struct {
	Revision   uint64
	Interfaces []Provision
}

func (r *Registry) Catalogue() Catalogue {
	return Catalogue{Revision: r.catalog.Snapshot().Revision, Interfaces: r.declarations.Provisions()}
}

func (r *Registry) Contributions() Snapshot {
	return r.catalog.Snapshot()
}

func (r *Registry) Find(
	ctx context.Context,
	id domain.ExtensionID,
) (
	*Record,
	error,
) {
	return r.records.Find(ctx, id)
}

func (r *Registry) List(
	ctx context.Context,
) (
	[]*Record,
	error,
) {
	return r.records.List(ctx)
}

func (r *Registry) IdentifyAll(
	ctx context.Context,
) error {
	return r.records.IdentifyAll(ctx)
}

func (r *Registry) Fail(
	ctx context.Context,
	id domain.ExtensionID,
	reason string,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.records.Fail(ctx, id, reason)
}

func (r *Registry) Grants() *Grants {
	return r.grants
}

func (r *Registry) Hosts(
	ctx context.Context,
	id domain.ExtensionID,
) (
	[]string,
	error,
) {
	return r.grants.Hosts(ctx, id)
}

func (r *Registry) Tools(
	id domain.ExtensionID,
) []ToolDefinition {
	return r.tools.Tools(id.String())
}

func (r *Registry) Hermes(
	order []string,
) ToolSelection {
	return r.tools.Hermes(order)
}

func (r *Registry) Decide(
	ctx context.Context,
	offered Candidate,
) (
	Outcome,
	error,
) {
	return r.records.Decide(ctx, offered)
}

func (r *Registry) Stage(
	ctx context.Context,
	offered Candidate,
) error {
	return r.records.Change(ctx, offered.ID, func(held *Record) error {
		return held.Stage(offered)
	})
}

func (r *Registry) Accept(
	ctx context.Context,
	id domain.ExtensionID,
	storageVersion int,
) error {
	return r.records.Change(ctx, id, func(held *Record) error {
		if err := held.Accept(); err != nil {
			return err
		}
		held.Migrated(storageVersion)
		return nil
	})
}

func (r *Registry) Unstage(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	return r.records.Change(ctx, id, func(held *Record) error {
		held.Staged = nil
		return nil
	})
}
