package inventory

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

type registrations interface {
	List(
		ctx context.Context,
	) (
		[]*record.Entry,
		error,
	)

	ListGrants(
		ctx context.Context,
		id extension.ID,
	) (
		[]grant.Grant,
		error,
	)

	Lookup(
		id extension.ID,
	) (
		directory.Declaration,
		bool,
	)

	Installed() []extension.ID

	Tools(
		id extension.ID,
	) []tool.Definition
}
