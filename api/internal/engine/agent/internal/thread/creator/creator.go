package creator

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Creator interface {
	Create(
		ctx context.Context,
		spec Spec,
	) (
		modelrecord.Record,
		error,
	)
	Existing(
		ctx context.Context,
		id string,
	) (
		existing modelrecord.Record,
		found bool,
		err error,
	)
	Mint(
		ctx context.Context,
		spec Spec,
	) (
		modelrecord.Record,
		error,
	)
}
