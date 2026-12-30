package registry

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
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
	found *Record,
	err error,
) {
	found, err = r.records.Find(ctx, id)
	if found != nil {
		r.tellBrought(found)
	}
	return found, err
}

func (r *holdings) tellBrought(
	held *Record,
) {
	if _, brought := r.brought.Load(held.ID); brought {
		held.Bundled = true
	}
}

func (r *holdings) List(
	ctx context.Context,
) (
	listed []*Record,
	err error,
) {
	listed, err = r.records.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, held := range listed {
		r.tellBrought(held)
		if reason, found := r.unreadable.Load(held.ID); found {
			held.Reason = fmt.Sprint(reason)
		}
	}
	slices.SortStableFunc(listed, byPosition)
	return listed, nil
}

func (r *holdings) Explain(
	id extension.ID,
	reason string,
) {
	r.unreadable.Store(id, reason)
}

func (r *holdings) IdentifyAll(
	ctx context.Context,
) error {
	return r.records.IdentifyAll(ctx)
}

func (r *holdings) Fail(
	ctx context.Context,
	id extension.ID,
	reason string,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.records.Fail(ctx, id, reason)
}

func (r *holdings) Lookup(
	id extension.ID,
) (
	directory.Declaration,
	bool,
) {
	return r.declarations.Looking.Lookup(id)
}

func (r *holdings) ListGrants(
	ctx context.Context,
	id extension.ID,
) (
	[]Grant,
	error,
) {
	return r.grants.List(ctx, id)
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
	return r.grants.Hosts(ctx, id)
}

func (r *holdings) Tools(
	id extension.ID,
) []ToolDefinition {
	return r.tools.Tools(id.String())
}

func (r *holdings) Decide(
	ctx context.Context,
	offered Candidate,
) (
	Outcome,
	error,
) {
	return r.records.Decide(ctx, offered)
}

func (r *holdings) Stage(
	ctx context.Context,
	offered Candidate,
) error {
	return r.records.Change(ctx, offered.ID, func(held *Record) error {
		return held.Stage(offered)
	})
}

func (r *holdings) Accept(
	ctx context.Context,
	id extension.ID,
) error {
	return r.records.Change(ctx, id, func(held *Record) error {
		if err := held.Accept(); err != nil {
			return err
		}
		held.Settle()
		return nil
	})
}

func (r *holdings) Migrate(
	ctx context.Context,
	id extension.ID,
	storageVersion int,
	write func(native any) error,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.records.Migrate(ctx, id, storageVersion, write)
}

func (r *holdings) Unstage(
	ctx context.Context,
	id extension.ID,
) error {
	return r.records.Change(ctx, id, func(held *Record) error {
		held.Staged = nil
		return nil
	})
}

func byPosition(
	a *Record,
	b *Record,
) int {
	return a.Position().Compare(b.Position())
}

func (r *holdings) MarkBundled(
	ctx context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	r.brought.Store(id, true)
	return r.changeRecorded(ctx, id, (*Record).ComeWithCrowbar)
}

func (r *holdings) ReleaseBundled(
	ctx context.Context,
	id extension.ID,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.changeRecorded(ctx, id, (*Record).LeaveCrowbar)
}

func (r *holdings) changeRecorded(
	ctx context.Context,
	id extension.ID,
	change func(held *Record) error,
) error {
	held, err := r.records.Find(ctx, id)
	if err != nil || held == nil {
		return err
	}
	return r.records.Change(ctx, id, change)
}

func (r *holdings) TurnOn(
	ctx context.Context,
	turn Turn,
) (
	undo func(ctx context.Context) error,
	err error,
) {
	r.writer.Lock()
	defer r.writer.Unlock()
	restore := restoresNothing
	approve := func(
		native any,
	) error {
		approved, err := r.grants.TurnOn(ctx, native, turn)
		if err == nil {
			restore = approved
		}
		return err
	}
	err = r.serve(turn.Extension, func() error {
		return r.records.ChangeWith(ctx, turn.Extension, (*Record).Enable, approve)
	})
	if err != nil {
		return nil, errors.Join(err, restore(ctx, nil))
	}
	return r.turningBack(turn.Extension, restore), nil
}

func restoresNothing(
	context.Context,
	any,
) error {
	return nil
}

func (r *holdings) turningBack(
	id extension.ID,
	restore func(ctx context.Context, native any) error,
) func(
	ctx context.Context,
) error {
	return func(
		ctx context.Context,
	) error {
		r.writer.Lock()
		defer r.writer.Unlock()
		err := r.records.ChangeWith(ctx, id, (*Record).Disable, func(
			native any,
		) error {
			return restore(ctx, native)
		})
		if err != nil {
			return err
		}
		r.deactivate(id)
		r.unreadable.Delete(id)
		return nil
	}
}
