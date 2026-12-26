package directory

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

const (
	reasonRef     = "interface %q must be <name>@<major>.<minor>.<patch>"
	reasonOff     = "%s is off"
	reasonTaken   = "%s%s%s is served by %s; disable it first"
	whatInterface = "interface %s"
)

type Provision struct {
	Interface string
	Version   string
	Provider  extension.ID
	Available bool
	Functions []contribution.Function
	Events    []contribution.Event
}

func (d *declarationBook) Provisions() (
	all []Provision,
) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.provisions()
}

func (d *declarationBook) provisions() (
	all []Provision,
) {
	for id, held := range d.declared {
		for _, provided := range held.Offer.Provides {
			name, version, _ := splitRef(provided.Ref)
			all = append(all, Provision{
				Interface: name,
				Version:   version,
				Provider:  id,
				Available: held.Available,
				Functions: slices.Clone(provided.Functions),
				Events:    slices.Clone(provided.Events),
			})
		}
	}
	slices.SortFunc(all, d.byInterface)
	return all
}

func (d *declarationBook) Route(
	requested string,
) (
	Provision,
	error,
) {
	name, version, ok := splitRef(requested)
	if !ok {
		return Provision{}, fault.Invalid{Reason: fmt.Sprintf(reasonRef, requested)}
	}
	matches := slices.DeleteFunc(d.Provisions(), func(held Provision) bool {
		return !compatible(held, name, version)
	})
	if index := slices.IndexFunc(matches, func(held Provision) bool { return held.Available }); index >= 0 {
		return matches[index], nil
	}
	if len(matches) > 0 {
		return Provision{}, fault.Unavailable{Reason: fmt.Sprintf(reasonOff, matches[0].Provider)}
	}
	return Provision{}, fault.NotFound{What: fmt.Sprintf(whatInterface, requested)}
}

func (d *declarationBook) RequireFree(
	offer contribution.Offer,
) error {
	taken := d.Provisions()
	for _, provided := range offer.Provides {
		name, version, _ := splitRef(provided.Ref)
		index := slices.IndexFunc(taken, func(held Provision) bool {
			return held.Available && held.Provider != offer.ID && sameMajor(held, name, version)
		})
		if index >= 0 {
			return verdict.Refuse(fmt.Sprintf(reasonTaken, name, versionSeparator, major(version), taken[index].Provider))
		}
	}
	return nil
}

func (d *declarationBook) byInterface(
	a Provision,
	b Provision,
) int {
	return cmp.Or(cmp.Compare(a.Interface, b.Interface), d.compare(a.Provider, b.Provider))
}
