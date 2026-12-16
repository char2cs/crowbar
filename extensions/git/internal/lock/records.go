package lock

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const maxAttempts = 8

type records struct {
	store Store
}

func (r records) load(owner string) (
	current record,
	err error,
) {
	current, _, err = r.read(owner)
	return current, err
}

func (r records) update(
	owner string,
	change func(record) record,
) (
	next record,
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
	change func(record) record,
) (
	next record,
	err error,
) {
	current, revision, err := r.read(owner)
	if err != nil {
		return record{}, err
	}
	next = change(current)
	data, err := guest.EncodeJSON(next)
	if err != nil {
		return record{}, fmt.Errorf("lock: encode %s: %w", owner, err)
	}
	if err = r.store.Set(recordKey(owner), data, revision); err != nil {
		return record{}, fmt.Errorf("lock: set %s: %w", owner, err)
	}
	return next, nil
}

func (r records) read(owner string) (
	current record,
	revision uint64,
	err error,
) {
	entry, found, err := r.store.Get(recordKey(owner))
	if err != nil {
		return record{}, 0, fmt.Errorf("lock: get %s: %w", owner, err)
	}
	if !found {
		return record{}, 0, nil
	}
	if err = guest.DecodeJSON(entry.Value, &current); err != nil {
		return record{}, 0, fmt.Errorf("lock: decode %s: %w", owner, err)
	}
	return current, entry.Revision, nil
}

func isConflict(err error) bool {
	var conflict ConflictError
	return errors.As(err, &conflict)
}
