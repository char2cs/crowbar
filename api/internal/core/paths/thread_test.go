package paths_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/paths"
)

func TestThreadPaths(t *testing.T) {
	const home = "/h"
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"thread", paths.ThreadDir(home, "t1"), "/h/threads/t1"},
		{"attachments", paths.AttachmentsDir(home, "t1"), "/h/threads/t1/attachments"},
		{"relay", paths.RelayDir(home, "t1"), "/h/threads/t1/relay"},
		{"terminal", paths.TerminalDir(home, "t1"), "/h/threads/t1/terminal"},
		{"runner", paths.RunnerDir(home, "t1", "r1", "claude"), "/h/threads/t1/runners/r1-claude"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.got)
		})
	}
}
