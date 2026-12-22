package corpus_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/plan"

	"github.com/stretchr/testify/require"
)

func TestTallyKeepsSkippedChatsOutOfThreads(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	stored := probe.Count(t, probe.StateFile(home, "store", "agent_chat.db"), "SELECT COUNT(*) FROM agent_chats_read")
	require.Equal(t, stored, counts.Threads+counts.Skipped)

	_, more := probe.Generate(t, plan.Spec{Seed: 1, Threads: probe.SmallThreads + 25})
	require.Equal(t, counts.Skipped, more.Skipped)
	require.Equal(t, counts.Threads+25, more.Threads)
}

func TestTallyCountsFilesByKind(t *testing.T) {
	t.Parallel()
	_, counts := probe.Small(t)
	cases := []struct {
		name string
		got  int
		want int
	}{
		{"attachments", counts.Attachments, 1},
		{"relay files", counts.RelayFiles, 1},
		{"prompt files", counts.PromptFiles, 1},
		{"terminal buffers", counts.TerminalBuffers, counts.TerminalThreads},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, tc.got)
		})
	}
}
