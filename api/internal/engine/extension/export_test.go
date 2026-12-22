package extension

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/containment"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/schedule"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"
)

func engineOf(
	t *testing.T,
	ext Extension,
) *engine {
	t.Helper()
	impl, ok := ext.Process.(*engine)
	require.True(t, ok)
	return impl
}

func UseContainmentClock(
	t *testing.T,
	ext Extension,
	now func() time.Time,
) {
	t.Helper()
	engineOf(t, ext).containment = containment.New(now, func(
		domainextension.ID,
		crash.State,
	) {
	})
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
) interopport.InteropProviders {
	t.Helper()
	return supplier.Router(engineOf(t, ext).serve)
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
	return engineOf(t, ext).operations.Start(ctx, owner, "space-1", "demo.job", "job", "", "", event.UserOrigin())
}
