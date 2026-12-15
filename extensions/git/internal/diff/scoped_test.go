package diff_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
)

func TestCommitScopeReadsTheCommitRange(t *testing.T) {
	cases := []actionCase{
		{
			name: "files of a commit", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","commit":"HEAD","view":"files"}`,
			want:   `"path":"b.txt","status":"added"`,
		},
		{
			name: "outline of a commit", action: diff.ActionDiff,
			values: `{"workspace":"ws-1","commit":"HEAD","view":"outline"}`,
			want:   `"path":"b.txt"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
