package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type ThreadDeletion interface {
	OpenOfThread(
		ctx context.Context,
		thread string,
	) (
		[]domainoperation.Operation,
		error,
	)
	Cancel(
		ctx context.Context,
		id string,
	) (
		domainoperation.Operation,
		error,
	)
	Drop(
		ctx context.Context,
		space string,
		thread thread.ID,
		working threadview.Working,
	) error
}
