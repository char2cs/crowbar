package fixture

import (
	"context"
	"errors"

	domainspace "github.com/char2cs/crowbar/api/internal/domain/space"
)

const SpaceRoot = "/work"

var ErrSpaceGone = errors.New("space is gone")

type Roots map[string]string

func (f Roots) Get(
	_ context.Context,
	id string,
) (
	domainspace.Space,
	error,
) {
	root, found := f[id]
	if !found {
		return domainspace.Space{}, ErrSpaceGone
	}
	return domainspace.Space{ID: id, Root: root}, nil
}
