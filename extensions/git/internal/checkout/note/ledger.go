package note

import (
	"fmt"

	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"
	"github.com/char2cs/crowbar/extensions/guest/codec"
)

const keyPrefix = "checkout/"

type ledger struct {
	store kv.Client
}

func New(store kv.Client) Book {
	return &ledger{store: store}
}

func keyOf(
	space string,
	path string,
) string {
	return keyPrefix + space + "/" + path
}

func (l *ledger) Put(
	space string,
	held Note,
) error {
	encoded, err := codec.EncodeJSON(held)
	if err != nil {
		return fmt.Errorf("note: encode %s: %w", held.Path, err)
	}
	if err = l.store.Set(keyOf(space, held.Path), encoded, cm.None[uint64]()); err != nil {
		return fmt.Errorf("note: keep %s: %w", held.Path, err)
	}
	return nil
}

func (l *ledger) Delete(
	space string,
	path string,
) error {
	if err := l.store.Delete(keyOf(space, path), cm.None[uint64]()); err != nil {
		return fmt.Errorf("note: forget %s: %w", path, err)
	}
	return nil
}

func (l *ledger) read(key string) (
	held Note,
	found bool,
	err error,
) {
	current, found, err := l.store.Get(key)
	if err != nil {
		return Note{}, false, fmt.Errorf("note: read %s: %w", key, err)
	}
	if !found {
		return Note{}, false, nil
	}
	if err = codec.DecodeJSON(current.Value, &held); err != nil {
		return Note{}, false, fmt.Errorf("note: decode %s: %w", key, err)
	}
	return held, true, nil
}

func (l *ledger) Find(
	space string,
	path string,
) (
	held Note,
	found bool,
	err error,
) {
	return l.read(keyOf(space, path))
}

func (l *ledger) List(space string) (
	held []Note,
	err error,
) {
	keys, err := l.store.List(keyOf(space, ""))
	if err != nil {
		return nil, fmt.Errorf("note: list: %w", err)
	}
	for _, key := range keys {
		held, err = l.appendNote(held, key)
		if err != nil {
			return nil, err
		}
	}
	return held, nil
}

func (l *ledger) appendNote(
	held []Note,
	key string,
) (
	grown []Note,
	err error,
) {
	kept, found, err := l.read(key)
	if err != nil {
		return nil, err
	}
	if !found {
		return held, nil
	}
	return append(held, kept), nil
}
