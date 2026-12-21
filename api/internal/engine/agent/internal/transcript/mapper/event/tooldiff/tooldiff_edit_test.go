package tooldiff_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/internal/fixture/tooldifffix"
)

func TestTooldiffEdit_AStartedEditShowsItsChange(
	t *testing.T,
) {
	for name, tc := range map[string]struct {
		target string
		cwd    string
		before string
		After  string
		want   string
	}{
		"a replacement keeps shared lines as context": {
			"a/b.go", "", "one\ntwo\nthree\n", "one\n2\nthree\n",
			"--- a/a/b.go\n+++ b/a/b.go\n@@ -1,3 +1,3 @@\n one\n-two\n+2\n three\n",
		},
		"new content is a creation": {
			"n.txt", "", "", "hello\nworld",
			"--- /dev/null\n+++ b/n.txt\n@@ -0,0 +1,2 @@\n+hello\n+world\n",
		},
		"nothing to show": {"", "", "a", "b", ""},
		"nothing changed": {"f", "", "same", "same", ""},
		"an absolute path names one file in both headers": {
			"/repo/README.md", "", "a\n", "b\n",
			"--- a/repo/README.md\n+++ b/repo/README.md\n@@ -1,1 +1,1 @@\n-a\n+b\n",
		},
		"a file in the session's directory is named from there": {
			"/ws/repo/src/a.go", "/ws/repo", "a\n", "b\n",
			"--- a/src/a.go\n+++ b/src/a.go\n@@ -1,1 +1,1 @@\n-a\n+b\n",
		},
		"a file outside it keeps its path": {
			"/elsewhere/a.go", "/ws/repo", "a\n", "b\n",
			"--- a/elsewhere/a.go\n+++ b/elsewhere/a.go\n@@ -1,1 +1,1 @@\n-a\n+b\n",
		},
		"context is bounded to three lines each side": {
			"c.go", "", "1\n2\n3\n4\n5\n6\n7\n8\n9\n", "1\n2\n3\n4\nfive\n6\n7\n8\n9\n",
			"--- a/c.go\n+++ b/c.go\n@@ -2,7 +2,7 @@\n 2\n 3\n 4\n-5\n+five\n 6\n 7\n 8\n",
		},
	} {
		t.Run(name, func(
			t *testing.T,
		) {
			call := tooldifffix.StartedTool(t, &tool.Event{
				ID: "t1", Kind: "edit", Target: tc.target, Cwd: tc.cwd, EditBefore: tc.before, EditAfter: tc.After,
			})

			assert.Equal(t, tc.want, call.Diff)
		})
	}
}
