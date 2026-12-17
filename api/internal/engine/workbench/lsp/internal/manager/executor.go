package manager

import (
	"context"
	"encoding/json"
)

type Executor interface {
	CanExecute(
		command string,
	) bool
	ExecuteCommand(
		ctx context.Context,
		params any,
	) (json.RawMessage, []json.RawMessage, error)
}
