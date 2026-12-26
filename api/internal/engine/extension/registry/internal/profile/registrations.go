package profile

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/directory"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type registrations interface {
	Find(
		ctx context.Context,
		id extension.ID,
	) (
		*record.Entry,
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
}
