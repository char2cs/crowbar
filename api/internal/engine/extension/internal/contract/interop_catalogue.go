package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry"

func (i *Interop) Catalogue() (
	entries []InteropEntry,
) {
	for _, provision := range i.directory.Catalogue().Interfaces {
		entries = append(entries, entryOf(provision))
	}
	return entries
}

func entryOf(
	provision registry.Provision,
) (
	entry InteropEntry,
) {
	events := make([]string, 0, len(provision.Events))
	for _, event := range provision.Events {
		events = append(events, event.Name)
	}
	return InteropEntry{
		Iface:     provision.Interface,
		Functions: provision.Functions,
		Events:    events,
		Provider:  provision.Provider,
		Available: provision.Available,
	}
}
