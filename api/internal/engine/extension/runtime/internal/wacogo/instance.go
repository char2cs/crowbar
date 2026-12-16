package wacogo

import (
	"context"
	"errors"
	"fmt"

	"github.com/tetratelabs/wazero/experimental"
)

const (
	instantiateAction  = "instantiate"
	bindGuestFailure   = "bind guest: %w"
	unknownExportError = "%w: %s"
)

type Instance struct {
	guest    Guest
	imports  Imports
	handles  *handleSet
	releases []func(context.Context) error
}

func newInstance(
	ctx context.Context,
	loader *Loader,
	module *LoaderModule,
	imports Imports,
	memory *MemoryAccount,
) (
	instance *Instance,
	err error,
) {
	if err = requireImports(imports); err != nil {
		return nil, err
	}
	handles := newHandleSet()
	instance = &Instance{imports: handles.wrap(imports), handles: handles}
	ctx = WithImports(ctx, instance.imports)
	err = guard(instantiateAction, func() error {
		return instance.assemble(ctx, loader, module, memory)
	})
	if err != nil {
		return nil, errors.Join(err, instance.Close(ctx))
	}
	return instance, nil
}

func (instance *Instance) assemble(
	ctx context.Context,
	loader *Loader,
	module *LoaderModule,
	memory *MemoryAccount,
) (
	err error,
) {
	caller, err := loader.bindings.wallClock.Instantiate(ctx, ctxWallClock{})
	if err != nil {
		return err
	}
	instance.releases = append(instance.releases, caller.Close)
	hosts, err := loader.openHosts(ctx)
	if err != nil {
		return err
	}
	instance.releases = append(instance.releases, hosts.Close)
	component, err := module.component.Instantiate(experimental.WithMemoryAllocator(ctx, memory), hosts.Options()...)
	if err != nil {
		return err
	}
	instance.releases = append(instance.releases, component.Close)
	if instance.guest, err = BindGuest(caller, component); err != nil {
		return fmt.Errorf(bindGuestFailure, err)
	}
	return nil
}

func (instance *Instance) Call(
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
	callCtx := WithImports(ctx, instance.imports)
	err = guard(export, func() (callErr error) {
		results, callErr = call(callCtx, instance.guest, args)
		return classify(export, callErr)
	})
	if err != nil {
		return nil, instance.releaseOnCrash(ctx, err)
	}
	return results, nil
}

func (instance *Instance) releaseOnCrash(
	ctx context.Context,
	err error,
) (
	failure error,
) {
	var crash *InstanceCrashError
	if !errors.As(err, &crash) {
		return err
	}
	if releaseErr := instance.handles.releaseAll(ctx); releaseErr != nil {
		return errors.Join(err, releaseErr)
	}
	return err
}

func (instance *Instance) Held() (held bool) {
	return instance.handles.held()
}

func (instance *Instance) Close(ctx context.Context) (err error) {
	err = instance.handles.releaseAll(ctx)
	for index := len(instance.releases) - 1; index >= 0; index-- {
		err = errors.Join(err, instance.releases[index](ctx))
	}
	instance.releases = nil
	return err
}
