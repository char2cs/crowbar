package place_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs/internal/place"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/tree"
)

func TestCandidates(t *testing.T) {
	tests := []struct {
		name  string
		scope tree.Scope
		want  []place.Candidate
	}{
		{name: "empty scope"},
		{name: "space only", scope: tree.Scope{Space: "/s"}, want: []place.Candidate{{Path: "/s"}}},
		{
			name:  "allocated before the space",
			scope: tree.Scope{Space: "/s", Allocated: []string{"/a", "/b"}},
			want:  []place.Candidate{{Path: "/a", Allocated: true}, {Path: "/b", Allocated: true}, {Path: "/s"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, place.Candidates(tt.scope))
		})
	}
}
