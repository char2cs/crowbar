package killwrite

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFolder_OwnerKey(t *testing.T) {
	tests := []struct {
		name   string
		folder Folder
		want   string
	}{
		{name: "owned", folder: Folder{Owner: "git", OwnerKey: "wt-1"}, want: "git/wt-1"},
		{name: "unowned", folder: Folder{Owner: "git"}},
		{name: "detached", folder: Folder{Owner: "git", OwnerKey: "wt-1", Detached: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.folder.ownerKey())
		})
	}
}
