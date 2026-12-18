package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

const spacesListFailure = "contract: list spaces: %w"

type Spaces struct {
	reader port.SpaceReader
}

func NewSpaces(
	reader port.SpaceReader,
) *Spaces {
	return &Spaces{reader: reader}
}

func (s *Spaces) Get(
	ctx context.Context,
	id string,
) (
	result wit.Result[wit.SpaceInfo, wit.Error],
	err error,
) {
	stored, err := s.reader.Get(ctx, id)
	if err != nil {
		return wit.Result[wit.SpaceInfo, wit.Error]{Err: foldersFailure(err), Failed: true}, nil
	}
	return wit.Result[wit.SpaceInfo, wit.Error]{Ok: wireSpace(stored)}, nil
}

func (s *Spaces) List(
	ctx context.Context,
) (
	listed []wit.SpaceInfo,
	err error,
) {
	stored, err := s.reader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf(spacesListFailure, err)
	}
	listed = make([]wit.SpaceInfo, 0, len(stored))
	for _, one := range stored {
		listed = append(listed, wireSpace(one))
	}
	return listed, nil
}
