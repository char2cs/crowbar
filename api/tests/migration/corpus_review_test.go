package migration_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReviewThreadsAndViewedMarksPointAtWorkspaces(t *testing.T) {
	t.Parallel()
	home, counts := smallCorpus(t)
	reviews := stateFile(home, "store", "review_thread.db")
	require.Equal(t, counts.ReviewThreads, count(t, reviews, "SELECT COUNT(*) FROM read_review_threads"))
	require.Len(t, storedEvents(t, stateFile(home, "events", "review_thread.db")), counts.ReviewThreads)

	data, err := os.ReadFile(filepath.Join(home, "shell", "review-viewed.json"))
	require.NoError(t, err)
	var viewed map[string]map[string]string
	require.NoError(t, json.Unmarshal(data, &viewed))
	marks := 0
	for workspace, files := range viewed {
		known := count(t, stateFile(home, "store", "workspace.db"), "SELECT COUNT(*) FROM read_workspaces WHERE id = ?", workspace)
		require.Equal(t, 1, known)
		marks += len(files)
	}
	require.Equal(t, counts.ViewedMarks, marks)
}
