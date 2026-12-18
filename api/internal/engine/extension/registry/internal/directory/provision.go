package directory

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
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
	Provider  domain.ExtensionID
	Available bool
	Functions []contribution.Function
	Events    []contribution.Event
}

func (d *Declarations) Provisions() (
	all []Provision,
) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.provisions()
}

func (d *Declarations) provisions() (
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
	slices.SortFunc(all, byInterface)
	return all
}

func (d *Declarations) Route(
	requested string,
) (
	Provision,
	error,
) {
	name, version, ok := splitRef(requested)
	if !ok {
		return Provision{}, model.Invalid{Reason: fmt.Sprintf(reasonRef, requested)}
	}
	matches := slices.DeleteFunc(d.Provisions(), func(held Provision) bool {
		return !compatible(held, name, version)
	})
	if index := slices.IndexFunc(matches, func(held Provision) bool { return held.Available }); index >= 0 {
		return matches[index], nil
	}
	if len(matches) > 0 {
		return Provision{}, model.Unavailable{Reason: fmt.Sprintf(reasonOff, matches[0].Provider)}
	}
	return Provision{}, model.NotFound{What: fmt.Sprintf(whatInterface, requested)}
}

func (d *Declarations) RequireFree(
	offer contribution.Offer,
) error {
	taken := d.Provisions()
	for _, provided := range offer.Provides {
		name, version, _ := splitRef(provided.Ref)
		index := slices.IndexFunc(taken, func(held Provision) bool {
			return held.Available && held.Provider != offer.ID && sameMajor(held, name, version)
		})
		if index >= 0 {
			return model.Refused{Reason: fmt.Sprintf(reasonTaken, name, versionSeparator, major(version), taken[index].Provider)}
		}
	}
	return nil
}

func (d *Declarations) ValidateRefs(
	offer contribution.Offer,
) error {
	for _, provided := range offer.Provides {
		if _, _, ok := splitRef(provided.Ref); !ok {
			return model.Invalid{Reason: fmt.Sprintf(reasonRef, provided.Ref)}
		}
	}
	return nil
}

func byInterface(
	a Provision,
	b Provision,
) int {
	return cmp.Or(cmp.Compare(a.Interface, b.Interface), cmp.Compare(a.Provider, b.Provider))
}
