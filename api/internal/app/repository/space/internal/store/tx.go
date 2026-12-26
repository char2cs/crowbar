package store

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	adapterstore "github.com/char2cs/crowbar/api/internal/adapter/store"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Tx struct {
	tx adapterstore.Tx[Record, string]
}

func (t Tx) All(
	ctx context.Context,
) (
	spaces []space.Space,
	err error,
) {
	records, err := t.tx.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("space tx: all: %w", err)
	}
	return spacesOf(records), nil
}

func (t Tx) Save(
	ctx context.Context,
	s space.Space,
) error {
	if err := t.tx.Save(ctx, recordOf(s)); err != nil {
		return fmt.Errorf("space tx: save %s: %w", s.ID, err)
	}
	return nil
}

func (t Tx) Delete(
	ctx context.Context,
	id string,
) error {
	if err := t.tx.Delete(ctx, id); err != nil {
		return fmt.Errorf("space tx: delete %s: %w", id, err)
	}
	return nil
}

func (t Tx) Announce(
	ctx context.Context,
	name event.Name,
	s space.Space,
) error {
	fact, err := encodeChanged(name, s)
	if err != nil {
		return fmt.Errorf("space tx: announce %s: %w", s.ID, err)
	}
	if err := outbox.Append(ctx, t.tx, fact); err != nil {
		return fmt.Errorf("space tx: announce %s: %w", s.ID, err)
	}
	return nil
}
