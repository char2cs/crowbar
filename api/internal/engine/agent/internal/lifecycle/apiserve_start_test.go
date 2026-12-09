package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
)

type fakeOrigins struct{}

func (fakeOrigins) Origin(
	_ string,
	_ string,
	_ string,
) protocol.ApidriverOrigin {
	return nil
}

type fakePlan struct{}

func (fakePlan) Steps(
	_ *descriptor.Descriptor,
	_ model.Selection,
) []spawn.Step {
	return nil
}

func (fakePlan) APISteps(
	_ *descriptor.Descriptor,
	_ model.Selection,
) []spawn.Step {
	return nil
}

func (fakePlan) Resolve(
	_ *descriptor.Descriptor,
	selection model.Selection,
) model.Selection {
	return selection
}

func TestApiserveStartStart(t *testing.T) {
	tests := []struct {
		name       string
		cfg        lifecycle.SpawnConfig
		provider   string
		wantNoConn bool
	}{
		{name: "transport disabled", cfg: lifecycle.SpawnConfig{NoAPITransport: true}, provider: "codex", wantNoConn: true},
		{name: "provider declares no api serve", cfg: lifecycle.SpawnConfig{}, provider: "claude", wantNoConn: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conns := newConns()
			start := lifecycle.NewApiserveStart(tc.cfg, fakePlan{}, conns, fakeOrigins{})
			d := shippedDescriptor(t, tc.provider)
			conn, _, err := start.Start(context.Background(), "r1", d, model.TemplateCtx{ChatID: "t1"})
			require.NoError(t, err)
			require.Equal(t, tc.wantNoConn, conn == nil)
		})
	}
}
