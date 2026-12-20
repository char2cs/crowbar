package instance

import (
	"context"
	"errors"
	"fmt"

	"github.com/tetratelabs/wazero/experimental"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/dispatch/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/loader"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/memory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witguest "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/guest"
)

const (
	bindGuestFailure   = "bind guest: %w"
	unknownExportError = "%w: %s"
)

type running struct {
	guest    witguest.Exports
	imports  wit.Imports
	handles  handles
	releases []func(context.Context) error
}

func (instance *running) assemble(
	ctx context.Context,
	linker loader.Linker,
	module loader.Module,
	account memory.Account,
) (
	err error,
) {
	caller, err := linker.Caller(ctx)
	if err != nil {
		return err
	}
	instance.releases = append(instance.releases, caller.Close)
	hosts, err := linker.Open(ctx)
	if err != nil {
		return err
	}
	instance.releases = append(instance.releases, hosts.Close)
	component, err := module.Instantiate(experimental.WithMemoryAllocator(ctx, account), hosts.Options()...)
	if err != nil {
		return err
	}
	instance.releases = append(instance.releases, component.Close)
	if instance.guest, err = witguest.Bind(caller, component); err != nil {
		return fmt.Errorf(bindGuestFailure, err)
	}
	return nil
}

func (instance *running) Call(
	ctx context.Context,
	export string,
	args ...any,
) (
	results []any,
	err error,
) {
	call, found := guestCallFor(export)
	if !found {
		return nil, fmt.Errorf(unknownExportError, ErrUnknownExport, export)
	}
	callCtx := scope.With(ctx, instance.imports)
	err = crash.Guard(export, func() (callErr error) {
		results, callErr = call(callCtx, instance.guest, args)
		return crash.Classify(export, callErr)
	})
	if err != nil {
		return nil, instance.releaseOnCrash(ctx, err)
	}
	return results, nil
}

func (instance *running) releaseOnCrash(
	ctx context.Context,
	err error,
) (
	failure error,
) {
	var crashed *crash.Error
	if !errors.As(err, &crashed) {
		return err
	}
	if releaseErr := instance.handles.ReleaseAll(ctx); releaseErr != nil {
		return errors.Join(err, releaseErr)
	}
	return err
}

func (instance *running) Held() (held bool) {
	return instance.handles.Held()
}

func (instance *running) Close(ctx context.Context) (err error) {
	err = instance.handles.ReleaseAll(ctx)
	for index := len(instance.releases) - 1; index >= 0; index-- {
		err = errors.Join(err, instance.releases[index](ctx))
	}
	instance.releases = nil
	return err
}
