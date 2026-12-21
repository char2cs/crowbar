package supplier

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	portspace "github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const parentSegment = ".."

type Cover struct {
	Grants *registry.Grants
	Spaces portspace.Reader
}

func (c Cover) CoversPath(
	ctx context.Context,
	owner extension.ID,
	path string,
) bool {
	return c.granted(ctx, owner) && c.insideSpace(ctx, path)
}

func (c Cover) granted(
	ctx context.Context,
	owner extension.ID,
) bool {
	readable := c.Grants.Check(ctx, owner, registry.FSReadCapability) == nil
	writable := c.Grants.Check(ctx, owner, registry.FSReadWriteCapability) == nil
	return readable || writable
}

func (c Cover) insideSpace(
	ctx context.Context,
	path string,
) bool {
	spaces, err := c.Spaces.List(ctx)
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
