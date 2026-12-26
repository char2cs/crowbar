package history_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestTranscriptsBelongToEveryChat(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	ledger := probe.StateFile(home, "store", "chat_ledger.db")
	cases := []struct {
		name  string
		query string
		want  int
	}{
		{"heads", "SELECT COUNT(*) FROM chat_ledger_heads", counts.Threads + counts.Skipped},
		{"bound sessions", "SELECT COUNT(*) FROM chat_ledger_sessions", counts.Threads + counts.Skipped},
		{"rows of a settled turn", "SELECT COUNT(*) FROM chat_ledger WHERE kind = 'turn_ended'", counts.Threads + counts.Skipped},
		{"relays", "SELECT COUNT(*) FROM chat_ledger_relays", counts.RelayFiles},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, tc.want, probe.Count(t, ledger, tc.query))
		})
	}
}

func TestAttachmentsStayWhereTheirTranscriptNamesThem(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	texts := probe.Texts(t, probe.StateFile(home, "store", "chat_ledger.db"),
		"SELECT json_extract(CAST(body AS TEXT), '$.text') FROM chat_ledger WHERE kind = 'user_message' AND json_extract(CAST(body AS TEXT), '$.text') LIKE 'see chats/%'")
	require.Len(t, texts, counts.Attachments)
	for _, text := range texts {
		ref := strings.TrimPrefix(text, "see ")
		_, err := os.Stat(filepath.Join(home, ref))
		require.NoError(t, err)
	}
}

func TestRelayAndPromptFilesSitBesideTheirChat(t *testing.T) {
	t.Parallel()
	home, counts := probe.Small(t)
	for _, kind := range []string{"relay", "prompt-requests"} {
		files, err := filepath.Glob(filepath.Join(home, "chats", "*", kind, "*"))
		require.NoError(t, err)
		require.Len(t, files, counts.RelayFiles, kind)
	}
	require.Equal(t, counts.RelayFiles, counts.PromptFiles)
}
