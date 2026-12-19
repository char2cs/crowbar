package extension

import (
	"context"
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Operations interface {
	Start(
		ctx context.Context,
		_ domain.ExtensionID,
		space string,
		kind domainoperation.Kind,
		label string,
		folder domainfolder.Key,
		thread domain.ThreadID,
		origin domain.Origin,
	) (
		id string,
		err error,
	)
	Renew(
		ctx context.Context,
		id string,
	) error
	SaveState(
		ctx context.Context,
		id string,
		state json.RawMessage,
	) error
	Cancelled(
		ctx context.Context,
		id string,
	) (
		bool,
		error,
	)
	Succeed(
		ctx context.Context,
		id string,
		text string,
	) error
	Fail(
		ctx context.Context,
		id string,
		reason string,
	) error
}
