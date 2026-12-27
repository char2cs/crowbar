package viewed

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/review/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/record"
)

func (m Marks) settle(owner string) error {
	key := record.ViewedKey(owner)
	entry, found, err := m.records.Reader.Get(key)
	if err != nil {
		return fmt.Errorf("review: get %s: %w", key, err)
	}
	if !found {
		return nil
	}
	whole, err := record.Decode[map[string]string](key, entry.Value)
	if err != nil {
		return err
	}
	if err = m.apply(owner, *whole, fill); err != nil {
		return err
	}
	return removed(record.Remove(m.records, key, key))
}

func removed(err error) error {
	var gone fault.NotFoundError
	if errors.As(err, &gone) {
		return nil
	}
	return err
}
