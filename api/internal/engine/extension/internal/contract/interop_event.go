package contract

import (
	"context"
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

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
