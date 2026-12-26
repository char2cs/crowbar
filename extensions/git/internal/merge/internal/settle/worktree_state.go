package settle

import (
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

func stopMarkers() []string {
	return []string{"rebase-merge", "rebase-apply", "MERGE_HEAD", "SQUASH_HEAD", "CHERRY_PICK_HEAD"}
}

type worktreeState struct {
	markers  map[string]bool
	Unmerged bool
	err      error
}

func (m settler) snapshot(dir string) (state worktreeState) {
	gitDir := m.session.GitDir(dir)
	state.markers = map[string]bool{}
	for _, marker := range stopMarkers() {
		state.markers[marker] = m.session.Exists(filepath.Join(gitDir, marker))
	}
	result, err := m.session.Run(dir, "ls-files", "--unmerged")
	if err == nil {
		err = cli.RequireSuccess("ls-files --unmerged", result)
	}
	state.err = err
	state.Unmerged = strings.TrimSpace(result.Stdout) != ""
	return state
}

func (s worktreeState) startedSince(before worktreeState) bool {
	for marker, present := range s.markers {
		if present && !before.markers[marker] {
			return true
		}
	}
	return false
}
