package startup_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve/startup"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/require"
)

func TestApiserveStartStart(t *testing.T) {
	tests := []struct {
		name       string
		cfg        spawnsite.SpawnConfig
		provider   string
		wantNoConn bool
	}{
		{name: "transport disabled", cfg: spawnsite.SpawnConfig{NoAPITransport: true}, provider: "codex", wantNoConn: true},
		{name: "provider declares no api serve", cfg: spawnsite.SpawnConfig{}, provider: "claude", wantNoConn: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conns := startup.NewConns()
			start := startup.NewStart(tc.cfg, startup.FakePlan{}, conns, startup.FakeOrigins{}.Origin, startup.ForkWith(startup.FakeBinPath{}))
			d := startup.ShippedDescriptor(t, tc.provider)
			conn, _, err := start.Start(context.Background(), "r1", d, template.Values{ChatID: "t1"})
			require.NoError(t, err)
			require.Equal(t, tc.wantNoConn, conn == nil)
		})
	}
}
