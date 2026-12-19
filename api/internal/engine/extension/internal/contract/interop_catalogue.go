package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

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
	functions := make([]string, 0, len(provision.Functions))
	for _, function := range provision.Functions {
		functions = append(functions, function.Name)
	}
	events := make([]string, 0, len(provision.Events))
	for _, event := range provision.Events {
		events = append(events, event.Name)
	}
	return InteropEntry{
		Iface:     provision.Interface,
		Functions: functions,
		Events:    events,
		Provider:  provision.Provider,
		Available: provision.Available,
	}
}
