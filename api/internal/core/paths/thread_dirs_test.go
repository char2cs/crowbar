package paths_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/paths"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"
)

var _ env.Paths = paths.NewThreadDirs()

func TestThreadDirs_MatchThePackageFunctions(t *testing.T) {
	const home = "/h"
	dirs := paths.NewThreadDirs()
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"attachments", dirs.AttachmentsDir(home, "t1"), paths.AttachmentsDir(home, "t1")},
		{"relay", dirs.RelayDir(home, "t1"), paths.RelayDir(home, "t1")},
		{"runner", dirs.RunnerDir(home, "t1", "r1", "claude"), "/h/threads/t1/runners/r1-claude"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.got)
		})
	}
}
