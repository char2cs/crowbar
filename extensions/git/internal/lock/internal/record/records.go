package record

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

const maxAttempts = 8

type Records interface {
	Load(owner string) (
		current Record,
		err error,
	)
	Update(
		owner string,
		change func(Record) Record,
	) (
		next Record,
		err error,
	)
}

type records struct {
	store Store
}

func New(store Store) Records {
	return records{store: store}
}

func (r records) Load(owner string) (
	current Record,
	err error,
) {
	current, _, err = r.read(owner)
	return current, err
}

func (r records) Update(
	owner string,
	change func(Record) Record,
) (
	next Record,
	err error,
) {
	for range maxAttempts {
		next, err = r.attempt(owner, change)
		if !isConflict(err) {
			return next, err
		}
	}
	return next, fmt.Errorf("lock: update %s: %w", owner, err)
}

func (r records) attempt(
	owner string,
	change func(Record) Record,
) (
	next Record,
	err error,
) {
	current, revision, err := r.read(owner)
	if err != nil {
		return Record{}, err
	}
	next = change(current)
	data, err := codec.EncodeJSON(next)
	if err != nil {
		return Record{}, fmt.Errorf("lock: encode %s: %w", owner, err)
	}
	if err = r.store.Set(recordKey(owner), data, revision); err != nil {
		return Record{}, fmt.Errorf("lock: set %s: %w", owner, err)
	}
	return next, nil
}

func (r records) read(owner string) (
	current Record,
	revision uint64,
	err error,
) {
	entry, found, err := r.store.Get(recordKey(owner))
	if err != nil {
		return Record{}, 0, fmt.Errorf("lock: get %s: %w", owner, err)
	}
	if !found {
		return Record{}, 0, nil
	}
	if err = codec.DecodeJSON(entry.Value, &current); err != nil {
		return Record{}, 0, fmt.Errorf("lock: decode %s: %w", owner, err)
	}
	return current, entry.Revision, nil
}

func isConflict(err error) bool {
	var conflict veto.ConflictError
	return errors.As(err, &conflict)
}
