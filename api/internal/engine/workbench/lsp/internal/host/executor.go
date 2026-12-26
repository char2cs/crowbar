package host

import (
	"context"
	"encoding/json"
)

type executor interface {
	CanExecute(
		command string,
	) bool
	ExecuteCommand(
		ctx context.Context,
		params any,
	) (json.RawMessage, []json.RawMessage, error)
}
