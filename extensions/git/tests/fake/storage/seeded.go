package storage

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

func Seeded(keys ...string) (
	store *Storage,
	err error,
) {
	store = NewStorage(fault.NewFaults())
	for _, key := range keys {
		if _, err = store.Set(key, []byte(key), nil); err != nil {
			return nil, fmt.Errorf("storagefake: seed %s: %w", key, err)
		}
	}
	return store, nil
}
