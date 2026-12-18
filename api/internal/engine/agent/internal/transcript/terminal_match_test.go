package transcript_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
)

func TestTerminalMatch_AScreenIsMatchedAgainstItsProvidersDescriptor(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.screens = fakeScreens{
		known:  true,
		notice: terminal.Notice{Kind: terminal.NoticeUsageLimit, Needle: "limit hit"},
		prompt: terminal.Prompt{Kind: "workspace_trust", Needle: "trust this folder"},
	}
	f.build()

	notice, ok := f.ingest.MatchTerminalNotice(t.Context(), testProvider, "limit hit")
	require.True(t, ok)
	assert.Equal(t, terminal.NoticeUsageLimit, notice.Kind)
	_, ok = f.ingest.MatchTerminalNotice(t.Context(), testProvider, "something else")
	assert.False(t, ok)

	prompt, ok := f.ingest.MatchTerminalPrompt(t.Context(), testProvider, "trust this folder")
	require.True(t, ok)
	assert.Equal(t, "workspace_trust", prompt.Kind)
	_, ok = f.ingest.MatchTerminalPrompt(t.Context(), testProvider, "something else")
	assert.False(t, ok)
}

func TestTerminalMatch_AProviderNoDescriptorKnowsMatchesNothing(
	t *testing.T,
) {
	f := newIngestFixture(t)
	f.screens = fakeScreens{known: false, notice: terminal.Notice{Needle: "x"}, prompt: terminal.Prompt{Needle: "x"}}
	f.build()

	_, ok := f.ingest.MatchTerminalNotice(t.Context(), "no-such-provider", "x")
	assert.False(t, ok)
	_, ok = f.ingest.MatchTerminalPrompt(t.Context(), "no-such-provider", "x")
	assert.False(t, ok)
}
