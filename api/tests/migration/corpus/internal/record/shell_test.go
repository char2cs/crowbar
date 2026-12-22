package record_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"
)

func TestShellFilesAreValidJSON(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	names := []string{
		"settings.json", "layout.json", "review-viewed.json", "sidebar.json",
		"chosen-spaces.json", "editor-drafts.json", "window.json", "hosts.json", "host-notes.json",
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(filepath.Join(home, "shell", name))
			require.NoError(t, err)
			require.True(t, json.Valid(data))
		})
	}
}

func TestLayoutHoldsAReviewTabOfAChat(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	data, err := os.ReadFile(filepath.Join(home, "shell", "layout.json"))
	require.NoError(t, err)
	var layout struct {
		Tabs []struct {
			Panes map[string]struct {
				Type   string            `json:"type"`
				Params map[string]string `json:"params"`
			} `json:"panes"`
		} `json:"tabs"`
	}
	require.NoError(t, json.Unmarshal(data, &layout))
	pane := layout.Tabs[0].Panes["review"]
	require.Equal(t, "core.review", pane.Type)
	require.Equal(t, 1, probe.Count(t, probe.StateFile(home, "store", "agent_chat.db"), "SELECT COUNT(*) FROM agent_chats_read WHERE id = ?", pane.Params["chatId"]))
}
