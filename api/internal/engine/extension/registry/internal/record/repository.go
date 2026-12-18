package record

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/signal"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

const factSource = "extension.registry"

type Repository struct {
	reads   store.Store[Record, domain.ExtensionID]
	writes  store.StoreAtomic[Record, domain.ExtensionID]
	emitter signal.Emitter
	ids     func() string
}

func NewRepository(
	reads store.Store[Record, domain.ExtensionID],
	writes store.StoreAtomic[Record, domain.ExtensionID],
	emitter signal.Emitter,
	ids func() string,
) *Repository {
	return &Repository{reads: reads, writes: writes, emitter: emitter, ids: ids}
}

func (r *Repository) Find(
	ctx context.Context,
	id domain.ExtensionID,
) (
	found *Record,
	err error,
) {
	found, err = r.reads.FindByKey(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("record: find %s: %w", id, err)
	}
	return found, nil
}

func (r *Repository) Decide(
	ctx context.Context,
	offered Candidate,
) (
	outcome Outcome,
	err error,
) {
	installed, err := r.Find(ctx, offered.ID)
	if err != nil {
		return "", err
	}
	return Decide(installed, offered)
}

func (r *Repository) Put(
	ctx context.Context,
	next Record,
) error {
	return r.atomically(ctx, next.ID, func(
		tx store.StoreTx[Record, domain.ExtensionID],
	) error {
		return r.write(ctx, tx, next)
	})
}

func (r *Repository) Change(
	ctx context.Context,
	id domain.ExtensionID,
	mutate func(*Record) error,
) error {
	return r.atomically(ctx, id, func(
		tx store.StoreTx[Record, domain.ExtensionID],
	) error {
		found, err := tx.FindByKey(ctx, id)
		if err != nil {
			return err
		}
		if found == nil {
			return model.NotFound{What: "extension " + id.String()}
		}
		if err := mutate(found); err != nil {
			return err
		}
		return r.write(ctx, tx, *found)
	})
}

func (r *Repository) Remove(
	ctx context.Context,
	id domain.ExtensionID,
) error {
	return r.atomically(ctx, id, func(
		tx store.StoreTx[Record, domain.ExtensionID],
	) error {
		found, err := tx.FindByKey(ctx, id)
		if err != nil {
			return err
		}
		if err = beginUninstall(found); err != nil {
			return err
		}
		if err = tx.Delete(ctx, id); err != nil {
			return err
		}
		return r.announce(ctx, tx, id, StateOff, "")
	})
}

func beginUninstall(
	found *Record,
) error {
	if found == nil {
		return nil
	}
	return found.BeginUninstall()
}

func (r *Repository) atomically(
	ctx context.Context,
	id domain.ExtensionID,
	fn func(tx store.StoreTx[Record, domain.ExtensionID]) error,
) error {
	if err := r.writes.Atomically(ctx, fn); err != nil {
		return fmt.Errorf("record: write %s: %w", id, err)
	}
	return nil
}

func (r *Repository) write(
	ctx context.Context,
	tx store.StoreTx[Record, domain.ExtensionID],
	next Record,
) error {
	next.Identify(r.ids)
	if err := tx.Save(ctx, next); err != nil {
		return err
	}
	return r.announce(ctx, tx, next.ID, next.State, next.Current.Version)
}

func (r *Repository) announce(
	ctx context.Context,
	tx store.StoreTx[Record, domain.ExtensionID],
	id domain.ExtensionID,
	state State,
	version Version,
) error {
	payload, err := json.Marshal(changePayload{ID: id.String(), State: state, Version: version})
	if err != nil {
		return err
	}
	return r.emitter.Emit(ctx, tx.Native(), event.Fact{
		Name:    event.ExtensionChanged,
		Target:  id.String(),
		Payload: payload,
		Source:  factSource,
	})
}
