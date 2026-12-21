package contract

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (i *Interop) Available(
	consumer extension.ID,
	iface string,
) (
	available bool,
) {
	ref, listed := i.usedRef(consumer, iface)
	if !listed {
		return false
	}
	_, err := i.directory.Route(ref)
	return err == nil
}

func (i *Interop) Catalogue() (
	entries []interopport.InteropEntry,
) {
	for _, provision := range i.directory.Catalogue().Interfaces {
		entries = append(entries, entryOf(provision))
	}
	return entries
}

func entryOf(
	provision registry.Provision,
) (
	entry interopport.InteropEntry,
) {
	functions := make([]string, 0, len(provision.Functions))
	for _, function := range provision.Functions {
		functions = append(functions, function.Name)
	}
	events := make([]string, 0, len(provision.Events))
	for _, event := range provision.Events {
		events = append(events, event.Name)
	}
	return interopport.InteropEntry{
		Iface:     provision.Interface,
		Functions: functions,
		Events:    events,
		Provider:  provision.Provider,
		Available: provision.Available,
	}
}

func (i *Interop) Admits(
	ctx context.Context,
	subscriber extension.ID,
	event string,
) (
	admitted bool,
	err error,
) {
	provision, provided := i.providing(event)
	if !provided {
		return false, nil
	}
	if _, listed := i.usedRef(subscriber, provision.Interface); !listed {
		return false, nil
	}
	err = i.grants.Check(ctx, subscriber, registry.UseCapability(provision.Interface))
	var denied verdict.Denied
	if errors.As(err, &denied) {
		return false, nil
	}
	if err != nil {
		return false, wrapGrant(provision.Interface, err)
	}
	return true, nil
}

func (i *Interop) providing(
	event string,
) (
	provision registry.Provision,
	found bool,
) {
	for _, candidate := range i.directory.Catalogue().Interfaces {
		if candidate.Available && declares(candidate, event) {
			return candidate, true
		}
	}
	return provision, false
}

func declares(
	provision registry.Provision,
	event string,
) (
	declared bool,
) {
	for _, held := range provision.Events {
		if held.Name == event {
			return true
		}
	}
	return false
}
