package wacogo

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/partite-ai/wacogo"
)

const (
	instantiateAction  = "instantiate"
	bindGuestFailure   = "bind guest: %w"
	unknownExportError = "%w: %s"
)

type Instance struct {
	guest    Guest
	releases []func(context.Context) error
}

func newInstance(
	ctx context.Context,
	engine *wacogo.Engine,
	bindings *Bindings,
	module *LoaderModule,
	imports Imports,
	log io.Writer,
) (
	instance *Instance,
	err error,
) {
	instance = &Instance{}
	err = guard(instantiateAction, func() error {
		return instance.assemble(ctx, engine, bindings, module, imports, log)
	})
	if err != nil {
		return nil, errors.Join(err, instance.Close(ctx))
	}
	return instance, nil
}

func (instance *Instance) assemble(
	ctx context.Context,
	engine *wacogo.Engine,
	bindings *Bindings,
	module *LoaderModule,
	imports Imports,
	log io.Writer,
) (
	err error,
) {
	stub, err := newInstanceStub(ctx, engine, log)
	if err != nil {
		return err
	}
	instance.releases = append(instance.releases, stub.Close)
	linked, err := bindings.Link(ctx, imports)
	if err != nil {
		return err
	}
	instance.releases = append(instance.releases, linked.Close)
	options := append(stub.Imports(), linked.Options()...)
	component, err := module.component.Instantiate(ctx, options...)
	if err != nil {
		return err
	}
	instance.releases = append(instance.releases, component.Close)
	if instance.guest, err = BindGuest(linked.Caller(), component); err != nil {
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
	err = guard(export, func() (callErr error) {
		results, callErr = call(ctx, instance.guest, args)
		return classify(export, callErr)
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

func (instance *Instance) Close(ctx context.Context) (err error) {
	for index := len(instance.releases) - 1; index >= 0; index-- {
		err = errors.Join(err, instance.releases[index](ctx))
	}
	instance.releases = nil
	return err
}
