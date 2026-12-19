package registry

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/registry/hold"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

var ErrQuarantineUnknownFlow = errors.New("registry: quarantine names a flow that is not live")

type Quarantine struct {
	Holds []hold.Hold `yaml:"holds"`
}

func LoadQuarantine(
	fsys fs.FS,
	name string,
) (
	loaded Quarantine,
	err error,
) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return Quarantine{}, fmt.Errorf("load quarantine: %s: %w", name, err)
	}
	if err = decodeStrict(data, &loaded); err != nil {
		return Quarantine{}, fmt.Errorf("load quarantine: %s: %w", name, err)
	}
	for _, hold := range loaded.Holds {
		if err = hold.Validate(); err != nil {
			return Quarantine{}, fmt.Errorf("load quarantine: %s: %w", name, err)
		}
	}
	return loaded, nil
}

func (q Quarantine) Check(
	flows Registry,
	now time.Time,
) error {
	for _, held := range q.Holds {
		entry, found := flows.Find(held.ID)
		if !found || entry.Destination.IsRetired() {
			return fmt.Errorf("check quarantine: %s: %w", held.ID, ErrQuarantineUnknownFlow)
		}
		if held.Expired(now) {
			return fmt.Errorf("check quarantine: %s: %w", held.ID, hold.ErrQuarantineExpired)
		}
	}
	return nil
}

func (q Quarantine) Contains(id kind.ID) bool {
	return slices.ContainsFunc(q.Holds, func(hold hold.Hold) bool {
		return hold.ID == id
	})
}
