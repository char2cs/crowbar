package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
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
	Get(
		ctx context.Context,
		id string,
	) (
		*domainoperation.Operation,
		error,
	)
	BeginAttempt(
		ctx context.Context,
		id string,
	) (
		idempotency.Key,
		error,
	)
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Remove(
		ctx context.Context,
		owner extension.ID,
		space string,
		key domainfolder.Key,
	) error
	Exists(
		path string,
	) (
		bool,
		error,
	)
	Drop(
		ctx context.Context,
		space string,
		thread thread.ID,
		working threadview.Working,
	) error
}
