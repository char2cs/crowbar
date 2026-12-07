package command

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/store"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Run func(
	ctx context.Context,
	tx store.Tx,
) (
	domainoperation.Operation,
	error,
)
