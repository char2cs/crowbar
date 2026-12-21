package extension

import (
	"context"
	"testing"
	"time"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/interop"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
)

func engineOf(
	t *testing.T,
	ext Extension,
) *extension {
	t.Helper()
	engine, ok := ext.(*extension)
	require.True(t, ok)
	return engine
}

func UseContainmentClock(
	t *testing.T,
	ext Extension,
	now func() time.Time,
) {
	t.Helper()
	engineOf(t, ext).containment = containment.New(now)
}

func NewDispatcher(
	t *testing.T,
	ext Extension,
) schedule.DispatchFunc {
	t.Helper()
	return schedule.DispatchFunc(engineOf(t, ext).dispatch)
}

func NewProviders(
	t *testing.T,
	ext Extension,
) contract.InteropProviders {
	t.Helper()
	return interop.Router(engineOf(t, ext).serve)
}

func StartOperation(
	ctx context.Context,
	t *testing.T,
	ext Extension,
	owner domainextension.ID,
) (
	string,
	error,
) {
	t.Helper()
	return engineOf(t, ext).operations.Start(ctx, owner, "space-1", "demo.job", "job", "", "", origin.User())
}
