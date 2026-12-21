package loader

import (
	"context"
	"errors"

	"github.com/partite-ai/wacogo"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type linkedHosts struct {
	stub interface {
		Imports() (imports []wacogo.InstantiateOption)
		Close(ctx context.Context) (err error)
	}
	linked *wit.Linked
}

func (hosts *linkedHosts) Options() (options []wacogo.InstantiateOption) {
	return append(hosts.stub.Imports(), hosts.linked.Options()...)
}

func (hosts *linkedHosts) Close(ctx context.Context) (err error) {
	return errors.Join(hosts.linked.Close(ctx), hosts.stub.Close(ctx))
}
