package importer

import (
	"context"

	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type Finder interface {
	Existing(
		ctx context.Context,
		id string,
	) (
		record threadrecord.Record,
		found bool,
		err error,
	)
}
