package wacogo

import (
	"context"
	"errors"
	"fmt"

	"github.com/partite-ai/wacogo"
)

type guestHosts struct {
	stub   *instanceStub
	linked *Linked
}

func (loader *Loader) openHosts(
	ctx context.Context,
) (
	hosts *guestHosts,
	err error,
) {
	select {
	case loader.building <- struct{}{}:
		defer func() { <-loader.building }()
	case <-ctx.Done():
		return nil, fmt.Errorf(loaderBindFailure, context.Cause(ctx))
	}
	stub, err := newInstanceStub(ctx, loader.engine, loader.log)
	if err != nil {
		return nil, fmt.Errorf(loaderBindFailure, err)
	}
	linked, err := loader.bindings.Link(ctx, dispatchImports())
	if err != nil {
		return nil, errors.Join(fmt.Errorf(loaderBindFailure, err), stub.Close(ctx))
	}
	return &guestHosts{stub: stub, linked: linked}, nil
}

func (hosts *guestHosts) Options() (options []wacogo.InstantiateOption) {
	return append(hosts.stub.Imports(), hosts.linked.Options()...)
}

func (hosts *guestHosts) Close(ctx context.Context) (err error) {
	return errors.Join(hosts.linked.Close(ctx), hosts.stub.Close(ctx))
}
