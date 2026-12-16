package storm

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/api/middleware/idempotency"
	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

var (
	ErrDiverged = errors.New("storm: the same key answered differently")
	ErrEffect   = errors.New("storm: the second call changed what the first one stored")
)

type Caller interface {
	Do(ctx context.Context, request binding.Request) (client.Response, error)
}

type Resolver interface {
	Resolve(version engine.APIVersion, action string, args map[string]any) (binding.Request, error)
}

func Send(
	ctx context.Context,
	caller Caller,
	request binding.Request,
	key string,
) (
	response client.Response,
	err error,
) {
	keyed := request
	keyed.Header = request.Header.Clone()
	if keyed.Header == nil {
		keyed.Header = http.Header{}
	}
	keyed.Header.Set(idempotency.Header, key)
	response, err = caller.Do(ctx, keyed)
	if err != nil {
		return client.Response{}, fmt.Errorf("send %s %s: %w", request.Method, request.Path, err)
	}
	return response, nil
}

func SameAnswer(
	first client.Response,
	second client.Response,
) error {
	if first.Status == second.Status && bytes.Equal(first.Body, second.Body) {
		return nil
	}
	return fmt.Errorf("same answer: first %d %s, second %d %s: %w", first.Status, first.Body, second.Status, second.Body, ErrDiverged)
}
