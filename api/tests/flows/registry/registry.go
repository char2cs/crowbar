package registry

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var ErrDuplicateID = errors.New("registry: duplicate id")

type Registry struct {
	Flows []entry.Entry `yaml:"flows"`
}

func Load(
	fsys fs.FS,
	name string,
) (
	loaded Registry,
	err error,
) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return Registry{}, fmt.Errorf("load registry: %s: %w", name, err)
	}
	if err = decodeStrict(data, &loaded); err != nil {
		return Registry{}, fmt.Errorf("load registry: %s: %w", name, err)
	}
	if err = loaded.Validate(); err != nil {
		return Registry{}, fmt.Errorf("load registry: %s: %w", name, err)
	}
	return loaded, nil
}

func decodeStrict(
	data []byte,
	target any,
) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}

func (r Registry) Validate() error {
	seen := make(map[kind.ID]bool, len(r.Flows))
	for _, entry := range r.Flows {
		if err := entry.Validate(); err != nil {
			return err
		}
		if seen[entry.ID] {
			return fmt.Errorf("validate registry: %s: %w", entry.ID, ErrDuplicateID)
		}
		seen[entry.ID] = true
	}
	return nil
}

func (r Registry) Find(
	id kind.ID,
) (
	flow entry.Entry,
	found bool,
) {
	index := slices.IndexFunc(r.Flows, func(candidate entry.Entry) bool {
		return candidate.ID == id
	})
	if index < 0 {
		return entry.Entry{}, false
	}
	return r.Flows[index], true
}

func (r Registry) Live() (live []entry.Entry) {
	for _, entry := range r.Flows {
		if !entry.Destination.IsRetired() {
			live = append(live, entry)
		}
	}
	return live
}
