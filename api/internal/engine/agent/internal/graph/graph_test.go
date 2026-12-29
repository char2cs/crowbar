package graph_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/terminal"

	modeltelemetry "github.com/char2cs/crowbar/api/internal/domain/agent"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/telemetry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type silentTexts struct {
	prompt.Texts
	prompt.Handoff
}

func (silentTexts) Wrapper() string {
	return ""
}

func (silentTexts) ResumeWrapper() string {
	return ""
}

func (silentTexts) Lineage() string {
	return ""
}

type noReports struct {
	telemetry.Chat
}

func (noReports) FindAll(
	context.Context,
) (
	[]modeltelemetry.ChatTelemetry,
	error,
) {
	return nil, nil
}

type unusedHost struct {
	env.BinPath
	env.Paths
}

type unusedLedger struct {
	ledger.Ledger
}

type unusedTerminal struct {
	terminal.Host
}

type unusedHookURL struct {
	hook.URL
}

func build(
	t *testing.T,
) *graph.Built {
	t.Helper()
	built, err := graph.Build(t.Context(), port.Set{
		Home: t.TempDir(), Now: time.Now, PromptTexts: silentTexts{}, HandoffTexts: silentTexts{}, ChatTelemetry: noReports{},
		BinPath: unusedHost{}, Paths: unusedHost{}, Ledger: unusedLedger{}, Terminal: unusedTerminal{}, HookURL: unusedHookURL{},
	}, &store.Store{})
	require.NoError(t, err)
	return built
}

func TestPromptBasics_InjectionsAndSigilsStartEmpty(t *testing.T) {
	built := build(t)

	remainder, found := built.Injections.ConsumeInjectedPrefix("r1", "text")

	assert.False(t, found)
	assert.Equal(t, "text", remainder)
	assert.Equal(t, "text", built.Sigils.Guard(nil, "", "r1", "text"))
	_, waiting := built.Desk.Pending("ask-1", "t1")
	assert.False(t, waiting)
}
