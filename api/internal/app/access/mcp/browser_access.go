package mcp

import (
	"context"
	"encoding/json"
)

type BrowserAccess interface {
	Do(
		ctx context.Context,
		threadID string,
		op string,
		tabID string,
		args json.RawMessage,
	) (
		result json.RawMessage,
		err error,
	)
	Tabs(
		threadID string,
	) (
		tabs json.RawMessage,
	)
}
