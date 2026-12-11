package mcp

import (
	"context"
	"encoding/json"
)

type coreTool func(
	ctx context.Context,
	caller DispatchCaller,
	args json.RawMessage,
) (
	string,
	error,
)
