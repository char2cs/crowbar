package registry

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

var ErrQuarantineUnknownFlow = errors.New("registry: quarantine names a flow that is not live")

type Quarantine struct {
	Holds []Hold `yaml:"holds"`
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
	for _, hold := range q.Holds {
		entry, found := flows.Find(hold.ID)
		if !found || entry.Destination.IsRetired() {
			return fmt.Errorf("check quarantine: %s: %w", hold.ID, ErrQuarantineUnknownFlow)
		}
		if hold.Expired(now) {
			return fmt.Errorf("check quarantine: %s: %w", hold.ID, ErrQuarantineExpired)
		}
	}
	return nil
}

func (q Quarantine) Contains(id scenario.ID) bool {
	return slices.ContainsFunc(q.Holds, func(hold Hold) bool {
		return hold.ID == id
	})
}
