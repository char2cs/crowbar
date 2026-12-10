package agent_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mcpinject"
)

func TestHookListener_FeedsTheInjectorTheHookURLOfTheHome(t *testing.T) {
	w := newWorld(t)
	tmp := t.TempDir()

	injection, err := agent.StagesOf(w.agent).Injector.Inject(t.Context(), mcpinject.Request{
		RunnerID: "r1", ProviderID: claude, TmpDir: tmp,
	})

	require.NoError(t, err)
	require.Len(t, injection.Args, 2)
	config, err := os.ReadFile(injection.Args[1])
	require.NoError(t, err)
	assert.Contains(t, string(config), "http://127.0.0.1:7777/"+filepath.Base(w.home))
	assert.Contains(t, string(config), "extra")
	_, unsupported := agent.StagesOf(w.agent).Injector.Inject(t.Context(), mcpinject.Request{ProviderID: "nope"})
	require.ErrorIs(t, unsupported, mcpinject.ErrUnsupported)
}
