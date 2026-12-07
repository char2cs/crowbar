package decoration_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

func TestScopeMatches(t *testing.T) {
	key := keyOf(gitOwner, spaceOne, decoration.TargetFile, "/a", "row.badges")
	tests := []struct {
		name  string
		scope decoration.Scope
		want  bool
	}{
		{"empty scope matches everything", decoration.Scope{}, true},
		{"owner", decoration.Scope{Owner: gitOwner}, true},
		{"other owner", decoration.Scope{Owner: other}, false},
		{"space", decoration.Scope{Space: spaceOne}, true},
		{"other space", decoration.Scope{Space: spaceTwo}, false},
		{"target kind only", decoration.Scope{Target: decoration.Target{Kind: decoration.TargetFile}}, true},
		{"other target kind", decoration.Scope{Target: decoration.Target{Kind: decoration.TargetFolder}}, false},
		{"exact target", decoration.Scope{Target: decoration.Target{Kind: decoration.TargetFile, ID: "/a"}}, true},
		{"other target id", decoration.Scope{Target: decoration.Target{Kind: decoration.TargetFile, ID: "/b"}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.scope.Matches(key))
		})
	}
}
