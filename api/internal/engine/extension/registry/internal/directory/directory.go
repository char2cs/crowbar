package directory

import (
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

const reasonEnabled = "extension %s is enabled"

type Directory struct {
	mu       sync.RWMutex
	declared map[domain.ExtensionID]Declaration
}

func New() *Directory {
	return &Directory{declared: make(map[domain.ExtensionID]Declaration)}
}

func (d *Directory) Lookup(
	id domain.ExtensionID,
) (
	held Declaration,
	ok bool,
) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	held, ok = d.declared[id]
	return held, ok
}

func (d *Directory) Add(
	offer contribution.Offer,
) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.declared[offer.ID].Available {
		return model.Invalid{Reason: fmt.Sprintf(reasonEnabled, offer.ID)}
	}
	d.declared[offer.ID] = Declaration{Offer: offer}
	return nil
}

func (d *Directory) Hold(
	offer contribution.Offer,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.declared[offer.ID] = Declaration{Offer: offer}
}

func (d *Directory) Serve(
	offer contribution.Offer,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.declared[offer.ID] = Declaration{Offer: offer, Available: true}
}

func (d *Directory) Activate(
	id domain.ExtensionID,
) {
	d.amend(id, func(held Declaration) Declaration {
		held.Available = true
		return held
	})
}

func (d *Directory) Deactivate(
	id domain.ExtensionID,
) {
	d.amend(id, func(held Declaration) Declaration {
		held.Available = false
		return held
	})
}

func (d *Directory) amend(
	id domain.ExtensionID,
	change func(Declaration) Declaration,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	held, ok := d.declared[id]
	if !ok {
		return
	}
	d.declared[id] = change(held)
}

func (d *Directory) Forget(
	id domain.ExtensionID,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.declared, id)
}

func (d *Directory) Installed() []domain.ExtensionID {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return slices.Sorted(maps.Keys(d.declared))
}
