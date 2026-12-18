package turn

import (
	"context"
	"errors"
	"strconv"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/wire"
)

var ErrInterrupted = errors.New("codex: turn interrupted")

type End struct {
	Status  string
	Message *string
	Reason  string
	Kind    string
	Detail  string
}

func (e *End) Error() string {
	return "codex: turn ended " + e.Status
}

func (e *End) failure() map[string]any {
	return map[string]any{
		"message":           e.Reason,
		"codexErrorInfo":    e.errorInfo(),
		"additionalDetails": NilIfEmpty(e.Detail),
	}
}

func (e *End) errorInfo() any {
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
	end End,
	err error,
) {
	var ended *End
	switch {
	case played == nil:
		return End{Status: wire.StatusCompleted}, nil
	case errors.As(played, &ended):
		return *ended, nil
	case errors.Is(context.Cause(ctx), ErrInterrupted):
		return End{Status: wire.StatusInterrupted}, nil
	}
	return End{}, played
}
