package offer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type Reviewer interface {
	Waiting(
		ctx context.Context,
		id extension.ID,
	) (
		review notice.Review[registry.Entry],
		found bool,
		err error,
	)

	Review(
		ctx context.Context,
		id extension.ID,
	) (
		digest string,
		err error,
	)
}
