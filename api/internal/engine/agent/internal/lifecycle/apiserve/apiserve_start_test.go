package apiserve_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnsite"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/apiprocfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/apiservefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/connfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/surfacefix"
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
			conns := connfix.NewConns()
			start := apiserve.NewStart(tc.cfg, apiservefix.FakePlan{}, conns, apiservefix.FakeOrigins{}, apiprocfix.FakeBinPath{})
			d := surfacefix.ShippedDescriptor(t, tc.provider)
			conn, _, err := start.Start(context.Background(), "r1", d, template.Values{ChatID: "t1"})
			require.NoError(t, err)
			require.Equal(t, tc.wantNoConn, conn == nil)
		})
	}
}
