package directory

import (
	"fmt"
	"maps"
	"slices"
	"sync"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

const reasonEnabled = "extension %s is enabled"

type Declarations struct {
	mu       sync.RWMutex
	declared map[domainextension.ID]Declaration
}

func New() *Declarations {
	return &Declarations{declared: make(map[domainextension.ID]Declaration)}
}

func (d *Declarations) Lookup(
	id domainextension.ID,
) (
	held Declaration,
	ok bool,
) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	held, ok = d.declared[id]
	return held, ok
}

func (d *Declarations) Add(
	offer contribution.Offer,
) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.declared[offer.ID].Available {
		return fault.Invalid{Reason: fmt.Sprintf(reasonEnabled, offer.ID)}
	}
	d.declared[offer.ID] = Declaration{Offer: offer}
	return nil
}

func (d *Declarations) Hold(
	offer contribution.Offer,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.declared[offer.ID] = Declaration{Offer: offer}
}

func (d *Declarations) Serve(
	offer contribution.Offer,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.declared[offer.ID] = Declaration{Offer: offer, Available: true}
}

func (d *Declarations) Activate(
	id domainextension.ID,
) {
	d.amend(id, func(held Declaration) Declaration {
		held.Available = true
		return held
	})
}

func (d *Declarations) Deactivate(
	id domainextension.ID,
) {
	d.amend(id, func(held Declaration) Declaration {
		held.Available = false
		return held
	})
}

func (d *Declarations) amend(
	id domainextension.ID,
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

func (d *Declarations) Forget(
	id domainextension.ID,
) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.declared, id)
}

func (d *Declarations) Installed() []domainextension.ID {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return slices.Sorted(maps.Keys(d.declared))
}
