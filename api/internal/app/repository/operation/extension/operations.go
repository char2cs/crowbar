package extension

import (
	"context"
	"encoding/json"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	domainorigin "github.com/char2cs/crowbar/api/internal/domain/origin"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Operations interface {
	Start(
		ctx context.Context,
		_ domainextension.ID,
		space string,
		kind domainoperation.Kind,
		label string,
		folder domainfolder.Key,
		thread domainthread.ID,
		origin domainorigin.Origin,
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
