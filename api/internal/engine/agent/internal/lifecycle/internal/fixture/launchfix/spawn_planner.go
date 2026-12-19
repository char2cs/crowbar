package launchfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
)

type FakeInjector struct {
	Injection mcpinject.Injection
	Err       error
	Requests  []mcpinject.Request
}

func (i *FakeInjector) Inject(
	_ context.Context,
	req mcpinject.Request,
) (
	mcpinject.Injection,
	error,
) {
	i.Requests = append(i.Requests, req)
	return i.Injection, i.Err
}
