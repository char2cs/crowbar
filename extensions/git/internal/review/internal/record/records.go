package record

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
)

const maxAttempts = 8

type Records struct {
	Reader Reader
	Writer Writer
}

func Modify[T any](
	rec Records,
	key string,
	change func(current *T) (T, error),
) (
	next T,
	err error,
) {
	for range maxAttempts {
		next, err = attempt(rec, key, change)
		if !isConflict(err) {
			return next, err
		}
	}
	return next, fmt.Errorf("review: modify %s: %w", key, err)
}

func attempt[T any](
	rec Records,
	key string,
	change func(current *T) (T, error),
) (
	next T,
	err error,
) {
	entry, found, err := rec.Reader.Get(key)
	if err != nil {
		return next, fmt.Errorf("review: get %s: %w", key, err)
	}
	var current *T
	if found {
		current, err = Decode[T](key, entry.Value)
	}
	if err != nil {
		return next, err
	}
	next, err = change(current)
	if err != nil {
		return next, err
	}
	data, err := codec.EncodeJSON(next)
	if err != nil {
		return next, fmt.Errorf("review: encode %s: %w", key, err)
	}
	if err = rec.Writer.Set(key, data, entry.Revision); err != nil {
		return next, fmt.Errorf("review: set %s: %w", key, err)
	}
	return next, nil
}

func Decode[T any](
	key string,
	value []byte,
) (
	decoded *T,
	err error,
) {
	decoded = new(T)
	if err = codec.DecodeJSON(value, decoded); err != nil {
		return nil, fmt.Errorf("review: decode %s: %w", key, err)
	}
	return decoded, nil
}

func Remove(
	rec Records,
	id string,
	key string,
) (err error) {
	for range maxAttempts {
		err = removeOnce(rec, id, key)
		if !isConflict(err) {
			return err
		}
	}
	return fmt.Errorf("review: remove %s: %w", key, err)
}

func removeOnce(
	rec Records,
	id string,
	key string,
) error {
	entry, found, err := rec.Reader.Get(key)
	if err != nil {
		return fmt.Errorf("review: get %s: %w", key, err)
	}
	if !found {
		return fault.NotFoundError{ID: id}
	}
	if err = rec.Writer.Delete(key, entry.Revision); err != nil {
		return fmt.Errorf("review: delete %s: %w", key, err)
	}
	return nil
}

func isConflict(err error) bool {
	var conflict fault.ConflictError
	return errors.As(err, &conflict)
}
