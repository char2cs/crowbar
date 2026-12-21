package importer

import (
	"context"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Finder interface {
	Existing(
		ctx context.Context,
		id string,
	) (
		record modelrecord.Record,
		found bool,
		err error,
	)
}
