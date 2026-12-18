package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const spacesListFailure = "contract: list spaces: %w"

type Spaces struct {
	reader space.SpaceReader
}

func NewSpaces(
	reader space.SpaceReader,
) *Spaces {
	return &Spaces{reader: reader}
}

func (s *Spaces) Get(
	ctx context.Context,
	id string,
) (
	result runtime.Result[runtime.SpaceInfo, runtime.Error],
	err error,
) {
	stored, err := s.reader.Get(ctx, id)
	if err != nil {
		return runtime.Result[runtime.SpaceInfo, runtime.Error]{Err: foldersFailure(err), Failed: true}, nil
	}
	return runtime.Result[runtime.SpaceInfo, runtime.Error]{Ok: wireSpace(stored)}, nil
}

func (s *Spaces) List(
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
