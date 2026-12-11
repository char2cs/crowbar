package deadletter

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

type Deadletter struct {
	store Store
	clock Clock
}

func New(
	store Store,
	clock Clock,
) *Deadletter {
	return &Deadletter{store: store, clock: clock}
}

func (d *Deadletter) Record(
	ctx context.Context,
	letter port.Letter,
) error {
	if !complete(letter) {
		return fmt.Errorf("deadletter: record %s/%s/%d: %w", letter.Subscriber, letter.Source, letter.Seq, ErrInvalid)
	}
	letter.Created = d.clock.Now()
	if err := d.store.Put(ctx, letter); err != nil {
		return fmt.Errorf("deadletter: record %s/%s/%d: %w", letter.Subscriber, letter.Source, letter.Seq, err)
	}
	return nil
}

func (d *Deadletter) List(
	ctx context.Context,
	subscriber string,
) (
	letters []port.Letter,
	err error,
) {
	letters, err = d.store.List(ctx, subscriber)
	if err != nil {
		return nil, fmt.Errorf("deadletter: list %s: %w", subscriber, err)
	}
	return letters, nil
}

func (d *Deadletter) Drop(
	ctx context.Context,
	subscriber string,
	source string,
	seq int64,
) error {
	if err := d.store.Delete(ctx, subscriber, source, seq); err != nil {
		return fmt.Errorf("deadletter: drop %s/%s/%d: %w", subscriber, source, seq, err)
	}
	return nil
}

func complete(
	l port.Letter,
) bool {
	hasOwner := l.Subscriber != "" && l.Source != ""
	hasHistory := l.Attempts > 0 && l.Reason != ""
	return hasOwner && hasHistory
}
