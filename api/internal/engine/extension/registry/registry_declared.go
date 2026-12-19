package registry

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

func (r *Registry) Template(
	id extension.ID,
	name string,
) (
	command broker.Command,
	declared bool,
) {
	held, _ := r.lookup(id)
	template, declared := held.offer.Templates[name]
	if !declared {
		return broker.Command{}, false
	}
	return broker.Command{
		Program:     template.Program,
		DenyArgs:    slices.Clone(template.DenyArgs),
		AllowConfig: slices.Clone(template.AllowConfig),
		Env:         slices.Clone(template.Env),
	}, true
}

func (r *Registry) OwnsPanel(
	id extension.ID,
	panel string,
) bool {
	held, _ := r.lookup(id)
	return slices.Contains(panelIDs(held.offer.Entry.Contributions), panel)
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

func (r *Registry) EventSchema(
	id extension.ID,
	name string,
) (
	schema json.RawMessage,
	declared bool,
) {
	held, _ := r.lookup(id)
	events := slices.Clone(held.offer.Emits)
	for _, provided := range held.offer.Provides {
		events = append(events, provided.Events...)
	}
	index := slices.IndexFunc(events, func(item Event) bool { return item.Name == name })
	if index < 0 {
		return nil, false
	}
	return slices.Clone(events[index].Schema), true
}

func (r *Registry) Installed() []extension.ID {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return slices.Sorted(maps.Keys(r.declared))
}

func (r *Registry) Entry(
	id extension.ID,
) (
	entry Entry,
	declared bool,
) {
	held, declared := r.lookup(id)
	if !declared {
		return Entry{}, false
	}
	return held.offer.Entry, true
}
