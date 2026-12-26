package interop

import (
	"context"
	"errors"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const ownedSeparator = "."

func (i *served) Available(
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

func (i *served) Catalogue() (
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
	for _, emitted := range provision.Events {
		events = append(events, emitted.Name)
	}
	return interopport.InteropEntry{
		Iface:     provision.Interface,
		Functions: functions,
		Events:    events,
		Provider:  provision.Provider,
		Available: provision.Available,
	}
}

func (i *served) Admits(
	ctx context.Context,
	subscriber extension.ID,
	name string,
) (
	admitted bool,
	err error,
) {
	if event.Name(name).IsEngine() {
		return true, nil
	}
	provisions := i.providing(name)
	if len(provisions) == 0 {
		return strings.HasPrefix(name, subscriber.String()+ownedSeparator), nil
	}
	for _, provision := range provisions {
		admitted, err = i.entitled(ctx, subscriber, provision)
		if admitted || err != nil {
			return admitted, err
		}
	}
	return false, nil
}

func (i *served) entitled(
	ctx context.Context,
	subscriber extension.ID,
	provision registry.Provision,
) (
	entitled bool,
	err error,
) {
	if provision.Provider == subscriber {
		return true, nil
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

func (i *served) providing(
	name string,
) (
	provisions []registry.Provision,
) {
	for _, candidate := range i.directory.Catalogue().Interfaces {
		if candidate.Available && declares(candidate, name) {
			provisions = append(provisions, candidate)
		}
	}
	return provisions
}

func declares(
	provision registry.Provision,
	name string,
) (
	declared bool,
) {
	for _, held := range provision.Events {
		if held.Name == name {
			return true
		}
	}
	return false
}
