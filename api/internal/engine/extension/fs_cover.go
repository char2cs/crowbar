package extension

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	extensionspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const parentSegment = ".."

type fsCover struct {
	grants *registry.Grants
	spaces extensionspace.SpaceReader
}

func (c fsCover) CoversPath(
	ctx context.Context,
	owner domain.ExtensionID,
	path string,
) bool {
	return c.granted(ctx, owner) && c.insideSpace(ctx, path)
}

func (c fsCover) granted(
	ctx context.Context,
	owner domain.ExtensionID,
) bool {
	readable := c.grants.Check(ctx, owner, registry.FSReadCapability) == nil
	writable := c.grants.Check(ctx, owner, registry.FSReadWriteCapability) == nil
	return readable || writable
}

func (c fsCover) insideSpace(
	ctx context.Context,
	path string,
) bool {
	spaces, err := c.spaces.List(ctx)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(spaces, func(held space.Space) bool {
		return within(held.Root, path)
	})
}

func within(
	root string,
	path string,
) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	escapes := relative == parentSegment || strings.HasPrefix(relative, parentSegment+string(filepath.Separator))
	return !escapes
}
