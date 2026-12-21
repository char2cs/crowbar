package spacehost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const spacesListFailure = "contract: list spaces: %w"

type Spaces struct {
	reader space.Reader
}

func NewSpaces(
	reader space.Reader,
) *Spaces {
	return &Spaces{reader: reader}
}

func (s *Spaces) Get(
	ctx context.Context,
	id string,
) (
	result witabi.Result[wittypes.SpaceInfo, wittypes.Error],
	err error,
) {
	stored, err := s.reader.Get(ctx, id)
	if err != nil {
		return witabi.Result[wittypes.SpaceInfo, wittypes.Error]{Err: witresult.FoldersFailure(err), Failed: true}, nil
	}
	return witabi.Result[wittypes.SpaceInfo, wittypes.Error]{Ok: wireSpace(stored)}, nil
}

func (s *Spaces) List(
	ctx context.Context,
) (
	listed []wittypes.SpaceInfo,
	err error,
) {
	stored, err := s.reader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf(spacesListFailure, err)
	}
	listed = make([]wittypes.SpaceInfo, 0, len(stored))
	for _, one := range stored {
		listed = append(listed, wireSpace(one))
	}
	return listed, nil
}
