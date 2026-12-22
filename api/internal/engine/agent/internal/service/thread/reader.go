package thread

import (
	"context"

	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
)

type Reader interface {
	Get(
		ctx context.Context,
		id string,
	) (
		record.Record,
		error,
	)
	List(
		ctx context.Context,
		spaceID string,
	) (
		[]record.Record,
		error,
	)
	Snapshot(
		ctx context.Context,
		space string,
	) (
		threads []record.Record,
		offset int64,
		err error,
	)
	State(
		ctx context.Context,
		id string,
	) (
		string,
		error,
	)
	Deleted(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
	IsWorking(
		id domainthread.ID,
	) bool
	Cwd(
		ctx context.Context,
		id string,
	) (
		string,
		error,
	)
}
