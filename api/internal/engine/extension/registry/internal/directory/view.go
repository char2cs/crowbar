package directory

import (
	"encoding/json"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func (d *Declarations) Template(
	id domain.ExtensionID,
	name string,
) (
	command launch.Command,
	declared bool,
) {
	held, _ := d.Lookup(id)
	template, declared := held.Offer.Templates[name]
	if !declared {
		return launch.Command{}, false
	}
	return launch.Command{
		Program:     template.Program,
		DenyArgs:    slices.Clone(template.DenyArgs),
		AllowConfig: slices.Clone(template.AllowConfig),
		Env:         slices.Clone(template.Env),
	}, true
}

func (d *Declarations) OwnsPanel(
	id domain.ExtensionID,
	panel string,
) bool {
	held, _ := d.Lookup(id)
	return slices.Contains(panelIDs(held.Offer.Entry.Contributions), panel)
}

func panelIDs(
	declared contribution.Set,
) (
	ids []string,
) {
	for _, item := range declared.Views {
		ids = append(ids, item.ID)
	}
	for _, item := range declared.IDETabs {
		ids = append(ids, item.ID)
	}
	for _, item := range declared.Sidebars {
		ids = append(ids, item.ID)
	}
	return ids
}

func (d *Declarations) EventSchema(
	id domain.ExtensionID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	held, _ := d.Lookup(id)
	events := slices.Clone(held.Offer.Emits)
	for _, provided := range held.Offer.Provides {
		events = append(events, provided.Events...)
	}
	index := slices.IndexFunc(events, func(item contribution.Event) bool { return item.Name == name })
	if index < 0 {
		return nil, false
	}
	return slices.Clone(events[index].Schema), true
}

func (d *Declarations) Entry(
	id domain.ExtensionID,
) (
	entry contribution.Entry,
	declared bool,
) {
	held, declared := d.Lookup(id)
	if !declared {
		return contribution.Entry{}, false
	}
	return held.Offer.Entry, true
}

func (d *Declarations) Settings(
	id domain.ExtensionID,
) []contribution.Setting {
	held, _ := d.Lookup(id)
	return slices.Clone(held.Offer.Entry.Contributions.Settings)
}

func (d *Declarations) Uses(
	id domain.ExtensionID,
) []string {
	held, _ := d.Lookup(id)
	return slices.Clone(held.Offer.Uses)
}

func (d *Declarations) Display(
	id domain.ExtensionID,
) (
	name string,
	enabled bool,
) {
	held, _ := d.Lookup(id)
	return held.Offer.Entry.Name, held.Available
}

func (d *Declarations) On(
	id domain.ExtensionID,
) bool {
	held, declared := d.Lookup(id)
	return declared && held.Available
}
