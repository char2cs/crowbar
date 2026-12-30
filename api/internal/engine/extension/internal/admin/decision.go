package admin

import (
	"context"
	"os"

	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Decision interface {
	Accept(
		ctx context.Context,
		id extension.ID,
		decision registry.Decision,
	) error
	Review(
		ctx context.Context,
		id extension.ID,
	) (
		digest string,
		err error,
	)
	Waiting(
		ctx context.Context,
		id extension.ID,
	) (
		review notice.Review[registry.Entry],
		found bool,
		err error,
	)
	Open(
		id extension.ID,
		rel string,
	) (
		*os.File,
		error,
	)
	UIDigest(
		id extension.ID,
	) (
		digest map[string]string,
		err error,
	)
}
