package parse

import (
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/vocabulary"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func Parse(raw []byte) (
	*spec.Descriptor,
	error,
) {
	d, err := decodeDescriptor(raw)
	if err != nil {
		return nil, err
	}
	if err := validate(d); err != nil {
		return nil, err
	}
	return d, nil
}

func validate(d *spec.Descriptor) error {
	vocabulary, err := vocabulary.Load()
	if err != nil {
		return err
	}
	if err := vocabulary.Validate(d.ID, eventFieldPresence(d)); err != nil {
		return wrapDescriptor(err)
	}
	for _, name := range slices.Sorted(maps.Keys(d.Events)) {
		if err := checkEvent(vocabulary, d.ID, name, d.Events[name]); err != nil {
			return err
		}
	}
	return nil
}
