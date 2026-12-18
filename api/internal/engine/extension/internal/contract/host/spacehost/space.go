package spacehost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const spacesListFailure = "contract: list spaces: %w"

type Spaces interface {
	Get(
		ctx context.Context,
		id string,
	) (
		result runtime.Result[runtime.SpaceInfo, runtime.Error],
		err error,
	)
	List(
		ctx context.Context,
	) (
		listed []runtime.SpaceInfo,
		err error,
	)
}
type spaces struct {
	reader port.SpaceReader
}

func New(
	reader port.SpaceReader,
) Spaces {
	return &spaces{reader: reader}
}

func (s *spaces) Get(
	ctx context.Context,
	id string,
) (
	result runtime.Result[runtime.SpaceInfo, runtime.Error],
	err error,
) {
	stored, err := s.reader.Get(ctx, id)
	if err != nil {
		return runtime.Result[runtime.SpaceInfo, runtime.Error]{Err: outcome.FoldersFailure(err), Failed: true}, nil
	}
	return runtime.Result[runtime.SpaceInfo, runtime.Error]{Ok: wireSpace(stored)}, nil
}

func (s *spaces) List(
	ctx context.Context,
) (
	listed []runtime.SpaceInfo,
	err error,
) {
	stored, err := s.reader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf(spacesListFailure, err)
	}
	listed = make([]runtime.SpaceInfo, 0, len(stored))
	for _, one := range stored {
		listed = append(listed, wireSpace(one))
	}
	return listed, nil
}
