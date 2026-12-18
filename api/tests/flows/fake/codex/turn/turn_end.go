package turn

import (
	"context"
	"errors"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"
)

var ErrInterrupted = errors.New("codex: turn interrupted")

type TurnEnd struct {
	Status  string
	Message *string
	Reason  string
	Kind    string
	Detail  string
}

func (e *TurnEnd) Error() string {
	return "codex: turn ended " + e.Status
}

func (e *TurnEnd) failure() map[string]any {
	return map[string]any{
		"message":           e.Reason,
		"codexErrorInfo":    e.errorInfo(),
		"additionalDetails": NilIfEmpty(e.Detail),
	}
}

func (e *TurnEnd) errorInfo() any {
	if e.Kind == "" {
		return nil
	}
	code, err := strconv.Atoi(e.Kind)
	if err != nil {
		return e.Kind
	}
	return map[string]any{"httpConnectionFailed": map[string]any{"httpStatusCode": code}}
}

func NilIfEmpty(
	value string,
) any {
	if value == "" {
		return nil
	}
	return value
}

func EndOf(
	ctx context.Context,
	played error,
) (
	end TurnEnd,
	err error,
) {
	var ended *TurnEnd
	switch {
	case played == nil:
		return TurnEnd{Status: wire.StatusCompleted}, nil
	case errors.As(played, &ended):
		return *ended, nil
	case errors.Is(context.Cause(ctx), ErrInterrupted):
		return TurnEnd{Status: wire.StatusInterrupted}, nil
	}
	return TurnEnd{}, played
}
