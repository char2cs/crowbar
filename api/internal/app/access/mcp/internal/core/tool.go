package core

import (
	"context"
	"encoding/json"

	internalcaller "github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
)

type tool func(
	ctx context.Context,
	caller internalcaller.Caller,
	args json.RawMessage,
) (
	string,
	error,
)
